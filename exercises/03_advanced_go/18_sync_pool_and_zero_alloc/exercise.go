// Package sync_pool_and_zero_alloc covers safe `sync.Pool` usage:
//   - Resetting pooled `*bytes.Buffer` on Get/Put so previous caller data never leaks.
//   - Returning an independent string (`buf.String()`) instead of aliasing `buf.Bytes()`.
//   - Dropping oversized buffers (`buf.Cap() > maxKeepCap`) instead of pooling them forever.
package sync_pool_and_zero_alloc

type Formatter struct {
	// TODO: add sync.Pool and maxKeepCap
}

func NewFormatter(maxKeepCap int) *Formatter {
	// TODO: initialize Formatter with sync.Pool{New: ...}
	return &Formatter{}
}

// FormatPairs formats key/value pairs as "k=v;..." using the pooled buffer.
// Must reset buffers, never leak data across calls, and skip Put if buf.Cap() > maxKeepCap.
func (f *Formatter) FormatPairs(pairs [][2]string) string {
	// TODO: Get buffer, Reset, format pairs, conditionally Put back, return string
	return ""
}
