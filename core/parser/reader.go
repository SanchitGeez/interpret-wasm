package parser

import (
	"fmt"
	"io"
)

// Reader wraps a byte slice and tracks position
type Reader struct {
	data []byte
	pos  int
}

// NewReader creates a new Reader from byte slice
func NewReader(data []byte) *Reader {
	return &Reader{data: data, pos: 0}
}

// ReadByte reads a single byte and advances position
func (r *Reader) ReadByte() (byte, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	b := r.data[r.pos]
	r.pos++
	return b, nil
}

// ReadBytes reads n bytes and advances position
func (r *Reader) ReadBytes(n int) ([]byte, error) {
	if r.pos+n > len(r.data) {
		return nil, fmt.Errorf("unexpected EOF: need %d bytes, have %d", n, len(r.data)-r.pos)
	}
	bytes := r.data[r.pos : r.pos+n]
	r.pos += n
	return bytes, nil
}

// ReadU32 reads an unsigned LEB128-encoded uint32
// Returns the value and error if any
func (r *Reader) ReadU32() (uint32, error) {
	var result uint32
	var shift uint

	for {
		if r.pos >= len(r.data) {
			return 0, io.EOF
		}

		b := r.data[r.pos]
		r.pos++

		// Extract lower 7 bits and add to result
		result |= uint32(b&0x7F) << shift

		// Check continuation bit (bit 7)
		if b&0x80 == 0 {
			break
		}

		shift += 7

		// Prevent overflow (max 5 bytes for uint32)
		if shift >= 35 {
			return 0, fmt.Errorf("LEB128 value too large")
		}
	}

	return result, nil
}

// Pos returns current position
func (r *Reader) Pos() int {
	return r.pos
}

// Remaining returns number of unread bytes
func (r *Reader) Remaining() int {
	return len(r.data) - r.pos
}

// EOF checks if we've reached end of data
func (r *Reader) EOF() bool {
	return r.pos >= len(r.data)
}
