package viewdoc

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"unicode/utf8"
)

// CopyProject returns a copy of p equal (reflect.DeepEqual) to decoding json.Marshal(p),
// made directly rather than by encoding and decoding the whole project. The editor
// edits a copy so that a failed edit leaves the document as it was, and the round trip
// was most of the cost of an edit on a large project.
//
// Values come out as decoding gives them: numbers in properties as float64, lists as
// []any and objects as map[string]any; maps and lists the encoding leaves out come out
// nil; every Extra is a map, empty when nothing was preserved, its values compacted as
// the encoder writes them; strings JSON would change (invalid UTF-8) take the form it
// gives them; Instance, which is not encoded, is empty. A value it cannot copy exactly
// is round-tripped on its own. ok is false when the copy might differ from the round
// trip, or the round trip would fail: the caller then takes the round trip, for its
// result or its error. TestCopyProjectMatchesRoundTrip checks this on generated trees.
func CopyProject(p *Project) (*Project, bool) {
	if p == nil {
		return nil, false
	}
	c := &treeCopier{ok: true}
	out := &Project{Version: p.Version, Name: c.str(p.Name), Extra: c.extra(p.Extra, projectKeys)}
	if p.Windows != nil {
		out.Windows = make([]*Window, len(p.Windows))
		for i, w := range p.Windows {
			out.Windows[i] = c.window(w)
		}
	}
	return out, c.ok
}

type treeCopier struct {
	ok    bool
	depth int // of the property value being copied
}

// maxValueDepth is how deep a property value may nest. The encoder refuses a value that
// refers to itself, and one this deep is taken for one: the round trip says which.
const maxValueDepth = 1000

func (c *treeCopier) window(w *Window) *Window {
	if w == nil {
		return nil
	}
	return &Window{ID: c.str(w.ID), Name: c.str(w.Name), Title: c.str(w.Title), Width: w.Width, Height: w.Height, Root: c.node(w.Root), Extra: c.extra(w.Extra, windowKeys)}
}

func (c *treeCopier) node(n *Node) *Node {
	if n == nil {
		return nil
	}
	out := &Node{ID: c.str(n.ID), Type: c.str(n.Type), Name: c.str(n.Name), Hidden: n.Hidden, Locked: n.Locked, Tooltip: c.str(n.Tooltip), Extra: c.extra(n.Extra, nodeKeys)}
	if len(n.Props) > 0 {
		out.Props = c.object(n.Props)
	}
	if len(n.Style) > 0 {
		out.Style = make(map[string]string, len(n.Style))
		for k, v := range n.Style {
			c.put(len(out.Style), func() { out.Style[c.str(k)] = c.str(v) }, func() int { return len(out.Style) })
		}
	}
	if len(n.Children) > 0 {
		out.Children = make([]*Node, len(n.Children))
		for i, child := range n.Children {
			out.Children[i] = c.node(child)
		}
	}
	return out
}

// put runs set, which adds one key to a map, and notes when two keys became one, as
// two invalid strings can: which value decoding keeps is not this copy's to say.
func (c *treeCopier) put(before int, set func(), size func() int) {
	set()
	if size() == before {
		c.ok = false
	}
}

// extra copies the fields the codec preserves: every key a struct field doesn't take,
// as encoding writes it. Decoding always gives a map.
func (c *treeCopier) extra(m map[string]json.RawMessage, known []string) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(m))
	for k, v := range m {
		switch knownKey(k, known) {
		case keyKnown:
			continue
		case keyFolded:
			// Decoding matches struct fields whatever their case, so this one could
			// land in a field: only a real round trip knows.
			c.ok = false
		}
		c.put(len(out), func() { out[c.str(k)] = c.raw(v) }, func() int { return len(out) })
	}
	return out
}

const (
	keyExtra = iota
	keyKnown
	keyFolded
)

func knownKey(k string, known []string) int {
	for _, key := range known {
		if k == key {
			return keyKnown
		}
		if strings.EqualFold(k, key) {
			return keyFolded
		}
	}
	return keyExtra
}

// raw returns v as encoding and decoding leave it: compacted, with the characters the
// encoder escapes escaped.
func (c *treeCopier) raw(v json.RawMessage) json.RawMessage {
	if len(v) == 0 {
		c.ok = false // an empty message is not JSON, so encoding fails
		return nil
	}
	if compactASCII(v) {
		return bytes.Clone(v)
	}
	data, err := json.Marshal(v)
	if err != nil {
		c.ok = false
		return nil
	}
	return data
}

// compactASCII reports whether data is already what encoding it gives: valid JSON
// with no spaces, printable ASCII only (so nothing is escaped or repaired) and none of
// the characters escaped for HTML.
func compactASCII(data []byte) bool {
	for _, b := range data {
		if b < 0x21 || b >= 0x7f || b == '<' || b == '>' || b == '&' {
			return false // a space may be inside a string: the encoder decides
		}
	}
	return json.Valid(data)
}

func (c *treeCopier) str(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var out string
	c.roundTrip(s, &out)
	return out
}

func (c *treeCopier) object(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		c.put(len(out), func() { out[c.str(k)] = c.value(v) }, func() int { return len(out) })
	}
	return out
}

// value copies one property value into the form decoding it into an any gives. Once
// the copy cannot be made it copies nothing more: a value that refers to itself twice
// would otherwise be visited twice as often at each level.
func (c *treeCopier) value(v any) any {
	if !c.ok {
		return nil
	}
	if c.depth++; c.depth > maxValueDepth {
		c.ok = false
		c.depth--
		return nil
	}
	defer func() { c.depth-- }()
	switch v := v.(type) {
	case nil:
		return nil
	case string:
		return c.str(v)
	case bool:
		return v
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			c.ok = false
			return nil
		}
		return v
	case int:
		if v > 1<<53 || v < -(1<<53) {
			break // decoding gives the nearest float64, which may not be float64(v)
		}
		return float64(v)
	case []any:
		if v == nil {
			return nil
		}
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = c.value(e)
		}
		return out
	case []string:
		if v == nil {
			return nil
		}
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = c.str(e)
		}
		return out
	case map[string]any:
		if v == nil {
			return nil
		}
		return c.object(v)
	}
	var out any
	c.roundTrip(v, &out)
	return out
}

func (c *treeCopier) roundTrip(v, target any) {
	data, err := json.Marshal(v)
	if err == nil {
		err = json.Unmarshal(data, target)
	}
	if err != nil {
		c.ok = false
	}
}
