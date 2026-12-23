package componentref

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Guides lists the pictures the guides show, such as the layout diagrams. They are
// drawn as the reference's pictures are, but have no page of their own.
func Guides() []Entry {
	return []Entry{
		{ID: "layout-rows-columns", Name: "Rows and columns", Width: 720, Example: rowsColumnsDiagram,
			Alt: "On the left a FlexRow with boxes 1, 2 and 3 side by side; on the right a FlexColumn with the same boxes one above another"},
		{ID: "layout-gap-padding", Name: "Gap and padding", Width: 720, Example: gapPaddingDiagram,
			Alt: "A row of three boxes inside a shaded container: the 24-pixel band around them is marked Padding(24) and the 12-pixel spaces between them Gap(12)"},
		{ID: "layout-sizing", Name: "Sizing", Width: 720, Example: sizingDiagram,
			Alt: "Four bars in the same container: one only as wide as its label, one 280 pixels wide, one half the container's width, and one filling it with Fluid()"},
		{ID: "layout-grow", Name: "Growing and shrinking", Width: 720, Example: growDiagram,
			Alt: "Three rows: two boxes that grow equally from a basis of zero; a box beside one that grows twice as fast and ends up wider; and a fixed 120-pixel box that does not shrink beside one that grows into the rest"},
		{ID: "layout-justify", Name: "Justify", Width: 720, Example: justifyDiagram,
			Alt: "Six rows of three boxes, placed along the row by JustifyStart, JustifyCenter, JustifyEnd, SpaceBetween, SpaceAround and SpaceEvenly"},
		{ID: "layout-align", Name: "Align", Width: 720, Example: alignDiagram,
			Alt: "Four rows of three boxes of different heights, placed across the row by AlignStretch, where they fill its height, AlignStart, AlignCenter and AlignEnd"},
		{ID: "layout-wrap", Name: "Wrapping", Width: 720, Example: wrapDiagram,
			Alt: "Seven boxes in a row with Wrap(): four fit on the first line and three carry on to a second, each line's boxes growing to fill it"},
		{ID: "layout-grid", Name: "Grid", Width: 560, Example: layoutGridExample,
			Alt: "A form drawn by the grid example: Name and Email labels in a 120-pixel column beside inputs that fill the rest, and a Save button across both columns below"},
	}
}

// fill is a box's colour: the theme's primary, faint, so the box's number reads on
// it in light and dark.
var fill = fluidui.Paint{Color: color.NRGBA{R: 0x6d, G: 0x5c, B: 0xe8, A: 0x38}}

// box is one numbered child in a diagram.
func box(label string) fluidui.Element {
	return fluidui.FlexRow(fluidui.Text(label).FontSize(14).Weight(600)).
		Center().Padding(10, 16).Radius(6).
		Background(fill).Border(1.5, fluidui.Solid(fluidui.ColorPrimary))
}

// frame is the container a diagram is about, with what it is above it.
func frame(caption string, child fluidui.Element) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(caption).FontSize(13).Muted(),
		child.Radius(8).Background(fluidui.Solid(fluidui.ColorMuted)).Border(1, fluidui.Solid(fluidui.ColorBorder)),
	).Gap(6)
}

func diagram(children ...fluidui.Element) fluidui.Element {
	return fluidui.FlexColumn(children...).Gap(18).Padding(20).Fluid()
}

func rowsColumnsDiagram() fluidui.Element {
	return fluidui.FlexRow(
		frame("FlexRow(1, 2, 3)", fluidui.FlexRow(box("1"), box("2"), box("3")).Gap(8).Padding(12)).Grow(1),
		frame("FlexColumn(1, 2, 3)", fluidui.FlexColumn(box("1"), box("2"), box("3")).Gap(8).Padding(12)).Grow(1),
	).Gap(24).Padding(20).Align(fluidui.AlignStart).Fluid()
}

func gapPaddingDiagram() fluidui.Element {
	return diagram(
		frame("FlexRow(1, 2, 3).Gap(12).Padding(24)",
			fluidui.FlexRow(box("1").Grow(1), box("2").Grow(1), box("3").Grow(1)).Gap(12).Padding(24)),
		fluidui.FlexRow(
			legend("Padding(24)", "the shaded band inside the edge"),
			legend("Gap(12)", "the space between the boxes"),
		).Gap(24),
	)
}

func legend(name, meaning string) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Text(name).FontSize(13).Weight(600),
		fluidui.Text(meaning).FontSize(13).Muted(),
	).Gap(8)
}

func sizingDiagram() fluidui.Element {
	return diagram(
		frame("content size", fluidui.FlexRow(box("As wide as its text")).Padding(8)),
		frame(".Width(fluidui.Px(280))", fluidui.FlexRow(box("280 px").Width(fluidui.Px(280))).Padding(8)),
		frame(".Width(fluidui.Percent(50))", fluidui.FlexRow(box("50%").Width(fluidui.Percent(50))).Padding(8)),
		frame(".Fluid()", fluidui.FlexRow(box("100%").Fluid()).Padding(8)),
	)
}

func growDiagram() fluidui.Element {
	return diagram(
		frame(".Grow(1).Basis(fluidui.Px(0)) on both", fluidui.FlexRow(
			box("One").Grow(1).Basis(fluidui.Px(0)),
			box("A much longer second box").Grow(1).Basis(fluidui.Px(0)),
		).Gap(12).Padding(8)),
		frame(".Grow(1) and .Grow(2)", fluidui.FlexRow(
			box("Grow(1)").Grow(1).Basis(fluidui.Px(0)),
			box("Grow(2)").Grow(2).Basis(fluidui.Px(0)),
		).Gap(12).Padding(8)),
		frame(".Width(fluidui.Px(120)).NoShrink() and .Grow(1)", fluidui.FlexRow(
			box("Fixed").Width(fluidui.Px(120)).NoShrink(),
			box("The rest").Grow(1),
		).Gap(12).Padding(8)),
	)
}

func justifyDiagram() fluidui.Element {
	row := func(name string, j fluidui.FlexJustify) fluidui.Element {
		return frame(".Justify(fluidui."+name+")",
			fluidui.FlexRow(box("1"), box("2"), box("3")).Gap(8).Padding(8).Justify(j))
	}
	return diagram(
		row("JustifyStart", fluidui.JustifyStart),
		row("JustifyCenter", fluidui.JustifyCenter),
		row("JustifyEnd", fluidui.JustifyEnd),
		row("SpaceBetween", fluidui.SpaceBetween),
		row("SpaceAround", fluidui.SpaceAround),
		row("SpaceEvenly", fluidui.SpaceEvenly),
	).Gap(12)
}

func alignDiagram() fluidui.Element {
	row := func(name string, a fluidui.FlexAlign) fluidui.Element {
		return frame(".Align(fluidui."+name+")", fluidui.FlexRow(
			box("1"), box("2").Padding(18, 16), box("3").Padding(4, 16),
		).Gap(8).Padding(8).Height(fluidui.Px(88)).Align(a))
	}
	return diagram(
		row("AlignStretch", fluidui.AlignStretch),
		row("AlignStart", fluidui.AlignStart),
		row("AlignCenter", fluidui.AlignCenter),
		row("AlignEnd", fluidui.AlignEnd),
	).Gap(12)
}

func wrapDiagram() fluidui.Element {
	var boxes []fluidui.Element
	for _, n := range []string{"1", "2", "3", "4", "5", "6", "7"} {
		boxes = append(boxes, box(n).Basis(fluidui.Px(120)).Grow(1))
	}
	return diagram(
		frame("FlexRow(...).Wrap(), each .Basis(fluidui.Px(120)).Grow(1)",
			fluidui.FlexRow(boxes...).Wrap().Gap(8).Padding(8)),
	)
}

func layoutGridExample() fluidui.Element {
	return fluidui.NewGrid(fluidui.GridStyle{
		Columns: []fluidui.GridTrack{fluidui.FixedTrack(120), fluidui.FractionTrack(1)},
	},
		fluidui.Text("Name"),
		fluidui.Input().Fluid(),
		fluidui.Text("Email"),
		fluidui.Input().Fluid(),
		fluidui.Button("Save").InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1}),
	).Gap(12).Padding(20).Fluid()
}
