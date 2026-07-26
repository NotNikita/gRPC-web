package config

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// apiKeyEnv holds the CoinGecko API key. It is a secret and therefore lives in
// the environment rather than the committed YAML.
const apiKeyEnv = "COINGECKO_API_KEY"

//go:embed config.yaml
var configBytes []byte

// Config is the fully resolved backend configuration.
type Config struct {
	CoinGecko CoinGeckoConfig `yaml:"coingecko"`
	Provider  ProviderConfig  `yaml:"provider"`
	Stream    StreamConfig    `yaml:"stream"`
	Tokens    []TokenConfig   `yaml:"tokens"`
}

// CoinGeckoConfig describes how to reach the upstream CoinGecko API.
// APIKey is populated from the environment, not the YAML.
type CoinGeckoConfig struct {
	BaseURL        string   `yaml:"base_url"`
	APIKeyHeader   string   `yaml:"api_key_header"`
	RequestTimeout Duration `yaml:"request_timeout"`
	VsCurrency     string   `yaml:"vs_currency"`
	APIKey         string   `yaml:"-"`
}

// ProviderConfig holds the throttle/cache tuning for the price provider.
type ProviderConfig struct {
	MinFetchInterval Duration `yaml:"min_fetch_interval"`
	StaleTTL         Duration `yaml:"stale_ttl"`
	DefaultLimit     int      `yaml:"default_limit"`
	MaxLimit         int      `yaml:"max_limit"`
	RateLimitBackoff Duration `yaml:"rate_limit_backoff"`
}

// StreamConfig holds the defaults for the StreamMarket RPC.
type StreamConfig struct {
	DefaultInterval Duration `yaml:"default_interval"`
	MinInterval     Duration `yaml:"min_interval"`
	DefaultSymbols  []string `yaml:"default_symbols"`
}

// TokenConfig is one supported token's metadata.
type TokenConfig struct {
	Symbol string `yaml:"symbol"`
	Name   string `yaml:"name"`
	ID     string `yaml:"id"`
}

// Load parses the embedded YAML and overlays secrets from the environment.
func Load() (*Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(configBytes, &cfg); err != nil {
		return nil, fmt.Errorf("config: parse embedded yaml: %w", err)
	}

	cfg.CoinGecko.APIKey = strings.TrimSpace(os.Getenv(apiKeyEnv))
	return &cfg, nil
}

// Duration is a time.Duration that unmarshals from a Go duration string
// (e.g. "5s", "2m", "1500ms") so the YAML stays human-readable.
type Duration time.Duration

// Std returns the underlying time.Duration.
func (d Duration) Std() time.Duration {
	return time.Duration(d)
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	var raw string
	if err := value.Decode(&raw); err != nil {
		return fmt.Errorf("config: duration must be a string: %w", err)
	}

	parsed, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("config: invalid duration %q: %w", raw, err)
	}
	*d = Duration(parsed)
	return nil
}
