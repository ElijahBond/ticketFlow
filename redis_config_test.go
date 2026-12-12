package main

import (
	"crypto/tls"
	"strings"
	"testing"
)

func TestRedisOptionsFromEnv(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		addr     string
		wantAddr string
		wantTLS  bool
		wantUser string
		wantPass string
	}{
		{
			name:     "local address",
			addr:     "redis:6379",
			wantAddr: "redis:6379",
		},
		{
			name:     "plain local URL",
			url:      "redis://127.0.0.1:6379/0",
			wantAddr: "127.0.0.1:6379",
		},
		{
			name:     "TLS URL takes priority over local address",
			url:      "rediss://default:example%40password@redis.example.invalid:6379/0",
			addr:     "redis:6379",
			wantAddr: "redis.example.invalid:6379",
			wantTLS:  true,
			wantUser: "default",
			wantPass: "example@password",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("REDIS_URL", tt.url)
			t.Setenv("REDIS_ADDR", tt.addr)
			options, err := redisOptionsFromEnv()
			if err != nil {
				t.Fatal(err)
			}
			if options.Addr != tt.wantAddr || options.Username != tt.wantUser || options.Password != tt.wantPass || options.DB != 0 {
				t.Fatal("unexpected Redis address, credentials or database")
			}
			if options.Protocol != 2 || !options.ContextTimeoutEnabled {
				t.Fatal("RESP2 and context timeouts must remain enabled")
			}
			if (options.TLSConfig != nil) != tt.wantTLS {
				t.Fatal("unexpected TLS configuration")
			}
			if tt.wantTLS && (options.TLSConfig.InsecureSkipVerify || options.TLSConfig.ServerName != "redis.example.invalid" || options.TLSConfig.MinVersion < tls.VersionTLS12) {
				t.Fatal("TLS must verify the server certificate and hostname with TLS 1.2 or newer")
			}
		})
	}
}

func TestRedisOptionsFromEnvInvalidURL(t *testing.T) {
	t.Setenv("REDIS_URL", "rediss://default:example-secret%zz@redis.example.invalid:6379/0")
	t.Setenv("REDIS_ADDR", "redis:6379")
	options, err := redisOptionsFromEnv()
	if err == nil || options != nil {
		t.Fatal("invalid URL must fail instead of falling back to the local address")
	}
	if strings.Contains(err.Error(), "example-secret") {
		t.Fatal("configuration errors must not expose the Redis password")
	}
}
