package main

import (
	"testing"
	"time"

	"github.com/gtsteffaniak/html-web-crawler/fetch"
	"github.com/stretchr/testify/require"
)

func TestKongParsesFlags(t *testing.T) {
	cli, _, err := parseCLI([]string{
		"--url", "http://example.com/",
		"--format", "text",
		"--render", "never",
		"--max-chars", "500",
		"--timeout", "3s",
		"--ignore-robots",
	})
	require.NoError(t, err)
	require.Equal(t, "http://example.com/", cli.URLFlag)
	require.Equal(t, OutputFormat("text"), cli.Format)
	require.Equal(t, RenderMode("never"), cli.Render)
	require.Equal(t, 500, cli.MaxChars)
	require.Equal(t, 3*time.Second, cli.Timeout)
	require.True(t, cli.IgnoreRobots)
}

func TestKongParsesPositionalURL(t *testing.T) {
	cli, _, err := parseCLI([]string{"https://example.com/page"})
	require.NoError(t, err)
	require.Equal(t, "https://example.com/page", cli.URL)
	u, err := cli.targetURL()
	require.NoError(t, err)
	require.Equal(t, "https://example.com/page", u)
}

func TestKongShortURLFlag(t *testing.T) {
	cli, _, err := parseCLI([]string{"-u", "http://a.test"})
	require.NoError(t, err)
	u, err := cli.targetURL()
	require.NoError(t, err)
	require.Equal(t, "http://a.test", u)
}

func TestKongRejectsInvalidFormat(t *testing.T) {
	_, _, err := parseCLI([]string{"--url", "http://example.com", "--format", "xml"})
	require.Error(t, err)
}

func TestKongRejectsInvalidRender(t *testing.T) {
	_, _, err := parseCLI([]string{"--url", "http://example.com", "--render", "sometimes"})
	require.Error(t, err)
}

func TestTargetURLRequiresValue(t *testing.T) {
	cli := &CLI{}
	_, err := cli.targetURL()
	require.Error(t, err)
}

func TestTargetURLConflict(t *testing.T) {
	cli := &CLI{URL: "http://a", URLFlag: "http://b"}
	_, err := cli.targetURL()
	require.Error(t, err)
}

func TestFetchModeMapping(t *testing.T) {
	require.Equal(t, fetch.RenderAlways, (&CLI{Render: "always"}).fetchRenderMode())
	require.Equal(t, fetch.RenderNever, (&CLI{Render: "never"}).fetchRenderMode())
	require.Equal(t, fetch.RenderAuto, (&CLI{Render: "auto"}).fetchRenderMode())
}
