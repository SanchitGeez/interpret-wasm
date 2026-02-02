package decoder

import (
	"cli/core/parser"
	"encoding/binary"
	"fmt"
	"math"
)

// DecoderReader extends parser.Reader with signed LEB128 and float support
type DecoderReader struct {
	*parser.Reader
}

// NewDecoderReader creates a new DecoderReader from byte slice
func NewDecoderReader(data []byte) *DecoderReader {
	return &DecoderReader{Reader: parser.NewReader(data)}
}

// ReadI32 reads a signed 32-bit LEB128 integer
// This is used for i32.const immediates which can be negative
func (r *DecoderReader) ReadI32() (int32, error) {
	var result int32
	var shift uint
	var b byte
	var err error

	for {
		b, err = r.ReadByte()
		if err != nil {
			return 0, fmt.Errorf("LEB128 i32: %w", err)
		}

		// Extract lower 7 bits
		result |= int32(b&0x7F) << shift
		shift += 7

		// Check continuation bit
		if b&0x80 == 0 {
			break
		}

		// Prevent overflow (max 5 bytes for 32-bit: 5 * 7 = 35 bits)
		if shift >= 35 {
			return 0, fmt.Errorf("LEB128 i32 overflow: too many bytes")
		}
	}

	// CRITICAL: Sign extend if the high bit of the last 7-bit group is set
	// This is necessary for negative numbers
	if shift < 32 && (b&0x40) != 0 {
		// Fill remaining high bits with 1s for negative numbers
		result |= int32(-1) << shift
	}

	return result, nil
}

// ReadI64 reads a signed 64-bit LEB128 integer
// This is used for i64.const immediates and block types
func (r *DecoderReader) ReadI64() (int64, error) {
	var result int64
	var shift uint
	var b byte
	var err error

	for {
		b, err = r.ReadByte()
		if err != nil {
			return 0, fmt.Errorf("LEB128 i64: %w", err)
		}

		// Extract lower 7 bits
		result |= int64(b&0x7F) << shift
		shift += 7

		// Check continuation bit
		if b&0x80 == 0 {
			break
		}

		// Prevent overflow (max 10 bytes for 64-bit: 10 * 7 = 70 bits)
		if shift >= 70 {
			return 0, fmt.Errorf("LEB128 i64 overflow: too many bytes")
		}
	}

	// CRITICAL: Sign extend if the high bit of the last 7-bit group is set
	if shift < 64 && (b&0x40) != 0 {
		// Fill remaining high bits with 1s for negative numbers
		result |= int64(-1) << shift
	}

	return result, nil
}

// ReadF32 reads a 32-bit IEEE 754 floating point number (little-endian)
// This is used for f32.const immediates
func (r *DecoderReader) ReadF32() (float32, error) {
	bytes, err := r.ReadBytes(4)
	if err != nil {
		return 0, fmt.Errorf("failed to read f32: %w", err)
	}

	// IEEE 754 is stored in little-endian format
	bits := binary.LittleEndian.Uint32(bytes)
	return math.Float32frombits(bits), nil
}

// ReadF64 reads a 64-bit IEEE 754 floating point number (little-endian)
// This is used for f64.const immediates
func (r *DecoderReader) ReadF64() (float64, error) {
	bytes, err := r.ReadBytes(8)
	if err != nil {
		return 0, fmt.Errorf("failed to read f64: %w", err)
	}

	// IEEE 754 is stored in little-endian format
	bits := binary.LittleEndian.Uint64(bytes)
	return math.Float64frombits(bits), nil
}
