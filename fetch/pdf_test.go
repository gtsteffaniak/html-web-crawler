package fetch

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMalformedPDFNoPanic(t *testing.T) {
	_, _, err := extractPDFText([]byte("%PDF-1.4\nnot a real pdf"))
	require.Error(t, err)
}

func TestCorruptPDFRecover(t *testing.T) {
	require.NotPanics(t, func() {
		_, _, _ = extractPDFText([]byte("%%EOF garbage"))
	})
}
