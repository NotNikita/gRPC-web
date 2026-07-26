package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv(apiKeyEnv, "test-key")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	t.Run("durations parse", func(t *testing.T) {
		cases := []struct {
			name string
			got  time.Duration
			want time.Duration
		}{
			{"request_timeout", cfg.CoinGecko.RequestTimeout.Std(), 5 * time.Second},
			{"min_fetch_interval", cfg.Provider.MinFetchInterval.Std(), 5 * time.Second},
			{"stale_ttl", cfg.Provider.StaleTTL.Std(), 2 * time.Minute},
			{"rate_limit_backoff", cfg.Provider.RateLimitBackoff.Std(), 20 * time.Second},
			{"stream default_interval", cfg.Stream.DefaultInterval.Std(), 1500 * time.Millisecond},
			{"stream min_interval", cfg.Stream.MinInterval.Std(), 500 * time.Millisecond},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if tc.got != tc.want {
					t.Errorf("got %v, want %v", tc.got, tc.want)
				}
			})
		}
	})

	t.Run("tokens loaded", func(t *testing.T) {
		if len(cfg.Tokens) != 6 {
			t.Fatalf("got %d tokens, want 6", len(cfg.Tokens))
		}
		if cfg.Tokens[0].Symbol != "BTC" || cfg.Tokens[0].ID != "bitcoin" {
			t.Errorf("unexpected first token: %+v", cfg.Tokens[0])
		}
	})

	t.Run("api key overlaid from env", func(t *testing.T) {
		if cfg.CoinGecko.APIKey != "test-key" {
			t.Errorf("got API key %q, want %q", cfg.CoinGecko.APIKey, "test-key")
		}
	})
}
