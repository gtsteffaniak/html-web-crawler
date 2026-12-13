package fetch

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/ledongthuc/pdf"
)

const (
	maxPDFBytes = 4 << 20
	maxPDFPages = 50
)

// extractPDFText pulls text from a PDF with panic recovery and strict caps.
func extractPDFText(body []byte) (text string, note string, err error) {
	defer func() {
		if r := recover(); r != nil {
			text = ""
			note = "pdf extraction recovered from panic"
			err = errors.New("fetch: corrupt pdf")
		}
	}()
	if len(body) > maxPDFBytes {
		return "", "", fmt.Errorf("%w: pdf exceeds byte cap", ErrResponseTooLarge)
	}
	reader, err := pdf.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return "", "", fmt.Errorf("fetch: pdf open: %w", err)
	}
	numPages := reader.NumPage()
	if numPages > maxPDFPages {
		numPages = maxPDFPages
		note = fmt.Sprintf("pdf truncated to first %d pages", maxPDFPages)
	}
	var b strings.Builder
	for i := 1; i <= numPages; i++ {
		page := reader.Page(i)
		if page.V.IsNull() {
			continue
		}
		txt, perr := page.GetPlainText(nil)
		if perr != nil {
			continue
		}
		b.WriteString(txt)
		b.WriteByte('\n')
	}
	return strings.TrimSpace(b.String()), note, nil
}
