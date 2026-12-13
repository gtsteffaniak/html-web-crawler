package fetch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestClientCacheHit(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("cached"))
	}))
	defer srv.Close()

	c := testClient(t, WithCache(10, 1<<20, time.Minute))
	opts := FetchOptions{Render: RenderNever, Format: FormatText, IgnoreRobots: true}
	_, err := c.Fetch(context.Background(), srv.URL, opts)
	require.NoError(t, err)
	_, err = c.Fetch(context.Background(), srv.URL, opts)
	require.NoError(t, err)
	require.Equal(t, int32(1), hits.Load())
}

func TestCacheConcurrent(t *testing.T) {
	c := newBoundedCache(50, 1<<20, time.Minute)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			k := cacheKey{url: "http://x", renderMode: RenderNever, format: FormatMarkdown}
			c.Put(k, &FetchResult{Content: "x"})
			_, _ = c.Get(k)
		}(i)
	}
	wg.Wait()
}
