package fetch

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCacheTTLAndEviction(t *testing.T) {
	c := newBoundedCache(2, 100, 30*time.Millisecond)
	r1 := &FetchResult{Content: "a"}
	r2 := &FetchResult{Content: "bbbb"}
	r3 := &FetchResult{Content: "c"}
	k1 := cacheKey{url: "http://a", renderMode: RenderNever, format: FormatMarkdown}
	k2 := cacheKey{url: "http://b", renderMode: RenderNever, format: FormatMarkdown}
	k3 := cacheKey{url: "http://c", renderMode: RenderNever, format: FormatText}

	c.Put(k1, r1)
	c.Put(k2, r2)
	c.Put(k3, r3)
	_, ok := c.Get(k1)
	require.False(t, ok)
	_, ok = c.Get(k2)
	require.True(t, ok)

	time.Sleep(40 * time.Millisecond)
	_, ok = c.Get(k2)
	require.False(t, ok)
}

func TestCacheRenderModeIsolation(t *testing.T) {
	c := newBoundedCache(10, 1<<20, time.Minute)
	base := cacheKey{url: "http://x", format: FormatMarkdown}
	r := &FetchResult{Content: "static"}
	c.Put(cacheKey{url: base.url, renderMode: RenderNever, format: base.format}, r)
	_, ok := c.Get(cacheKey{url: base.url, renderMode: RenderAlways, format: base.format})
	require.False(t, ok)
}
