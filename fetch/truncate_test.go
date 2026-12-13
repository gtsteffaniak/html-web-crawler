package fetch

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func TestTruncateHeadTailUTF8Safe(t *testing.T) {
	s := strings.Repeat("日本語", 200)
	out, trunc := truncateHeadTail(s, 50)
	require.True(t, trunc)
	require.LessOrEqual(t, utf8.RuneCountInString(out), 50)
	require.True(t, utf8.ValidString(out))
	require.Contains(t, out, "truncated")
}

func TestTruncateHeadTailNoOp(t *testing.T) {
	s := "hello"
	out, trunc := truncateHeadTail(s, 100)
	require.False(t, trunc)
	require.Equal(t, s, out)
}
