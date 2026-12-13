package fetch

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestIsPublicIP(t *testing.T) {
	require.False(t, isPublicIP(net.ParseIP("127.0.0.1")))
	require.False(t, isPublicIP(net.ParseIP("::1")))
	require.False(t, isPublicIP(net.ParseIP("10.0.0.1")))
	require.False(t, isPublicIP(net.ParseIP("192.168.1.1")))
	require.False(t, isPublicIP(net.ParseIP("169.254.169.254")))
	require.False(t, isPublicIP(net.ParseIP("100.64.0.1")))
	require.False(t, isPublicIP(normalizeIP(net.ParseIP("::ffff:127.0.0.1"))))
	require.True(t, isPublicIP(net.ParseIP("8.8.8.8")))
}

func TestSSRFBlocksLoopbackURL(t *testing.T) {
	c := NewClient()
	ctx := context.Background()
	_, err := c.Fetch(ctx, "http://127.0.0.1/", fetchOptionsZero())
	require.ErrorIs(t, err, ErrSSRFBlocked)
}

func TestSSRFBlocksPrivateHost(t *testing.T) {
	c := NewClient()
	_, err := c.Fetch(context.Background(), "http://10.0.0.5/", fetchOptionsZero())
	require.ErrorIs(t, err, ErrSSRFBlocked)
}

func TestSSRFBlocksMetadataIP(t *testing.T) {
	c := NewClient()
	_, err := c.Fetch(context.Background(), "http://169.254.169.254/latest/meta-data/", fetchOptionsZero())
	require.ErrorIs(t, err, ErrSSRFBlocked)
}

func TestSSRFBlocksNonHTTPScheme(t *testing.T) {
	c := NewClient()
	_, err := c.Fetch(context.Background(), "file:///etc/passwd", fetchOptionsZero())
	require.ErrorIs(t, err, ErrInvalidURL)
}

func TestRedirectToPrivateBlocked(t *testing.T) {
	hc := NewHTTPClient(transportConfig{allowPrivateIPs: false}, time.Second, 5)
	first, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com/", nil)
	require.NoError(t, err)
	second, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://127.0.0.1/secret", nil)
	require.NoError(t, err)
	err = hc.CheckRedirect(second, []*http.Request{first})
	require.ErrorIs(t, err, ErrSSRFBlocked)
}

func TestMaxRedirects(t *testing.T) {
	n := 0
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if n > 10 {
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("done"))
			return
		}
		http.Redirect(w, r, srv.URL+"/"+string(rune('a'+n)), http.StatusFound)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.AllowPrivateIPs = true
	cfg.MaxRedirects = 3
	cfg.CacheEntries = 0
	c := NewClient(WithConfig(cfg))
	_, err := c.Fetch(context.Background(), srv.URL, fetchOptionsZero())
	require.ErrorIs(t, err, ErrTooManyRedirects)
}

func TestAllowPrivateIPsEnablesHTTptest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	c := NewClient(WithAllowPrivateIPs(true), WithTimeout(5*time.Second))
	res, err := c.Fetch(context.Background(), srv.URL, fetchOptionsZero())
	require.NoError(t, err)
	require.Equal(t, "ok", res.Content)
}

func fetchOptionsZero() FetchOptions {
	return FetchOptions{Render: RenderNever}
}
