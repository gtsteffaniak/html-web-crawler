// Package fetch provides a pure-Go, SSRF-safe HTTP fetch and content extraction library.
package fetch

import (
	"context"
	"time"
)

// RenderMode controls when optional JavaScript rendering is used.
type RenderMode int

const (
	// RenderAuto performs a static HTTP fetch first and escalates to JSRenderer when needed.
	RenderAuto RenderMode = iota
	// RenderNever never invokes JSRenderer.
	RenderNever
	// RenderAlways requires JSRenderer for every fetch.
	RenderAlways
)

// OutputFormat selects how extracted page content is represented.
type OutputFormat string

const (
	// FormatMarkdown is the default readable Markdown output for HTML pages.
	FormatMarkdown OutputFormat = "markdown"
	// FormatText returns plain text without Markdown structure.
	FormatText OutputFormat = "text"
	// FormatHTML returns simplified HTML from readability extraction.
	FormatHTML OutputFormat = "html"
)

// BlockedReason describes why page content may be unusable without further action.
type BlockedReason string

const (
	// BlockedNone means no block was detected.
	BlockedNone BlockedReason = ""
	// BlockedCaptcha indicates a CAPTCHA or bot challenge interstitial.
	BlockedCaptcha BlockedReason = "captcha"
	// BlockedAuth indicates an authentication or login wall.
	BlockedAuth BlockedReason = "auth"
	// BlockedWAF indicates a generic WAF or access denial page.
	BlockedWAF BlockedReason = "waf"
	// BlockedRateLimited indicates HTTP 429 or similar throttling.
	BlockedRateLimited BlockedReason = "rate_limited"
)

// JSRenderer renders JavaScript-heavy pages. Inject via Client options; nil means HTTP-only.
type JSRenderer interface {
	Render(ctx context.Context, rawURL string, opts RenderOptions) (*RenderResult, error)
}

// RenderOptions are passed to JSRenderer.Render.
type RenderOptions struct {
	// FinalURL is the URL after redirects from the static fetch, when applicable.
	FinalURL string
}

// RenderResult holds HTML produced by a JS renderer.
type RenderResult struct {
	// HTML is the document source after script execution.
	HTML string
	// FinalURL is the browser location after navigation.
	FinalURL string
	// StatusCode is the HTTP status when available.
	StatusCode int
}

// FetchOptions customize a single Fetch call.
type FetchOptions struct {
	// Render selects JavaScript rendering behavior for this request.
	Render RenderMode
	// Format selects the output encoding for extracted content.
	Format OutputFormat
	// MaxChars limits returned content length with head+tail truncation (0 = client default).
	MaxChars int
	// IgnoreRobots skips robots.txt checks when true.
	IgnoreRobots bool
}

// FetchResult is the structured outcome of Fetch.
type FetchResult struct {
	// FinalURL is the URL after redirects.
	FinalURL string
	// StatusCode is the HTTP response status.
	StatusCode int
	// ContentType is the response Content-Type without parameters.
	ContentType string
	// FetchedAt is when the fetch completed (UTC).
	FetchedAt time.Time
	// ContentHash is SHA-256 hex of Content.
	ContentHash string
	// Title is the document title when available.
	Title string
	// Content is extracted or passed-through body text.
	Content string
	// Links are normalized absolute URLs found in HTML.
	Links []string
	// Truncated is true when Content was shortened to MaxChars.
	Truncated bool
	// RenderedJS is true when JSRenderer produced the HTML.
	RenderedJS bool
	// NeedsJS is true when static HTML appears to require JavaScript and no renderer ran.
	NeedsJS bool
	// BlockedReason is set when the page looks blocked or challenged.
	BlockedReason BlockedReason
	// Skipped is true for binary/media types that are not decoded.
	Skipped bool
	// ContentLength is the raw response body size before extraction limits.
	ContentLength int64
	// Note explains Skipped or other non-error conditions.
	Note string
}

// cacheKey identifies a cached FetchResult.
type cacheKey struct {
	url        string
	renderMode RenderMode
	format     OutputFormat
}
