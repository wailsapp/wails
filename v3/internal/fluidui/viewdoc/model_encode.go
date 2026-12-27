package viewdoc

import (
	"encoding/json"
	"slices"
	"strconv"
)

// The project, its windows and their components are encoded in one pass over the tree.
// Each used to encode its plain fields with the standard encoder, decode that again
// into a map to merge the fields it keeps for others, and write the map out in order;
// a window's encoding then went through the same for every component above it, so a
// project of ten pages of three hundred components took about 40 ms to encode, which
// the editor did several times for each edit and twice in every frame.
//
// The encoder below writes the same object: the known fields in their usual order,
// then the preserved fields sorted by key, then the nested content (windows, root or
// children). Field values are encoded by the standard encoder; preserved fields are
// written as they are held, as before, and json.Marshal compacts and checks the whole
// once. json.Marshal of a project, window or component gives the bytes it always gave:
// TestEncodingMatchesTheMergedFields compares it with the old way on generated trees.

type treeEncoder struct {
	buf   []byte
	first bool
}

func encodeProject(p *Project) ([]byte, error) {
	e := &treeEncoder{buf: make([]byte, 0, 4096)}
	if err := e.project(p); err != nil {
		return nil, err
	}
	return e.buf, nil
}

func encodeWindow(w *Window) ([]byte, error) {
	e := &treeEncoder{buf: make([]byte, 0, 1024)}
	if err := e.window(w); err != nil {
		return nil, err
	}
	return e.buf, nil
}

func encodeNode(n *Node) ([]byte, error) {
	e := &treeEncoder{buf: make([]byte, 0, 256)}
	if err := e.node(n); err != nil {
		return nil, err
	}
	return e.buf, nil
}

func (e *treeEncoder) open() {
	e.buf = append(e.buf, '{')
	e.first = true
}

func (e *treeEncoder) close() { e.buf = append(e.buf, '}') }

func (e *treeEncoder) key(name string) error {
	if !e.first {
		e.buf = append(e.buf, ',')
	}
	e.first = false
	if err := e.string(name); err != nil {
		return err
	}
	e.buf = append(e.buf, ':')
	return nil
}

func (e *treeEncoder) field(name string, value any) error {
	if err := e.key(name); err != nil {
		return err
	}
	switch v := value.(type) {
	case string:
		return e.string(v)
	case int:
		e.buf = strconv.AppendInt(e.buf, int64(v), 10)
		return nil
	case bool:
		e.buf = strconv.AppendBool(e.buf, v)
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	e.buf = append(e.buf, data...)
	return nil
}

// string writes s as the standard encoder does. Printable ASCII with nothing to
// escape, which is nearly every ID, type and name, is written as it is.
func (e *treeEncoder) string(s string) error {
	for i := 0; i < len(s); i++ {
		if b := s[i]; b < 0x20 || b >= 0x7f || b == '"' || b == '\\' || b == '<' || b == '>' || b == '&' {
			data, err := json.Marshal(s)
			if err != nil {
				return err
			}
			e.buf = append(e.buf, data...)
			return nil
		}
	}
	e.buf = append(e.buf, '"')
	e.buf = append(e.buf, s...)
	e.buf = append(e.buf, '"')
	return nil
}

// extras writes the preserved fields that no known field replaces, sorted by key.
func (e *treeEncoder) extras(extra map[string]json.RawMessage, keys []string) error {
	if len(extra) == 0 {
		return nil
	}
	names := make([]string, 0, len(extra))
	for k := range extra {
		if !slices.Contains(keys, k) {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	for _, k := range names {
		if err := e.key(k); err != nil {
			return err
		}
		e.buf = append(e.buf, extra[k]...)
	}
	return nil
}

func (e *treeEncoder) project(p *Project) error {
	if p == nil {
		e.buf = append(e.buf, "null"...)
		return nil
	}
	e.open()
	if err := e.field("version", p.Version); err != nil {
		return err
	}
	if err := e.field("name", p.Name); err != nil {
		return err
	}
	if err := e.extras(p.Extra, projectKeys); err != nil {
		return err
	}
	if err := e.key("windows"); err != nil {
		return err
	}
	if p.Windows == nil {
		e.buf = append(e.buf, "null"...)
	} else {
		e.buf = append(e.buf, '[')
		for i, w := range p.Windows {
			if i > 0 {
				e.buf = append(e.buf, ',')
			}
			if err := e.window(w); err != nil {
				return err
			}
		}
		e.buf = append(e.buf, ']')
	}
	e.close()
	return nil
}

func (e *treeEncoder) window(w *Window) error {
	if w == nil {
		e.buf = append(e.buf, "null"...)
		return nil
	}
	e.open()
	for _, f := range []struct {
		name  string
		value any
	}{{"id", w.ID}, {"name", w.Name}, {"title", w.Title}, {"width", w.Width}, {"height", w.Height}} {
		if err := e.field(f.name, f.value); err != nil {
			return err
		}
	}
	if err := e.extras(w.Extra, windowKeys); err != nil {
		return err
	}
	if err := e.key("root"); err != nil {
		return err
	}
	if err := e.node(w.Root); err != nil {
		return err
	}
	e.close()
	return nil
}

func (e *treeEncoder) node(n *Node) error {
	if n == nil {
		e.buf = append(e.buf, "null"...)
		return nil
	}
	e.open()
	if err := e.field("id", n.ID); err != nil {
		return err
	}
	if err := e.field("type", n.Type); err != nil {
		return err
	}
	if n.Name != "" {
		if err := e.field("name", n.Name); err != nil {
			return err
		}
	}
	if len(n.Props) > 0 {
		if err := e.field("props", n.Props); err != nil {
			return err
		}
	}
	if len(n.Style) > 0 {
		if err := e.field("style", n.Style); err != nil {
			return err
		}
	}
	if n.Hidden {
		if err := e.field("hidden", true); err != nil {
			return err
		}
	}
	if n.Locked {
		if err := e.field("locked", true); err != nil {
			return err
		}
	}
	if n.Tooltip != "" {
		if err := e.field("tooltip", n.Tooltip); err != nil {
			return err
		}
	}
	if err := e.extras(n.Extra, nodeKeys); err != nil {
		return err
	}
	if len(n.Children) > 0 {
		if err := e.key("children"); err != nil {
			return err
		}
		e.buf = append(e.buf, '[')
		for i, child := range n.Children {
			if i > 0 {
				e.buf = append(e.buf, ',')
			}
			if err := e.node(child); err != nil {
				return err
			}
		}
		e.buf = append(e.buf, ']')
	}
	e.close()
	return nil
}
