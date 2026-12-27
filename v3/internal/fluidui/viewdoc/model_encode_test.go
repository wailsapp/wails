package viewdoc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"
	"time"
)

// The way the tree was encoded before the one-pass encoder: each object encodes its
// plain fields, merges them into its preserved fields and writes the map in order.
type oldProject struct {
	Version int                        `json:"version"`
	Name    string                     `json:"name"`
	Windows []*oldWindow               `json:"windows"`
	Extra   map[string]json.RawMessage `json:"-"`
}

type oldWindow struct {
	ID     string                     `json:"id"`
	Name   string                     `json:"name"`
	Title  string                     `json:"title"`
	Width  int                        `json:"width"`
	Height int                        `json:"height"`
	Root   *oldNode                   `json:"root"`
	Extra  map[string]json.RawMessage `json:"-"`
}

type oldNode struct {
	ID       string                     `json:"id"`
	Type     string                     `json:"type"`
	Name     string                     `json:"name,omitempty"`
	Props    map[string]any             `json:"props,omitempty"`
	Style    map[string]string          `json:"style,omitempty"`
	Children []*oldNode                 `json:"children,omitempty"`
	Hidden   bool                       `json:"hidden,omitempty"`
	Locked   bool                       `json:"locked,omitempty"`
	Tooltip  string                     `json:"tooltip,omitempty"`
	Extra    map[string]json.RawMessage `json:"-"`
}

func (p oldProject) MarshalJSON() ([]byte, error) {
	type plain oldProject
	return encodePreserved(plain(p), p.Extra, projectKeys)
}
func (w oldWindow) MarshalJSON() ([]byte, error) {
	type plain oldWindow
	return encodePreserved(plain(w), w.Extra, windowKeys)
}
func (n oldNode) MarshalJSON() ([]byte, error) {
	type plain oldNode
	return encodePreserved(plain(n), n.Extra, nodeKeys)
}

func toOld(p *Project) *oldProject {
	if p == nil {
		return nil
	}
	out := &oldProject{Version: p.Version, Name: p.Name, Extra: p.Extra}
	if p.Windows != nil {
		out.Windows = make([]*oldWindow, len(p.Windows))
		for i, w := range p.Windows {
			if w != nil {
				out.Windows[i] = &oldWindow{ID: w.ID, Name: w.Name, Title: w.Title, Width: w.Width, Height: w.Height, Root: toOldNode(w.Root), Extra: w.Extra}
			}
		}
	}
	return out
}

func toOldNode(n *Node) *oldNode {
	if n == nil {
		return nil
	}
	out := &oldNode{ID: n.ID, Type: n.Type, Name: n.Name, Props: n.Props, Style: n.Style, Hidden: n.Hidden, Locked: n.Locked, Tooltip: n.Tooltip, Extra: n.Extra}
	if n.Children != nil {
		out.Children = make([]*oldNode, len(n.Children))
		for i, c := range n.Children {
			out.Children[i] = toOldNode(c)
		}
	}
	return out
}

// treeGen makes projects with the awkward cases in them: text the encoder escapes or
// repairs, numbers of every kind, lists, objects, empty and missing maps, preserved
// fields with spaces, keys that differ from a field's only in case, and nil windows,
// roots and children.
type treeGen struct{ r *rand.Rand }

var genStrings = []string{"", "plain", "Save", "a <b> & c", "café", "line\u2028sep", "tab\there", "quote\"s", "bad\xffutf8", "emoji 🎉", "\\back"}

func (g treeGen) str() string { return genStrings[g.r.IntN(len(genStrings))] }

func (g treeGen) value(depth int) any {
	switch g.r.IntN(12) {
	case 0:
		return nil
	case 1:
		return g.r.IntN(2) == 0
	case 2:
		return float64(g.r.IntN(1000)) / 8
	case 3:
		return g.r.IntN(100) - 50
	case 4:
		return int64(g.r.IntN(9))
	case 5:
		return json.Number("12.50")
	case 6:
		if depth > 2 {
			return "deep"
		}
		list := make([]any, g.r.IntN(3))
		for i := range list {
			list[i] = g.value(depth + 1)
		}
		return list
	case 7:
		return []string{g.str(), g.str()}
	case 8:
		if depth > 2 {
			return 1.5
		}
		m := map[string]any{}
		for range g.r.IntN(3) {
			m[g.str()] = g.value(depth + 1)
		}
		return m
	case 9:
		return []any(nil)
	default:
		return g.str()
	}
}

var genRaw = []string{`1`, `"x"`, `{"a":1}`, `{ "a" : [1, 2] }`, `"<tag>"`, `[true,null]`, `"café"`, `null`}

func (g treeGen) extra(known []string) map[string]json.RawMessage {
	if g.r.IntN(3) == 0 {
		return nil
	}
	keys := append([]string{"zeta", "alpha", "<k>", "Bindings", "events"}, known...)
	keys = append(keys, "ID", "Name") // differ from a field's only in case
	m := map[string]json.RawMessage{}
	for range g.r.IntN(4) {
		m[keys[g.r.IntN(len(keys))]] = json.RawMessage(genRaw[g.r.IntN(len(genRaw))])
	}
	return m
}

func (g treeGen) node(depth int) *Node {
	if g.r.IntN(30) == 0 {
		return nil
	}
	n := &Node{ID: fmt.Sprintf("n%d", g.r.IntN(1000)), Type: []string{"text", "row", "button"}[g.r.IntN(3)], Hidden: g.r.IntN(4) == 0, Locked: g.r.IntN(5) == 0, Extra: g.extra(nodeKeys)}
	if g.r.IntN(2) == 0 {
		n.Name = g.str()
	}
	if g.r.IntN(3) == 0 {
		n.Tooltip = g.str()
	}
	if g.r.IntN(6) == 0 {
		n.Instance = "card"
	}
	switch g.r.IntN(4) {
	case 0:
	case 1:
		n.Props = map[string]any{}
	default:
		n.Props = map[string]any{}
		for range 1 + g.r.IntN(4) {
			n.Props[g.str()] = g.value(0)
		}
	}
	if g.r.IntN(3) == 0 {
		n.Style = map[string]string{"gap": "8px", g.str(): g.str()}
	}
	if depth < 3 {
		switch g.r.IntN(3) {
		case 0:
		case 1:
			n.Children = []*Node{}
		default:
			for range 1 + g.r.IntN(3) {
				n.Children = append(n.Children, g.node(depth+1))
			}
		}
	}
	return n
}

func (g treeGen) project() *Project {
	p := &Project{Version: 1, Name: g.str(), Extra: g.extra(projectKeys)}
	if g.r.IntN(20) != 0 {
		p.Windows = []*Window{}
		for range 1 + g.r.IntN(3) {
			if g.r.IntN(15) == 0 {
				p.Windows = append(p.Windows, nil)
				continue
			}
			w := &Window{ID: "w" + g.str(), Name: g.str(), Title: g.str(), Width: 400 + g.r.IntN(400), Height: 300, Extra: g.extra(windowKeys)}
			if g.r.IntN(15) != 0 {
				w.Root = g.node(0)
			}
			p.Windows = append(p.Windows, w)
		}
	}
	return p
}

func TestEncodingMatchesTheMergedFields(t *testing.T) {
	g := treeGen{rand.New(rand.NewPCG(1, 96))}
	for i := range 3000 {
		p := g.project()
		got, gotErr := json.Marshal(p)
		want, wantErr := json.Marshal(toOld(p))
		if (gotErr == nil) != (wantErr == nil) || !bytes.Equal(got, want) {
			t.Fatalf("project %d:\n got %s (%v)\nwant %s (%v)", i, got, gotErr, want, wantErr)
		}
		for _, w := range p.Windows {
			if w == nil {
				continue
			}
			got, gotErr := json.Marshal(w)
			want, wantErr := json.Marshal(toOld(&Project{Windows: []*Window{w}}).Windows[0])
			if (gotErr == nil) != (wantErr == nil) || !bytes.Equal(got, want) {
				t.Fatalf("window of project %d:\n got %s (%v)\nwant %s (%v)", i, got, gotErr, want, wantErr)
			}
		}
	}
}

func TestCopyProjectMatchesRoundTrip(t *testing.T) {
	g := treeGen{rand.New(rand.NewPCG(2, 96))}
	copied := 0
	const runs = 3000
	for i := range runs {
		p := g.project()
		before, _ := json.Marshal(p)
		got, ok := CopyProject(p)
		var want Project
		data, err := json.Marshal(p)
		if err == nil {
			err = json.Unmarshal(data, &want)
		}
		if err != nil {
			if ok {
				t.Fatalf("project %d: the round trip fails (%v) but the copy says it matches", i, err)
			}
			continue
		}
		if after, _ := json.Marshal(p); !bytes.Equal(before, after) {
			t.Fatalf("project %d: copying changed the original", i)
		}
		if !ok {
			continue
		}
		copied++
		if !reflect.DeepEqual(got, &want) {
			gotJSON, _ := json.Marshal(got)
			t.Fatalf("project %d: copy differs from the round trip\n copy %s\nwant %s\n copy %#v\nwant %#v", i, gotJSON, data, got, &want)
		}
	}
	// Most projects must take the direct copy, or it saves nothing.
	if copied < runs/3 {
		t.Fatalf("only %d of %d projects were copied directly", copied, runs)
	}
}

// A copy shares nothing with what it was copied from: changing one leaves the other.
func TestCopyProjectSharesNothing(t *testing.T) {
	p := NewProject()
	p.Windows[0].Root.Children[0].Props["list"] = []any{"a", map[string]any{"b": 1.0}}
	before, _ := json.Marshal(p)
	c, ok := CopyProject(p)
	if !ok {
		t.Fatal("a new project cannot be copied directly")
	}
	c.Windows[0].Root.Children[0].Props["list"].([]any)[1].(map[string]any)["b"] = 2.0
	c.Windows[0].Root.Children[0].Props["text"] = "changed"
	c.Windows[0].Root.Children = c.Windows[0].Root.Children[1:]
	c.Windows[0].Root.Style = map[string]string{"gap": "1px"}
	c.Extra["x"] = json.RawMessage(`1`)
	if after, _ := json.Marshal(p); !bytes.Equal(before, after) {
		t.Fatal("changing the copy changed the original")
	}
}

func BenchmarkProjectEncoding(b *testing.B) {
	p := NewProject()
	root := p.Windows[0].Root
	for range 300 {
		n, _ := NewNode("text", "t")
		n.Style = map[string]string{"color": "#334155"}
		row, _ := NewNode("row", "r")
		row.Children = []*Node{n}
		root.Children = append(root.Children, row)
	}
	b.Run("one pass", func(b *testing.B) {
		for range b.N {
			if _, err := json.Marshal(p); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("merged fields", func(b *testing.B) {
		old := toOld(p)
		for range b.N {
			if _, err := json.Marshal(old); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("copy", func(b *testing.B) {
		for range b.N {
			CopyProject(p)
		}
	})
}

// A value that refers to itself is not followed for ever: the copy says it cannot be
// made, and the round trip gives the encoder's error.
func TestCopyProjectRefusesAValueThatRefersToItself(t *testing.T) {
	p := NewProject()
	loop := map[string]any{}
	loop["self"] = loop
	p.Windows[0].Root.Children[0].Props["loop"] = loop
	if _, ok := CopyProject(p); ok {
		t.Fatal("a value that refers to itself was copied")
	}
	if _, err := json.Marshal(p); err == nil {
		t.Fatal("a value that refers to itself was encoded")
	}
}

// A value that refers to itself twice, in a map and in a list, is given up on as soon
// as the copy cannot be made: each visit would otherwise make two more, and the copy
// would not come back.
func TestCopyProjectGivesUpOnAValueThatRefersToItselfTwice(t *testing.T) {
	p := NewProject()
	loop := map[string]any{}
	loop["a"], loop["b"] = loop, loop
	list := make([]any, 2)
	list[0], list[1] = list, list
	p.Windows[0].Root.Children[0].Props["loop"] = loop
	p.Windows[0].Root.Children[0].Props["list"] = list
	done := make(chan bool, 1)
	go func() {
		_, ok := CopyProject(p)
		done <- ok
	}()
	select {
	case ok := <-done:
		if ok {
			t.Fatal("a value that refers to itself was copied")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("copying a value that refers to itself twice did not finish")
	}
}
