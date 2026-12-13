package fetch

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client fetches URLs with SSRF protection, extraction, caching, and optional JS rendering.
// Use [NewClient] to construct a Client.
type Client struct {
	cfg    Config
	http   *http.Client
	cache  *boundedCache
	robots *robotsCache
	limit  *hostLimiter
}

// NewClient builds a Client from options layered on DefaultConfig.
func NewClient(opts ...Option) *Client {
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}
	tc := transportConfig{allowPrivateIPs: cfg.AllowPrivateIPs}
	var hc *http.Client
	if cfg.HTTPClient != nil {
		hc = cfg.HTTPClient
	} else {
		hc = NewHTTPClient(tc, cfg.Timeout, cfg.MaxRedirects)
	}
	c := &Client{
		cfg:   cfg,
		http:  hc,
		cache: newBoundedCache(cfg.CacheEntries, cfg.CacheMaxBytes, cfg.CacheTTL),
		limit: newHostLimiter(cfg.MinHostInterval),
	}
	c.robots = newRobotsCache(hc, cfg.UserAgent)
	return c
}

// Fetch retrieves and processes a single URL.
func (c *Client) Fetch(ctx context.Context, rawURL string, opts FetchOptions) (*FetchResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil, ErrInvalidURL
	}
	if err := validateRequestURL(ctx, mustParse(rawURL), c.cfg.AllowPrivateIPs, netDialer); err != nil {
		return nil, err
	}
	render := opts.Render
	if render < RenderAuto || render > RenderAlways {
		render = RenderAuto
	}
	format := opts.Format
	if format == "" {
		format = FormatMarkdown
	}
	maxChars := opts.MaxChars
	if maxChars <= 0 {
		maxChars = c.cfg.MaxChars
	}
	ignoreRobots := c.cfg.IgnoreRobots
	if opts.IgnoreRobots {
		ignoreRobots = true
	}

	key := cacheKey{url: normalizeURL(rawURL), renderMode: render, format: format}
	if cached, ok := c.cache.Get(key); ok {
		return cached, nil
	}

	if !ignoreRobots {
		ok, err := c.robots.Allowed(ctx, rawURL)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrRobotsDisallowed
		}
	}

	if err := c.limit.Wait(ctx, rawURL); err != nil {
		return nil, err
	}

	switch render {
	case RenderAlways:
		if c.cfg.JSRenderer == nil {
			return nil, ErrJSRendererRequired
		}
		res, err := c.fetchViaJS(ctx, rawURL, rawURL, format, maxChars)
		if err != nil {
			return nil, err
		}
		c.cache.Put(key, res)
		return res, statusErr(res)
	case RenderNever:
		res, err := c.fetchHTTP(ctx, rawURL, format, maxChars, false)
		if err != nil && res == nil {
			return nil, err
		}
		if res != nil {
			res.NeedsJS = false
			c.cache.Put(key, res)
		}
		return res, mergeErr(err, statusErr(res))
	default:
		res, err := c.fetchHTTP(ctx, rawURL, format, maxChars, false)
		if err != nil && res == nil {
			return nil, err
		}
		if res != nil && res.NeedsJS && c.cfg.JSRenderer != nil {
			jsRes, jsErr := c.fetchViaJS(ctx, rawURL, res.FinalURL, format, maxChars)
			if jsErr == nil && jsRes != nil {
				jsRes.NeedsJS = false
				jsRes.RenderedJS = true
				c.cache.Put(key, jsRes)
				return jsRes, statusErr(jsRes)
			}
			if jsErr != nil {
				return res, mergeErr(err, jsErr)
			}
		}
		if res != nil {
			c.cache.Put(key, res)
		}
		return res, mergeErr(err, statusErr(res))
	}
}

func (c *Client) fetchHTTP(ctx context.Context, rawURL string, format OutputFormat, maxChars int, _ bool) (*FetchResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "*/*")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := ReadLimitedBody(resp.Body, c.cfg.MaxResponseBytes)
	if err != nil {
		return nil, err
	}
	finalURL := resp.Request.URL.String()
	res, perr := processBody(rawURL, finalURL, resp.StatusCode, resp.Header.Get("Content-Type"), body, format, maxChars)
	return res, perr
}

func (c *Client) fetchViaJS(ctx context.Context, rawURL, finalURL string, format OutputFormat, maxChars int) (*FetchResult, error) {
	rr, err := c.cfg.JSRenderer.Render(ctx, rawURL, RenderOptions{FinalURL: finalURL})
	if err != nil {
		return nil, err
	}
	if rr == nil {
		return nil, fmt.Errorf("fetch: js renderer returned nil result")
	}
	status := rr.StatusCode
	if status == 0 {
		status = http.StatusOK
	}
	fu := rr.FinalURL
	if fu == "" {
		fu = finalURL
	}
	res, err := processBody(rawURL, fu, status, "text/html", []byte(rr.HTML), format, maxChars)
	if res != nil {
		res.RenderedJS = true
		res.NeedsJS = false
	}
	return res, err
}

func normalizeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.Fragment = ""
	return u.String()
}

func mustParse(raw string) *url.URL {
	u, _ := url.Parse(raw)
	return u
}

var netDialer = defaultDialer()

func defaultDialer() *net.Dialer {
	return &net.Dialer{Timeout: 10 * time.Second}
}

func statusErr(res *FetchResult) error {
	if res == nil {
		return nil
	}
	if res.StatusCode >= 400 {
		return &HTTPStatusError{StatusCode: res.StatusCode, URL: res.FinalURL}
	}
	return nil
}

func mergeErr(a, b error) error {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	return fmt.Errorf("%w; %v", a, b)
}
