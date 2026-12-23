package pdf

import (
	"bytes"
	"fmt"
	"strconv"
)

const (
	maxPDFObjects    = 200000
	maxPDFStreamSize = 64 << 20
	maxParseDepth    = 64
)

func newParser(data []byte) (*parser, error) {
	return newParserWithPassword(data, "", false)
}

// newParserWithPassword parses a document and unlocks its encryption dictionary.
// explicit reports whether the caller supplied a password; it only affects the
// error returned when authentication fails.
func newParserWithPassword(data []byte, password string, explicit bool) (*parser, error) {
	if len(data) < 8 || !bytes.HasPrefix(data, []byte("%PDF-")) {
		return nil, fmt.Errorf("pdf: not a PDF file")
	}
	p := &parser{data: data, xref: make(map[int]xrefEntry), objects: make(map[int]*Object)}
	start := bytes.LastIndex(data, []byte("startxref"))
	if start < 0 {
		return nil, fmt.Errorf("pdf: missing startxref")
	}
	pos := start + len("startxref")
	offset, ok := parseIntAt(data, &pos)
	if !ok || offset < 0 || offset >= len(data) {
		return nil, fmt.Errorf("pdf: invalid startxref")
	}
	seen := map[int]bool{}
	var trailer *Object
	for offset > 0 && !seen[offset] {
		seen[offset] = true
		if len(seen) > 128 {
			return nil, fmt.Errorf("pdf: too many xref sections")
		}
		t, err := p.readXref(offset)
		if err != nil {
			return nil, err
		}
		if trailer == nil {
			trailer = t
		}
		if t == nil || (t.kind != objDict && t.kind != objStream) {
			break
		}
		prev := p.number(t.dict["Prev"], 0)
		if prev <= 0 {
			break
		}
		offset = int(prev)
	}
	if trailer == nil {
		return nil, fmt.Errorf("pdf: missing trailer")
	}
	p.trailer = trailer
	if err := p.loadRegularObjects(); err != nil {
		return nil, err
	}
	if encObj := p.encryptionObject(); encObj != nil {
		p.encryptDict = encObj
		if err := p.setupEncryption(encObj, password, explicit); err != nil {
			return nil, err
		}
		p.decryptObjects(encObj)
	}
	if err := p.expandObjectStreams(); err != nil {
		return nil, err
	}
	return p, nil
}

// encryptionObject returns the trailer's /Encrypt dictionary. The object may
// already have been loaded by loadRegularObjects or may only be reachable
// through an xref entry.
func (p *parser) encryptionObject() *Object {
	ref := p.trailer.dict["Encrypt"]
	if ref == nil {
		return nil
	}
	if obj := p.resolve(ref); obj != nil {
		return obj
	}
	if ref.kind == objRef {
		if entry, ok := p.xref[ref.ref]; ok && entry.kind == 1 && entry.a > 0 && entry.a < len(p.data) {
			obj, err := p.parseIndirectAt(entry.a)
			if err == nil && obj != nil {
				obj.ref = ref.ref
				p.objects[ref.ref] = obj
				return obj
			}
		}
	}
	return nil
}

func (p *parser) loadRegularObjects() error {
	type pending struct{ num, off int }
	var pendingObjects []pending
	for num, entry := range p.xref {
		if entry.kind == 1 {
			pendingObjects = append(pendingObjects, pending{num: num, off: entry.a})
		}
	}
	if len(pendingObjects) > maxPDFObjects {
		return fmt.Errorf("pdf: too many objects")
	}
	for _, item := range pendingObjects {
		if item.off <= 0 || item.off >= len(p.data) {
			continue
		}
		obj, err := p.parseIndirectAt(item.off)
		if err != nil {
			// Broken xref offsets are common in real files. Keep the error and
			// let page/font resolution decide whether the object is needed.
			p.errs = append(p.errs, fmt.Errorf("object %d: %w", item.num, err))
			continue
		}
		obj.ref = item.num
		p.objects[item.num] = obj
	}
	return nil
}

func (p *parser) expandObjectStreams() error {
	for num, entry := range p.xref {
		if entry.kind != 2 {
			continue
		}
		if _, exists := p.objects[num]; exists {
			continue
		}
		stream := p.objects[entry.a]
		if stream == nil || stream.kind != objStream {
			continue
		}
		data, err := p.streamData(stream)
		if err != nil {
			p.errs = append(p.errs, err)
			continue
		}
		if err := p.expandObjectStream(stream, data); err != nil {
			p.errs = append(p.errs, err)
		}
	}
	return nil
}

// decryptObjects decrypts strings and stream payloads once the file key is
// known. Object streams are decrypted here too, before expandObjectStreams
// parses the objects they contain.
func (p *parser) decryptObjects(encObj *Object) {
	for num, obj := range p.objects {
		if obj == nil || obj == encObj || p.name(obj.dict["Type"], "") == "XRef" {
			continue
		}
		p.decryptStrings(obj, num, obj.gen, 0)
		if obj.kind != objStream {
			continue
		}
		if p.hasCryptFilter(obj) {
			// The /Crypt filter decrypts the payload itself.
			obj.decrypted = true
			continue
		}
		if !p.enc.encryptMetadata && p.name(obj.dict["Type"], "") == "Metadata" {
			obj.decrypted = true
			continue
		}
		data, err := p.enc.decrypt(num, obj.gen, p.enc.streamMethod, obj.raw)
		if err != nil {
			p.errs = append(p.errs, fmt.Errorf("object %d stream: %w", num, err))
			continue
		}
		obj.raw = data
		obj.decrypted = true
	}
}

func (p *parser) decryptStrings(obj *Object, num, gen, depth int) {
	if obj == nil || depth > maxParseDepth {
		return
	}
	switch obj.kind {
	case objString:
		if p.enc == nil {
			return
		}
		data, err := p.enc.decrypt(num, gen, p.enc.stringMethod, obj.data)
		if err != nil {
			p.errs = append(p.errs, fmt.Errorf("object %d string: %w", num, err))
			return
		}
		obj.data = data
	case objArray:
		for _, item := range obj.array {
			p.decryptStrings(item, num, gen, depth+1)
		}
	case objDict, objStream:
		for _, value := range obj.dict {
			p.decryptStrings(value, num, gen, depth+1)
		}
	}
}

func (p *parser) hasCryptFilter(o *Object) bool {
	for _, f := range p.filterNames(o.dict["Filter"]) {
		if f == "Crypt" {
			return true
		}
	}
	return false
}

func (p *parser) readXref(offset int) (*Object, error) {
	pos := offset
	skipSpace(p.data, &pos)
	if bytes.HasPrefix(p.data[pos:], []byte("xref")) {
		pos += 4
		for {
			skipSpace(p.data, &pos)
			if bytes.HasPrefix(p.data[pos:], []byte("trailer")) {
				pos += len("trailer")
				break
			}
			start, ok := parseIntAt(p.data, &pos)
			if !ok {
				return nil, fmt.Errorf("pdf: malformed xref subsection")
			}
			count, ok := parseIntAt(p.data, &pos)
			if !ok || count < 0 || count > maxPDFObjects || len(p.xref)+count > maxPDFObjects {
				return nil, fmt.Errorf("pdf: malformed xref count")
			}
			for i := 0; i < count; i++ {
				skipSpace(p.data, &pos)
				line := readLine(p.data, &pos)
				fields := bytes.Fields(line)
				if len(fields) < 3 {
					return nil, fmt.Errorf("pdf: malformed xref entry")
				}
				off, err1 := strconv.Atoi(string(fields[0]))
				gen, err2 := strconv.Atoi(string(fields[1]))
				if err1 != nil || err2 != nil {
					return nil, fmt.Errorf("pdf: malformed xref offset")
				}
				num := start + i
				if _, exists := p.xref[num]; exists {
					continue
				}
				if len(fields[2]) > 0 && fields[2][0] == 'n' {
					p.xref[num] = xrefEntry{kind: 1, a: off, b: gen}
				} else {
					p.xref[num] = xrefEntry{kind: 0}
				}
			}
		}
		value, err := p.parseValue(&pos, 0)
		if err != nil {
			return nil, err
		}
		if value == nil || value.kind != objDict {
			return nil, fmt.Errorf("pdf: malformed trailer")
		}
		// Hybrid-reference files keep some entries in an xref stream.
		if stm := p.number(value.dict["XRefStm"], 0); stm > 0 {
			if _, err := p.readXrefStream(int(stm)); err != nil {
				return nil, err
			}
		}
		return value, nil
	}
	return p.readXrefStream(offset)
}

func (p *parser) readXrefStream(offset int) (*Object, error) {
	obj, err := p.parseIndirectAt(offset)
	if err != nil {
		return nil, err
	}
	if obj == nil || obj.kind != objStream || p.name(obj.dict["Type"], "") != "XRef" {
		return nil, fmt.Errorf("pdf: invalid xref stream at %d", offset)
	}
	if obj.ref > 0 {
		p.objects[obj.ref] = obj
	}
	data, err := p.streamData(obj)
	if err != nil {
		return nil, fmt.Errorf("pdf: xref stream: %w", err)
	}
	w := numberArray3(p.resolve(obj.dict["W"]))
	if w[0] < 0 || w[1] < 0 || w[2] < 0 || w[0]+w[1]+w[2] == 0 || w[0]+w[1]+w[2] > 32 {
		return nil, fmt.Errorf("pdf: invalid xref stream widths")
	}
	size := int(p.number(obj.dict["Size"], 0))
	index := numberArrayN(p.resolve(obj.dict["Index"]))
	if len(index) == 0 {
		index = []float64{0, float64(size)}
	}
	row := w[0] + w[1] + w[2]
	pos := 0
	for i := 0; i+1 < len(index); i += 2 {
		start, count := int(index[i]), int(index[i+1])
		for j := 0; j < count; j++ {
			if pos+row > len(data) {
				return nil, fmt.Errorf("pdf: truncated xref stream")
			}
			typ := 1
			if w[0] > 0 {
				typ = int(readBE(data[pos:pos+w[0]], w[0]))
			}
			a := int(readBE(data[pos+w[0]:pos+w[0]+w[1]], w[1]))
			b := int(readBE(data[pos+w[0]+w[1]:pos+row], w[2]))
			pos += row
			num := start + j
			if _, exists := p.xref[num]; exists {
				continue
			}
			p.xref[num] = xrefEntry{kind: typ, a: a, b: b}
		}
	}
	return obj, nil
}

func readBE(b []byte, width int) uint64 {
	var v uint64
	for i := 0; i < width && i < len(b); i++ {
		v = v<<8 | uint64(b[i])
	}
	return v
}

// parseIndirectAt parses "N G obj value [stream ... endstream] endobj".
func (p *parser) parseIndirectAt(offset int) (*Object, error) {
	if offset < 0 || offset >= len(p.data) {
		return nil, fmt.Errorf("pdf: object offset out of range")
	}
	pos := offset
	skipSpace(p.data, &pos)
	num, ok := parseIntAt(p.data, &pos)
	if !ok {
		return nil, fmt.Errorf("pdf: object number missing at %d", offset)
	}
	gen, ok := parseIntAt(p.data, &pos)
	if !ok {
		return nil, fmt.Errorf("pdf: object generation missing at %d", offset)
	}
	word, ok := readKeyword(p.data, &pos)
	if !ok || word != "obj" {
		return nil, fmt.Errorf("pdf: expected obj at %d", offset)
	}
	value, err := p.parseValue(&pos, 0)
	if err != nil {
		return nil, err
	}
	if value == nil {
		value = nullValue
	}
	value.ref, value.gen = num, gen
	skipSpace(p.data, &pos)
	if word, _ := peekKeyword(p.data, pos); word == "stream" {
		p.readKeywordAt(&pos, "stream")
		if pos < len(p.data) && p.data[pos] == '\r' {
			pos++
		}
		if pos < len(p.data) && p.data[pos] == '\n' {
			pos++
		}
		length := -1
		if l := p.resolve(value.dict["Length"]); l != nil && l.kind == objNumber {
			length = int(l.num)
		}
		start := pos
		if length >= 0 && start+length <= len(p.data) {
			value.raw = append([]byte(nil), p.data[start:start+length]...)
			pos = start + length
			skipSpace(p.data, &pos)
			if word, _ := peekKeyword(p.data, pos); word == "endstream" {
				p.readKeywordAt(&pos, "endstream")
			}
		} else {
			end := bytes.Index(p.data[start:], []byte("endstream"))
			if end < 0 {
				return nil, fmt.Errorf("pdf: unterminated stream")
			}
			value.raw = append([]byte(nil), trimEOL(p.data[start:start+end])...)
			pos = start + end + len("endstream")
		}
		value.kind = objStream
	}
	return value, nil
}

func (p *parser) parseValue(pos *int, depth int) (*Object, error) {
	if depth > maxParseDepth {
		return nil, fmt.Errorf("pdf: object nesting too deep")
	}
	skipSpace(p.data, pos)
	if *pos >= len(p.data) {
		return nil, fmt.Errorf("pdf: unexpected end of file")
	}
	c := p.data[*pos]
	switch {
	case c == '/':
		*pos = *pos + 1
		name := readName(p.data, pos)
		return &Object{kind: objName, name: name}, nil
	case c == '(':
		data, err := readLiteralString(p.data, pos)
		if err != nil {
			return nil, err
		}
		return &Object{kind: objString, data: data}, nil
	case c == '<':
		if *pos+1 < len(p.data) && p.data[*pos+1] == '<' {
			*pos += 2
			dict := make(map[string]*Object)
			for {
				skipSpace(p.data, pos)
				if *pos+1 < len(p.data) && p.data[*pos] == '>' && p.data[*pos+1] == '>' {
					*pos += 2
					return &Object{kind: objDict, dict: dict}, nil
				}
				if *pos >= len(p.data) || p.data[*pos] != '/' {
					return nil, fmt.Errorf("pdf: dictionary key is not a name at byte %d (%q)", *pos, snippet(p.data, *pos))
				}
				*pos = *pos + 1
				key := readName(p.data, pos)
				value, err := p.parseValue(pos, depth+1)
				if err != nil {
					return nil, err
				}
				dict[key] = value
			}
		}
		data, err := readHexString(p.data, pos)
		if err != nil {
			return nil, err
		}
		return &Object{kind: objString, data: data}, nil
	case c == '[':
		*pos = *pos + 1
		var values []*Object
		for {
			skipSpace(p.data, pos)
			if *pos >= len(p.data) {
				return nil, fmt.Errorf("pdf: unterminated array")
			}
			if p.data[*pos] == ']' {
				*pos = *pos + 1
				return &Object{kind: objArray, array: values}, nil
			}
			value, err := p.parseValue(pos, depth+1)
			if err != nil {
				return nil, err
			}
			values = append(values, value)
		}
	case c == 't' || c == 'f' || c == 'n':
		word, ok := readKeyword(p.data, pos)
		if ok {
			switch word {
			case "true":
				return &Object{kind: objBool, b: true}, nil
			case "false":
				return &Object{kind: objBool, b: false}, nil
			case "null":
				return nullValue, nil
			}
		}
		return nil, fmt.Errorf("pdf: unexpected keyword")
	case c == '+' || c == '-' || c == '.' || (c >= '0' && c <= '9'):
		start := *pos
		if c == '+' || c == '-' {
			*pos = *pos + 1
		}
		for *pos < len(p.data) && (p.data[*pos] >= '0' && p.data[*pos] <= '9' || p.data[*pos] == '.') {
			*pos = *pos + 1
		}
		text := string(p.data[start:*pos])
		value, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("pdf: invalid number %q", text)
		}
		if ref, gen, ok := p.tryReference(value, pos); ok {
			return &Object{kind: objRef, ref: ref, gen: gen}, nil
		}
		return &Object{kind: objNumber, num: value}, nil
	default:
		return nil, fmt.Errorf("pdf: unexpected byte %q", c)
	}
}

func snippet(b []byte, pos int) string {
	if pos < 0 || pos >= len(b) {
		return ""
	}
	end := pos + 32
	if end > len(b) {
		end = len(b)
	}
	return string(b[pos:end])
}

func (p *parser) tryReference(first float64, pos *int) (int, int, bool) {
	if first != float64(int(first)) || first < 0 {
		return 0, 0, false
	}
	p2 := *pos
	skipSpace(p.data, &p2)
	gen, ok := parseIntAt(p.data, &p2)
	if !ok {
		return 0, 0, false
	}
	skipSpace(p.data, &p2)
	word, ok := readKeyword(p.data, &p2)
	if !ok || word != "R" {
		return 0, 0, false
	}
	*pos = p2
	return int(first), gen, true
}

func (p *parser) expandObjectStream(stream *Object, data []byte) error {
	count := int(p.number(stream.dict["N"], 0))
	first := int(p.number(stream.dict["First"], 0))
	if count <= 0 || count > maxPDFObjects || first < 0 || first > len(data) {
		return fmt.Errorf("pdf: invalid object stream")
	}
	pos := 0
	type entry struct{ num, off int }
	entries := make([]entry, 0, count)
	for i := 0; i < count; i++ {
		num, ok := parseIntAt(data, &pos)
		if !ok {
			return fmt.Errorf("pdf: object stream header")
		}
		off, ok := parseIntAt(data, &pos)
		if !ok {
			return fmt.Errorf("pdf: object stream header")
		}
		entries = append(entries, entry{num: num, off: off})
	}
	// Parsing happens against the decoded object stream, not the outer file.
	sp := &parser{data: data}
	for _, e := range entries {
		if _, exists := p.objects[e.num]; exists {
			continue
		}
		start := first + e.off
		if start < 0 || start >= len(data) {
			continue
		}
		obj, err := sp.parseValue(&start, 0)
		if err != nil {
			p.errs = append(p.errs, err)
			continue
		}
		obj.ref = e.num
		p.objects[e.num] = obj
	}
	return nil
}
