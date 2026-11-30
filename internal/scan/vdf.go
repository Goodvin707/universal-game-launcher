package scan

import (
	"strconv"
	"strings"
)

type vdfMap map[string]any

func parseVDF(input string) (vdfMap, error) {
	s := strings.TrimPrefix(input, "\uFEFF")
	p := &vdfParser{s: s}
	root := vdfMap{}
	p.skip()
	for p.i < len(p.s) {
		p.skip()
		if p.i >= len(p.s) || p.s[p.i] != '"' {
			break
		}
		key, err := p.str()
		if err != nil {
			return nil, err
		}
		val, err := p.value()
		if err != nil {
			return nil, err
		}
		root[key] = val
		p.skip()
	}
	return root, nil
}

type vdfParser struct {
	s string
	i int
}

func (p *vdfParser) skip() {
	for p.i < len(p.s) {
		if p.s[p.i] == '/' && p.i+1 < len(p.s) && p.s[p.i+1] == '/' {
			p.i += 2
			for p.i < len(p.s) && p.s[p.i] != '\n' {
				p.i++
			}
			continue
		}
		if p.s[p.i] == ' ' || p.s[p.i] == '\t' || p.s[p.i] == '\n' || p.s[p.i] == '\r' {
			p.i++
			continue
		}
		break
	}
}

func (p *vdfParser) str() (string, error) {
	if p.i >= len(p.s) || p.s[p.i] != '"' {
		return "", errVDF
	}
	p.i++
	var b strings.Builder
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == '\\' && p.i+1 < len(p.s) {
			n := p.s[p.i+1]
			switch n {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(n)
			}
			p.i += 2
			continue
		}
		if c == '"' {
			p.i++
			return b.String(), nil
		}
		b.WriteByte(c)
		p.i++
	}
	return "", errVDF
}

func (p *vdfParser) value() (any, error) {
	p.skip()
	if p.i >= len(p.s) {
		return nil, errVDF
	}
	if p.s[p.i] == '"' {
		return p.str()
	}
	if p.s[p.i] == '{' {
		return p.obj()
	}
	return nil, errVDF
}

func (p *vdfParser) obj() (vdfMap, error) {
	p.skip()
	if p.i >= len(p.s) || p.s[p.i] != '{' {
		return nil, errVDF
	}
	p.i++
	m := vdfMap{}
	for p.i < len(p.s) {
		p.skip()
		if p.i < len(p.s) && p.s[p.i] == '}' {
			p.i++
			return m, nil
		}
		key, err := p.str()
		if err != nil {
			return nil, err
		}
		val, err := p.value()
		if err != nil {
			return nil, err
		}
		m[key] = val
	}
	return nil, errVDF
}

var errVDF = errString("повреждён vdf")

type errString string

func (e errString) Error() string { return string(e) }

func asMap(v any) vdfMap {
	m, _ := v.(vdfMap)
	return m
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func pick(m vdfMap, keys ...string) any {
	if m == nil {
		return nil
	}
	for _, k := range keys {
		if v, ok := m[k]; ok {
			return v
		}
	}
	folded := map[string]string{}
	for k := range m {
		folded[strings.ToLower(k)] = k
	}
	for _, k := range keys {
		if real, ok := folded[strings.ToLower(k)]; ok {
			return m[real]
		}
	}
	return nil
}

func parseBinaryVDF(buf []byte) (vdfMap, error) {
	if len(buf) == 0 || buf[0] != 0x00 {
		return nil, errVDF
	}
	p := &binVDF{b: buf, i: 1}
	name := p.cstr()
	obj, err := p.obj()
	if err != nil {
		return nil, err
	}
	return vdfMap{name: obj}, nil
}

type binVDF struct {
	b []byte
	i int
}

func (p *binVDF) cstr() string {
	start := p.i
	for p.i < len(p.b) && p.b[p.i] != 0 {
		p.i++
	}
	s := string(p.b[start:p.i])
	if p.i < len(p.b) {
		p.i++
	}
	return s
}

func (p *binVDF) obj() (vdfMap, error) {
	m := vdfMap{}
	for p.i < len(p.b) {
		typ := p.b[p.i]
		p.i++
		if typ == 0x08 {
			return m, nil
		}
		name := p.cstr()
		switch typ {
		case 0x00:
			child, err := p.obj()
			if err != nil {
				return nil, err
			}
			m[name] = child
		case 0x01:
			m[name] = p.cstr()
		case 0x02:
			if p.i+4 > len(p.b) {
				return nil, errVDF
			}
			n := int32(uint32(p.b[p.i]) | uint32(p.b[p.i+1])<<8 | uint32(p.b[p.i+2])<<16 | uint32(p.b[p.i+3])<<24)
			p.i += 4
			m[name] = strconv.Itoa(int(n))
		default:
			return nil, errVDF
		}
	}
	return m, nil
}
