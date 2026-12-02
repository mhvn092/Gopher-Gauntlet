package testing_iotest_and_resilience

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"testing/iotest"
)

func encodeFrames(msgs ...string) []byte {
	var b bytes.Buffer
	var hdr [4]byte
	for _, m := range msgs {
		binary.BigEndian.PutUint32(hdr[:], uint32(len(m)))
		b.Write(hdr[:])
		b.WriteString(m)
	}
	return b.Bytes()
}

func TestReadFramesSurvivesAdversarialReaders(t *testing.T) {
	raw := encodeFrames("hello", "", "gopher-gauntlet")

	for _, wrap := range []struct {
		name string
		fn   func(io.Reader) io.Reader
	}{
		{"OneByteReader", iotest.OneByteReader},
		{"HalfReader", iotest.HalfReader},
		{"DataErrReader", iotest.DataErrReader},
	} {
		t.Run(wrap.name, func(t *testing.T) {
			frames, err := ReadFrames(wrap.fn(bytes.NewReader(raw)), 1024)
			if err != nil {
				t.Fatalf("ReadFrames failed: %v", err)
			}
			if len(frames) != 3 || string(frames[0]) != "hello" || string(frames[1]) != "" || string(frames[2]) != "gopher-gauntlet" {
				t.Fatalf("unexpected frames: %q", frames)
			}
		})
	}
}

func TestReadFramesLimitsAndTruncation(t *testing.T) {
	tooBig := encodeFrames("123456")
	if _, err := ReadFrames(bytes.NewReader(tooBig), 4); !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("expected ErrFrameTooLarge, got %v", err)
	}

	truncated := encodeFrames("abcdef")
	truncated = truncated[:len(truncated)-2]
	if _, err := ReadFrames(bytes.NewReader(truncated), 64); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected io.ErrUnexpectedEOF, got %v", err)
	}
}
