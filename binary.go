package binary

import "fmt"

// Zigzag encode a signed integer into an unsigned integer
func ZigzagEncode(val int64) uint64 {
	return uint64((val << 1) ^ (val >> 63))
}

// Zigzag decode an unsigned integer into a signed integer
func ZigzagDecode(uval uint64) int64 {
	return int64((uval >> 1) ^ (-(uval & 1)))
}

// Write a variable length integer
func WriteVarint(buf []byte, val uint64) []byte {
	return WriteVarintWithWidth(buf, val, 1)
}

// Write a variable length integer with a specified minimum width
func WriteVarintWithWidth(buf []byte, val uint64, width int) []byte {
	// write by byte until it becomes 0 or at least width bytes are written
	count := 0
	for {
		b0 := byte(val & 0x7f)
		val >>= 7
		count++
		islast := val == 0 && count >= width
		if !islast {
			b0 |= 0x80
		}
		buf = append(buf, b0)
		if islast {
			break
		}
	}

	// done
	return buf
}

func writeuintimpl(buf []byte, val uint64, width int) []byte {
	for i := 0; i < width; i++ {
		buf = append(buf, byte(val&0xff))
		val >>= 8
	}
	return buf
}

func WriteUint8(buf []byte, val uint8) []byte {
	return writeuintimpl(buf, uint64(val), 1)
}

func WriteUint16(buf []byte, val uint16) []byte {
	return writeuintimpl(buf, uint64(val), 2)
}

func WriteUint32(buf []byte, val uint32) []byte {
	return writeuintimpl(buf, uint64(val), 4)
}

func WriteUint64(buf []byte, val uint64) []byte {
	return writeuintimpl(buf, val, 8)
}

func WriteSint8(buf []byte, val int8) []byte {
	return writeuintimpl(buf, uint64(uint8(val)), 1)
}

func WriteSint16(buf []byte, val int16) []byte {
	return writeuintimpl(buf, uint64(uint16(val)), 2)
}

func WriteSint32(buf []byte, val int32) []byte {
	return writeuintimpl(buf, uint64(uint32(val)), 4)
}

func WriteSint64(buf []byte, val int64) []byte {
	return writeuintimpl(buf, uint64(val), 8)
}

func WriteBytes(buf []byte, data []byte) []byte {
	buf = WriteVarint(buf, uint64(len(data)))
	buf = append(buf, data...)
	return buf
}

func WriteString(buf []byte, data string) []byte {
	buf = WriteVarint(buf, uint64(len(data)))
	buf = append(buf, data...)
	return buf
}

func ReadVarint(buf []byte) (uint64, []byte, error) {
	buflen := len(buf)
	const firstbytebits = 8
	bits := firstbytebits - 1
	contbit := byte(1 << bits)
	mask := contbit - 1
	p := 0
	var result uint64
	shift := 0
	const totalbits = 64
	for {
		if p >= buflen {
			return 0, nil, fmt.Errorf("unterminated varint")
		}
		b := buf[p]
		//const allowpaddingbytes = true
		//if (b == 0) && !allowpaddingbytes {
		//return 0, nil, fmt.Errorf("unexpected padding byte")
		//}
		cont := b & contbit
		b &= mask
		validbits := totalbits - shift
		if validbits < 0 {
			if b != 0 {
				return 0, nil, fmt.Errorf("varint overflow")
			}
		} else if bits > validbits {
			mm := byte(0x7f) << validbits
			if b&mm != 0 {
				return 0, nil, fmt.Errorf("varint overflow")
			}
		}

		result |= uint64(b) << shift
		if shift < totalbits {
			shift += bits
		}
		if p == 0 {
			mask = 0x7f
			bits = 7
			contbit = 0x80
		}
		p++
		if cont == 0 {
			return result, buf[p:], nil
		}
	}
}

func readuintimpl(buf []byte, width int) (uint64, []byte, error) {
	if len(buf) < width {
		return 0, nil, fmt.Errorf("buffer too small")
	}
	var val uint64
	for i := width - 1; i >= 0; i-- {
		val = (val << 8) | uint64(buf[i])
	}
	return val, buf[width:], nil
}

func ReadUint8(buf []byte) (uint8, []byte, error) {
	val, buf, err := readuintimpl(buf, 1)
	return uint8(val), buf, err
}

func ReadUint16(buf []byte) (uint16, []byte, error) {
	val, buf, err := readuintimpl(buf, 2)
	return uint16(val), buf, err
}

func ReadUint32(buf []byte) (uint32, []byte, error) {
	val, buf, err := readuintimpl(buf, 4)
	return uint32(val), buf, err
}

func ReadUint64(buf []byte) (uint64, []byte, error) {
	val, buf, err := readuintimpl(buf, 8)
	return val, buf, err
}

func ReadSint8(buf []byte) (int8, []byte, error) {
	val, buf, err := readuintimpl(buf, 1)
	return int8(val), buf, err
}

func ReadSint16(buf []byte) (int16, []byte, error) {
	val, buf, err := readuintimpl(buf, 2)
	return int16(val), buf, err
}

func ReadSint32(buf []byte) (int32, []byte, error) {
	val, buf, err := readuintimpl(buf, 4)
	return int32(val), buf, err
}

func ReadSint64(buf []byte) (int64, []byte, error) {
	val, buf, err := readuintimpl(buf, 8)
	return int64(val), buf, err
}

func ReadBytes(buf []byte) (result []byte, newbuf []byte, err error) {
	length, buf, err := ReadVarint(buf)
	if err != nil {
		return nil, nil, err
	}
	if len(buf) < int(length) {
		return nil, nil, fmt.Errorf("buffer too small")
	}
	return buf[:length], buf[length:], nil
}

func ReadString(buf []byte) (string, []byte, error) {
	resbytes, buf, err := ReadBytes(buf)
	if err != nil {
		return "", nil, err
	}
	return string(resbytes), buf, nil
}
