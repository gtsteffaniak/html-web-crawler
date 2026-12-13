package main

import (
	"fmt"
	"time"

	"github.com/alecthomas/kong"
	"github.com/gtsteffaniak/html-web-crawler/fetch"
)

// OutputFormat is a CLI output format with Kong enum validation.
type OutputFormat string

// RenderMode is a CLI JS render mode with Kong enum validation.
type RenderMode string

// CLI defines Kong flags and an optional positional URL for the fetch command.
type CLI struct {
	URL          string        `arg:"" optional:"" help:"URL to fetch."`
	URLFlag      string        `name:"url" short:"u" help:"URL to fetch (alternative to positional argument)."`
	Format       OutputFormat  `help:"Output format." enum:"markdown,text,html" default:"markdown"`
	MaxChars     int           `name:"max-chars" help:"Max content characters (0 = library default)."`
	Timeout      time.Duration `help:"HTTP request timeout." default:"15s"`
	IgnoreRobots bool          `name:"ignore-robots" help:"Skip robots.txt check."`
	Render       RenderMode    `help:"JavaScript render mode." enum:"auto,never,always" default:"auto"`
}

func (c *CLI) targetURL() (string, error) {
	if c.URLFlag != "" && c.URL != "" && c.URL != c.URLFlag {
		return "", fmt.Errorf("conflicting URL argument and --url flag")
	}
	if c.URLFlag != "" {
		return c.URLFlag, nil
	}
	if c.URL != "" {
		return c.URL, nil
	}
	return "", fmt.Errorf("url is required (positional or --url)")
}

func (c *CLI) fetchRenderMode() fetch.RenderMode {
	switch c.Render {
	case "never":
		return fetch.RenderNever
	case "always":
		return fetch.RenderAlways
	default:
		return fetch.RenderAuto
	}
}

func (c *CLI) fetchFormat() fetch.OutputFormat {
	return fetch.OutputFormat(c.Format)
}

func parseCLI(args []string) (*CLI, *kong.Context, error) {
	var cli CLI
	parser, err := kong.New(&cli,
		kong.Name("fetch"),
		kong.Description("Fetch a URL via the html-web-crawler library and print JSON."),
	)
	if err != nil {
		return nil, nil, err
	}
	ctx, err := parser.Parse(args)
	return &cli, ctx, err
}
