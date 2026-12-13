package fetch

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/temoto/robotstxt"
)

func TestRobotsTxtParsing(t *testing.T) {
	body := "User-agent: *\nDisallow: /private\n"
	r, err := robotstxt.FromBytes([]byte(body))
	require.NoError(t, err)
	ua := DefaultConfig().UserAgent
	require.False(t, r.TestAgent("/private", ua))
	require.True(t, r.TestAgent("/ok", ua))
}
