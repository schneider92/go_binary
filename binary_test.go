package binary

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVarintEncode(t *testing.T) {
	var buf []byte

	// 0 -> 0x00
	buf = WriteVarint(buf, 0)
	assert.Equal(t, []byte{0x00}, buf)

	// 1 -> 0x01
	buf = WriteVarint(buf, 1)
	assert.Equal(t, []byte{0x00, 0x01}, buf)

	// 127 -> 0x7f
	buf = WriteVarint(buf, 127)
	assert.Equal(t, []byte{0x00, 0x01, 0x7f}, buf)

	// 128, HEX 0x80, BIN 10000000
	// 1_0000000 0_0000001
	// 0x80 0x01
	buf = WriteVarint(buf, 128)
	assert.Equal(t, []byte{0x00, 0x01, 0x7f, 0x80, 0x01}, buf)

	// 255, HEX 0xFF, BIN 11111111
	// 1_1111111 0_0000001
	// 0xFF 0x01
	buf = WriteVarint(buf, 255)
	assert.Equal(t, []byte{0x00, 0x01, 0x7f, 0x80, 0x01, 0xFF, 0x01}, buf)

	// 256, HEX 0x100, BIN 1_00000000
	// 1_0000000 0_0000010
	// 0x80 0x02
	buf = WriteVarint(buf, 256)
	assert.Equal(t, []byte{0x00, 0x01, 0x7f, 0x80, 0x01, 0xFF, 0x01, 0x80, 0x02}, buf)

	buf = []byte{}

	// 16383, HEX 3FFF, BIN 11 1111 1111 1111
	// 1_1111111 0_1111111
	// 0xFF 0x7F
	buf = WriteVarint(buf, 16383)
	assert.Equal(t, []byte{0xff, 0x7f}, buf)

	// 16384, HEX 4000, BIN 100 0000 0000 0000
	// 1_0000000 1_0000000 0_0000001
	// 0x80 0x80 0x01
	buf = WriteVarint(buf, 16384)
	assert.Equal(t, []byte{0xff, 0x7f, 0x80, 0x80, 0x01}, buf)

	// 66666, HEX 1046A, BIN 1 0000 0100 0110 1010
	// 1_1101010 1_0001000 0_0000100
	// 0xEA 0x88 0x04
	buf = WriteVarint(buf, 66666)
	assert.Equal(t, []byte{0xff, 0x7f, 0x80, 0x80, 0x01, 0xEA, 0x88, 0x04}, buf)

	buf = nil

	// DEC: 1000000000000
	// HEX: 0xE8D4A51000
	// BIN: 1110 1000 1101 0100 1010 0101 0001 0000 0000 0000
	// 1_0000000 1_0100000 1_0010100 1_0100101 1_0001101 0_0011101
	// 0x80 0xA0 0x94 0xA5 0x8D 0x1D
	buf = WriteVarint(buf, 1000000000000)
	assert.Equal(t, []byte{0x80, 0xA0, 0x94, 0xA5, 0x8D, 0x1D}, buf)

	buf = nil

	// encode 200 with width=1
	// 200, HEX C8, BIN 11001000
	// 1_1001000 0_00000001
	buf = WriteVarintWithWidth(buf, 200, 1)
	assert.Equal(t, []byte{0xC8, 0x01}, buf)

	// encode 200 with width=2
	buf = WriteVarintWithWidth(buf, 200, 2)
	assert.Equal(t, []byte{0xC8, 0x01, 0xC8, 0x01}, buf)

	// encode 200 with width=3
	buf = WriteVarintWithWidth(buf, 200, 3)
	assert.Equal(t, []byte{0xC8, 0x01, 0xC8, 0x01, 0xC8, 0x81, 0x00}, buf)

	buf = nil

	buf = WriteVarint(buf, 54321)
	assert.Equal(t, []byte{0xB1, 0xA8, 0x03}, buf)
}

func TestVarintDecode(t *testing.T) {
	buf := []byte{
		0x00,       // 0
		0x01,       // 1
		0x7f,       // 127
		0x80, 0x01, // 128
		0x95, 0x9A, 0xEF, 0x3A, // 123456789
		0xC8, 0x01, // 200
		0xC8, 0x81, 0x80, 0x80, 0x00, // 200 with padding bytes
		'x', 'x', // dummy data at the end
	}

	// read 0
	v, buf, err := ReadVarint(buf)
	assert.Nil(t, err)
	assert.Equal(t, uint64(0), v)

	// read 1
	v, buf, err = ReadVarint(buf)
	assert.Nil(t, err)
	assert.Equal(t, uint64(1), v)

	// read 127
	v, buf, err = ReadVarint(buf)
	assert.Nil(t, err)
	assert.Equal(t, uint64(127), v)

	// read 128
	v, buf, err = ReadVarint(buf)
	assert.Nil(t, err)
	assert.Equal(t, uint64(128), v)

	// read 123456789
	v, buf, err = ReadVarint(buf)
	assert.Nil(t, err)
	assert.Equal(t, uint64(123456789), v)

	// read 200
	v, buf, err = ReadVarint(buf)
	assert.Nil(t, err)
	assert.Equal(t, uint64(200), v)

	// read 200 with padding bytes
	v, buf, err = ReadVarint(buf)
	assert.Nil(t, err)
	assert.Equal(t, uint64(200), v)

	// check remaining buffer contains the dummy data
	assert.Equal(t, []byte{'x', 'x'}, buf)

	// unterminated varint
	_, _, err = ReadVarint([]byte{0x80})
	assert.NotNil(t, err)
}

func TestVarintDecode_overflow1(t *testing.T) {
	// 63 1s bit: OK
	v, buf, err := ReadVarint([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f, 'x', 'x'})
	assert.Nil(t, err)
	assert.Equal(t, uint64(0x7fffffffffffffff), v)
	assert.Equal(t, []byte{'x', 'x'}, buf)

	// 64 1s bit: still OK
	v, buf, err = ReadVarint([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01, 'x', 'x'})
	assert.Nil(t, err)
	assert.Equal(t, uint64(0xffffffffffffffff), v)
	assert.Equal(t, []byte{'x', 'x'}, buf)

	// 65 1s bit: overflow, should error
	_, _, err = ReadVarint([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x03, 'x', 'x'})
	assert.NotNil(t, err)

	// 64 1s bit> still does not overflow it we have a lot of 0 bits padding
	v, buf, err = ReadVarint([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x81, 0x80, 0x80, 0x80, 0x00, 'x', 'x'})
	assert.Nil(t, err)
	assert.Equal(t, uint64(0xffffffffffffffff), v)
	assert.Equal(t, []byte{'x', 'x'}, buf)
}

// there was a bug where very large numbers were parsed and overflow not detected
// and the following tests are for this case
func TestVarintDecode_overflow2(t *testing.T) {
	// bin: 1000_[60*0] 64-bit value: it is fine
	v, buf, err := ReadVarint([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01, 'x', 'x'})
	assert.Nil(t, err)
	assert.Equal(t, uint64(0x8000000000000000), v)
	assert.Equal(t, []byte{'x', 'x'}, buf)

	// 1_[64*0] - 65-bit value: overflow
	_, _, err = ReadVarint([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x02, 'x', 'x'})
	assert.NotNil(t, err)

	// 10_[64*0] - 66-bit value: overflow
	_, _, err = ReadVarint([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x04, 'x', 'x'})
	assert.NotNil(t, err)

	// 100_[64*0] - 67-bit value: overflow
	_, _, err = ReadVarint([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x08, 'x', 'x'})
	assert.NotNil(t, err)

	// 1000_[64*0] - 68-bit value: overflow
	_, _, err = ReadVarint([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x10, 'x', 'x'})
	assert.NotNil(t, err)

	// 1_[68*0] - 69-bit value: overflow
	_, _, err = ReadVarint([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x20, 'x', 'x'})
	assert.NotNil(t, err)

	// 10_[68*0] - 70-bit value: overflow
	_, _, err = ReadVarint([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x40, 'x', 'x'})
	assert.NotNil(t, err)

	// 100_[68*0] - 71-bit value: overflow
	_, _, err = ReadVarint([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01, 'x', 'x'})
	assert.NotNil(t, err)

	// 1000_[68*0] - 72-bit value: overflow
	_, _, err = ReadVarint([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x02, 'x', 'x'})
	assert.NotNil(t, err)

	// all lower level bits are 0, and the highest bit at position 99 is 1: overflow
	_, _, err = ReadVarint([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01, 'x', 'x'})
	assert.NotNil(t, err)
}

func TestZigZag(t *testing.T) {
	assert.Equal(t, uint64(0), ZigzagEncode(0))
	assert.Equal(t, uint64(2), ZigzagEncode(1))
	assert.Equal(t, uint64(4), ZigzagEncode(2))
	assert.Equal(t, uint64(6), ZigzagEncode(3))
	assert.Equal(t, uint64(8), ZigzagEncode(4))
	assert.Equal(t, uint64(10), ZigzagEncode(5))

	assert.Equal(t, uint64(1), ZigzagEncode(-1))
	assert.Equal(t, uint64(3), ZigzagEncode(-2))
	assert.Equal(t, uint64(5), ZigzagEncode(-3))
	assert.Equal(t, uint64(7), ZigzagEncode(-4))
	assert.Equal(t, uint64(9), ZigzagEncode(-5))

	assert.Equal(t, int64(0), ZigzagDecode(0))
	assert.Equal(t, int64(1), ZigzagDecode(2))
	assert.Equal(t, int64(2), ZigzagDecode(4))
	assert.Equal(t, int64(3), ZigzagDecode(6))
	assert.Equal(t, int64(4), ZigzagDecode(8))
	assert.Equal(t, int64(5), ZigzagDecode(10))

	assert.Equal(t, int64(-1), ZigzagDecode(1))
	assert.Equal(t, int64(-2), ZigzagDecode(3))
	assert.Equal(t, int64(-3), ZigzagDecode(5))
	assert.Equal(t, int64(-4), ZigzagDecode(7))
	assert.Equal(t, int64(-5), ZigzagDecode(9))
}

func TestFixedEncode(t *testing.T) {
	var buf []byte

	buf = WriteUint8(buf, 6)
	assert.Equal(t, []byte{6}, buf)

	buf = WriteUint16(buf, 0x1234)
	assert.Equal(t, []byte{6, 0x34, 0x12}, buf)

	buf = WriteUint32(buf, 0x12345678)
	assert.Equal(t, []byte{6, 0x34, 0x12, 0x78, 0x56, 0x34, 0x12}, buf)

	buf = WriteUint64(buf, 0x1234567890ABCDEF)
	assert.Equal(t, []byte{6, 0x34, 0x12, 0x78, 0x56, 0x34, 0x12, 0xEF, 0xCD, 0xAB, 0x90, 0x78, 0x56, 0x34, 0x12}, buf)

	buf = []byte{}

	buf = WriteSint64(buf, 0x1234567890ABCDEF)
	assert.Equal(t, []byte{0xEF, 0xCD, 0xAB, 0x90, 0x78, 0x56, 0x34, 0x12}, buf)

	buf = WriteSint32(buf, 0x12345678)
	assert.Equal(t, []byte{0xEF, 0xCD, 0xAB, 0x90, 0x78, 0x56, 0x34, 0x12, 0x78, 0x56, 0x34, 0x12}, buf)

	buf = WriteSint16(buf, 0x1234)
	assert.Equal(t, []byte{0xEF, 0xCD, 0xAB, 0x90, 0x78, 0x56, 0x34, 0x12, 0x78, 0x56, 0x34, 0x12, 0x34, 0x12}, buf)

	buf = WriteSint8(buf, 0x12)
	assert.Equal(t, []byte{0xEF, 0xCD, 0xAB, 0x90, 0x78, 0x56, 0x34, 0x12, 0x78, 0x56, 0x34, 0x12, 0x34, 0x12, 0x12}, buf)

	buf = WriteSint8(buf, -1)
	assert.Equal(t, []byte{0xEF, 0xCD, 0xAB, 0x90, 0x78, 0x56, 0x34, 0x12, 0x78, 0x56, 0x34, 0x12, 0x34, 0x12, 0x12, 0xFF}, buf)
}

func TestFixedDecode(t *testing.T) {
	origbuf := []byte{
		0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // 64-bit 1
		0x78, 0x56, 0x34, 0x12, // 32-bit 0x12345678
		0x22, 0x11, // 16-bit 0x1122
		0x80, // 8-bit 0x80
		'x', 'x',
	}

	u64, buf, err := ReadUint64(origbuf)
	assert.Nil(t, err)
	assert.Equal(t, uint64(1), u64)

	u32, buf, err := ReadUint32(buf)
	assert.Nil(t, err)
	assert.Equal(t, uint32(0x12345678), u32)

	u16, buf, err := ReadUint16(buf)
	assert.Nil(t, err)
	assert.Equal(t, uint16(0x1122), u16)

	u8, buf, err := ReadUint8(buf)
	assert.Nil(t, err)
	assert.Equal(t, uint8(0x80), u8)

	assert.Equal(t, []byte{'x', 'x'}, buf)

	i64, buf, err := ReadSint64(origbuf)
	assert.Nil(t, err)
	assert.Equal(t, int64(1), i64)

	i32, buf, err := ReadSint32(buf)
	assert.Nil(t, err)
	assert.Equal(t, int32(0x12345678), i32)

	i16, buf, err := ReadSint16(buf)
	assert.Nil(t, err)
	assert.Equal(t, int16(0x1122), i16)

	i8, buf, err := ReadSint8(buf)
	assert.Nil(t, err)
	assert.Equal(t, int8(-128), i8)

	// too small
	_, _, err = ReadUint64([]byte{0x01})
	assert.NotNil(t, err)
	_, _, err = ReadUint32([]byte{0x01})
	assert.NotNil(t, err)
	_, _, err = ReadUint16([]byte{0x01})
	assert.NotNil(t, err)
	_, _, err = ReadUint8([]byte{})
	assert.NotNil(t, err)
}

func TestBytesAndString(t *testing.T) {
	buf := []byte{}
	buf = WriteBytes(buf, []byte{'a', 'b', 'c'})
	assert.Equal(t, []byte{0x03, 'a', 'b', 'c'}, buf)

	buf = WriteString(buf, "hello")
	assert.Equal(t, []byte{0x03, 'a', 'b', 'c', 0x05, 'h', 'e', 'l', 'l', 'o'}, buf)

	b, buf, err := ReadBytes(buf)
	assert.Nil(t, err)
	assert.Equal(t, []byte{'a', 'b', 'c'}, b)

	s, buf, err := ReadString(buf)
	assert.Nil(t, err)
	assert.Equal(t, "hello", s)

	// read string when the length is an invalid varint (unterminated)
	_, _, err = ReadString([]byte{0x80})
	assert.NotNil(t, err)

	// read string when the buffer is too small
	_, _, err = ReadString([]byte{0x03, 'a', 'b'})
	assert.NotNil(t, err)
}
