package constructor

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	fillColour   = "Colour"
	fillGradient = "Gradient"
	fillImage    = "Image"
	fillInk      = "var(--w-accent)"
)

// fillTab is the part of a node's background on show: the one chosen for this node, or
// what it has.
func (e *Editor) fillTab(node *viewdoc.Node, parsed viewdoc.Background) string {
	switch {
	case viewdoc.FillsItself(node.Type):
		return fillColour
	case e.fillChoice != "" && e.fillNode == node.ID:
		return e.fillChoice
	case parsed.Image != "":
		return fillImage
	case parsed.Gradient != nil:
		return fillGradient
	}
	return fillColour
}

// fillWidgets is the Fill section, which stands for the background properties. Each edit
// reads the value, changes one part and writes the rest back as it was written.
func (e *Editor) fillWidgets(parent string, node *viewdoc.Node, width float64, y *float64) []*fluidui.Widget {
	const id = "inspector:fill"
	written := node.Style["background"]
	parsed, err := viewdoc.ParseBackground(written)
	tab := e.fillTab(node, parsed)
	defs := []*fluidui.Widget{fieldLabel(parent, id+":label", "Fill", width, y)}
	if !viewdoc.FillsItself(node.Type) {
		const gap = 4.
		each := (width - 2*gap) / 3
		for i, name := range []string{fillColour, fillGradient, fillImage} {
			nodeID := node.ID
			defs = append(defs, &fluidui.Widget{ID: id + ":tab:" + name, Parent: parent, Kind: fluidui.TabKind, Group: id + ":tabs", Choice: name, Text: name,
				Checked: name == tab, Variant: fluidui.Line, Flex: absolute(inspectorInset+float64(i)*(each+gap), *y, each, 30), OnEvent: func(ev fluidui.Event) {
					if ev.Type == fluidui.Change {
						e.fillNode, e.fillChoice = nodeID, name
						e.inspectorDirty = true
					}
				}})
		}
		*y += 38
	}
	if err != nil {
		// Something typed by hand that is not one of these: say so, and keep it to mend.
		e.addBindingError(&defs, parent, id+":problem", err.Error(), width, y)
		return append(defs, e.fillText(parent, node, written, width, y)...)
	}
	switch tab {
	case fillGradient:
		defs = append(defs, e.fillGradientWidgets(parent, node, parsed, width, y)...)
	case fillImage:
		defs = append(defs, e.fillImageWidgets(parent, node, parsed, width, y)...)
	default:
		defs = append(defs, e.colorPropertyWidgets(parent, node, viewdoc.PropertySpec{Key: "background", Label: "Colour", Type: "color"}, parsed.Color, true, y, width)...)
	}
	for i, issue := range e.Issues {
		if issue.NodeID == node.ID && issue.Property == "background" {
			e.addBindingError(&defs, parent, fmt.Sprintf("%s:issue:%d", id, i), issue.Message, width, y)
		}
	}
	return defs
}

// fillRow holds several controls on a line. It is what the Inspector stretches to the
// panel, and the controls in it share that.
func fillRow(parent, id string, gap float64, y *float64) *fluidui.Widget {
	return &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Top: fluidui.Px(*y), Height: fluidui.Px(32), Direction: fluidui.Row, Gap: gap}}
}

func fieldLabel(parent, id, text string, width float64, y *float64) *fluidui.Widget {
	w := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.TextKind, Text: text, Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)}
	*y += 21
	return w
}

func (e *Editor) fillText(parent string, node *viewdoc.Node, value string, width float64, y *float64) []*fluidui.Widget {
	nodeID := node.ID
	w := &fluidui.Widget{ID: "inspector:fill:text", Parent: parent, Kind: fluidui.InputKind, Text: value, Flex: absolute(0, *y, width, 32), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.report(e.Document.Update(nodeID, "Set Fill", func(n *viewdoc.Node) { setStyle(n, "background", fmt.Sprint(ev.Value)) }))
		}
	}}
	*y += 40
	return []*fluidui.Widget{w}
}

// setStyle writes a style property, and an empty value leaves it out.
func setStyle(n *viewdoc.Node, key, value string) {
	if value == "" {
		delete(n.Style, key)
		return
	}
	if n.Style == nil {
		n.Style = map[string]string{}
	}
	n.Style[key] = value
}

// setFill changes a part of a node's background as one undo step.
func (e *Editor) setFill(nodeID, label string, change func(*viewdoc.Background)) {
	e.report(e.Document.Update(nodeID, label, func(n *viewdoc.Node) {
		parsed, err := viewdoc.ParseBackground(n.Style["background"])
		if err != nil {
			parsed = viewdoc.Background{}
		}
		change(&parsed)
		setStyle(n, "background", parsed.String())
	}))
	e.inspectorDirty = true
}

func (e *Editor) fillGradientWidgets(parent string, node *viewdoc.Node, parsed viewdoc.Background, width float64, y *float64) []*fluidui.Widget {
	const id = "inspector:fill:gradient"
	nodeID := node.ID
	locked := e.Document.IsLocked(nodeID)
	gradient := parsed.Gradient
	if gradient == nil {
		add := &fluidui.Widget{ID: id + ":add", Parent: parent, Kind: fluidui.ButtonKind, Text: "Add a gradient", Variant: fluidui.Outline, Disabled: locked,
			Flex: absolute(0, *y, width, 32), OnEvent: clicked(func() {
				e.setFill(nodeID, "Add gradient", func(b *viewdoc.Background) {
					b.Gradient = &viewdoc.BackgroundGradient{Direction: "to right", Stops: []viewdoc.BackgroundStop{{Color: fillInk}, {Color: e.designColor(parsed.Color)}}}
				})
			})}
		*y += 40
		return []*fluidui.Widget{add}
	}
	preview := viewdoc.BackgroundPaint(parsed)
	defs := []*fluidui.Widget{{ID: id + ":preview", Parent: parent, Kind: fluidui.CustomKind, Flex: absolute(0, *y, width, 28), Paint: func(r *fluidui.Renderer, b fluidui.Rect) {
		_ = r.DrawSurface(b, fluidui.SurfaceStyle{Fill: preview, Radius: 6})
	}}}
	*y += 36
	kind := "Linear"
	if gradient.Radial {
		kind = "Radial"
	}
	defs = append(defs, fieldLabel(parent, id+":kind:label", "Kind", width, y), &fluidui.Widget{ID: id + ":kind", Parent: parent, Kind: fluidui.SelectKind, Choice: kind,
		Text: kind, Options: []fluidui.SelectOption{{Value: "Linear", Label: "Linear"}, {Value: "Radial", Label: "Radial"}}, Disabled: locked, Flex: absolute(0, *y, width, 32),
		OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				e.setFill(nodeID, "Set gradient kind", func(b *viewdoc.Background) {
					if b.Gradient != nil {
						// A direction belongs to one kind or the other.
						b.Gradient.Radial, b.Gradient.Direction = fmt.Sprint(ev.Value) == "Radial", ""
					}
				})
			}
		}})
	*y += 40
	defs = append(defs, fieldLabel(parent, id+":direction:label", "Direction", width, y), &fluidui.Widget{ID: id + ":direction", Parent: parent, Kind: fluidui.InputKind,
		Text: gradient.Direction, Placeholder: "to right, 135deg", Tooltip: "As in CSS: 135deg or to right, or circle at 25% 75% for a radial one", Disabled: locked,
		Flex: absolute(0, *y, width, 32), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				e.setFill(nodeID, "Set gradient direction", func(b *viewdoc.Background) {
					if b.Gradient != nil {
						b.Gradient.Direction = strings.TrimSpace(fmt.Sprint(ev.Value))
					}
				})
			}
		}})
	*y += 40
	defs = append(defs, fieldLabel(parent, id+":stops", "Stops", width, y))
	for i, stop := range gradient.Stops {
		defs = append(defs, e.fillStop(parent, nodeID, i, stop, len(gradient.Stops), y)...)
	}
	defs = append(defs, &fluidui.Widget{ID: id + ":add-stop", Parent: parent, Kind: fluidui.ButtonKind, Text: "Add stop", Variant: fluidui.Outline, Disabled: locked,
		Flex: absolute(0, *y, width, 32), OnEvent: clicked(func() {
			e.setFill(nodeID, "Add gradient stop", func(b *viewdoc.Background) {
				if b.Gradient != nil {
					b.Gradient.Stops = append(b.Gradient.Stops, viewdoc.BackgroundStop{Color: b.Gradient.Stops[len(b.Gradient.Stops)-1].Color})
				}
			})
		})})
	*y += 40
	return defs
}

// designColor is a colour to go with the one given, or the design's own background.
func (e *Editor) designColor(color string) string {
	if color != "" {
		return color
	}
	return "var(--w-surface)"
}

// fillStop is a row for one stop: its colour, how far along it is, and a way to remove
// it while two would be left.
func (e *Editor) fillStop(parent, nodeID string, index int, stop viewdoc.BackgroundStop, stops int, y *float64) []*fluidui.Widget {
	id := fmt.Sprintf("inspector:fill:stop:%d", index)
	const position, remove, gap = 60., 32., 6.
	row := fillRow(parent, id+":row", gap, y)
	initial, ok := viewdoc.ParseColor(stop.Color, e.designTheme())
	if !ok {
		initial = e.designTheme().Foreground
	}
	change := func(label string, apply func(*viewdoc.BackgroundStop)) {
		e.setFill(nodeID, label, func(b *viewdoc.Background) {
			if b.Gradient != nil && index < len(b.Gradient.Stops) {
				apply(&b.Gradient.Stops[index])
			}
		})
	}
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{Color: initial, Alpha: true, Compact: true, OnCommit: func(c color.NRGBA) {
		change("Set stop colour", func(s *viewdoc.BackgroundStop) { s.Color = fluidui.FormatHexColor(c, c.A != 255) })
	}})
	fields := picker.Widgets(e.UI, id, row.ID)
	fields[0].Flex = &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 6, Grow: 1, Basis: fluidui.Px(0), Height: fluidui.Px(32)}
	locked := e.Document.IsLocked(nodeID)
	fields[0].Disabled = locked
	defs := append([]*fluidui.Widget{row}, fields...)
	defs = append(defs, &fluidui.Widget{ID: id + ":position", Parent: row.ID, Kind: fluidui.InputKind, Text: stop.Position, Placeholder: "auto", Tooltip: "How far along, such as 25%",
		Disabled: locked, Flex: &fluidui.FlexStyle{Width: fluidui.Px(position), Height: fluidui.Px(32), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				change("Set stop position", func(s *viewdoc.BackgroundStop) { s.Position = strings.TrimSpace(fmt.Sprint(ev.Value)) })
			}
		}}, &fluidui.Widget{ID: id + ":remove", Parent: row.ID, Kind: fluidui.ButtonKind, Text: "×", Tooltip: "Remove this stop", Variant: fluidui.Ghost, Disabled: locked || stops <= 2,
		Flex: &fluidui.FlexStyle{Width: fluidui.Px(remove), Height: fluidui.Px(32), NoShrink: true}, OnEvent: clicked(func() {
			e.setFill(nodeID, "Remove gradient stop", func(b *viewdoc.Background) {
				if b.Gradient != nil && index < len(b.Gradient.Stops) {
					b.Gradient.Stops = slices.Delete(b.Gradient.Stops, index, index+1)
				}
			})
		})})
	*y += 40
	return defs
}

func (e *Editor) fillImageWidgets(parent string, node *viewdoc.Node, parsed viewdoc.Background, width float64, y *float64) []*fluidui.Widget {
	const id = "inspector:fill:image"
	nodeID := node.ID
	locked := e.Document.IsLocked(nodeID)
	const choose, gap = 84., 6.
	file := func(value string) {
		e.setFill(nodeID, "Set fill image", func(b *viewdoc.Background) { b.Image = strings.TrimSpace(value) })
	}
	label := fieldLabel(parent, id+":label", "File", width, y)
	row := fillRow(parent, id+":row", gap, y)
	defs := []*fluidui.Widget{label, row, {ID: id, Parent: row.ID, Kind: fluidui.InputKind, Text: parsed.Image, Placeholder: "paper.png", Tooltip: "A file in the project", Disabled: locked,
		Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), Height: fluidui.Px(32)}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				file(fmt.Sprint(ev.Value))
			}
		}}, {ID: id + ":choose", Parent: row.ID, Kind: fluidui.ButtonKind, Text: "Choose…", Variant: fluidui.Outline, Disabled: locked || e.OnChooseImage == nil,
		Flex: &fluidui.FlexStyle{Width: fluidui.Px(choose), Height: fluidui.Px(32), NoShrink: true}, OnEvent: clicked(func() {
			e.OnChooseImage(func(path string) {
				if name, err := e.projectFile(path); err != nil {
					e.Status = err.Error()
				} else {
					file(name)
				}
			})
		})}}
	*y += 40
	choice := func(key, label string, options []string) {
		value := node.Style[key]
		spec := viewdoc.PropertySpec{Key: key, Label: label, Type: "select", Options: options}
		defs = append(defs, e.propertyWidget(parent, node, spec, value, true, y, width)...)
	}
	choice("background-size", "Fit", []string{"", "cover", "contain", "auto", "100% 100%"})
	choice("background-repeat", "Repeat", []string{"", "no-repeat", "repeat", "repeat-x", "repeat-y"})
	choice("background-position", "Position", []string{"", "center", "top", "bottom", "left", "right"})
	return defs
}

// projectFile gives a chosen file's name as the design refers to it: where it is, if
// that is in the project, or a copy put beside the view.
func (e *Editor) projectFile(path string) (string, error) {
	directory := filepath.Dir(e.Path)
	if name, err := filepath.Rel(directory, path); err == nil && !strings.HasPrefix(name, "..") {
		return filepath.ToSlash(name), nil
	}
	name := filepath.Base(path)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("Not added: %w", err)
	}
	target := filepath.Join(directory, name)
	if existing, err := os.ReadFile(target); err == nil && string(existing) != string(data) {
		return "", fmt.Errorf("Not added: this project has a different %s", name)
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return "", fmt.Errorf("Not added: %w", err)
	}
	return name, nil
}

func clicked(do func()) func(fluidui.Event) {
	return func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			do()
		}
	}
}
