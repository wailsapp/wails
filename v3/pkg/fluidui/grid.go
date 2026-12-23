package fluidui

import (
	"fmt"
	"slices"
)

// GridTrack describes a fixed, content-sized or fractional track. Min is a
// lower bound in logical pixels. The zero value sizes to content.
type GridTrack struct {
	Kind       GridTrackKind
	Value, Min float64
}

type GridTrackKind uint8

const (
	GridContent GridTrackKind = iota
	GridFixed
	GridFraction
)

func FixedTrack(pixels float64) GridTrack                 { return GridTrack{Kind: GridFixed, Value: pixels} }
func FractionTrack(weight float64) GridTrack              { return GridTrack{Kind: GridFraction, Value: weight} }
func ContentTrack() GridTrack                             { return GridTrack{} }
func MinTrack(minimum float64, track GridTrack) GridTrack { track.Min = minimum; return track }

// GridStyle specifies explicit tracks and the tracks made by auto placement.
// An empty Columns starts with one column. Missing rows size to their content.
// JustifyItems aligns children horizontally; Flex.AlignItems aligns vertically.
// Dense fills earlier holes; the default preserves forward reading order.
type GridStyle struct {
	Columns, Rows       []GridTrack
	AutoColumn, AutoRow GridTrack
	JustifyItems        FlexAlign
	Dense               bool
}

// GridCell uses one-based starts; zero means automatic placement. A zero span
// means one track, and -1 extends to the end of the explicit axis.
type GridCell struct {
	Column, Row, ColumnSpan, RowSpan int
	JustifySelf                      FlexAlign
}

func NewGrid(style GridStyle, children ...Element) Element {
	return idNewGrid(placeholderID(), style, children...)
}

// idNewGrid is NewGrid with the ID it is given.
func idNewGrid(id string, style GridStyle, children ...Element) Element {
	e := idNewFlex(id, FlexStyle{}, children...)
	e.Widget.Grid = cloneGrid(&style)
	return e
}

// WithGrid turns a flex container into a grid without changing its parent sizing.
func (e Element) WithGrid(style GridStyle) Element {
	if e.Widget != nil {
		e.Widget.Grid = cloneGrid(&style)
	}
	return e
}

func (e Element) InGrid(cell GridCell) Element {
	if e.Widget != nil {
		e.Widget.GridCell = cell
	}
	return e
}

func cloneGrid(style *GridStyle) *GridStyle {
	if style == nil {
		return nil
	}
	copy := *style
	copy.Columns, copy.Rows = slices.Clone(style.Columns), slices.Clone(style.Rows)
	return &copy
}

// Bounding axes also bounds sparse placement and rejects accidentally enormous
// serialised layouts before constructing occupancy or track arrays.
const maxGridTracks = 4096

func validateGrid(w *Widget) error {
	if b := w.Baseline; b != nil {
		if !finite(b.Size) || b.Size < 0 || !finite(b.LineHeight) || b.LineHeight < 0 || !finite(b.Top) || b.Weight < 0 {
			return fmt.Errorf("%s: invalid text baseline", w.ID)
		}
	}
	c := w.GridCell
	if c.Column < 0 || c.Row < 0 || c.Column > maxGridTracks || c.Row > maxGridTracks || c.ColumnSpan < -1 || c.RowSpan < -1 || c.ColumnSpan > maxGridTracks || c.RowSpan > maxGridTracks || !gridAlignment(c.JustifySelf) {
		return fmt.Errorf("%s: invalid grid cell", w.ID)
	}
	if c.Column+max(1, c.ColumnSpan)-1 > maxGridTracks || c.Row+max(1, c.RowSpan)-1 > maxGridTracks {
		return fmt.Errorf("%s: grid cell exceeds track limit", w.ID)
	}
	g := w.Grid
	if g == nil {
		return nil
	}
	if !isFlexKind(w.Kind) || len(g.Columns) > maxGridTracks || len(g.Rows) > maxGridTracks || !gridAlignment(g.JustifyItems) {
		return fmt.Errorf("%s: invalid grid container", w.ID)
	}
	for _, tracks := range [][]GridTrack{g.Columns, g.Rows, {g.AutoColumn, g.AutoRow}} {
		for _, t := range tracks {
			if t.Kind > GridFraction || !finite(t.Value) || t.Value < 0 || !finite(t.Min) || t.Min < 0 {
				return fmt.Errorf("%s: invalid grid track", w.ID)
			}
		}
	}
	return nil
}

func gridAlignment(a FlexAlign) bool { return a <= AlignCenter }
