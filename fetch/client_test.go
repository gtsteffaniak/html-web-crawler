package fetch

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type mockRenderer struct {
	html string
	err  error
}

func (m *mockRenderer) Render(ctx context.Context, rawURL string, opts RenderOptions) (*RenderResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &RenderResult{HTML: m.html, FinalURL: rawURL, StatusCode: 200}, nil
}

func testClient(t *testing.T, extra ...Option) *Client {
	t.Helper()
	opts := []Option{WithAllowPrivateIPs(true), WithCache(0, 0, time.Minute), WithTimeout(3 * time.Second)}
	opts = append(opts, extra...)
	return NewClient(opts...)
}

func TestHTMLToMarkdown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><head><title>Hi</title></head><body><article><h1>Title</h1><p>Body</p></article><a href="/x">L</a></body></html>`))
	}))
	defer srv.Close()

	res, err := testClient(t).Fetch(context.Background(), srv.URL, FetchOptions{Render: RenderNever})
	require.NoError(t, err)
	require.Equal(t, "Hi", res.Title)
	require.Contains(t, res.Content, "Title")
	require.NotEmpty(t, res.Links)
}

func TestJSONPassThrough(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"a":1}`))
	}))
	defer srv.Close()

	res, err := testClient(t).Fetch(context.Background(), srv.URL, FetchOptions{Render: RenderNever})
	require.NoError(t, err)
	require.Contains(t, res.Content, `"a"`)
}

func TestBinarySkipped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte{0, 1, 2, 3})
	}))
	defer srv.Close()

	res, err := testClient(t).Fetch(context.Background(), srv.URL, FetchOptions{Render: RenderNever})
	require.NoError(t, err)
	require.True(t, res.Skipped)
}

func TestHTTP4xxReturnsStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusNotFound)
	}))
	defer srv.Close()

	res, err := testClient(t).Fetch(context.Background(), srv.URL, FetchOptions{Render: RenderNever})
	require.Error(t, err)
	var httpErr *HTTPStatusError
	require.True(t, errors.As(err, &httpErr))
	require.Equal(t, 404, res.StatusCode)
}

func TestBodyTooLarge(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(strings.Repeat("x", 200)))
	}))
	defer srv.Close()

	c := testClient(t, WithMaxResponseBytes(50))
	_, err := c.Fetch(context.Background(), srv.URL, FetchOptions{Render: RenderNever})
	require.ErrorIs(t, err, ErrResponseTooLarge)
}

func TestContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := testClient(t).Fetch(ctx, srv.URL, FetchOptions{Render: RenderNever})
	require.Error(t, err)
}

func TestRenderAutoEscalates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><body><div id="root"></div><noscript>enable javascript</noscript></body></html>`))
	}))
	defer srv.Close()

	r := &mockRenderer{html: `<html><body><article><p>Rendered</p></article></body></html>`}
	c := testClient(t, WithJSRenderer(r))
	res, err := c.Fetch(context.Background(), srv.URL, FetchOptions{Render: RenderAuto})
	require.NoError(t, err)
	require.True(t, res.RenderedJS)
	require.Contains(t, res.Content, "Rendered")
	require.False(t, res.NeedsJS)
}

func TestRenderAutoNilRendererSetsNeedsJS(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><body><div id="root"></div></body></html>`))
	}))
	defer srv.Close()

	res, err := testClient(t).Fetch(context.Background(), srv.URL, FetchOptions{Render: RenderAuto})
	require.NoError(t, err)
	require.True(t, res.NeedsJS)
}

func TestRenderAlwaysRequiresRenderer(t *testing.T) {
	_, err := testClient(t).Fetch(context.Background(), "http://example.com/", FetchOptions{Render: RenderAlways})
	require.ErrorIs(t, err, ErrJSRendererRequired)
}

func TestRendererFailurePropagates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><body><div id="root"></div></body></html>`))
	}))
	defer srv.Close()

	r := &mockRenderer{err: errors.New("boom")}
	res, err := testClient(t, WithJSRenderer(r)).Fetch(context.Background(), srv.URL, FetchOptions{Render: RenderAuto})
	require.Error(t, err)
	require.NotNil(t, res)
}

func TestBlockedCaptchaPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><body><div class="g-recaptcha"></div></body></html>`))
	}))
	defer srv.Close()

	res, err := testClient(t).Fetch(context.Background(), srv.URL, FetchOptions{Render: RenderNever})
	require.NoError(t, err)
	require.Equal(t, BlockedCaptcha, res.BlockedReason)
}

func TestRobotsDisallowed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /private\n"))
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("secret"))
	}))
	defer srv.Close()

	c := testClient(t)
	_, err := c.Fetch(context.Background(), srv.URL+"/private", FetchOptions{Render: RenderNever})
	require.ErrorIs(t, err, ErrRobotsDisallowed)

	res, err := c.Fetch(context.Background(), srv.URL+"/private", FetchOptions{Render: RenderNever, IgnoreRobots: true})
	require.NoError(t, err)
	require.Equal(t, "secret", res.Content)
}

func TestPerHostRateLimit(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		hits.Add(1)
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("x"))
	}))
	defer srv.Close()

	c := testClient(t, WithMinHostInterval(200*time.Millisecond))
	start := time.Now()
	_, err := c.Fetch(context.Background(), srv.URL+"/a", FetchOptions{Render: RenderNever, IgnoreRobots: true})
	require.NoError(t, err)
	_, err = c.Fetch(context.Background(), srv.URL+"/b", FetchOptions{Render: RenderNever, IgnoreRobots: true})
	require.NoError(t, err)
	require.GreaterOrEqual(t, time.Since(start), 200*time.Millisecond)
	require.Equal(t, int32(2), hits.Load())
}
