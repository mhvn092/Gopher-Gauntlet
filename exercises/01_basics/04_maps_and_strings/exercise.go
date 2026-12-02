// Package maps_and_strings refreshes Go maps (nil map trap, comma-ok, random
// iteration order) and UTF-8 strings vs runes.
//
// Syntax refresher:
//   - `var m map[string]int` is nil: reading `m["a"]` returns 0, writing `m["a"] = 1` PANICS!
//   - `v, ok := m[k]` distinguishes missing key from stored zero value.
//   - `len(s)` is byte length! `for _, r := range s` decodes UTF-8 runes (`rune` == `int32`).
package maps_and_strings

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// WordCount counts occurrences of whitespace-separated words (case-sensitive).
// Uses strings.Fields.
func WordCount(s string) map[string]int {
	counts := make(map[string]int)
	for _, w := range strings.Fields(s) {
		counts[w]++
	}
	return counts
}

// LookupOrDefault looks up key in m (which MAY be nil).
// Returns (value, true) if present, or (defaultVal, false) if missing or m is nil.
func LookupOrDefault(m map[string]int, key string, defaultVal int) (int, bool) {
	if v, ok := m[key]; ok {
		return v, true
	}
	return defaultVal, false
}

// FormatSortedMap returns "k1=v1, k2=v2" sorted lexicographically by key.
// Because Go randomizes map iteration order, you must sort keys explicitly.
func FormatSortedMap(m map[string]int) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s=%d", k, m[k])
	}
	return b.String()
}

// ReverseRunes reverses a UTF-8 string by Unicode code points (runes), NOT bytes!
// Also returns the rune count (not byte length).
func ReverseRunes(s string) (string, int) {
	runes := []rune(s)
	slices.Reverse(runes)
	return string(runes), utf8.RuneCountInString(s)
}
