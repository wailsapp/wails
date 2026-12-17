// Package lucide contains the pinned Lucide icon catalogue. Icons are immutable,
// safe to share, and own no graphics resources. See LICENSE for attribution.
package lucide

import "iter"

// Icon identifies a canonical Lucide icon. The zero value draws nothing.
// Numeric values are release-specific; persist Name(), not the integer.
type Icon uint16

type definition struct {
	name  string
	paths []Element
}

func (i Icon) Valid() bool { return i > Invalid && int(i) < len(definitions) }
func (i Icon) Name() string {
	if !i.Valid() {
		return ""
	}
	return definitions[i].name
}

// Lookup resolves a canonical kebab-case name, e.g. "arrow-up-right".
// Deprecated upstream aliases are deliberately excluded.
func Lookup(name string) (Icon, bool) {
	lo, hi := 1, len(definitions)
	for lo < hi {
		mid := (lo + hi) / 2
		if definitions[mid].name < name {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(definitions) && definitions[lo].name == name {
		return Icon(lo), true
	}
	return Invalid, false
}

// All iterates the catalogue in canonical name order without allocating.
func All() iter.Seq[Icon] {
	return func(yield func(Icon) bool) {
		for i := 1; i < len(definitions); i++ {
			if !yield(Icon(i)) {
				return
			}
		}
	}
}

// Elements retains SVG paint order and separate elements. Subpaths belonging
// to one element must be stroked together to preserve overlap/alpha semantics.
func (i Icon) Elements() iter.Seq[Element] {
	return func(yield func(Element) bool) {
		if !i.Valid() {
			return
		}
		for _, p := range definitions[i].paths {
			if !yield(p) {
				return
			}
		}
	}
}

// Element is immutable viewBox geometry for renderer implementations.
type Element struct {
	commands []PathCommand
	fill     bool
}

func (p Element) Filled() bool { return p.fill }
func (p Element) Commands() iter.Seq[PathCommand] {
	return func(yield func(PathCommand) bool) {
		for _, c := range p.commands {
			if !yield(c) {
				return
			}
		}
	}
}

type PathOp uint8

const (
	MoveTo PathOp = iota
	LineTo
	CubicTo
	QuadTo
	ClosePath
)

// PathCommand uses absolute coordinates in the 24×24 viewBox. Arguments are
// x,y for Move/Line; control1,control2,end for Cubic; control,end for Quad.
// Arcs are converted to cubic curves during generation, never at frame time.
type PathCommand struct {
	Op   PathOp
	Args [6]float32
}

// PathBuilder receives the normalised geometry; Ebitengine's vector.Path
// implements it directly. Close preserves the SVG closed-subpath join.
type PathBuilder interface {
	MoveTo(float32, float32)
	LineTo(float32, float32)
	CubicTo(float32, float32, float32, float32, float32, float32)
	QuadTo(float32, float32, float32, float32)
	Close()
}

// Trace appends transformed commands without exposing mutable catalogue slices.
func (p Element) Trace(dst PathBuilder, scale, x, y float32) {
	for _, c := range p.commands {
		a := c.Args
		for i := 0; i < 6; i += 2 {
			a[i] = a[i]*scale + x
			a[i+1] = a[i+1]*scale + y
		}
		switch c.Op {
		case MoveTo:
			dst.MoveTo(a[0], a[1])
		case LineTo:
			dst.LineTo(a[0], a[1])
		case CubicTo:
			dst.CubicTo(a[0], a[1], a[2], a[3], a[4], a[5])
		case QuadTo:
			dst.QuadTo(a[0], a[1], a[2], a[3])
		case ClosePath:
			dst.Close()
		}
	}
}
