// Package testing_iotest_and_resilience tests your ability to write rock-solid
// binary stream readers that survive `iotest.OneByteReader`, `iotest.HalfReader`,
// and `iotest.DataErrReader` (returning n>0 alongside io.EOF!).
package testing_iotest_and_resilience

import (
	"errors"
	"io"
)

var ErrFrameTooLarge = errors.New("frame exceeds max size")

// ReadFrames decodes length-prefixed frames from `r`:
// [uint32 big-endian length][payload bytes of that length], repeated until clean EOF.
// Must:
//   - Survive 1-byte-per-Read readers (`iotest.OneByteReader`) using `io.ReadFull`.
//   - Reject frames where length > maxFrameSize with `ErrFrameTooLarge`.
//   - Return `io.ErrUnexpectedEOF` if a header or payload is truncated mid-frame.
func ReadFrames(r io.Reader, maxFrameSize uint32) ([][]byte, error) {
	// TODO: loop reading 4-byte big-endian headers and payloads using io.ReadFull
	return nil, nil
}
