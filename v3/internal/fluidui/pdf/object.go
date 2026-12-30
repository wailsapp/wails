package pdf

import (
	"bytes"
	"sync"
)

type objKind uint8

const (
	objNull objKind = iota
	objBool
	objNumber
	objName
	objString
	objArray
	objDict
	objRef
	objStream
)

type Object struct {
	kind  objKind
	num   float64
	b     bool
	name  string
	data  []byte
	array []*Object
	dict  map[string]*Object
	ref   int
	gen   int
	raw   []byte
	// decoded stream cache; guarded by once.
	decoded []byte
	decErr  error
	once    sync.Once
	// decrypted records that the string/stream payload has already had the
	// document's security handler applied.
	decrypted bool
}

type xrefEntry struct {
	kind int // 0 free, 1 offset, 2 object stream
	a, b int
}

type parser struct {
	data        []byte
	xref        map[int]xrefEntry
	objects     map[int]*Object
	trailer     *Object
	errs        []error
	enc         *encryption
	encryptDict *Object
}

var nullValue = &Object{kind: objNull}

func (p *parser) resolve(o *Object) *Object {
	for depth := 0; o != nil && o.kind == objRef && depth < 32; depth++ {
		o = p.objects[o.ref]
	}
	return o
}

func (p *parser) number(o *Object, fallback float64) float64 {
	o = p.resolve(o)
	if o == nil || o.kind != objNumber {
		return fallback
	}
	return o.num
}

func (p *parser) name(o *Object, fallback string) string {
	o = p.resolve(o)
	if o == nil || o.kind != objName {
		return fallback
	}
	return o.name
}

func (p *parser) dictValue(o *Object, key string) *Object {
	o = p.resolve(o)
	if o == nil || o.kind != objDict && o.kind != objStream {
		return nil
	}
	return p.resolve(o.dict[key])
}

func (p *parser) arrayValues(o *Object) []*Object {
	o = p.resolve(o)
	if o == nil || o.kind != objArray {
		return nil
	}
	return o.array
}

func trimEOL(b []byte) []byte {
	if len(b) >= 2 && b[len(b)-2] == '\r' && b[len(b)-1] == '\n' {
		return b[:len(b)-2]
	}
	if len(b) >= 1 && (b[len(b)-1] == '\r' || b[len(b)-1] == '\n') {
		return b[:len(b)-1]
	}
	return b
}

func decodeTextString(b []byte) string {
	if len(b) >= 2 && b[0] == 0xfe && b[1] == 0xff {
		out := make([]rune, 0, (len(b)-2)/2)
		for i := 2; i+1 < len(b); i += 2 {
			out = append(out, rune(b[i])<<8|rune(b[i+1]))
		}
		return string(out)
	}
	return string(bytes.TrimRight(b, "\x00"))
}
