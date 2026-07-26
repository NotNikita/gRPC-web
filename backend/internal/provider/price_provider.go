package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"grpcweb-demo/internal/config"
)

// DataSource identifies which path served a quote.
type DataSource string

const (
	SourceCoinGecko      DataSource = "coingecko"
	SourceCoinGeckoCache DataSource = "coingecko-cache"
	SourceMockFallback   DataSource = "mock-fallback"
)

type TokenMeta struct {
	Symbol string
	Name   string
	ID     string
}

type PriceQuote struct {
	Meta      TokenMeta
	PriceUSD  float64
	UpdatedAt time.Time
	Source    DataSource

	Change1hPct  float64
	Change24hPct float64
	Change7dPct  float64
	Volume24hUSD float64
	MarketCapUSD float64
}

type PriceProvider interface {
	FetchPrices(ctx context.Context, symbols []string) ([]PriceQuote, error)
	FetchOne(ctx context.Context, symbol string) (PriceQuote, error)
}

type CoinGeckoProvider struct {
	httpClient   *http.Client
	metaBySym    map[string]TokenMeta
	apiKey       string
	apiKeyHeader string
	baseURL      string
	vsCurrency   string

	mu               sync.RWMutex
	cachedBySymbol   map[string]PriceQuote
	nextFetchAllowed time.Time
	minFetchInterval time.Duration
	staleTTL         time.Duration
	rateLimitBackoff time.Duration
	defaultLimit     int
}

func NewCoinGeckoProvider(cfg *config.Config) *CoinGeckoProvider {
	metaBySym := make(map[string]TokenMeta, len(cfg.Tokens))
	for _, token := range cfg.Tokens {
		symbol := strings.ToUpper(token.Symbol)
		metaBySym[symbol] = TokenMeta{Symbol: symbol, Name: token.Name, ID: token.ID}
	}

	return &CoinGeckoProvider{
		httpClient:       &http.Client{Timeout: cfg.CoinGecko.RequestTimeout.Std()},
		metaBySym:        metaBySym,
		apiKey:           cfg.CoinGecko.APIKey,
		apiKeyHeader:     cfg.CoinGecko.APIKeyHeader,
		baseURL:          cfg.CoinGecko.BaseURL,
		vsCurrency:       cfg.CoinGecko.VsCurrency,
		cachedBySymbol:   make(map[string]PriceQuote, len(cfg.Tokens)),
		minFetchInterval: cfg.Provider.MinFetchInterval.Std(),
		staleTTL:         cfg.Provider.StaleTTL.Std(),
		rateLimitBackoff: cfg.Provider.RateLimitBackoff.Std(),
		defaultLimit:     cfg.Provider.DefaultLimit,
	}
}

func (p *CoinGeckoProvider) DefaultSymbols() []string {
	symbols := make([]string, 0, len(p.metaBySym))
	for symbol := range p.metaBySym {
		symbols = append(symbols, symbol)
	}
	sort.Strings(symbols)
	return symbols
}

func (p *CoinGeckoProvider) FetchOne(ctx context.Context, symbol string) (PriceQuote, error) {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))
	quotes, err := p.FetchPrices(ctx, []string{symbol})
	if err != nil {
		return PriceQuote{}, err
	}
	if len(quotes) == 0 {
		return PriceQuote{}, fmt.Errorf("symbol %s is not supported", symbol)
	}
	return quotes[0], nil
}

func (p *CoinGeckoProvider) FetchPrices(ctx context.Context, symbols []string) ([]PriceQuote, error) {
	metas := make([]TokenMeta, 0, len(symbols))
	for _, rawSymbol := range symbols {
		symbol := strings.ToUpper(strings.TrimSpace(rawSymbol))
		if symbol == "" {
			continue
		}
		meta, ok := p.metaBySym[symbol]
		if !ok {
			continue
		}
		metas = append(metas, meta)
	}

	if len(metas) == 0 {
		for _, symbol := range p.DefaultSymbols() {
			metas = append(metas, p.metaBySym[symbol])
		}
	}

	ids := make([]string, 0, len(metas))
	for _, meta := range metas {
		ids = append(ids, meta.ID)
	}

	now := time.Now().UTC()
	if cached := p.readFromCache(metas, now); len(cached) > 0 {
		p.mu.RLock()
		nextAllowed := p.nextFetchAllowed
		p.mu.RUnlock()

		if now.Before(nextAllowed) {
			return cached, nil
		}
	}

	if !p.reserveFetchWindow(now) {
		if cached := p.readFromCache(metas, now); len(cached) > 0 {
			return cached, nil
		}
		return p.mockFallback(metas), nil
	}

	endpoint := p.buildMarketsEndpoint(ids)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if p.apiKey != "" {
		req.Header.Set(p.apiKeyHeader, p.apiKey)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		log.Printf("price provider: CoinGecko request failed (%v), using mock-fallback", err)
		p.extendBackoff(time.Now().UTC().Add(networkBackoffMultiplier * p.minFetchInterval))
		if cached := p.readFromCache(metas, time.Now().UTC()); len(cached) > 0 {
			return cached, nil
		}
		return p.mockFallback(metas), nil
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("price provider: CoinGecko returned status %d, using mock-fallback", resp.StatusCode)
		if resp.StatusCode == http.StatusTooManyRequests {
			p.extendBackoff(time.Now().UTC().Add(p.rateLimitBackoff))
		}
		if cached := p.readFromCache(metas, time.Now().UTC()); len(cached) > 0 {
			return cached, nil
		}
		return p.mockFallback(metas), nil
	}

	var payload []coinGeckoMarket
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		log.Printf("price provider: CoinGecko decode failed (%v), using mock-fallback", err)
		if cached := p.readFromCache(metas, time.Now().UTC()); len(cached) > 0 {
			return cached, nil
		}
		return p.mockFallback(metas), nil
	}

	now = time.Now().UTC()
	quotes := make([]PriceQuote, 0, len(payload))
	for _, item := range payload {
		quotes = append(quotes, toPriceQuote(item, now))
	}

	if len(quotes) == 0 {
		log.Printf("price provider: CoinGecko payload had no usable quotes, using mock-fallback")
		if cached := p.readFromCache(metas, time.Now().UTC()); len(cached) > 0 {
			return cached, nil
		}
		return p.mockFallback(metas), nil
	}
	p.updateCache(quotes)
	log.Printf("price provider: CoinGecko success for %d symbols", len(quotes))
	return quotes, nil
}

func (p *CoinGeckoProvider) reserveFetchWindow(now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if now.Before(p.nextFetchAllowed) {
		return false
	}
	p.nextFetchAllowed = now.Add(p.minFetchInterval)
	return true
}

func (p *CoinGeckoProvider) extendBackoff(next time.Time) {
	p.mu.Lock()
	if p.nextFetchAllowed.Before(next) {
		p.nextFetchAllowed = next
	}
	p.mu.Unlock()
}

func (p *CoinGeckoProvider) updateCache(quotes []PriceQuote) {
	p.mu.Lock()
	for _, quote := range quotes {
		symbol := strings.ToUpper(quote.Meta.Symbol)
		p.cachedBySymbol[symbol] = quote
	}
	p.mu.Unlock()
}

func (p *CoinGeckoProvider) readFromCache(metas []TokenMeta, now time.Time) []PriceQuote {
	p.mu.RLock()
	defer p.mu.RUnlock()

	quotes := make([]PriceQuote, 0, len(metas))
	for _, meta := range metas {
		quote, ok := p.cachedBySymbol[strings.ToUpper(meta.Symbol)]
		if !ok {
			continue
		}
		if now.Sub(quote.UpdatedAt) > p.staleTTL {
			continue
		}
		quote.Source = SourceCoinGeckoCache
		quotes = append(quotes, quote)
	}
	return quotes
}
