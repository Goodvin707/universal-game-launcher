package scan

import (
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

func exists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func canon(path string) string {
	p := strings.ReplaceAll(path, "/", `\`)
	p = strings.TrimRight(p, `\`)
	return strings.ToLower(p)
}

func inside(parent, child string) bool {
	if parent == "" || child == "" {
		return false
	}
	base := canon(parent)
	target := canon(child)
	return target == base || strings.HasPrefix(target, base+`\`)
}

func join(base string, parts ...string) string {
	all := append([]string{base}, parts...)
	return filepath.Join(all...)
}

func joinAll(parts []string) string {
	return filepath.Join(parts...)
}

func readText(path string, max int64) (string, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() || info.Size() > max {
		return "", false
	}
	buf, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	if len(buf) >= 2 && buf[0] == 0xff && buf[1] == 0xfe {
		return decodeUTF16(buf[2:]), true
	}
	if len(buf) >= 3 && buf[0] == 0xef && buf[1] == 0xbb && buf[2] == 0xbf {
		return string(buf[3:]), true
	}
	return string(buf), true
}

func decodeUTF16(b []byte) string {
	if len(b)%2 == 1 {
		b = b[:len(b)-1]
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[i*2]) | uint16(b[i*2+1])<<8
	}
	return string(utf16.Decode(u))
}
