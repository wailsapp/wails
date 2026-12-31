package constructor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/maphash"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// documentEncoding is the encoding of the document's project as it stands. Every edit
// encodes its result to see whether anything changed, and that encoding is the undo
// step of the next edit, the answer to Dirty (asked twice in every frame) and what a
// save is compared with. Encoding ten pages of three hundred components takes tens of
// milliseconds, so the encoding is kept with a fingerprint of the project it encodes,
// a hash of everything that goes into the encoding, which takes about a millisecond
// to work out. The kept encoding is used while the project's fingerprint is the same,
// however the project was changed: through the document, or in place, as tests set up
// what they need.
//
// In this package's tests verifyDocumentEncoding encodes again at every use, so a
// fingerprint that misses something the encoding has fails at once.
type documentEncoding struct {
	data        []byte
	fingerprint uint64
}

var verifyDocumentEncoding bool

// keep records data as the encoding of project.
func (c *documentEncoding) keep(project *viewdoc.Project, data []byte) {
	c.data, c.fingerprint = data, projectFingerprint(project)
}

// encoding returns the encoding of d's project, made again only when the project's
// fingerprint has changed.
func (d *Document) encoding() ([]byte, error) {
	c := &d.encoded
	if c.data != nil && c.fingerprint == projectFingerprint(d.Project) {
		if verifyDocumentEncoding {
			if now, err := json.Marshal(d.Project); err == nil && !bytes.Equal(now, c.data) {
				panic(fmt.Sprintf("the project's fingerprint missed a change at revision %d:\nkept %s\n now %s", d.Revision, c.data, now))
			}
		}
		return c.data, nil
	}
	data, err := json.Marshal(d.Project)
	if err != nil {
		return nil, err
	}
	c.keep(d.Project, data)
	return data, nil
}

var fingerprintSeed = maphash.MakeSeed()

// projectFingerprint hashes everything the encoding of p is made from, in the order it
// is written, with a tag for each kind of value: two projects with the same
// fingerprint have the same encoding. Map entries are summed, since a map has no order.
func projectFingerprint(p *viewdoc.Project) uint64 {
	if p == nil {
		return 0
	}
	f := fingerprinter{depth: new(int)}
	h := f.mix(1, uint64(p.Version))
	h = f.mix(h, f.str(p.Name))
	h = f.mix(h, f.raws(p.Extra))
	if p.Windows == nil {
		return f.mix(h, 2)
	}
	h = f.mix(h, uint64(len(p.Windows)))
	for _, w := range p.Windows {
		h = f.mix(h, f.window(w))
	}
	return h
}

type fingerprinter struct{ depth *int }

// maxFingerprintDepth is how deep a property value is followed. The encoder refuses a
// value that refers to itself, so below this every value is the same to the hash, and
// the encoding made again says what it is.
const maxFingerprintDepth = 1000

func (fingerprinter) mix(h, v uint64) uint64 {
	h ^= v + 0x9e3779b97f4a7c15 + h<<6 + h>>2
	return h * 0xff51afd7ed558ccd
}

func (fingerprinter) str(s string) uint64 { return maphash.String(fingerprintSeed, s) }

func (f fingerprinter) raws(m map[string]json.RawMessage) uint64 {
	var sum uint64
	for k, v := range m {
		sum += f.mix(f.str(k), maphash.Bytes(fingerprintSeed, v))
	}
	return f.mix(uint64(len(m)), sum)
}

func (f fingerprinter) window(w *viewdoc.Window) uint64 {
	if w == nil {
		return 3
	}
	h := f.mix(4, f.str(w.ID))
	h = f.mix(h, f.str(w.Name))
	h = f.mix(h, f.str(w.Title))
	h = f.mix(h, uint64(w.Width))
	h = f.mix(h, uint64(w.Height))
	h = f.mix(h, f.raws(w.Extra))
	return f.mix(h, f.node(w.Root))
}

func (f fingerprinter) node(n *viewdoc.Node) uint64 {
	if n == nil {
		return 5
	}
	h := f.mix(6, f.str(n.ID))
	h = f.mix(h, f.str(n.Type))
	h = f.mix(h, f.str(n.Name))
	h = f.mix(h, f.str(n.Tooltip))
	var flags uint64
	if n.Hidden {
		flags |= 1
	}
	if n.Locked {
		flags |= 2
	}
	h = f.mix(h, flags)
	h = f.mix(h, f.object(n.Props))
	var style uint64
	for k, v := range n.Style {
		style += f.mix(f.str(k), f.str(v))
	}
	h = f.mix(h, f.mix(uint64(len(n.Style)), style))
	h = f.mix(h, f.raws(n.Extra))
	h = f.mix(h, uint64(len(n.Children)))
	for _, child := range n.Children {
		h = f.mix(h, f.node(child))
	}
	return h
}

func (f fingerprinter) object(m map[string]any) uint64 {
	var sum uint64
	for k, v := range m {
		sum += f.mix(f.str(k), f.value(v))
	}
	return f.mix(uint64(len(m))+7, sum)
}

// value hashes one property value. A kind it does not know is hashed by its encoding.
func (f fingerprinter) value(v any) uint64 {
	if *f.depth++; *f.depth > maxFingerprintDepth {
		*f.depth--
		return 19
	}
	defer func() { *f.depth-- }()
	switch v := v.(type) {
	case nil:
		return 8
	case string:
		return f.mix(9, f.str(v))
	case bool:
		if v {
			return 10
		}
		return 11
	case float64:
		return f.mix(12, math.Float64bits(v))
	case int:
		return f.mix(13, uint64(v))
	case []any:
		if v == nil {
			return 8
		}
		h := f.mix(14, uint64(len(v)))
		for _, e := range v {
			h = f.mix(h, f.value(e))
		}
		return h
	case []string:
		if v == nil {
			return 8
		}
		h := f.mix(15, uint64(len(v)))
		for _, e := range v {
			h = f.mix(h, f.str(e))
		}
		return h
	case map[string]any:
		if v == nil {
			return 8
		}
		return f.mix(16, f.object(v))
	}
	data, err := json.Marshal(v)
	if err != nil {
		return f.mix(17, f.str(err.Error()))
	}
	return f.mix(18, maphash.Bytes(fingerprintSeed, data))
}
