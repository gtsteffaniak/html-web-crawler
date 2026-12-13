package fetch

import (
	"fmt"
	"unicode/utf8"
)

const truncationMarkerTemplate = "\n\n[... truncated, %d characters omitted ...]\n\n"

// truncateHeadTail shortens s to maxRunes using ~70% head and ~30% tail, UTF-8 safe.
func truncateHeadTail(s string, maxRunes int) (out string, truncated bool) {
	if maxRunes <= 0 {
		return "", true
	}
	if utf8.RuneCountInString(s) <= maxRunes {
		return s, false
	}
	markerReserve := 48
	headRunes := (maxRunes - markerReserve) * 70 / 100
	tailRunes := maxRunes - markerReserve - headRunes
	if headRunes < 1 {
		headRunes = 1
	}
	if tailRunes < 1 {
		tailRunes = 1
	}
	head := takeRunes(s, headRunes)
	tail := takeRunesFromEnd(s, tailRunes)
	omitted := utf8.RuneCountInString(s) - utf8.RuneCountInString(head) - utf8.RuneCountInString(tail)
	marker := fmt.Sprintf(truncationMarkerTemplate, omitted)
	return head + marker + tail, true
}

func takeRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	i := 0
	for ri := range s {
		if i == n {
			return s[:ri]
		}
		i++
	}
	return s
}

func takeRunesFromEnd(s string, n int) string {
	if n <= 0 {
		return ""
	}
	count := utf8.RuneCountInString(s)
	if count <= n {
		return s
	}
	skip := count - n
	i := 0
	start := 0
	for ri := range s {
		if i == skip {
			start = ri
			break
		}
		i++
	}
	return s[start:]
}
