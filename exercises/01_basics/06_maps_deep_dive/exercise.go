// Package maps_deep_dive covers Go maps thoroughly:
//   - nil map reads vs panicking writes (`make`)
//   - comma-ok distinction vs stored zero values
//   - `map[K]struct{}` sets & set intersection
//   - nested maps `map[string]map[string]int` (always initialize inner maps!)
//   - deterministic key sorting (`slices.Sorted(maps.Keys(m))`)
package maps_deep_dive

// IntersectSets returns a sorted slice of strings present in BOTH `a` and `b`.
// Handle nil/empty inputs safely.
func IntersectSets(a, b []string) []string {
	// TODO: use map[string]struct{} sets and return sorted intersection
	return nil
}

// TallyByCategory counts items into a nested map: category -> item -> count.
// Remember: you MUST initialize the inner map for each new category before writing!
func TallyByCategory(entries [][2]string) map[string]map[string]int {
	// TODO: build nested map initialized per category
	return nil
}

// FormatSorted returns "k1=v1, k2=v2" sorted by key. Works safely on nil maps.
func FormatSorted(m map[string]int) string {
	// TODO: sort keys deterministically and format
	return ""
}

// InvertUnique inverts map[string]int to map[int][]string (sorted values per key).
func InvertUnique(m map[string]int) map[int][]string {
	// TODO: group keys by value and sort each slice
	return nil
}
