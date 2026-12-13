package fetch

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/temoto/robotstxt"
)

type robotsCache struct {
	mu      sync.Mutex
	client  *http.Client
	ua      string
	items   map[string]*robotstxt.RobotsData
	expires map[string]time.Time
	ttl     time.Duration
}

func newRobotsCache(client *http.Client, ua string) *robotsCache {
	return &robotsCache{
		client:  client,
		ua:      ua,
		items:   make(map[string]*robotstxt.RobotsData),
		expires: make(map[string]time.Time),
		ttl:     time.Hour,
	}
}

func (r *robotsCache) Allowed(ctx context.Context, rawURL string) (bool, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false, ErrInvalidURL
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false, ErrInvalidURL
	}
	hostPort := u.Host
	if hostPort == "" {
		return false, ErrInvalidURL
	}
	data, err := r.get(ctx, u.Scheme, hostPort)
	if err != nil {
		// Unreachable robots.txt: allow fetch (common practice for agents).
		return true, nil
	}
	allowed := data.TestAgent(u.EscapedPath(), r.ua)
	if !allowed && u.RawQuery != "" {
		allowed = data.TestAgent(u.RequestURI(), r.ua)
	}
	return allowed, nil
}

func (r *robotsCache) get(ctx context.Context, scheme, host string) (*robotstxt.RobotsData, error) {
	key := scheme + "://" + host
	r.mu.Lock()
	if exp, ok := r.expires[key]; ok && time.Now().Before(exp) {
		data := r.items[key]
		r.mu.Unlock()
		return data, nil
	}
	r.mu.Unlock()

	robotsURL := fmt.Sprintf("%s://%s/robots.txt", scheme, host)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, robotsURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", r.ua)
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	data, err := robotstxt.FromBytes(body)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	r.items[key] = data
	r.expires[key] = time.Now().Add(r.ttl)
	r.mu.Unlock()
	return data, nil
}
