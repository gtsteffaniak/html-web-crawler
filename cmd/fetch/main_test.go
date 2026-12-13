package main

import (
	"flag"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFlagParsing(t *testing.T) {
	old := os.Args
	defer func() { os.Args = old }()
	os.Args = []string{"fetch", "-url", "http://example.com/", "-format", "text", "-ignore-robots"}
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	urlFlag := fs.String("url", "", "")
	formatFlag := fs.String("format", "markdown", "")
	ignoreRobots := fs.Bool("ignore-robots", false, "")
	require.NoError(t, fs.Parse(os.Args[1:]))
	require.Equal(t, "http://example.com/", *urlFlag)
	require.Equal(t, "text", *formatFlag)
	require.True(t, *ignoreRobots)
}
