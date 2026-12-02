// Package maps_deep_dive covers Go maps thoroughly:
//   - nil map reads vs panicking writes (`make`)
//   - comma-ok distinction vs stored zero values
//   - `map[K]struct{}` sets & set intersection
//   - nested maps `map[string]map[string]int` (always initialize inner maps!)
//   - deterministic key sorting (`slices.Sorted(maps.Keys(m))`)
package maps_deep_dive

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// IntersectSets returns a sorted slice of strings present in BOTH `a` and `b`.
// Handle nil/empty inputs safely.
func IntersectSets(a, b []string) []string {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	setA := make(map[string]struct{}, len(a))
	for _, s := range a {
		setA[s] = struct{}{}
	}
	seen := make(map[string]struct{})
	for _, s := range b {
		if _, ok := setA[s]; ok {
			seen[s] = struct{}{}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	return slices.Sorted(maps.Keys(seen))
}

// TallyByCategory counts items into a nested map: category -> item -> count.
// Remember: you MUST initialize the inner map for each new category before writing!
func TallyByCategory(entries [][2]string) map[string]map[string]int {
	out := make(map[string]map[string]int)
	for _, e := range entries {
		cat, item := e[0], e[1]
		if out[cat] == nil {
			out[cat] = make(map[string]int)
		}
		out[cat][item]++
	}
	return out
}

// FormatSorted returns "k1=v1, k2=v2" sorted by key. Works safely on nil maps.
func FormatSorted(m map[string]int) string {
	if len(m) == 0 {
		return ""
	}
	keys := slices.Sorted(maps.Keys(m))
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s=%d", k, m[k])
	}
	return b.String()
}

// InvertUnique inverts map[string]int to map[int][]string (sorted values per key).
func InvertUnique(m map[string]int) map[int][]string {
	out := make(map[int][]string)
	for k, v := range m {
		out[v] = append(out[v], k)
	}
	for v := range out {
		slices.Sort(out[v])
	}
	return out
}
