package pdf

import (
	"bytes"
	"encoding/binary"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/encoding/charmap"
)

type pdfFont struct {
	parserRef    *parser
	name         string
	program      *opentype.Font
	fallback     bool
	twoByte      bool
	toUnicode    map[int]string
	widths       map[int]float64
	defaultW     float64
	encoding     *charmap.Charmap
	encodingName map[int]string
	descriptor   map[string]*Object
	cff          *cffFont
	codeToGID    map[int]int
	cidToGID     map[int]int
}

var (
	fallbackOnce sync.Once
	fallbackFont *opentype.Font
	fallbackErr  error
)

func loadFallbackFont() (*opentype.Font, error) {
	fallbackOnce.Do(func() {
		fallbackFont, fallbackErr = opentype.Parse(goregular.TTF)
	})
	return fallbackFont, fallbackErr
}

func (r *renderer) loadFont(dict *Object) *pdfFont {
	dict = r.doc.parser.resolve(dict)
	if dict == nil || dict.kind != objDict {
		return nil
	}
	if f := r.fontCache[dict]; f != nil {
		return f
	}
	f := &pdfFont{parserRef: r.doc.parser, name: r.doc.parser.name(dict.dict["BaseFont"], "font"), widths: map[int]float64{}}
	r.fontCache[dict] = f
	f.encoding = charmap.Windows1252
	f.encodingName = make(map[int]string)
	f.defaultW = 500
	f.twoByte = r.doc.parser.name(dict.dict["Subtype"], "") == "Type0"
	f.descriptor = r.fontDescriptor(dict)
	f.loadEncoding(dict)
	f.loadToUnicode(dict)
	f.loadWidths(dict)
	f.loadCIDToGID(dict)
	f.loadProgram(dict)
	if f.program == nil {
		if prog, err := loadFallbackFont(); err == nil {
			f.program, f.fallback = prog, true
		}
	}
	return f
}

// loadProgram reads an embedded font program. FontFile2 normally contains
// TrueType or OpenType outlines. FontFile3 carries OpenType or a bare CFF
// (Type1C/CIDFontType0C) program; bare CFF is wrapped in a minimal SFNT so the
// existing sfnt/opentype rasteriser can consume its Type 2 charstrings.
func (f *pdfFont) loadProgram(dict *Object) {
	if f.descriptor == nil {
		return
	}
	p := f.parserRef
	if file := p.resolve(f.descriptor["FontFile2"]); file != nil && file.kind == objStream {
		if data, err := p.streamData(file); err == nil {
			if prog, err := opentype.Parse(data); err == nil {
				f.program = prog
				return
			}
			if f.tryCFF(data) {
				return
			}
		}
	}
	if file := p.resolve(f.descriptor["FontFile3"]); file != nil && file.kind == objStream {
		if data, err := p.streamData(file); err == nil {
			subtype := p.name(file.dict["Subtype"], "")
			if subtype == "OpenType" || bytes.HasPrefix(data, []byte("OTTO")) {
				if prog, err := opentype.Parse(data); err == nil {
					f.program = prog
					return
				}
			}
			if f.tryCFF(data) {
				return
			}
		}
	}
}

func (f *pdfFont) tryCFF(data []byte) bool {
	if len(data) < 4 || data[0] != 1 {
		return false
	}
	cff, err := parseCFF(data)
	if err != nil {
		return false
	}
	f.cff = cff
	f.buildCFFCodeMap()
	cmap := f.cffCMap()
	wrapped, err := cff.wrapSFNT(data, cmap)
	if err != nil {
		return false
	}
	prog, err := opentype.Parse(wrapped)
	if err != nil {
		return false
	}
	f.program = prog
	return true
}

// loadCIDToGID reads a Type0 descendant's CIDToGIDMap. Identity (or an absent
// map) is represented by a nil map, in which case the CID is used directly as a
// glyph id.
func (f *pdfFont) loadCIDToGID(dict *Object) {
	if !f.twoByte {
		return
	}
	desc := f.childDescendant(dict)
	if desc == nil {
		return
	}
	obj := f.parserRef.resolve(desc.dict["CIDToGIDMap"])
	if obj == nil || obj.kind == objName {
		return
	}
	if obj.kind != objStream {
		return
	}
	data, err := f.parserRef.streamData(obj)
	if err != nil {
		return
	}
	if len(data) < 2 {
		return
	}
	n := len(data) / 2
	f.cidToGID = make(map[int]int, n)
	for i := 0; i < n; i++ {
		gid := int(binary.BigEndian.Uint16(data[i*2:]))
		if gid != 0 {
			f.cidToGID[i] = gid
		}
	}
}

func (f *pdfFont) buildCFFCodeMap() {
	if f.cff == nil {
		return
	}
	f.codeToGID = make(map[int]int)
	if f.twoByte {
		// Type0 character codes are CIDs under the common Identity encodings.
		// Prefer the PDF CIDToGIDMap, then the CFF charset, then Identity.
		maxCode := 0
		for code := range f.toUnicode {
			if code > maxCode {
				maxCode = code
			}
		}
		for code := range f.widths {
			if code > maxCode {
				maxCode = code
			}
		}
		if maxCode < 255 {
			maxCode = 255
		}
		for code := 0; code <= maxCode; code++ {
			gid := -1
			if f.cidToGID != nil {
				if v, ok := f.cidToGID[code]; ok {
					gid = v
				}
			} else if v, ok := f.cff.cidToGID[code]; ok {
				gid = v
			} else if code < f.cff.numGlyphs {
				gid = code
			}
			if gid > 0 && gid < f.cff.numGlyphs {
				f.codeToGID[code] = gid
			}
		}
		return
	}
	codes := map[int]bool{}
	for code := range f.encodingName {
		codes[code] = true
	}
	for code := range f.toUnicode {
		codes[code] = true
	}
	for code := range f.widths {
		codes[code] = true
	}
	for code := range f.cff.encoding {
		codes[code] = true
	}
	for code := range codes {
		gid := 0
		if name := f.encodingName[code]; name != "" {
			gid = f.cff.nameToGID[name]
		}
		if gid == 0 {
			if v, ok := f.cff.encoding[code]; ok {
				gid = v
			}
		}
		if gid == 0 {
			if text := f.textFor(code); text != "" {
				r := []rune(text)[0]
				gid = f.cffGIDForRune(r)
			}
		}
		if gid > 0 {
			f.codeToGID[code] = gid
		}
	}
}

func (f *pdfFont) cffGIDForRune(r rune) int {
	if f.cff == nil {
		return 0
	}
	for name, gid := range f.cff.nameToGID {
		if glyphNameRune(name) == r {
			return gid
		}
	}
	// ASCII names have a direct standard-encoding code.
	if name := cffStandardEncoding[int(r)]; name != "" {
		return f.cff.nameToGID[name]
	}
	return 0
}

func (f *pdfFont) cffCMap() map[rune]int {
	out := make(map[rune]int)
	for code, gid := range f.codeToGID {
		if text := f.textFor(code); text != "" {
			r := []rune(text)[0]
			if _, exists := out[r]; !exists {
				out[r] = gid
			}
		}
	}
	for name, gid := range f.cff.nameToGID {
		if r := glyphNameRune(name); r != 0 {
			if _, exists := out[r]; !exists {
				out[r] = gid
			}
		}
	}
	for code, name := range cffStandardEncoding {
		if gid, ok := f.cff.nameToGID[name]; ok {
			r := rune(code)
			if _, exists := out[r]; !exists {
				out[r] = gid
			}
		}
	}
	return out
}

func (r *renderer) fontDescriptor(fontDict *Object) map[string]*Object {
	desc := r.doc.parser.resolve(fontDict.dict["FontDescriptor"])
	if desc != nil && desc.kind == objDict {
		return desc.dict
	}
	// Type0 fonts carry the descriptor on their descendant font.
	if kids := r.doc.parser.resolve(fontDict.dict["DescendantFonts"]); kids != nil && kids.kind == objArray && len(kids.array) > 0 {
		child := r.doc.parser.resolve(kids.array[0])
		if child != nil && child.kind == objDict {
			if d := r.doc.parser.resolve(child.dict["FontDescriptor"]); d != nil && d.kind == objDict {
				return d.dict
			}
		}
	}
	return nil
}

func (f *pdfFont) loadEncoding(dict *Object) {
	enc := f.dictValue(dict, "Encoding")
	if enc == nil {
		return
	}
	if enc.kind == objName {
		switch enc.name {
		case "MacRomanEncoding":
			f.encoding = charmap.Macintosh
		case "WinAnsiEncoding":
			f.encoding = charmap.Windows1252
		}
		return
	}
	if enc.kind != objDict {
		return
	}
	if base := f.dictValue(enc, "BaseEncoding"); base != nil && base.kind == objName {
		switch base.name {
		case "MacRomanEncoding":
			f.encoding = charmap.Macintosh
		case "WinAnsiEncoding":
			f.encoding = charmap.Windows1252
		}
	}
	if diffs := f.dictArray(enc, "Differences"); len(diffs) > 0 {
		code := 0
		for _, item := range diffs {
			switch item.kind {
			case objNumber:
				code = int(item.num)
			case objName:
				if f.encodingName == nil {
					f.encodingName = make(map[int]string)
				}
				f.encodingName[code] = item.name
				if r := glyphNameRune(item.name); r != 0 {
					if f.toUnicode == nil {
						f.toUnicode = make(map[int]string)
					}
					f.toUnicode[code] = string(r)
				}
				code++
			}
		}
	}
}

func (f *pdfFont) loadToUnicode(dict *Object) {
	stream := f.resolveDict(dict, "ToUnicode")
	if stream == nil || stream.kind != objStream {
		return
	}
	data, err := f.parserStream(stream)
	if err != nil {
		return
	}
	if f.toUnicode == nil {
		f.toUnicode = make(map[int]string)
	}
	parseToUnicode(data, f.toUnicode)
}

func (f *pdfFont) parserStream(stream *Object) ([]byte, error) {
	return f.parser().streamData(stream)
}

func (f *pdfFont) parser() *parser { return f.parserRef }
func (f *pdfFont) resolveDict(dict *Object, key string) *Object {
	return f.parserRef.resolve(dict.dict[key])
}

// These hooks are filled by loadFont; they keep the small helpers local while
// allowing a font to resolve nested resource objects with the document parser.

func (f *pdfFont) loadWidths(dict *Object) {
	first := int(f.numberDict(dict, "FirstChar", 0))
	if arr := f.arrayDict(dict, "Widths"); len(arr) > 0 {
		for i, item := range arr {
			if item != nil && item.kind == objNumber {
				f.widths[first+i] = item.num
			}
		}
	}
	if f.twoByte {
		if desc := f.childDescendant(dict); desc != nil {
			if arr := f.arrayDict(desc, "W"); len(arr) > 0 {
				// Parse the compact CID width syntax: c [w1 w2 ...] or cfirst clast w.
				for i := 0; i < len(arr); {
					if arr[i] == nil || arr[i].kind != objNumber {
						i++
						continue
					}
					start := int(arr[i].num)
					i++
					if i < len(arr) && arr[i].kind == objArray {
						for j, w := range arr[i].array {
							if w != nil && w.kind == objNumber {
								f.widths[start+j] = w.num
							}
						}
						i++
						continue
					}
					if i+1 < len(arr) && arr[i].kind == objNumber && arr[i+1].kind == objNumber {
						end := int(arr[i].num)
						w := arr[i+1].num
						for c := start; c <= end && c-start < 65536; c++ {
							f.widths[c] = w
						}
						i += 2
					}
				}
			}
		}
	}
}

func (f *pdfFont) childDescendant(dict *Object) *Object {
	kids := f.resolveDict(dict, "DescendantFonts")
	if kids == nil || kids.kind != objArray || len(kids.array) == 0 {
		return nil
	}
	return f.parserRef.resolve(kids.array[0])
}

func (f *pdfFont) dictValue(dict *Object, key string) *Object {
	if dict == nil {
		return nil
	}
	return f.parserRef.resolve(dict.dict[key])
}
func (f *pdfFont) dictArray(dict *Object, key string) []*Object {
	v := f.dictValue(dict, key)
	if v == nil || v.kind != objArray {
		return nil
	}
	return v.array
}
func (f *pdfFont) arrayDict(dict *Object, key string) []*Object {
	return f.dictArray(dict, key)
}
func (f *pdfFont) numberDict(dict *Object, key string, fallback float64) float64 {
	v := f.dictValue(dict, key)
	if v == nil || v.kind != objNumber {
		return fallback
	}
	return v.num
}

func (f *pdfFont) textFor(code int) string {
	if s, ok := f.toUnicode[code]; ok {
		return s
	}
	if f.twoByte {
		if code >= 0 && code <= 0x10ffff {
			return string(rune(code))
		}
		return "\uFFFD"
	}
	if f.encoding != nil {
		if decoded, err := f.encoding.NewDecoder().Bytes([]byte{byte(code)}); err == nil {
			return string(decoded)
		}
	}
	if code >= 32 && code < 127 {
		return string(rune(code))
	}
	return "\uFFFD"
}

func (f *pdfFont) widthFor(code int) float64 {
	if w, ok := f.widths[code]; ok {
		return w
	}
	if f.program != nil {
		var buf sfnt.Buffer
		text := f.textFor(code)
		if text != "" {
			if idx, err := f.program.GlyphIndex(&buf, []rune(text)[0]); err == nil {
				units := f.program.UnitsPerEm()
				if units == 0 {
					units = 1000
				}
				if adv, err := f.program.GlyphAdvance(&buf, idx, fixed.Int26_6(int(units)<<6), font.HintingNone); err == nil {
					return float64(adv) / 64 * 1000 / float64(units)
				}
			}
		}
	}
	return f.defaultW
}

// glyphForCode selects the embedded glyph for a PDF character code. CFF direct
// mappings take precedence, then the font's Unicode cmap, and finally the CID
// identity convention used by Type0 fonts.
func (f *pdfFont) glyphForCode(code int) (*sfnt.Font, sfnt.GlyphIndex, bool) {
	if f.program == nil {
		return nil, 0, false
	}
	if gid, ok := f.codeToGID[code]; ok && gid > 0 && gid < f.program.NumGlyphs() {
		return f.program, sfnt.GlyphIndex(gid), true
	}
	if f.twoByte && f.cidToGID != nil {
		if gid, ok := f.cidToGID[code]; ok && gid > 0 && gid < f.program.NumGlyphs() {
			return f.program, sfnt.GlyphIndex(gid), true
		}
	}
	if text := f.textFor(code); text != "" {
		var buf sfnt.Buffer
		for _, r := range text {
			if gid, err := f.program.GlyphIndex(&buf, r); err == nil && gid != 0 {
				return f.program, gid, true
			}
		}
	}
	if f.twoByte && code > 0 && code < f.program.NumGlyphs() {
		return f.program, sfnt.GlyphIndex(code), true
	}
	return nil, 0, false
}

// fallbackGlyphForRune returns a glyph from the bundled fallback face. It is
// used for punctuation that a subset font omitted.
func (f *pdfFont) fallbackGlyphForRune(r rune) (*sfnt.Font, sfnt.GlyphIndex, bool) {
	prog, err := loadFallbackFont()
	if err != nil || prog == nil {
		return nil, 0, false
	}
	var buf sfnt.Buffer
	gid, err := prog.GlyphIndex(&buf, r)
	if err != nil || gid == 0 {
		return nil, 0, false
	}
	return prog, gid, true
}

func glyphNameRune(name string) rune {
	switch name {
	case "space":
		return ' '
	case "period":
		return '.'
	case "comma":
		return ','
	case "hyphen":
		return '-'
	case "colon":
		return ':'
	case "semicolon":
		return ';'
	case "parenleft":
		return '('
	case "parenright":
		return ')'
	case "slash":
		return '/'
	case "quotedbl":
		return '"'
	case "quotesingle":
		return '\''
	case "ampersand":
		return '&'
	case "percent":
		return '%'
	case "dollar":
		return '$'
	case "numbersign":
		return '#'
	case "at":
		return '@'
	case "bracketleft":
		return '['
	case "bracketright":
		return ']'
	case "underscore":
		return '_'
	}
	if len(name) == 1 {
		return rune(name[0])
	}
	return 0
}

func parseToUnicode(data []byte, out map[int]string) {
	text := string(data)
	readHex := func(s string) (int, string, bool) {
		i := strings.IndexByte(s, '<')
		if i < 0 {
			return 0, "", false
		}
		j := strings.IndexByte(s[i+1:], '>')
		if j < 0 {
			return 0, "", false
		}
		hexText := strings.ReplaceAll(s[i+1:i+1+j], " ", "")
		if len(hexText) == 0 || len(hexText)%2 != 0 {
			return 0, "", false
		}
		b := make([]byte, len(hexText)/2)
		for k := range b {
			hi, ok1 := hexNibbleErr(hexText[k*2])
			lo, ok2 := hexNibbleErr(hexText[k*2+1])
			if !ok1 || !ok2 {
				return 0, "", false
			}
			b[k] = hi<<4 | lo
		}
		code := 0
		for _, v := range b {
			code = code<<8 | int(v)
		}
		return code, decodeUTF16(b), true
	}
	for {
		i := strings.Index(text, "beginbfchar")
		if i < 0 {
			break
		}
		text = text[i+len("beginbfchar"):]
		j := strings.Index(text, "endbfchar")
		if j < 0 {
			break
		}
		block := text[:j]
		text = text[j+len("endbfchar"):]
		// Entries are pairs: <source code> <Unicode in UTF-16BE>.
		for {
			code, _, ok := readHex(block)
			if !ok {
				break
			}
			block = block[strings.IndexByte(block, '>')+1:]
			_, val, ok := readHex(block)
			if !ok {
				break
			}
			block = block[strings.IndexByte(block, '>')+1:]
			out[code] = val
		}
	}
	for {
		i := strings.Index(text, "beginbfrange")
		if i < 0 {
			break
		}
		text = text[i+len("beginbfrange"):]
		j := strings.Index(text, "endbfrange")
		if j < 0 {
			break
		}
		block := text[:j]
		text = text[j+len("endbfrange"):]
		for {
			lo, _, ok := readHex(block)
			if !ok {
				break
			}
			rest := block[strings.IndexByte(block, '>')+1:]
			hi, _, ok := readHex(rest)
			if !ok {
				break
			}
			rest = rest[strings.IndexByte(rest, '>')+1:]
			if strings.HasPrefix(strings.TrimSpace(rest), "[") {
				a := strings.IndexByte(rest, '[')
				b := strings.IndexByte(rest, ']')
				if a < 0 || b < a {
					break
				}
				items := rest[a+1 : b]
				code := lo
				for {
					_, val, ok := readHex(items)
					if !ok {
						break
					}
					out[code] = val
					code++
					k := strings.IndexByte(items, '>')
					if k < 0 {
						break
					}
					items = items[k+1:]
				}
				block = rest[b+1:]
				continue
			}
			_, dst, ok := readHex(rest)
			if !ok {
				break
			}
			base := []rune(dst)
			if len(base) > 0 {
				for code := lo; code <= hi && code-lo < 65536; code++ {
					out[code] = string(append(append([]rune(nil), base[:len(base)-1]...), base[len(base)-1]+rune(code-lo)))
				}
			}
			block = rest[strings.IndexByte(rest, '>')+1:]
		}
	}
}

func decodeUTF16(b []byte) string {
	if len(b)%2 != 0 {
		return string(b)
	}
	var out []rune
	for i := 0; i < len(b); i += 2 {
		v := rune(b[i])<<8 | rune(b[i+1])
		if v >= 0xd800 && v <= 0xdbff && i+3 < len(b) {
			low := rune(b[i+2])<<8 | rune(b[i+3])
			if low >= 0xdc00 && low <= 0xdfff {
				v = 0x10000 + (v-0xd800)<<10 + (low - 0xdc00)
				i += 2
			}
		}
		out = append(out, v)
	}
	return string(out)
}

func hexNibbleErr(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}
