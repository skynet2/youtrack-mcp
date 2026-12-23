package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Success(t *testing.T) {
	tests := []struct {
		name           string
		yaml           string
		env            map[string]string
		wantURL        string
		wantToken      string
		wantTimeout    time.Duration
		wantLogLevel   string
		wantTransport  string
		wantListenAddr string
		wantAPIKey     string
	}{
		{
			name:           "yaml only",
			yaml:           "url: https://yt.example.com\ntoken: abc123\n",
			wantURL:        "https://yt.example.com",
			wantToken:      "abc123",
			wantTimeout:    30 * time.Second,
			wantLogLevel:   "info",
			wantTransport:  "stdio",
			wantListenAddr: ":8080",
		},
		{
			name:           "http transport with api key",
			yaml:           "url: https://yt.example.com\ntoken: abc123\ntransport: http\nlisten_addr: \":9000\"\napi_key: topsecret\n",
			wantURL:        "https://yt.example.com",
			wantToken:      "abc123",
			wantTimeout:    30 * time.Second,
			wantLogLevel:   "info",
			wantTransport:  "http",
			wantListenAddr: ":9000",
			wantAPIKey:     "topsecret",
		},
		{
			name:           "http transport without api key",
			yaml:           "url: https://yt.example.com\ntoken: abc123\ntransport: http\n",
			wantURL:        "https://yt.example.com",
			wantToken:      "abc123",
			wantTimeout:    30 * time.Second,
			wantLogLevel:   "info",
			wantTransport:  "http",
			wantListenAddr: ":8080",
		},
		{
			name: "env overrides yaml url",
			yaml: "url: https://yt.example.com\ntoken: abc123\n",
			env: map[string]string{
				"YOUTRACK_URL": "https://override.example.com",
			},
			wantURL:        "https://override.example.com",
			wantToken:      "abc123",
			wantTimeout:    30 * time.Second,
			wantLogLevel:   "info",
			wantTransport:  "stdio",
			wantListenAddr: ":8080",
		},
		{
			name: "env only without yaml file",
			env: map[string]string{
				"YOUTRACK_URL":   "https://env.example.com",
				"YOUTRACK_TOKEN": "envtoken",
			},
			wantURL:        "https://env.example.com",
			wantToken:      "envtoken",
			wantTimeout:    30 * time.Second,
			wantLogLevel:   "info",
			wantTransport:  "stdio",
			wantListenAddr: ":8080",
		},
		{
			name:           "defaults for timeout and log_level",
			yaml:           "url: https://yt.example.com\ntoken: abc123\ntimeout: 10s\nlog_level: debug\n",
			wantURL:        "https://yt.example.com",
			wantToken:      "abc123",
			wantTimeout:    10 * time.Second,
			wantLogLevel:   "debug",
			wantTransport:  "stdio",
			wantListenAddr: ":8080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			cfgPath := filepath.Join(t.TempDir(), "config.yaml")

			if tt.yaml != "" {
				require.NoError(t, os.WriteFile(cfgPath, []byte(tt.yaml), 0o644))
			}

			cfg, err := Load(cfgPath)

			require.NoError(t, err)
			assert.Equal(t, tt.wantURL, cfg.URL)
			assert.Equal(t, tt.wantToken, cfg.Token)
			assert.Equal(t, tt.wantTimeout, cfg.Timeout)
			assert.Equal(t, tt.wantLogLevel, cfg.LogLevel)
			assert.Equal(t, tt.wantTransport, cfg.Transport)
			assert.Equal(t, tt.wantListenAddr, cfg.ListenAddr)
			assert.Equal(t, tt.wantAPIKey, cfg.APIKey)
		})
	}
}

func TestLoad_Headers_Success(t *testing.T) {
	const base = "url: https://yt.example.com\ntoken: abc123\n"
	tests := []struct {
		name string
		yaml string
		env  string
		want map[string]string
	}{
		{
			name: "yaml",
			yaml: base + "headers:\n  X-Static: one\n",
			want: map[string]string{"X-Static": "one"},
		},
		{
			name: "env keeps equals signs in values",
			yaml: base,
			env:  "CF-Access-Client-Id=cid, CF-Access-Client-Secret=sec=with=eq",
			want: map[string]string{
				"Cf-Access-Client-Id":     "cid",
				"Cf-Access-Client-Secret": "sec=with=eq",
			},
		},
		{
			name: "env overrides yaml and keeps the rest",
			yaml: base + "headers:\n  CF-Access-Client-Id: yaml-cid\n  X-Static: one\n",
			env:  "CF-Access-Client-Id=env-cid",
			want: map[string]string{"Cf-Access-Client-Id": "env-cid", "X-Static": "one"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("YOUTRACK_HEADERS", tt.env)
			cfgPath := filepath.Join(t.TempDir(), "config.yaml")
			require.NoError(t, os.WriteFile(cfgPath, []byte(tt.yaml), 0o644))

			cfg, err := Load(cfgPath)

			require.NoError(t, err)
			assert.Equal(t, tt.want, cfg.Headers)
		})
	}
}

func TestLoad_Failure(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		env     map[string]string
		wantErr string
	}{
		{
			name:    "missing url",
			yaml:    "token: abc123\n",
			wantErr: "config: url is required",
		},
		{
			name:    "missing token",
			yaml:    "url: https://yt.example.com\n",
			wantErr: "config: token is required",
		},
		{
			name:    "unknown transport",
			yaml:    "url: https://yt.example.com\ntoken: abc123\ntransport: grpc\n",
			wantErr: `config: unknown transport "grpc"`,
		},
		{
			name:    "malformed header env",
			yaml:    "url: https://yt.example.com\ntoken: abc123\n",
			env:     map[string]string{"YOUTRACK_HEADERS": "A=1,nonsense"},
			wantErr: "config: YOUTRACK_HEADERS entry 2 is not Name=Value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			cfgPath := filepath.Join(t.TempDir(), "config.yaml")

			if tt.yaml != "" {
				require.NoError(t, os.WriteFile(cfgPath, []byte(tt.yaml), 0o644))
			}

			_, err := Load(cfgPath)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}
