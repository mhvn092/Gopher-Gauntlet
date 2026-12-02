// Package sync_pool_and_zero_alloc covers safe `sync.Pool` usage:
//   - Resetting pooled `*bytes.Buffer` on Get/Put so previous caller data never leaks.
//   - Copying output (`buf.String()` or cloned bytes) instead of returning `buf.Bytes()`
//     which would alias the buffer after it is returned to the pool!
//   - Dropping oversized buffers (`buf.Cap() > maxKeepCap`) instead of putting them back
//     so one 10 MiB payload doesn't pin RAM in the pool forever.
package sync_pool_and_zero_alloc

import (
	"bytes"
	"fmt"
	"sync"
)

type Formatter struct {
	pool       sync.Pool
	maxKeepCap int
}

func NewFormatter(maxKeepCap int) *Formatter {
	if maxKeepCap <= 0 {
		maxKeepCap = 4096
	}
	return &Formatter{
		maxKeepCap: maxKeepCap,
		pool: sync.Pool{
			New: func() any {
				return new(bytes.Buffer)
			},
		},
	}
}

// FormatPairs formats sorted or given key/value pairs as "k=v;..." using the pooled
// buffer, returning an independent string (not aliasing the pooled buffer).
// If the buffer grew beyond f.maxKeepCap, do NOT Put it back into f.pool.
func (f *Formatter) FormatPairs(pairs [][2]string) string {
	buf := f.pool.Get().(*bytes.Buffer)
	buf.Reset()
	defer func() {
		if buf.Cap() <= f.maxKeepCap {
			buf.Reset()
			f.pool.Put(buf)
		}
	}()

	for i, p := range pairs {
		if i > 0 {
			buf.WriteByte(';')
		}
		fmt.Fprintf(buf, "%s=%s", p[0], p[1])
	}
	return buf.String()
}
