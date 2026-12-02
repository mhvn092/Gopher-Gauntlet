// Package testing_iotest_and_resilience tests your ability to write rock-solid
// binary stream readers that survive `iotest.OneByteReader`, `iotest.HalfReader`,
// and `iotest.DataErrReader` (returning n>0 alongside io.EOF!).
package testing_iotest_and_resilience

import (
	"encoding/binary"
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
	var frames [][]byte
	var hdr [4]byte
	for {
		_, err := io.ReadFull(r, hdr[:])
		if err == io.EOF {
			return frames, nil
		}
		if err != nil {
			return nil, err
		}
		n := binary.BigEndian.Uint32(hdr[:])
		if n > maxFrameSize {
			return nil, ErrFrameTooLarge
		}
		payload := make([]byte, n)
		if _, err := io.ReadFull(r, payload); err != nil {
			if err == io.EOF {
				return nil, io.ErrUnexpectedEOF
			}
			return nil, err
		}
		frames = append(frames, payload)
	}
}
