package fetch

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDetectNeedsJS(t *testing.T) {
	html := `<html><body><div id="root"></div><script></script></body></html>`
	require.True(t, detectNeedsJS(html, "hi"))
	require.False(t, detectNeedsJS(html, stringsLong()))
}

func stringsLong() string {
	return stringsRepeat("word ", 100)
}

func stringsRepeat(s string, n int) string {
	b := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		b = append(b, s...)
	}
	return string(b)
}

func TestDetectBlockedReason(t *testing.T) {
	require.Equal(t, BlockedRateLimited, detectBlockedReason(http.StatusTooManyRequests, ""))
	require.Equal(t, BlockedAuth, detectBlockedReason(http.StatusUnauthorized, ""))
	require.Equal(t, BlockedCaptcha, detectBlockedReason(http.StatusOK, `<div class="g-recaptcha"></div>`))
	require.Equal(t, BlockedWAF, detectBlockedReason(http.StatusForbidden, "Access Denied cf-browser-verification"))
}
