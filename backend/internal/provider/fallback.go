package provider

import "time"

// Synthetic pricing used only when neither upstream nor cache can serve a quote.
const (
	mockBasePrice = 50.0
	mockPriceStep = 111.11
)

// mockFallback synthesizes deterministic placeholder quotes so the dashboard
// still renders when CoinGecko is unavailable and the cache is empty.
func (p *CoinGeckoProvider) mockFallback(metas []TokenMeta) []PriceQuote {
	now := time.Now().UTC()
	quotes := make([]PriceQuote, 0, len(metas))
	for idx, meta := range metas {
		quotes = append(quotes, PriceQuote{
			Meta:      meta,
			PriceUSD:  mockBasePrice + float64(idx+1)*mockPriceStep,
			UpdatedAt: now,
			Source:    SourceMockFallback,
		})
	}
	return quotes
}
