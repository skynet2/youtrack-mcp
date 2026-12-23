package config

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	URL        string        `mapstructure:"url"`
	Token      string        `mapstructure:"token"`
	Timeout    time.Duration `mapstructure:"timeout"`
	LogLevel   string        `mapstructure:"log_level"`
	Transport  string        `mapstructure:"transport"`
	ListenAddr string        `mapstructure:"listen_addr"`
	APIKey     string        `mapstructure:"api_key"`
	// Headers go on every YouTrack request, e.g. Cloudflare Access service tokens.
	Headers map[string]string `mapstructure:"headers"`
}

const (
	TransportStdio = "stdio"
	TransportHTTP  = "http"
)

func Load(path string) (Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetEnvPrefix("YOUTRACK")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	v.SetDefault("timeout", "30s")
	v.SetDefault("log_level", "info")
	v.SetDefault("transport", TransportStdio)
	v.SetDefault("listen_addr", ":8080")

	for _, k := range []string{"url", "token", "timeout", "log_level", "transport", "listen_addr", "api_key"} {
		_ = v.BindEnv(k)
	}

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) && !os.IsNotExist(err) {
			return Config{}, fmt.Errorf("config: read: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("config: unmarshal: %w", err)
	}

	headers, err := mergeHeaders(cfg.Headers, os.Getenv("YOUTRACK_HEADERS"))
	if err != nil {
		return Config{}, err
	}
	cfg.Headers = headers

	if cfg.URL == "" {
		return Config{}, errors.New("config: url is required")
	}
	if cfg.Token == "" {
		return Config{}, errors.New("config: token is required")
	}
	switch cfg.Transport {
	case TransportStdio, TransportHTTP:
	default:
		return Config{}, fmt.Errorf("config: unknown transport %q", cfg.Transport)
	}
	return cfg, nil
}

// mergeHeaders adds comma-separated Name=Value pairs from env on top of the YAML headers.
// Names are canonicalized because viper lowercases YAML keys.
func mergeHeaders(yaml map[string]string, env string) (map[string]string, error) {
	out := make(map[string]string, len(yaml))
	for name, value := range yaml {
		out[http.CanonicalHeaderKey(name)] = value
	}
	if strings.TrimSpace(env) == "" {
		return out, nil
	}

	for i, pair := range strings.Split(env, ",") {
		name, value, ok := strings.Cut(pair, "=")
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			// The entry may hold a secret, so report only its position.
			return nil, fmt.Errorf("config: YOUTRACK_HEADERS entry %d is not Name=Value", i+1)
		}
		out[http.CanonicalHeaderKey(name)] = strings.TrimSpace(value)
	}
	return out, nil
}
