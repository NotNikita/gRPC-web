package service

import (
	"context"
	"strings"
	"time"

	cryptov1 "grpcweb-demo/gen/crypto/v1"
	"grpcweb-demo/internal/provider"
)

type CryptoMarketService struct {
	cryptov1.UnimplementedCryptoMarketServiceServer
	provider provider.PriceProvider
}

func NewCryptoMarketService(priceProvider provider.PriceProvider) *CryptoMarketService {
	return &CryptoMarketService{provider: priceProvider}
}

func (s *CryptoMarketService) GetDashboardSnapshot(
	ctx context.Context,
	req *cryptov1.GetDashboardSnapshotRequest,
) (*cryptov1.GetDashboardSnapshotResponse, error) {
	quotes, err := s.provider.FetchPrices(ctx, req.GetSymbols())
	if err != nil {
		return nil, err
	}

	resp := &cryptov1.GetDashboardSnapshotResponse{
		Tokens:        make([]*cryptov1.TokenSummary, 0, len(quotes)),
		GeneratedAtMs: time.Now().UTC().UnixMilli(),
	}
	for _, quote := range quotes {
		resp.Tokens = append(resp.Tokens, toProtoToken(quote))
	}
	return resp, nil
}

func (s *CryptoMarketService) GetTokenSummary(
	ctx context.Context,
	req *cryptov1.GetTokenSummaryRequest,
) (*cryptov1.GetTokenSummaryResponse, error) {
	quote, err := s.provider.FetchOne(ctx, req.GetSymbol())
	if err != nil {
		return nil, err
	}

	return &cryptov1.GetTokenSummaryResponse{Token: toProtoToken(quote)}, nil
}

func (s *CryptoMarketService) StreamMarket(
	req *cryptov1.StreamMarketRequest,
	stream cryptov1.CryptoMarketService_StreamMarketServer,
) error {
	intervalMs := req.GetIntervalMs()
	if intervalMs < 500 {
		intervalMs = 1500
	}

	symbols := req.GetSymbols()
	if len(symbols) == 0 {
		symbols = []string{"BTC", "ETH", "SOL", "ADA"}
	}

	ticker := time.NewTicker(time.Duration(intervalMs) * time.Millisecond)
	defer ticker.Stop()

	for {
		quotes, err := s.provider.FetchPrices(stream.Context(), symbols)
		if err == nil {
			for _, quote := range quotes {
				if err := stream.Send(&cryptov1.MarketUpdate{
					Token:         toProtoToken(quote),
					GeneratedAtMs: time.Now().UTC().UnixMilli(),
				}); err != nil {
					return err
				}
			}
		}

		select {
		case <-stream.Context().Done():
			return nil
		case <-ticker.C:
		}
	}
}

func toProtoToken(quote provider.PriceQuote) *cryptov1.TokenSummary {
	return &cryptov1.TokenSummary{
		Symbol:      strings.ToUpper(quote.Meta.Symbol),
		Name:        quote.Meta.Name,
		PriceUsd:    quote.PriceUSD,
		UpdatedAtMs: quote.UpdatedAt.UnixMilli(),
		Source:      quote.Source,
		Change_1HPct:  quote.Change1hPct,
		Change_24HPct: quote.Change24hPct,
		Change_7DPct:  quote.Change7dPct,
		Volume_24HUsd: quote.Volume24hUSD,
		MarketCapUsd: quote.MarketCapUSD,
	}
}
