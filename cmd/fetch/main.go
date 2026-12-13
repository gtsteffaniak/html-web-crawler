// Command fetch is a small CLI for manual testing of the fetch library.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gtsteffaniak/html-web-crawler/fetch"
)

func main() {
	urlFlag := flag.String("url", "", "URL to fetch (required)")
	formatFlag := flag.String("format", "markdown", "Output format: markdown, text, html")
	maxCharsFlag := flag.Int("max-chars", 0, "Max content characters (0 = library default)")
	timeoutFlag := flag.Duration("timeout", 15*time.Second, "HTTP timeout")
	ignoreRobots := flag.Bool("ignore-robots", false, "Skip robots.txt check")
	renderFlag := flag.String("render", "auto", "Render mode: auto, never, always")
	flag.Parse()

	if *urlFlag == "" {
		fmt.Fprintln(os.Stderr, "error: -url is required")
		flag.Usage()
		os.Exit(2)
	}

	mode := fetch.RenderAuto
	switch *renderFlag {
	case "never":
		mode = fetch.RenderNever
	case "always":
		mode = fetch.RenderAlways
	case "auto":
		mode = fetch.RenderAuto
	default:
		fmt.Fprintf(os.Stderr, "error: unknown render mode %q\n", *renderFlag)
		os.Exit(2)
	}

	client := fetch.NewClient(
		fetch.WithTimeout(*timeoutFlag),
		fetch.WithIgnoreRobots(*ignoreRobots),
	)
	ctx, cancel := context.WithTimeout(context.Background(), *timeoutFlag+5*time.Second)
	defer cancel()

	res, err := client.Fetch(ctx, *urlFlag, fetch.FetchOptions{
		Render:       mode,
		Format:       fetch.OutputFormat(*formatFlag),
		MaxChars:     *maxCharsFlag,
		IgnoreRobots: *ignoreRobots,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "fetch error: %v\n", err)
		if res == nil {
			os.Exit(1)
		}
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(res); err != nil {
		fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
		os.Exit(1)
	}
	if err != nil {
		os.Exit(1)
	}
}
