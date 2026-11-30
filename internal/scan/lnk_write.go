package scan

import "encoding/binary"

// writeTestLnk builds a shortcut our parser can read. It is used by tests and
// is not a general .lnk writer.
func writeTestLnk(target, workDir string) []byte {
	var flags uint32 = 0x2 | 0x80 // LinkInfo + Unicode
	if workDir != "" {
		flags |= 0x10
	}
	header := make([]byte, 0x4c)
	binary.LittleEndian.PutUint32(header[0:], 0x4c)
	copy(header[4:], []byte{0x01, 0x14, 0x02, 0x00, 0x00, 0x00, 0x00, 0x00, 0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46})
	binary.LittleEndian.PutUint32(header[0x14:], flags)

	volume := make([]byte, 17)
	binary.LittleEndian.PutUint32(volume[0:], 17)
	binary.LittleEndian.PutUint32(volume[4:], 3)
	binary.LittleEndian.PutUint32(volume[12:], 16)

	ascii := append([]byte(target), 0)
	uni := append(encodeUTF16(target), 0, 0)
	headerSize := 0x24
	volumeOff := headerSize
	asciiOff := volumeOff + len(volume)
	uniOff := asciiOff + len(ascii)
	suffixOff := uniOff + len(uni)
	size := suffixOff + 1
	info := make([]byte, size)
	binary.LittleEndian.PutUint32(info[0:], uint32(size))
	binary.LittleEndian.PutUint32(info[4:], uint32(headerSize))
	binary.LittleEndian.PutUint32(info[8:], 1)
	binary.LittleEndian.PutUint32(info[12:], uint32(volumeOff))
	binary.LittleEndian.PutUint32(info[16:], uint32(asciiOff))
	binary.LittleEndian.PutUint32(info[24:], uint32(suffixOff))
	binary.LittleEndian.PutUint32(info[28:], uint32(uniOff))
	binary.LittleEndian.PutUint32(info[32:], uint32(suffixOff))
	copy(info[volumeOff:], volume)
	copy(info[asciiOff:], ascii)
	copy(info[uniOff:], uni)

	out := append(header, info...)
	if workDir != "" {
		body := encodeUTF16(workDir)
		count := make([]byte, 2)
		binary.LittleEndian.PutUint16(count, uint16(len([]rune(workDir))))
		out = append(out, count...)
		out = append(out, body...)
	}
	return out
}

func encodeUTF16(s string) []byte {
	u := []rune(s)
	out := make([]byte, len(u)*2)
	for i, r := range u {
		out[i*2] = byte(r)
		out[i*2+1] = byte(r >> 8)
	}
	return out
}
