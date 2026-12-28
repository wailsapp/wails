package pdf

import (
	"encoding/binary"
	"fmt"
	"math"
	"sort"
)

// cffFont is the small subset of a bare CFF font that the PDF reader needs in
// order to wrap it in an SFNT container for golang.org/x/image/font/sfnt:
// glyph count, charset names/CIDs, built-in encoding and font matrix.
type cffFont struct {
	numGlyphs int
	names     []string
	cids      []int
	cidKeyed  bool
	encoding  map[int]int // built-in code -> glyph id
	nameToGID map[string]int
	cidToGID  map[int]int
	bbox      [4]float64
	matrix    [6]float64
}

func parseCFF(data []byte) (*cffFont, error) {
	if len(data) < 4 || data[0] != 1 {
		return nil, fmt.Errorf("pdf: unsupported CFF header")
	}
	hdrSize := int(data[2])
	if hdrSize < 4 || hdrSize > len(data) {
		return nil, fmt.Errorf("pdf: invalid CFF header size")
	}
	nameIndex, next, ok := readCFFIndex(data, hdrSize)
	if !ok || len(nameIndex) == 0 {
		return nil, fmt.Errorf("pdf: invalid CFF name index")
	}
	topIndex, next, ok := readCFFIndex(data, next)
	if !ok || len(topIndex) == 0 {
		return nil, fmt.Errorf("pdf: invalid CFF top dict index")
	}
	stringIndex, next, ok := readCFFIndex(data, next)
	if !ok {
		return nil, fmt.Errorf("pdf: invalid CFF string index")
	}
	// Global subr index follows; we only need to skip it.
	if _, _, ok := readCFFIndex(data, next); !ok {
		return nil, fmt.Errorf("pdf: invalid CFF global subr index")
	}
	f := &cffFont{encoding: map[int]int{}, nameToGID: map[string]int{}, cidToGID: map[int]int{}, matrix: [6]float64{0.001, 0, 0, 0.001, 0, 0}, bbox: [4]float64{0, -200, 1000, 800}}
	top := parseCFFDict(topIndex[0])
	charStrings, ok := cffInt(top, 17)
	if !ok {
		return nil, fmt.Errorf("pdf: CFF font has no charstrings")
	}
	cs, _, ok := readCFFIndex(data, charStrings)
	if !ok || len(cs) == 0 {
		return nil, fmt.Errorf("pdf: invalid CFF charstrings")
	}
	f.numGlyphs = len(cs)
	if m, ok := top[1207]; ok && len(m) >= 6 {
		copy(f.matrix[:], m[:6])
	}
	if b, ok := top[5]; ok && len(b) >= 4 {
		copy(f.bbox[:], b[:4])
	}
	_, cidKeyed := top[1230]
	f.cidKeyed = cidKeyed

	charsetOff := 0
	if v, ok := cffInt(top, 15); ok {
		charsetOff = v
	}
	if err := f.parseCharset(data, charsetOff, stringIndex); err != nil {
		return nil, err
	}
	encOff := 0
	if v, ok := cffInt(top, 16); ok {
		encOff = v
	}
	if err := f.parseEncoding(data, encOff); err != nil {
		return nil, err
	}
	f.buildNameIndex()
	return f, nil
}

func cffInt(dict map[int][]float64, op int) (int, bool) {
	v, ok := dict[op]
	if !ok || len(v) == 0 {
		return 0, false
	}
	return int(v[len(v)-1]), true
}

func parseCFFDict(data []byte) map[int][]float64 {
	out := map[int][]float64{}
	var operands []float64
	for i := 0; i < len(data); {
		b := data[i]
		switch {
		case b >= 32 && b <= 246:
			operands = append(operands, float64(int(b)-139))
			i++
		case b >= 247 && b <= 250:
			if i+1 >= len(data) {
				return out
			}
			operands = append(operands, float64((int(b)-247)*256+int(data[i+1])+108))
			i += 2
		case b >= 251 && b <= 254:
			if i+1 >= len(data) {
				return out
			}
			operands = append(operands, float64(-(int(b)-251)*256-int(data[i+1])-108))
			i += 2
		case b == 28:
			if i+2 >= len(data) {
				return out
			}
			operands = append(operands, float64(int16(binary.BigEndian.Uint16(data[i+1:]))))
			i += 3
		case b == 29:
			if i+4 >= len(data) {
				return out
			}
			operands = append(operands, float64(int32(binary.BigEndian.Uint32(data[i+1:]))))
			i += 5
		case b == 30:
			v, n := parseCFFReal(data[i+1:])
			operands = append(operands, v)
			i += 1 + n
		case b == 255:
			if i+4 >= len(data) {
				return out
			}
			operands = append(operands, float64(int32(binary.BigEndian.Uint32(data[i+1:])))/65536)
			i += 5
		default:
			i++
			if b == 12 {
				if i >= len(data) {
					return out
				}
				out[1200+int(data[i])] = operands
				i++
			} else {
				out[int(b)] = operands
			}
			operands = nil
		}
	}
	return out
}

func parseCFFReal(data []byte) (float64, int) {
	var b []byte
	n := 0
	for n < len(data) {
		v := data[n]
		n++
		for shift := 0; shift < 8; shift += 4 {
			nib := (v >> uint(4-shift)) & 0x0f
			switch nib {
			case 0x0a:
				s := string(b)
				if s == "" || s == "-" || s == "+" {
					return 0, n
				}
				var f float64
				fmt.Sscanf(s, "%f", &f)
				return f, n
			case 0x0b, 0x0e:
				return 0, n
			case 0x0c:
				b = append(b, 'E')
			case 0x0d:
				b = append(b, '-')
			case 0x0f:
				// reserved
			default:
				b = append(b, byte('0'+nib))
			}
		}
	}
	return 0, n
}

func readCFFIndex(data []byte, off int) ([][]byte, int, bool) {
	if off < 0 || off+2 > len(data) {
		return nil, off, false
	}
	count := int(binary.BigEndian.Uint16(data[off:]))
	if count == 0 {
		return nil, off + 2, true
	}
	if off+3 > len(data) {
		return nil, off, false
	}
	offSize := int(data[off+2])
	if offSize < 1 || offSize > 4 {
		return nil, off, false
	}
	base := off + 3
	need := base + (count+1)*offSize
	if need > len(data) {
		return nil, off, false
	}
	offsets := make([]int, count+1)
	for i := range offsets {
		v := 0
		for j := 0; j < offSize; j++ {
			v = v<<8 | int(data[base+i*offSize+j])
		}
		offsets[i] = v
	}
	if offsets[0] < 1 || offsets[count] < offsets[0] {
		return nil, off, false
	}
	dataStart := need
	if dataStart+offsets[count]-1 > len(data) {
		return nil, off, false
	}
	items := make([][]byte, count)
	for i := 0; i < count; i++ {
		start, end := dataStart+offsets[i]-1, dataStart+offsets[i+1]-1
		if start < dataStart || end < start || end > len(data) {
			return nil, off, false
		}
		items[i] = data[start:end]
	}
	return items, dataStart + offsets[count] - 1, true
}

func cffString(sid int, strings [][]byte) string {
	// The standard strings occupy SIDs 0..390. The common Latin names are
	// included in cffStandardStrings; custom strings follow.
	if sid >= 0 && sid < len(cffStandardStrings) {
		return cffStandardStrings[sid]
	}
	i := sid - len(cffStandardStrings)
	if i >= 0 && i < len(strings) {
		return string(strings[i])
	}
	return ""
}

func (f *cffFont) parseCharset(data []byte, off int, strings [][]byte) error {
	f.names = make([]string, f.numGlyphs)
	f.cids = make([]int, f.numGlyphs)
	if off <= 0 {
		// ISOAdobe charset: glyph ids map to the first standard strings.
		for i := 1; i < f.numGlyphs && i < len(cffStandardStrings); i++ {
			f.names[i] = cffStandardStrings[i]
			f.cids[i] = i
		}
		return nil
	}
	if off >= len(data) {
		return fmt.Errorf("pdf: invalid CFF charset")
	}
	format := data[off]
	pos := off + 1
	readSID := func() (int, bool) {
		if f.cidKeyed {
			if pos+2 > len(data) {
				return 0, false
			}
			v := int(binary.BigEndian.Uint16(data[pos:]))
			pos += 2
			return v, true
		}
		if pos+2 > len(data) {
			return 0, false
		}
		v := int(binary.BigEndian.Uint16(data[pos:]))
		pos += 2
		return v, true
	}
	switch format {
	case 0:
		for gid := 1; gid < f.numGlyphs; gid++ {
			sid, ok := readSID()
			if !ok {
				return fmt.Errorf("pdf: truncated CFF charset")
			}
			f.setCharsetEntry(gid, sid, strings)
		}
	case 1, 2:
		gid := 1
		for gid < f.numGlyphs {
			first, ok := readSID()
			if !ok {
				return fmt.Errorf("pdf: truncated CFF charset")
			}
			var nLeft int
			if format == 1 {
				if pos >= len(data) {
					return fmt.Errorf("pdf: truncated CFF charset")
				}
				nLeft = int(data[pos])
				pos++
			} else {
				if pos+2 > len(data) {
					return fmt.Errorf("pdf: truncated CFF charset")
				}
				nLeft = int(binary.BigEndian.Uint16(data[pos:]))
				pos += 2
			}
			for i := 0; i <= nLeft && gid < f.numGlyphs; i++ {
				f.setCharsetEntry(gid, first+i, strings)
				gid++
			}
		}
	default:
		return fmt.Errorf("pdf: unsupported CFF charset format %d", format)
	}
	return nil
}

func (f *cffFont) setCharsetEntry(gid, sidOrCID int, strings [][]byte) {
	if gid < 0 || gid >= f.numGlyphs {
		return
	}
	f.cids[gid] = sidOrCID
	if f.cidKeyed {
		f.cidToGID[sidOrCID] = gid
		return
	}
	name := cffString(sidOrCID, strings)
	f.names[gid] = name
	if name != "" {
		if _, exists := f.nameToGID[name]; !exists {
			f.nameToGID[name] = gid
		}
	}
}

func (f *cffFont) parseEncoding(data []byte, off int) error {
	if f.cidKeyed {
		return nil
	}
	if off == 0 {
		// StandardEncoding: map the standard glyph names to their standard
		// codes. This is enough for code->glyph lookup; PDF /Differences
		// overrides individual codes in pdfFont.buildCodeToGID.
		for code, name := range cffStandardEncoding {
			if gid, ok := f.nameToGID[name]; ok {
				f.encoding[code] = gid
			}
		}
		return nil
	}
	if off == 1 {
		// ExpertEncoding is rare; leave the encoding empty and let Unicode or
		// /Differences provide the mapping.
		return nil
	}
	if off >= len(data) {
		return fmt.Errorf("pdf: invalid CFF encoding")
	}
	format := data[off]
	pos := off + 1
	switch format & 0x7f {
	case 0:
		if pos >= len(data) {
			return fmt.Errorf("pdf: truncated CFF encoding")
		}
		nCodes := int(data[pos])
		pos++
		if pos+nCodes > len(data) {
			return fmt.Errorf("pdf: truncated CFF encoding")
		}
		for i := 0; i < nCodes; i++ {
			sid := int(data[pos+i])
			if name := cffString(sid, nil); name != "" {
				if gid, ok := f.nameToGID[name]; ok {
					f.encoding[i] = gid
				}
			}
		}
		pos += nCodes
		if pos < len(data) {
			nSups := int(data[pos])
			pos++
			for i := 0; i < nSups && pos+3 <= len(data); i++ {
				code := int(data[pos])
				sid := int(binary.BigEndian.Uint16(data[pos+1:]))
				if name := cffString(sid, nil); name != "" {
					if gid, ok := f.nameToGID[name]; ok {
						f.encoding[code] = gid
					}
				}
				pos += 3
			}
		}
	case 1:
		if pos >= len(data) {
			return fmt.Errorf("pdf: truncated CFF encoding")
		}
		nRanges := int(data[pos])
		pos++
		code := 0
		for r := 0; r < nRanges && pos+2 <= len(data); r++ {
			first := int(data[pos])
			nLeft := int(data[pos+1])
			pos += 2
			code = first
			for i := 0; i <= nLeft; i++ {
				sid := r + i // encoding format 1 assigns consecutive SIDs from 0
				if name := cffString(sid, nil); name != "" {
					if gid, ok := f.nameToGID[name]; ok {
						f.encoding[code+i] = gid
					}
				}
			}
			code += nLeft + 1
		}
	default:
		return fmt.Errorf("pdf: unsupported CFF encoding format %d", format&0x7f)
	}
	return nil
}

func (f *cffFont) buildNameIndex() {
	// Glyph 0 is .notdef. Some subset fonts put the useful glyph at gid 0;
	// retaining the standard name avoids mapping it accidentally.
	if len(f.names) == 0 {
		f.names = make([]string, f.numGlyphs)
	}
}

// wrapSFNT builds a minimal OpenType wrapper around a bare CFF table. The
// resulting font is used only for glyph access; layout still comes from the PDF
// width arrays.
func (f *cffFont) wrapSFNT(cffData []byte, cmap map[rune]int) ([]byte, error) {
	if f.numGlyphs <= 0 || f.numGlyphs > 65535 {
		return nil, fmt.Errorf("pdf: invalid CFF glyph count")
	}
	tables := map[string][]byte{}
	tables["CFF "] = cffData
	tables["head"] = buildHeadTable(f)
	tables["hhea"] = buildHheaTable(f.numGlyphs)
	tables["hmtx"] = buildHmtxTable(f.numGlyphs)
	tables["maxp"] = buildMaxpTable(f.numGlyphs)
	tables["post"] = buildPostTable()
	tables["name"] = buildNameTable("FluidUICFF")
	tables["cmap"] = buildCmapTable(cmap)
	return assembleSFNT(tables)
}

func buildHeadTable(f *cffFont) []byte {
	b := make([]byte, 54)
	binary.BigEndian.PutUint32(b[0:], 0x00010000)
	binary.BigEndian.PutUint32(b[4:], 0x00010000)
	binary.BigEndian.PutUint32(b[12:], 0x5f0f3cf5)
	binary.BigEndian.PutUint16(b[18:], 1000)
	// Font bounding box in design units, clamped to int16.
	for i, v := range f.bbox {
		iv := int(math.Round(v))
		if iv < math.MinInt16 {
			iv = math.MinInt16
		}
		if iv > math.MaxInt16 {
			iv = math.MaxInt16
		}
		binary.BigEndian.PutUint16(b[36+i*2:], uint16(int16(iv)))
	}
	binary.BigEndian.PutUint16(b[46:], 8)
	binary.BigEndian.PutUint16(b[48:], 2)
	return b
}

func buildHheaTable(numGlyphs int) []byte {
	b := make([]byte, 36)
	binary.BigEndian.PutUint32(b[0:], 0x00010000)
	binary.BigEndian.PutUint16(b[4:], 800)
	binary.BigEndian.PutUint16(b[6:], 0xff38)
	binary.BigEndian.PutUint16(b[10:], 1000)
	binary.BigEndian.PutUint16(b[18:], 1)
	binary.BigEndian.PutUint16(b[34:], uint16(numGlyphs))
	return b
}

func buildHmtxTable(numGlyphs int) []byte {
	b := make([]byte, numGlyphs*4)
	for i := 0; i < numGlyphs; i++ {
		binary.BigEndian.PutUint16(b[i*4:], 1000)
	}
	return b
}

func buildMaxpTable(numGlyphs int) []byte {
	b := make([]byte, 6)
	binary.BigEndian.PutUint32(b[0:], 0x00005000)
	binary.BigEndian.PutUint16(b[4:], uint16(numGlyphs))
	return b
}

func buildPostTable() []byte {
	b := make([]byte, 32)
	binary.BigEndian.PutUint32(b[0:], 0x00030000)
	binary.BigEndian.PutUint16(b[8:], 0xff9c)
	binary.BigEndian.PutUint16(b[10:], 50)
	return b
}

func buildNameTable(family string) []byte {
	// One Windows Unicode BMP name record (nameID 1, family).
	name := []byte{0, 'A', 'u', 'r', 'o', 'r', 'a'}
	_ = family
	record := make([]byte, 12)
	binary.BigEndian.PutUint16(record[0:], 3) // Windows
	binary.BigEndian.PutUint16(record[2:], 1) // Unicode BMP
	binary.BigEndian.PutUint16(record[4:], 0x0409)
	binary.BigEndian.PutUint16(record[6:], 1)
	binary.BigEndian.PutUint16(record[8:], uint16(len(name)))
	binary.BigEndian.PutUint16(record[10:], 0)
	b := make([]byte, 6+len(record)+len(name))
	binary.BigEndian.PutUint16(b[0:], 0)
	binary.BigEndian.PutUint16(b[2:], 1)
	binary.BigEndian.PutUint16(b[4:], uint16(6+len(record)))
	copy(b[6:], record)
	copy(b[6+len(record):], name)
	return b
}

func buildCmapTable(m map[rune]int) []byte {
	type group struct{ start, end, gid int }
	keys := make([]int, 0, len(m))
	for r := range m {
		if r >= 0 && r <= 0x10ffff && m[r] > 0 && m[r] <= 0xffff {
			keys = append(keys, int(r))
		}
	}
	sort.Ints(keys)
	var groups []group
	for _, k := range keys {
		gid := m[rune(k)]
		if n := len(groups); n > 0 && groups[n-1].end == k-1 && groups[n-1].gid+(k-groups[n-1].start) == gid {
			groups[n-1].end = k
			continue
		}
		groups = append(groups, group{start: k, end: k, gid: gid})
	}
	sub := make([]byte, 16+12*len(groups))
	binary.BigEndian.PutUint16(sub[0:], 12)
	binary.BigEndian.PutUint32(sub[4:], uint32(len(sub)))
	binary.BigEndian.PutUint32(sub[8:], 0)
	binary.BigEndian.PutUint32(sub[12:], uint32(len(groups)))
	for i, g := range groups {
		off := 16 + i*12
		binary.BigEndian.PutUint32(sub[off:], uint32(g.start))
		binary.BigEndian.PutUint32(sub[off+4:], uint32(g.end))
		binary.BigEndian.PutUint32(sub[off+8:], uint32(g.gid))
	}
	header := make([]byte, 12)
	binary.BigEndian.PutUint16(header[2:], 1)
	binary.BigEndian.PutUint16(header[4:], 3)
	binary.BigEndian.PutUint16(header[6:], 10)
	binary.BigEndian.PutUint32(header[8:], 12)
	return append(header, sub...)
}

func assembleSFNT(tables map[string][]byte) ([]byte, error) {
	tags := make([]string, 0, len(tables))
	for tag := range tables {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	offset := 12 + 16*len(tags)
	out := make([]byte, offset)
	copy(out, []byte("OTTO"))
	binary.BigEndian.PutUint16(out[4:], uint16(len(tags)))
	for i, tag := range tags {
		data := tables[tag]
		if data == nil {
			continue
		}
		offset = (offset + 3) &^ 3
		if len(out) < offset {
			out = append(out, make([]byte, offset-len(out))...)
		}
		rec := 12 + i*16
		copy(out[rec:], tag)
		binary.BigEndian.PutUint32(out[rec+8:], uint32(offset))
		binary.BigEndian.PutUint32(out[rec+12:], uint32(len(data)))
		out = append(out, data...)
		offset += len(data)
		for _, pad := range []int{0, 1, 2, 3} {
			if (len(out)+pad)%4 == 0 {
				out = append(out, make([]byte, pad)...)
				break
			}
		}
	}
	return out, nil
}
