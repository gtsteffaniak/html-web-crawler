# html-web-crawler

Pure-Go (`CGO_ENABLED=0`) library for SSRF-safe HTTP fetching, readability extraction, and Markdown conversion. Designed for agent HTTP gateways such as `docker-agent-desktop` `/v1/web/fetch`.

## Features

- SSRF-hardened `http.Client` (DNS rebinding aware, redirect validation, private IP blocking)
- HTML → readability → Markdown (`text`, `html`, `markdown` output)
- JSON, CSV, plain text, XML, Markdown pass-through; pure-Go PDF text extraction
- Optional `JSRenderer` dependency injection (`RenderAuto` / `RenderNever` / `RenderAlways`)
- Bounded in-memory cache, `robots.txt` support, per-host rate limiting
- Head+tail truncation with UTF-8 safe rune boundaries

## Install

```bash
go get github.com/gtsteffaniak/html-web-crawler/fetch
```

## Library usage

```go
client := fetch.NewClient(
    fetch.WithTimeout(15*time.Second),
    fetch.WithJSRenderer(myRenderer), // optional
)

res, err := client.Fetch(ctx, "https://example.com", fetch.FetchOptions{
    Format: fetch.FormatMarkdown,
    Render: fetch.RenderAuto,
})
```

## CLI (`cmd/fetch`)

Uses [Kong](https://github.com/alecthomas/kong) for flags and `--help`:

```bash
go run ./cmd/fetch --help
go run ./cmd/fetch --url https://example.com --format markdown --timeout 15s
go run ./cmd/fetch https://example.com --render never --ignore-robots
```

Options: `--url` / `-u`, positional URL, `--format` (`markdown`|`text`|`html`), `--max-chars`, `--timeout`, `--ignore-robots`, `--render` (`auto`|`never`|`always`).

## Docker

```bash
docker build -t fetch .
docker run --rm fetch -url https://example.com
```

## Development

```bash
CGO_ENABLED=0 go build ./...
go test ./...
golangci-lint run ./...
```