package fetch

import (
	"net/http"
	"time"
)

// Option configures a Client via functional options.
type Option func(*Config)

// WithUserAgent sets the User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Config) { c.UserAgent = ua }
}

// WithTimeout sets the HTTP request timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Config) { c.Timeout = d }
}

// WithMaxResponseBytes sets the raw response body cap.
func WithMaxResponseBytes(n int64) Option {
	return func(c *Config) { c.MaxResponseBytes = n }
}

// WithMaxChars sets the default extracted content length limit.
func WithMaxChars(n int) Option {
	return func(c *Config) { c.MaxChars = n }
}

// WithAllowPrivateIPs allows private loopback targets (for httptest only).
func WithAllowPrivateIPs(allow bool) Option {
	return func(c *Config) { c.AllowPrivateIPs = allow }
}

// WithMinHostInterval configures polite per-host spacing.
func WithMinHostInterval(d time.Duration) Option {
	return func(c *Config) { c.MinHostInterval = d }
}

// WithCache tunes the in-memory cache; set entries or maxBytes to 0 to disable.
func WithCache(entries int, maxBytes int64, ttl time.Duration) Option {
	return func(c *Config) {
		c.CacheEntries = entries
		c.CacheMaxBytes = maxBytes
		c.CacheTTL = ttl
	}
}

// WithJSRenderer injects a JavaScript renderer.
func WithJSRenderer(r JSRenderer) Option {
	return func(c *Config) { c.JSRenderer = r }
}

// WithHTTPClient supplies a custom http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Config) { c.HTTPClient = hc }
}

// WithIgnoreRobots sets the default robots.txt behavior.
func WithIgnoreRobots(ignore bool) Option {
	return func(c *Config) { c.IgnoreRobots = ignore }
}

// WithConfig replaces defaults with cfg.
func WithConfig(cfg Config) Option {
	return func(c *Config) { *c = cfg }
}

// WithMaxRedirects sets redirect hop limit.
func WithMaxRedirects(n int) Option {
	return func(c *Config) { c.MaxRedirects = n }
}
