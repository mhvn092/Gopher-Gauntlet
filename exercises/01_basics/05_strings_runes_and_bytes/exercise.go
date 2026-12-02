// Package strings_runes_and_bytes covers UTF-8 strings vs runes vs bytes,
// `strings.Cut`, and `strings.Builder`.
package strings_runes_and_bytes

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// RuneStats returns (byteLen, runeCount) for s.
func RuneStats(s string) (int, int) {
	return len(s), utf8.RuneCountInString(s)
}

// ReverseRunes reverses s by Unicode runes (not raw UTF-8 bytes!).
func ReverseRunes(s string) string {
	r := []rune(s)
	slices.Reverse(r)
	return string(r)
}

// ParseKeyValue splits "key=val" on the FIRST '=' using strings.Cut,
// trimming whitespace around key and value. Returns ("", "", false) if '=' is missing or key is empty.
func ParseKeyValue(line string) (key, val string, ok bool) {
	k, v, found := strings.Cut(line, "=")
	if !found {
		return "", "", false
	}
	k = strings.TrimSpace(k)
	v = strings.TrimSpace(v)
	if k == "" {
		return "", "", false
	}
	return k, v, true
}

// JoinInts builds "1,2,3" using strings.Builder (no trailing comma).
func JoinInts(nums []int, sep string) string {
	var b strings.Builder
	for i, n := range nums {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(strconv.Itoa(n))
	}
	return b.String()
}
