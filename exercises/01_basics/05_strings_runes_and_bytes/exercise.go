// Package strings_runes_and_bytes covers UTF-8 strings vs runes vs bytes,
// `strings.Cut`, and `strings.Builder`.
package strings_runes_and_bytes

// RuneStats returns (byteLen, runeCount) for s.
func RuneStats(s string) (int, int) {
	// TODO: return len(s) and utf8.RuneCountInString(s)
	return 0, 0
}

// ReverseRunes reverses s by Unicode runes (not raw UTF-8 bytes!).
func ReverseRunes(s string) string {
	// TODO: convert to []rune, reverse, and convert back to string
	return ""
}

// ParseKeyValue splits "key=val" on the FIRST '=' using strings.Cut,
// trimming whitespace around key and value. Returns ("", "", false) if '=' is missing or key is empty.
func ParseKeyValue(line string) (key, val string, ok bool) {
	// TODO: use strings.Cut and strings.TrimSpace
	return "", "", false
}

// JoinInts builds "1,2,3" using strings.Builder (no trailing comma).
func JoinInts(nums []int, sep string) string {
	// TODO: format nums joined by sep with strings.Builder
	return ""
}
