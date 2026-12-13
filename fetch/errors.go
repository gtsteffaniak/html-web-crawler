package fetch

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidURL is returned when a URL is missing or uses a disallowed scheme.
	ErrInvalidURL = errors.New("fetch: invalid url")
	// ErrSSRFBlocked is returned when a target resolves to a non-public address.
	ErrSSRFBlocked = errors.New("fetch: request blocked (ssrf)")
	// ErrTooManyRedirects is returned when redirect limit is exceeded.
	ErrTooManyRedirects = errors.New("fetch: too many redirects")
	// ErrRobotsDisallowed is returned when robots.txt disallows the fetch.
	ErrRobotsDisallowed = errors.New("fetch: disallowed by robots.txt")
	// ErrJSRendererRequired is returned for RenderAlways without a JSRenderer.
	ErrJSRendererRequired = errors.New("fetch: js renderer required")
	// ErrResponseTooLarge is returned when the response body exceeds MaxResponseBytes.
	ErrResponseTooLarge = errors.New("fetch: response body too large")
)

// HTTPStatusError indicates a non-success HTTP status. The fetch result may still include a body snapshot.
type HTTPStatusError struct {
	// StatusCode is the HTTP status from the origin.
	StatusCode int
	// URL is the final request URL.
	URL string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("fetch: http %d for %s", e.StatusCode, e.URL)
}
