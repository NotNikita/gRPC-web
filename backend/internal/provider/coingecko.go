package provider

import (
	"fmt"
	"strings"
	"time"
)

// Fixed parts of the CoinGecko markets query contract. These are not operator
// tunables (unlike the values in config), so they live as constants here.
const (
	queryOrder      = "market_cap_desc"
	querySparkline  = "false"
	queryChangePcts = "1h,24h,7d"
	queryPage       = 1

	// networkBackoffMultiplier extends the fetch window to N x the min interval
	// after a network-level failure.
	networkBackoffMultiplier = 2
)

// coinGeckoMarket is one entry of the CoinGecko /coins/markets response.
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

// buildMarketsEndpoint assembles the markets URL for the given coin IDs. When no
// IDs are supplied it falls back to a top-N-by-market-cap listing.
func (p *CoinGeckoProvider) buildMarketsEndpoint(ids []string) string {
	base := fmt.Sprintf(
		"%s?vs_currency=%s&price_change_percentage=%s&sparkline=%s",
		p.baseURL, p.vsCurrency, queryChangePcts, querySparkline,
	)

	if len(ids) == 0 {
		return fmt.Sprintf("%s&order=%s&per_page=%d&page=%d", base, queryOrder, p.defaultLimit, queryPage)
	}

	return fmt.Sprintf(
		"%s&ids=%s&order=%s&per_page=%d&page=%d",
		base, strings.Join(ids, ","), queryOrder, len(ids), queryPage,
	)
}

// toPriceQuote maps a CoinGecko market entry to an internal PriceQuote.
func toPriceQuote(item coinGeckoMarket, now time.Time) PriceQuote {
	return PriceQuote{
		Meta: TokenMeta{
			Symbol: strings.ToUpper(item.Symbol),
			Name:   item.Name,
			ID:     item.ID,
		},
		PriceUSD:     item.CurrentPrice,
		UpdatedAt:    now,
		Source:       SourceCoinGecko,
		Change1hPct:  item.PriceChangePercentage1hInCurrency,
		Change24hPct: item.PriceChangePercentage24hInCurrency,
		Change7dPct:  item.PriceChangePercentage7dInCurrency,
		Volume24hUSD: item.TotalVolume,
		MarketCapUSD: item.MarketCap,
	}
}
