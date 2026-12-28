package uihost

// TextEditor is the focused text field, as a host whose platform edits text sees
// it. R is fluidui.Rect, which this package cannot name. Offsets are in runes of Text,
// which is what the field shows: a composition is in it, marked. Geometry is in
// the window's logical pixels.
type TextEditor[R any] struct {
	// ID names the field for as long as it is in the interface.
	ID                     uint64
	Text                   string
	Anchor, Caret          int
	MarkedStart, MarkedEnd int // equal without a composition
	// Bounds is the field, and Visible the part of it that shows.
	Bounds, Visible               R
	Rows                          []TextEditorRow
	Multiline, Password, ReadOnly bool
}

// TextEditorRow is a row of a field's text as it is laid out. A long text has only
// the rows about those that show.
type TextEditorRow struct {
	Start, End int
	// X is where a caret is before each rune from Start to End, and after the last.
	X []float64
	// Y and H are the row, and CaretY and CaretH a caret in it.
	Y, H, CaretY, CaretH float64
}
