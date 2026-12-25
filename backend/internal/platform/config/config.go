// Package config loads and validates process configuration from environment
// variables. Errors name the variable but never echo its value.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Keys holds independent secrets. Reusing one key across purposes is rejected.
type Keys struct {
	SessionPepper []byte
	CSRF          []byte
	FieldCipher   []byte
	PIIDigest     []byte
	PublicToken   []byte
	CheckInQR     []byte
	Ledger        []byte
}

// Config is the validated runtime configuration.
type Config struct {
	Environment       string
	HTTPAddr          string
	MetricsAddr       string
	PublicURL         *url.URL
	DatabaseURL       string
	DatabaseMaxConns  int32
	StatementTimeout  time.Duration
	ShutdownGrace     time.Duration
	LogLevel          string
	LogFormat         string
	TrustedProxies    []netip.Prefix
	AccessTTL         time.Duration
	RefreshIdleTTL    time.Duration
	SessionTTL        time.Duration
	Heartbeat         time.Duration
	MaxStreams        int
	RealtimePoll      time.Duration
	WorkerInterval    time.Duration
	RetentionInterval time.Duration
	RateLimitEnabled  bool
	Keys              Keys
}

// Development reports whether relaxed developer ergonomics are allowed.
func (c Config) Development() bool {
	return c.Environment == "development" || c.Environment == "test"
}

type loader struct {
	get      func(string) string
	problems []error
}

func (l *loader) fail(name, problem string) {
	l.problems = append(l.problems, fmt.Errorf("%s %s", name, problem))
}

func (l *loader) text(name, fallback string) string {
	if value := strings.TrimSpace(l.get(name)); value != "" {
		return value
	}
	return fallback
}

func (l *loader) required(name string) string {
	value := l.text(name, "")
	if value == "" {
		l.fail(name, "is required")
	}
	return value
}

func (l *loader) duration(name string, fallback, minimum, maximum time.Duration) time.Duration {
	value := l.text(name, "")
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed < minimum || parsed > maximum {
		l.fail(name, fmt.Sprintf("must be a duration between %s and %s", minimum, maximum))
		return fallback
	}
	return parsed
}

func (l *loader) integer(name string, fallback, minimum, maximum int) int {
	value := l.text(name, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < minimum || parsed > maximum {
		l.fail(name, fmt.Sprintf("must be an integer between %d and %d", minimum, maximum))
		return fallback
	}
	return parsed
}

func (l *loader) secret(name string) []byte {
	value := l.required(name)
	if value == "" {
		return nil
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil || len(decoded) != 32 {
		l.fail(name, "must be 32 random bytes encoded as standard base64")
		return nil
	}
	return decoded
}

// Load validates configuration returned by get, normally os.Getenv.
func Load(get func(string) string) (Config, error) {
	l := &loader{get: get}
	config := Config{
		Environment:       l.text("APP_ENV", "production"),
		HTTPAddr:          l.text("HTTP_ADDR", ":8080"),
		MetricsAddr:       l.text("METRICS_ADDR", ""),
		DatabaseURL:       l.required("DATABASE_URL"),
		DatabaseMaxConns:  int32(l.integer("DATABASE_MAX_CONNS", 20, 2, 500)),
		StatementTimeout:  l.duration("DATABASE_STATEMENT_TIMEOUT", 10*time.Second, time.Second, time.Minute),
		ShutdownGrace:     l.duration("SHUTDOWN_GRACE_PERIOD", 15*time.Second, time.Second, 5*time.Minute),
		LogLevel:          l.text("LOG_LEVEL", "info"),
		LogFormat:         l.text("LOG_FORMAT", "json"),
		AccessTTL:         l.duration("SESSION_ACCESS_TTL", 15*time.Minute, time.Minute, 15*time.Minute),
		RefreshIdleTTL:    l.duration("SESSION_REFRESH_IDLE_TTL", 30*time.Minute, time.Minute, 30*time.Minute),
		SessionTTL:        l.duration("SESSION_ABSOLUTE_TTL", 12*time.Hour, 5*time.Minute, 12*time.Hour),
		Heartbeat:         l.duration("SSE_HEARTBEAT_INTERVAL", 15*time.Second, 5*time.Second, 30*time.Second),
		MaxStreams:        l.integer("SSE_MAX_CONNECTIONS", 2000, 1, 100_000),
		RealtimePoll:      l.duration("REALTIME_POLL_INTERVAL", 400*time.Millisecond, 50*time.Millisecond, 500*time.Millisecond),
		WorkerInterval:    l.duration("WORKER_INTERVAL", 500*time.Millisecond, 50*time.Millisecond, 2*time.Second),
		RetentionInterval: l.duration("RETENTION_INTERVAL", time.Hour, time.Minute, 24*time.Hour),
		RateLimitEnabled:  l.text("RATE_LIMIT_ENABLED", "true") != "false",
	}
	switch config.Environment {
	case "development", "test", "staging", "production":
	default:
		l.fail("APP_ENV", "must be development, test, staging, or production")
	}
	if !config.RateLimitEnabled && !config.Development() {
		l.fail("RATE_LIMIT_ENABLED", "cannot be disabled outside development and test")
	}
	if l.text("REDIS_ENABLED", "false") == "true" {
		l.fail("REDIS_ENABLED", "is not supported by this release; ADR-0004 launches with one realtime replica and no Redis")
	}
	if raw := l.required("PUBLIC_APP_URL"); raw != "" {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" || strings.Trim(parsed.Path, "/") != "" || parsed.RawQuery != "" || parsed.User != nil {
			l.fail("PUBLIC_APP_URL", "must be an https origin without a path")
		} else {
			config.PublicURL = &url.URL{Scheme: parsed.Scheme, Host: parsed.Host}
		}
	}
	for item := range strings.SplitSeq(l.text("TRUSTED_PROXY_CIDRS", ""), ",") {
		if item = strings.TrimSpace(item); item == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(item)
		if err != nil {
			l.fail("TRUSTED_PROXY_CIDRS", "must be a comma-separated CIDR list")
			break
		}
		config.TrustedProxies = append(config.TrustedProxies, prefix)
	}
	config.Keys = Keys{
		SessionPepper: l.secret("SESSION_TOKEN_PEPPER"),
		CSRF:          l.secret("CSRF_SECRET"),
		FieldCipher:   l.secret("FIELD_ENCRYPTION_KEY"),
		PIIDigest:     l.secret("PII_DIGEST_KEY"),
		PublicToken:   l.secret("PUBLIC_TOKEN_KEY"),
		CheckInQR:     l.secret("CHECK_IN_QR_KEY"),
		Ledger:        l.secret("DELETION_LEDGER_KEY"),
	}
	seen := map[string]bool{}
	for _, key := range [][]byte{config.Keys.SessionPepper, config.Keys.CSRF, config.Keys.FieldCipher, config.Keys.PIIDigest, config.Keys.PublicToken, config.Keys.CheckInQR, config.Keys.Ledger} {
		if key == nil {
			continue
		}
		if seen[string(key)] {
			l.problems = append(l.problems, errors.New("every secret key must be independent; two variables share one value"))
			break
		}
		seen[string(key)] = true
	}
	if config.RefreshIdleTTL > config.SessionTTL || config.AccessTTL > config.RefreshIdleTTL {
		l.fail("SESSION_ACCESS_TTL", "must not exceed the refresh idle and absolute session lifetimes")
	}
	return config, errors.Join(l.problems...)
}
