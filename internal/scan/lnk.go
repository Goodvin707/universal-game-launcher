package scan

import (
	"encoding/binary"
	"strings"
	"unicode/utf16"
)

type lnkTarget struct {
	Path    string
	WorkDir string
	Args    string
}

func parseLnk(buf []byte) (lnkTarget, bool) {
	if len(buf) < 0x4c {
		return lnkTarget{}, false
	}
	headerSize := binary.LittleEndian.Uint32(buf[0:4])
	if headerSize < 0x4c || int(headerSize) > len(buf) {
		return lnkTarget{}, false
	}
	flags := binary.LittleEndian.Uint32(buf[0x14:0x18])
	off := int(headerSize)
	const (
		hasIDList = 0x1
		hasInfo   = 0x2
		hasName   = 0x4
		hasRel    = 0x8
		hasWork   = 0x10
		hasArgs   = 0x20
		hasIcon   = 0x40
		isUnicode = 0x80
	)
	if flags&hasIDList != 0 {
		if off+2 > len(buf) {
			return lnkTarget{}, false
		}
		n := int(binary.LittleEndian.Uint16(buf[off : off+2]))
		off += 2 + n
		if off > len(buf) {
			return lnkTarget{}, false
		}
	}
	var target string
	if flags&hasInfo != 0 {
		path, size, ok := linkInfo(buf, off)
		if !ok {
			return lnkTarget{}, false
		}
		target = path
		off += size
	}
	readStr := func() (string, bool) {
		if off+2 > len(buf) {
			return "", false
		}
		count := int(binary.LittleEndian.Uint16(buf[off : off+2]))
		off += 2
		byteLen := count
		if flags&isUnicode != 0 {
			byteLen = count * 2
		}
		if off+byteLen > len(buf) {
			return "", false
		}
		var s string
		if flags&isUnicode != 0 {
			u := make([]uint16, count)
			for i := 0; i < count; i++ {
				u[i] = binary.LittleEndian.Uint16(buf[off+i*2 : off+i*2+2])
			}
			s = string(utf16.Decode(u))
		} else {
			s = string(buf[off : off+byteLen])
		}
		off += byteLen
		return strings.TrimRight(s, "\x00"), true
	}
	var rel, work, args string
	if flags&hasName != 0 {
		if _, ok := readStr(); !ok {
			return lnkTarget{}, false
		}
	}
	if flags&hasRel != 0 {
		s, ok := readStr()
		if !ok {
			return lnkTarget{}, false
		}
		rel = s
	}
	if flags&hasWork != 0 {
		s, ok := readStr()
		if !ok {
			return lnkTarget{}, false
		}
		work = s
	}
	if flags&hasArgs != 0 {
		s, ok := readStr()
		if !ok {
			return lnkTarget{}, false
		}
		args = s
	}
	if flags&hasIcon != 0 {
		_, _ = readStr()
	}
	path := strings.Trim(target, `"`)
	if path == "" {
		path = strings.Trim(rel, `"`)
	}
	return lnkTarget{Path: path, WorkDir: strings.Trim(work, `"`), Args: args}, path != ""
}

func linkInfo(buf []byte, off int) (string, int, bool) {
	if off+8 > len(buf) {
		return "", 0, false
	}
	size := int(binary.LittleEndian.Uint32(buf[off : off+4]))
	header := int(binary.LittleEndian.Uint32(buf[off+4 : off+8]))
	if size < 16 || header > size || off+size > len(buf) {
		return "", 0, false
	}
	flags := binary.LittleEndian.Uint32(buf[off+8 : off+12])
	var path string
	if flags&1 != 0 {
		if header >= 0x24 {
			uoff := int(binary.LittleEndian.Uint32(buf[off+28 : off+32]))
			if uoff > 0 && uoff < size {
				path = cstrUTF16(buf[off+uoff : off+size])
			}
		}
		if path == "" && header >= 0x14 {
			loff := int(binary.LittleEndian.Uint32(buf[off+16 : off+20]))
			if loff > 0 && loff < size {
				path = cstrASCII(buf[off+loff : off+size])
			}
		}
	}
	return path, size, true
}

func cstrASCII(b []byte) string {
	if i := indexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	if len(b) == 0 {
		return ""
	}
	return string(b)
}

func cstrUTF16(b []byte) string {
	var u []uint16
	for i := 0; i+1 < len(b); i += 2 {
		v := binary.LittleEndian.Uint16(b[i : i+2])
		if v == 0 {
			break
		}
		u = append(u, v)
	}
	if len(u) == 0 {
		return ""
	}
	return string(utf16.Decode(u))
}

func indexByte(b []byte, c byte) int {
	for i, v := range b {
		if v == c {
			return i
		}
	}
	return -1
}
