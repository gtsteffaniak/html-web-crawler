package fetch

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/url"
	"strings"
	"time"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/go-shiori/go-readability"
	"golang.org/x/net/html"
)

func processBody(
	rawURL string,
	finalURL string,
	status int,
	contentType string,
	body []byte,
	format OutputFormat,
	maxChars int,
) (*FetchResult, error) {
	ct := normalizeContentType(contentType)
	now := time.Now().UTC()
	res := &FetchResult{
		FinalURL:      finalURL,
		StatusCode:    status,
		ContentType:   ct,
		FetchedAt:     now,
		ContentLength: int64(len(body)),
	}

	switch {
	case isHTML(ct):
		return extractHTML(res, rawURL, body, format, maxChars)
	case ct == "application/json" || strings.HasSuffix(ct, "+json"):
		return passThroughText(res, prettyJSON(body), maxChars)
	case ct == "text/csv" || ct == "text/plain" || ct == "text/markdown" ||
		ct == "application/xml" || strings.HasSuffix(ct, "+xml"):
		return passThroughText(res, string(body), maxChars)
	case ct == "application/pdf":
		text, note, err := extractPDFText(body)
		if err != nil {
			return res, err
		}
		res.Note = note
		return finalizeContent(res, text, maxChars)
	case isBinaryMedia(ct):
		res.Skipped = true
		res.Note = "binary content skipped"
		return res, nil
	default:
		if looksBinary(body) {
			res.Skipped = true
			res.Note = "unknown binary content skipped"
			return res, nil
		}
		return passThroughText(res, string(body), maxChars)
	}
}

func extractHTML(res *FetchResult, pageURL string, body []byte, format OutputFormat, maxChars int) (*FetchResult, error) {
	htmlStr := string(body)
	res.BlockedReason = detectBlockedReason(res.StatusCode, htmlStr)
	pageURLParsed, err := url.Parse(pageURL)
	if err != nil {
		pageURLParsed, _ = url.Parse(res.FinalURL)
	}
	article, err := readability.FromReader(bytes.NewReader(body), pageURLParsed)
	if err != nil {
		article = readability.Article{Content: htmlStr, Title: ""}
	}
	res.Title = strings.TrimSpace(article.Title)
	res.Links = collectLinks(htmlStr, res.FinalURL)
	var content string
	switch format {
	case FormatHTML:
		content = article.Content
	case FormatText:
		content = strings.TrimSpace(article.TextContent)
	default:
		content, err = htmlToMarkdown(article.Content)
		if err != nil {
			content = strings.TrimSpace(article.TextContent)
		}
	}
	res.NeedsJS = detectNeedsJS(htmlStr, content)
	out, err := finalizeContent(res, content, maxChars)
	if out != nil {
		out.BlockedReason = detectBlockedReason(out.StatusCode, htmlStr)
		out.NeedsJS = detectNeedsJS(htmlStr, out.Content)
	}
	return out, err
}

func htmlToMarkdown(contentHTML string) (string, error) {
	return htmltomarkdown.ConvertString(contentHTML)
}

func passThroughText(res *FetchResult, text string, maxChars int) (*FetchResult, error) {
	return finalizeContent(res, text, maxChars)
}

func finalizeContent(res *FetchResult, content string, maxChars int) (*FetchResult, error) {
	truncated, wasTrunc := truncateHeadTail(content, maxChars)
	res.Content = truncated
	res.Truncated = wasTrunc
	sum := sha256.Sum256([]byte(truncated))
	res.ContentHash = hex.EncodeToString(sum[:])
	return res, nil
}

func normalizeContentType(ct string) string {
	if ct == "" {
		return "application/octet-stream"
	}
	media, _, err := mime.ParseMediaType(ct)
	if err != nil {
		return strings.ToLower(strings.TrimSpace(strings.Split(ct, ";")[0]))
	}
	return strings.ToLower(media)
}

func isHTML(ct string) bool {
	return ct == "text/html" || ct == "application/xhtml+xml"
}

func isBinaryMedia(ct string) bool {
	if strings.HasPrefix(ct, "image/") || strings.HasPrefix(ct, "video/") ||
		strings.HasPrefix(ct, "audio/") || ct == "application/octet-stream" {
		return true
	}
	switch ct {
	case "application/zip", "application/gzip", "application/x-tar", "application/x-7z-compressed":
		return true
	}
	return false
}

func looksBinary(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	sample := body
	if len(sample) > 512 {
		sample = sample[:512]
	}
	for _, b := range sample {
		if b == 0 {
			return true
		}
	}
	return false
}

func prettyJSON(body []byte) string {
	var buf bytes.Buffer
	if err := json.Indent(&buf, body, "", "  "); err != nil {
		return string(body)
	}
	return buf.String()
}

func collectLinks(htmlStr, base string) []string {
	baseURL, err := url.Parse(base)
	if err != nil {
		return nil
	}
	doc, err := html.Parse(strings.NewReader(htmlStr))
	if err != nil {
		return nil
	}
	seen := make(map[string]struct{})
	var links []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, a := range n.Attr {
				if a.Key == "href" {
					if u := normalizeLink(baseURL, a.Val); u != "" {
						if _, ok := seen[u]; !ok {
							seen[u] = struct{}{}
							links = append(links, u)
						}
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return links
}

func normalizeLink(base *url.URL, href string) string {
	href = strings.TrimSpace(href)
	if href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(strings.ToLower(href), "javascript:") {
		return ""
	}
	ref, err := base.Parse(href)
	if err != nil {
		return ""
	}
	if ref.Scheme != "http" && ref.Scheme != "https" {
		return ""
	}
	ref.Fragment = ""
	return ref.String()
}

// ReadLimitedBody reads up to limit+1 bytes to detect overflow.
func ReadLimitedBody(r io.Reader, limit int64) ([]byte, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("fetch: invalid body limit")
	}
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, ErrResponseTooLarge
	}
	return data, nil
}
