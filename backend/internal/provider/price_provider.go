package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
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
	Source    string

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
	httpClient *http.Client
	metaBySym  map[string]TokenMeta
	apiKey     string

	mu               sync.RWMutex
	cachedBySymbol   map[string]PriceQuote
	nextFetchAllowed time.Time
	minFetchInterval time.Duration
	staleTTL         time.Duration
	defaultLimit     int
}

func NewCoinGeckoProvider() *CoinGeckoProvider {
	metas := []TokenMeta{
		{Symbol: "BTC", Name: "Bitcoin", ID: "bitcoin"},
		{Symbol: "ETH", Name: "Ethereum", ID: "ethereum"},
		{Symbol: "SOL", Name: "Solana", ID: "solana"},
		{Symbol: "ADA", Name: "Cardano", ID: "cardano"},
		{Symbol: "XRP", Name: "XRP", ID: "ripple"},
		{Symbol: "DOGE", Name: "Dogecoin", ID: "dogecoin"},
	}

	metaBySym := make(map[string]TokenMeta, len(metas))
	for _, meta := range metas {
		metaBySym[meta.Symbol] = meta
	}

	return &CoinGeckoProvider{
		httpClient:       &http.Client{Timeout: 5 * time.Second},
		metaBySym:        metaBySym,
		apiKey:           strings.TrimSpace(os.Getenv("COINGECKO_API_KEY")),
		cachedBySymbol:   make(map[string]PriceQuote, len(metas)),
		minFetchInterval: durationFromEnv("PRICE_MIN_FETCH_INTERVAL", 5*time.Second),
		staleTTL:         durationFromEnv("PRICE_STALE_TTL", 2*time.Minute),
		defaultLimit:     intFromEnv("PRICE_DEFAULT_LIMIT", 100),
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
		req.Header.Set("x-cg-demo-api-key", p.apiKey)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		log.Printf("price provider: CoinGecko request failed (%v), using mock-fallback", err)
		p.extendBackoff(time.Now().UTC().Add(2 * p.minFetchInterval))
		if cached := p.readFromCache(metas, time.Now().UTC()); len(cached) > 0 {
			return cached, nil
		}
		return p.mockFallback(metas), nil
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("price provider: CoinGecko returned status %d, using mock-fallback", resp.StatusCode)
		if resp.StatusCode == http.StatusTooManyRequests {
			p.extendBackoff(time.Now().UTC().Add(20 * time.Second))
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
		meta := TokenMeta{
			Symbol: strings.ToUpper(item.Symbol),
			Name:   item.Name,
			ID:     item.ID,
		}
		quotes = append(quotes, PriceQuote{
			Meta:         meta,
			PriceUSD:     item.CurrentPrice,
			UpdatedAt:    now,
			Source:       "coingecko",
			Change1hPct:  item.PriceChangePercentage1hInCurrency,
			Change24hPct: item.PriceChangePercentage24hInCurrency,
			Change7dPct:  item.PriceChangePercentage7dInCurrency,
			Volume24hUSD: item.TotalVolume,
			MarketCapUSD: item.MarketCap,
		})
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

func (p *CoinGeckoProvider) buildMarketsEndpoint(ids []string) string {
	base := "https://api.coingecko.com/api/v3/coins/markets?vs_currency=usd&price_change_percentage=1h,24h,7d&sparkline=false"

	if len(ids) == 0 {
		return fmt.Sprintf("%s&order=market_cap_desc&per_page=%d&page=1", base, p.defaultLimit)
	}

	return fmt.Sprintf("%s&ids=%s&order=market_cap_desc&per_page=%d&page=1", base, strings.Join(ids, ","), len(ids))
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
		quote.Source = "coingecko-cache"
		quotes = append(quotes, quote)
	}
	return quotes
}

func durationFromEnv(name string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds <= 0 {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}

func intFromEnv(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	if value > 250 {
		return 250
	}
	return value
}

type coinGeckoMarket struct {
	ID                                 string  `json:"id"`
	Symbol                             string  `json:"symbol"`
	Name                               string  `json:"name"`
	CurrentPrice                       float64 `json:"current_price"`
	MarketCap                          float64 `json:"market_cap"`
	TotalVolume                        float64 `json:"total_volume"`
	PriceChangePercentage1hInCurrency  float64 `json:"price_change_percentage_1h_in_currency"`
	PriceChangePercentage24hInCurrency float64 `json:"price_change_percentage_24h_in_currency"`
	PriceChangePercentage7dInCurrency  float64 `json:"price_change_percentage_7d_in_currency"`
}

func (p *CoinGeckoProvider) mockFallback(metas []TokenMeta) []PriceQuote {
	now := time.Now().UTC()
	quotes := make([]PriceQuote, 0, len(metas))
	for idx, meta := range metas {
		quotes = append(quotes, PriceQuote{
			Meta:      meta,
			PriceUSD:  50 + float64(idx+1)*111.11,
			UpdatedAt: now,
			Source:    "mock-fallback",
		})
	}
	return quotes
}
