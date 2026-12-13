package fetch

import (
	"net/http"
	"time"
)

// Config holds durable Client settings.
type Config struct {
	// UserAgent is sent on every request.
	UserAgent string
	// Timeout is the per-request deadline (default 15s).
	Timeout time.Duration
	// MaxResponseBytes caps raw response bodies (default 5 MiB).
	MaxResponseBytes int64
	// MaxRedirects limits redirect hops (default 5).
	MaxRedirects int
	// MaxChars is the default content truncation budget (default 10000).
	MaxChars int
	// AllowPrivateIPs disables SSRF blocking for loopback and private IPs (tests only).
	AllowPrivateIPs bool
	// IgnoreRobots defaults robots.txt enforcement for fetches without per-call override.
	IgnoreRobots bool
	// MinHostInterval enforces minimum spacing between requests to the same host.
	MinHostInterval time.Duration
	// CacheEntries is the maximum number of cached fetch results (0 disables cache).
	CacheEntries int
	// CacheMaxBytes is the total byte budget for cached content (0 disables cache).
	CacheMaxBytes int64
	// CacheTTL is how long cache entries remain valid (default 5m).
	CacheTTL time.Duration
	// HTTPClient overrides the built-in SSRF-safe client when set.
	HTTPClient *http.Client
	// JSRenderer is optional; nil means pure HTTP only.
	JSRenderer JSRenderer
}

// DefaultConfig returns production-oriented defaults.
func DefaultConfig() Config {
	return Config{
		UserAgent:        "html-web-crawler/1.0 (+https://github.com/gtsteffaniak/html-web-crawler)",
		Timeout:          15 * time.Second,
		MaxResponseBytes: 5 << 20,
		MaxRedirects:     5,
		MaxChars:         10_000,
		AllowPrivateIPs:  false,
		MinHostInterval:  0,
		CacheEntries:     256,
		CacheMaxBytes:    8 << 20,
		CacheTTL:         5 * time.Minute,
	}
}
