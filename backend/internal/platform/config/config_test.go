package config

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func valid() map[string]string {
	values := map[string]string{
		"APP_ENV":             "production",
		"DATABASE_URL":        "postgres://user:hunter2@db/antrein",
		"PUBLIC_APP_URL":      "https://antrein.example",
		"TRUSTED_PROXY_CIDRS": "10.0.0.0/8, 127.0.0.1/32",
	}
	for index, name := range []string{"SESSION_TOKEN_PEPPER", "CSRF_SECRET", "FIELD_ENCRYPTION_KEY", "PII_DIGEST_KEY", "PUBLIC_TOKEN_KEY", "CHECK_IN_QR_KEY", "DELETION_LEDGER_KEY"} {
		values[name] = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{byte(index + 1)}, 32))
	}
	return values
}

func load(values map[string]string) (Config, error) {
	return Load(func(name string) string { return values[name] })
}

func TestLoadAcceptsCompleteConfiguration(t *testing.T) {
	config, err := load(valid())
	if err != nil {
		t.Fatal(err)
	}
	if config.PublicURL.String() != "https://antrein.example" || len(config.TrustedProxies) != 2 || config.Development() {
		t.Fatalf("unexpected configuration: %+v", config.PublicURL)
	}
}

func TestLoadRejectsUnsafeConfigurationWithoutLeakingValues(t *testing.T) {
	tests := map[string]struct{ name, value, want string }{
		"missing database":   {"DATABASE_URL", "", "DATABASE_URL"},
		"missing secret":     {"CSRF_SECRET", "", "CSRF_SECRET"},
		"short secret":       {"CSRF_SECRET", "c2VjcmV0", "CSRF_SECRET"},
		"plain http":         {"PUBLIC_APP_URL", "http://antrein.example", "PUBLIC_APP_URL"},
		"long access ttl":    {"SESSION_ACCESS_TTL", "2h", "SESSION_ACCESS_TTL"},
		"unknown env":        {"APP_ENV", "prod", "APP_ENV"},
		"rate limit off":     {"RATE_LIMIT_ENABLED", "false", "RATE_LIMIT_ENABLED"},
		"redis requested":    {"REDIS_ENABLED", "true", "REDIS_ENABLED"},
		"bad proxy":          {"TRUSTED_PROXY_CIDRS", "everyone", "TRUSTED_PROXY_CIDRS"},
		"duplicated secrets": {"CSRF_SECRET", valid()["PII_DIGEST_KEY"], "independent"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			values := valid()
			values[test.name] = test.value
			_, err := load(values)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Load() error = %v, want mention of %s", err, test.want)
			}
			for _, secret := range []string{"hunter2", values["PII_DIGEST_KEY"], "c2VjcmV0"} {
				if strings.Contains(err.Error(), secret) {
					t.Fatalf("error leaks a configured value: %v", err)
				}
			}
		})
	}
}
