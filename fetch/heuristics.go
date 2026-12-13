package fetch

import (
	"net/http"
	"regexp"
	"strings"
)

var (
	reactRootRe = regexp.MustCompile(`(?i)<div[^>]+id=["'](?:root|__next|app)["']`)
	vueRootRe   = regexp.MustCompile(`(?i)<div[^>]+id=["']app["']`)
	noscriptRe  = regexp.MustCompile(`(?is)<noscript[^>]*>[^<]*enable javascript`)
	cfTurnstile = regexp.MustCompile(`(?i)(challenges\.cloudflare\.com|cf-turnstile|cloudflare.*challenge)`)
	recaptchaRe = regexp.MustCompile(`(?i)(g-recaptcha|www\.google\.com/recaptcha|hcaptcha\.com)`)
)

// detectNeedsJS reports SPA-style shells with very little extractable text.
func detectNeedsJS(html string, extractedText string) bool {
	trim := strings.TrimSpace(extractedText)
	if len(trim) > 400 {
		return false
	}
	lower := strings.ToLower(html)
	if strings.Contains(lower, "enable javascript") || noscriptRe.MatchString(html) {
		return true
	}
	if reactRootRe.MatchString(html) || vueRootRe.MatchString(html) {
		return len(trim) < 200
	}
	scriptCount := strings.Count(lower, "<script")
	if scriptCount >= 8 && len(trim) < 150 {
		return true
	}
	return false
}

// detectBlockedReason inspects status and body for challenges and walls.
func detectBlockedReason(status int, html string) BlockedReason {
	switch status {
	case http.StatusUnauthorized:
		return BlockedAuth
	case http.StatusForbidden:
		if looksLikeWAF(html) {
			return BlockedWAF
		}
		return BlockedAuth
	case http.StatusTooManyRequests:
		return BlockedRateLimited
	}
	if cfTurnstile.MatchString(html) || recaptchaRe.MatchString(html) {
		return BlockedCaptcha
	}
	if status == http.StatusOK && looksLikeWAF(html) {
		return BlockedWAF
	}
	return BlockedNone
}

func looksLikeWAF(html string) bool {
	lower := strings.ToLower(html)
	return strings.Contains(lower, "access denied") ||
		strings.Contains(lower, "request blocked") ||
		strings.Contains(lower, "attention required") ||
		strings.Contains(lower, "cf-browser-verification")
}
