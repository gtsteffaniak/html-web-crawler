package fetch

import (
	"context"
	"net/url"
	"sync"
	"time"
)

type hostLimiter struct {
	interval time.Duration
	mu       sync.Mutex
	last     map[string]time.Time
}

func newHostLimiter(interval time.Duration) *hostLimiter {
	if interval <= 0 {
		return nil
	}
	return &hostLimiter{interval: interval, last: make(map[string]time.Time)}
}

func (h *hostLimiter) Wait(ctx context.Context, rawURL string) error {
	if h == nil {
		return nil
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil
	}
	host := u.Hostname()
	if host == "" {
		return nil
	}
	for {
		h.mu.Lock()
		now := time.Now()
		prev, ok := h.last[host]
		if !ok || now.Sub(prev) >= h.interval {
			h.last[host] = now
			h.mu.Unlock()
			return nil
		}
		wait := h.interval - now.Sub(prev)
		h.mu.Unlock()
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
