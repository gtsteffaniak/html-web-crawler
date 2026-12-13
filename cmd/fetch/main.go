// Command fetch is a small CLI for manual testing of the fetch library.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/alecthomas/kong"
	"github.com/gtsteffaniak/html-web-crawler/fetch"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	cli, kctx, err := parseCLI(args)
	if err != nil {
		return handleKongErr(kctx, err)
	}

	rawURL, err := cli.targetURL()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}

	client := fetch.NewClient(
		fetch.WithTimeout(cli.Timeout),
		fetch.WithIgnoreRobots(cli.IgnoreRobots),
	)
	ctx, cancel := context.WithTimeout(context.Background(), cli.Timeout+5*time.Second)
	defer cancel()

	res, fetchErr := client.Fetch(ctx, rawURL, fetch.FetchOptions{
		Render:       cli.fetchRenderMode(),
		Format:       cli.fetchFormat(),
		MaxChars:     cli.MaxChars,
		IgnoreRobots: cli.IgnoreRobots,
	})
	if fetchErr != nil {
		fmt.Fprintf(os.Stderr, "fetch error: %v\n", fetchErr)
		if res == nil {
			return 1
		}
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(res); err != nil {
		fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
		return 1
	}
	if fetchErr != nil {
		return 1
	}
	return 0
}

func handleKongErr(kctx *kong.Context, err error) int {
	if kctx != nil {
		kctx.FatalIfErrorf(err)
	}
	fmt.Fprintln(os.Stderr, "error:", err)
	return 2
}
