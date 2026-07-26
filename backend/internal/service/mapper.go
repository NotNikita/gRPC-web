package service

import (
	"strings"

	cryptov1 "grpcweb-demo/gen/crypto/v1"
	"grpcweb-demo/internal/provider"
)

// toProtoToken maps an internal PriceQuote to the wire TokenSummary message.
func toProtoToken(quote provider.PriceQuote) *cryptov1.TokenSummary {
	return &cryptov1.TokenSummary{
		Symbol:        strings.ToUpper(quote.Meta.Symbol),
		Name:          quote.Meta.Name,
		PriceUsd:      quote.PriceUSD,
		UpdatedAtMs:   quote.UpdatedAt.UnixMilli(),
		Source:        string(quote.Source),
		Change_1HPct:  quote.Change1hPct,
		Change_24HPct: quote.Change24hPct,
		Change_7DPct:  quote.Change7dPct,
		Volume_24HUsd: quote.Volume24hUSD,
		MarketCapUsd:  quote.MarketCapUSD,
	}
}
