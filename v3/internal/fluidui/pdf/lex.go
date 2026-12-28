package pdf

import (
	"encoding/hex"
	"fmt"
)

func isSpace(c byte) bool {
	switch c {
	case 0, '\t', '\n', '\f', '\r', ' ':
		return true
	}
	return false
}

func isDelim(c byte) bool {
	switch c {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	}
	return false
}

func skipSpace(b []byte, pos *int) {
	for *pos < len(b) {
		if isSpace(b[*pos]) {
			*pos = *pos + 1
			continue
		}
		if b[*pos] == '%' {
			for *pos < len(b) && b[*pos] != '\n' && b[*pos] != '\r' {
				*pos = *pos + 1
			}
			continue
		}
		break
	}
}

func readLine(b []byte, pos *int) []byte {
	start := *pos
	for *pos < len(b) && b[*pos] != '\n' && b[*pos] != '\r' {
		*pos = *pos + 1
	}
	end := *pos
	if *pos < len(b) && b[*pos] == '\r' {
		*pos = *pos + 1
	}
	if *pos < len(b) && b[*pos] == '\n' {
		*pos = *pos + 1
	}
	return b[start:end]
}

func parseIntAt(b []byte, pos *int) (int, bool) {
	skipSpace(b, pos)
	start := *pos
	if *pos < len(b) && (b[*pos] == '+' || b[*pos] == '-') {
		*pos = *pos + 1
	}
	digits := 0
	for *pos < len(b) && b[*pos] >= '0' && b[*pos] <= '9' {
		*pos = *pos + 1
		digits++
	}
	if digits == 0 {
		*pos = start
		return 0, false
	}
	var v int
	neg := b[start] == '-'
	i := start
	if b[i] == '+' || b[i] == '-' {
		i++
	}
	for ; i < *pos; i++ {
		v = v*10 + int(b[i]-'0')
	}
	if neg {
		v = -v
	}
	return v, true
}

func readName(b []byte, pos *int) string {
	var out []byte
	for *pos < len(b) {
		c := b[*pos]
		if isSpace(c) || isDelim(c) {
			break
		}
		if c == '#' && *pos+2 < len(b) {
			if v, err := hex.DecodeString(string(b[*pos+1 : *pos+3])); err == nil {
				out = append(out, v[0])
				*pos += 3
				continue
			}
		}
		out = append(out, c)
		*pos = *pos + 1
	}
	return string(out)
}

func readKeyword(b []byte, pos *int) (string, bool) {
	skipSpace(b, pos)
	start := *pos
	for *pos < len(b) {
		c := b[*pos]
		if isSpace(c) || isDelim(c) {
			break
		}
		*pos = *pos + 1
	}
	if *pos == start {
		return "", false
	}
	return string(b[start:*pos]), true
}

func peekKeyword(b []byte, pos int) (string, bool) {
	p := pos
	skipSpace(b, &p)
	start := p
	for p < len(b) {
		c := b[p]
		if isSpace(c) || isDelim(c) {
			break
		}
		p++
	}
	if p == start {
		return "", false
	}
	return string(b[start:p]), true
}

func (p *parser) readKeywordAt(pos *int, want string) {
	word, _ := readKeyword(p.data, pos)
	if word != want {
		return
	}
}

func readLiteralString(b []byte, pos *int) ([]byte, error) {
	if *pos >= len(b) || b[*pos] != '(' {
		return nil, fmt.Errorf("pdf: expected string")
	}
	*pos = *pos + 1
	depth := 1
	var out []byte
	for *pos < len(b) {
		c := b[*pos]
		*pos = *pos + 1
		switch c {
		case '(':
			depth++
			out = append(out, c)
		case ')':
			depth--
			if depth == 0 {
				return out, nil
			}
			out = append(out, c)
		case '\\':
			if *pos >= len(b) {
				return out, nil
			}
			e := b[*pos]
			*pos = *pos + 1
			switch e {
			case 'n':
				out = append(out, '\n')
			case 'r':
				out = append(out, '\r')
			case 't':
				out = append(out, '\t')
			case 'b':
				out = append(out, '\b')
			case 'f':
				out = append(out, '\f')
			case '(', ')', '\\':
				out = append(out, e)
			case '\r':
				if *pos < len(b) && b[*pos] == '\n' {
					*pos = *pos + 1
				}
			case '\n':
			default:
				if e >= '0' && e <= '7' {
					v := int(e - '0')
					for i := 0; i < 2 && *pos < len(b) && b[*pos] >= '0' && b[*pos] <= '7'; i++ {
						v = v*8 + int(b[*pos]-'0')
						*pos = *pos + 1
					}
					out = append(out, byte(v))
				} else {
					out = append(out, e)
				}
			}
		default:
			out = append(out, c)
		}
	}
	return out, fmt.Errorf("pdf: unterminated string")
}

func readHexString(b []byte, pos *int) ([]byte, error) {
	if *pos >= len(b) || b[*pos] != '<' {
		return nil, fmt.Errorf("pdf: expected hex string")
	}
	*pos = *pos + 1
	start := *pos
	for *pos < len(b) && b[*pos] != '>' {
		if !isSpace(b[*pos]) && !isHex(b[*pos]) {
			return nil, fmt.Errorf("pdf: invalid hex string")
		}
		*pos = *pos + 1
	}
	if *pos >= len(b) {
		return nil, fmt.Errorf("pdf: unterminated hex string")
	}
	text := make([]byte, 0, *pos-start)
	for _, c := range b[start:*pos] {
		if !isSpace(c) {
			text = append(text, c)
		}
	}
	*pos = *pos + 1
	if len(text)%2 == 1 {
		text = append(text, '0')
	}
	out := make([]byte, len(text)/2)
	if _, err := hex.Decode(out, text); err != nil {
		return nil, err
	}
	return out, nil
}

func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func numberArray3(o *Object) [3]int {
	var out [3]int
	if o == nil || o.kind != objArray || len(o.array) < 3 {
		return out
	}
	for i := 0; i < 3; i++ {
		if o.array[i] == nil || o.array[i].kind != objNumber {
			return [3]int{}
		}
		out[i] = int(o.array[i].num)
	}
	return out
}

func numberArrayN(o *Object) []float64 {
	if o == nil || o.kind != objArray {
		return nil
	}
	out := make([]float64, 0, len(o.array))
	for _, v := range o.array {
		if v == nil || v.kind != objNumber {
			return nil
		}
		out = append(out, v.num)
	}
	return out
}
