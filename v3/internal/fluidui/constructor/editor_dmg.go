package constructor

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/internal/dmgdesign"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"golang.org/x/image/draw"
	"gopkg.in/yaml.v3"
)

// The disk image designer is a page of the Deploy stage, reached from macOS's page: the
// window a disk image opens in, as Finder shows it, with the two icons to drag and what
// is behind them to choose. What it shows is a dmgdesign.Design, kept in the project as
// the disk image's template, so packaging reads the numbers the picture was drawn from.

const (
	pageDiskImage = "dmg"

	dmgPreview   = "target:dmg:preview"
	dmgApp       = "app"
	dmgFolder    = "applications"
	dmgSideWide  = 252. // the controls, beside the window
	dmgSideGap   = 20.
	dmgStack     = 660. // narrower than this, the controls go under the window
	dmgLeastTall = 300.
	dmgMargin    = 24. // around the window, in its stage
	dmgSnapReach = 6
	dmgUndoMost  = 100
	dmgThumbWide = 142.
	dmgThumbTall = 100.
)

// dmgState is the design being edited, and what the designer has drawn of it.
type dmgState struct {
	// e is the editor whose disk image designer this is, which its methods reach through it.
	e        *Editor
	config   string // the wails.yaml the design belongs to
	file     string // the design's place in the project, with forward slashes
	named    bool   // the manifest names it as the disk image's template
	design   dmgdesign.Design
	problem  string
	selected string
	drag     *dmgDrag
	// guideX and guideY are the lines a dragged icon has snapped to.
	guideX, guideY bool
	undo, redo     []dmgdesign.Design
	pictures       map[string]dmgPicture
	height         float64
}

// dmgDrag is an icon being moved.
type dmgDrag struct {
	icon           string
	grabX, grabY   float64 // from the icon's centre to where it was taken hold of
	before         dmgdesign.Design
	moved, pressed bool
}

// dmgPicture keeps something drawn for as long as what it was drawn from stays the same.
type dmgPicture struct {
	from   string
	bitmap *fluidui.Bitmap
	dark   bool
}

var dmgTemplateField = wakeField{[]string{"packages", "dmg"}, "template"}

// dmgDesigned is what the designer edits, and so what macOS's page leaves to it.
var dmgDesigned = []string{"dmg.background", "dmg.window_width", "dmg.window_height"}

// dmgKept is what a design's file holds for the fields that stay on macOS's page: the
// manifest cannot name a template and anything else.
var dmgKept = map[string]string{"dmg.volume_icon": "volume_icon", "dmg.file_icon": "file_icon"}

// diskImageOffered reports a project the designer can work on.
func diskImageOffered(facts targetFacts) bool {
	return facts.wake && facts.document != nil
}

// load reads the design a project has, or what its disk image looks like
// without one. An undo history is the project's, and goes when another one is opened.
func (s *dmgState) load(facts targetFacts) {
	if s.drag != nil && s.config == facts.configPath {
		return
	}
	if s.config != facts.configPath {
		*s = dmgState{e: s.e, config: facts.configPath, height: s.height}
	}
	s.problem = ""
	template, _ := placeValue(facts.document, deploytargets.Place{Block: dmgTemplateField.block, Key: dmgTemplateField.key})
	if name, _ := template.(string); name != "" {
		s.file, s.named = filepath.ToSlash(name), true
		design, err := dmgdesign.Load(filepath.Join(facts.directory, filepath.FromSlash(s.file)))
		if err != nil {
			s.problem = "Could not read " + s.file + ": " + firstLine(err.Error())
			design = dmgdesign.Default()
		}
		s.design = design
		return
	}
	s.file, s.named = dmgdesign.File, false
	s.design = undesigned(facts)
}

// undesigned is the window a project's disk image has before it is designed: what the
// project and the person's defaults say of its size, and the project's picture.
func undesigned(facts targetFacts) dmgdesign.Design {
	design := dmgdesign.Default()
	for id, target := range map[string]*int{"dmg.window_width": &design.WindowWidth, "dmg.window_height": &design.WindowHeight} {
		if field, found := deploytargets.Find(id); found {
			if number, err := strconv.Atoi(facts.layered(field).Value); err == nil {
				*target = number
			}
		}
	}
	design.App, design.Applications = dmgdesign.DefaultPositions(design.WindowWidth, design.WindowHeight)
	if field, found := deploytargets.Find("dmg.background"); found {
		if picture, set := projectValue(facts.document, field); set && picture != "" {
			if _, err := os.Stat(filepath.Join(facts.directory, filepath.FromSlash(picture))); err == nil {
				design.Look.Type, design.Look.Image = dmgdesign.Image, filepath.ToSlash(picture)
			}
		}
	}
	return design.Normalize()
}

// change makes one change to the design and saves it. A change that leaves
// everything as it was is not one, and is not something to undo.
func (s *dmgState) change(change func(*dmgdesign.Design)) {
	before := s.design
	change(&s.design)
	s.design = s.design.Normalize()
	if reflect.DeepEqual(before, s.design) {
		return
	}
	s.remember(before)
	s.save()
}

func (s *dmgState) remember(before dmgdesign.Design) {
	s.undo = append(s.undo, before)
	if len(s.undo) > dmgUndoMost {
		s.undo = slices.Delete(s.undo, 0, len(s.undo)-dmgUndoMost)
	}
	s.redo = nil
}

// step goes back a change, or forward again.
func (s *dmgState) step(from, to *[]dmgdesign.Design) {
	if len(*from) == 0 {
		return
	}
	*to = append(*to, s.design)
	s.design = (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	s.save()
}

// save writes the design to the project, and the first time makes the
// manifest name it. The file goes first: the manifest must not name what is not there.
func (s *dmgState) save() {
	e := s.e
	e.targets.dirty, e.deployDirty = true, true
	if s.config == "" {
		return
	}
	directory := configDirectory(s.config)
	if !s.named {
		kept, err := manifestDiskImage(s.config)
		if err != nil {
			e.report(err)
			return
		}
		if len(kept) > 0 && s.design.Other == nil {
			s.design.Other = map[string]json.RawMessage{}
		}
		for key, value := range kept {
			s.design.Other[key] = value
		}
	}
	if err := s.design.Save(directory, s.file); err != nil {
		e.report(err)
		return
	}
	if !s.named {
		if err := nameDiskImage(s.config, s.file); err != nil {
			e.report(err)
			return
		}
		s.named = true
	}
	e.Status = "Saved " + s.file
}

// manifestDiskImage is what a manifest says of a disk image that the designer does not
// edit, as a design's file says it: the icons, and the files to add.
func manifestDiskImage(configPath string) (map[string]json.RawMessage, error) {
	document, err := readTargetValues(configPath)
	if err != nil {
		return nil, err
	}
	kept := map[string]json.RawMessage{}
	for _, key := range dmgKept {
		if value, set := placeValue(document, deploytargets.Place{Block: dmgTemplateField.block, Key: key}); set {
			kept[key], _ = json.Marshal(fmt.Sprint(value))
		}
	}
	if value, set := placeValue(document, deploytargets.Place{Block: dmgTemplateField.block, Key: "files"}); set {
		files, _ := value.(map[string]any)
		var items []string
		for _, name := range slices.Sorted(mapKeys(files)) {
			items = append(items, name+"="+fmt.Sprint(files[name]))
		}
		kept["files"], _ = json.Marshal(strings.Join(items, ","))
	}
	return kept, nil
}

func mapKeys(values map[string]any) func(func(string) bool) {
	return func(yield func(string) bool) {
		for key := range values {
			if !yield(key) {
				return
			}
		}
	}
}

// nameDiskImage makes a design the disk image's template. Wake takes a template or
// settings of its own and not both, so what the manifest said goes: the design's file
// says it now. Nothing is written unless the whole change can be made.
func nameDiskImage(configPath, file string) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	// The template goes in first, so that the block stays where the person put it.
	lines, err = setYAMLValue(lines, dmgTemplateField, file, false)
	if err != nil {
		return err
	}
	for _, key := range []string{"background", "window_width", "window_height", "volume_icon", "file_icon", "files"} {
		lines = removeYAMLValue(lines, dmgTemplateField.block, key)
	}
	changed := strings.Join(lines, "\n")
	var parsed map[string]any
	if err := yaml.Unmarshal([]byte(changed), &parsed); err != nil {
		return fmt.Errorf("%s would not read with the design in it: %w", wakeConfigName, firstLineError(err))
	}
	packages, _ := parsed["packages"].(map[string]any)
	block, _ := packages["dmg"].(map[string]any)
	if len(block) != 1 || block["template"] != file {
		return fmt.Errorf("packages.dmg in %s is written in a way the designer cannot change, so it has to be edited there", wakeConfigName)
	}
	return replaceFile(configPath, []byte(changed))
}

// setDesignValue changes one of the values a design's file keeps for macOS's page.
func setDesignValue(directory, file, key, text string) error {
	design, err := dmgdesign.Load(filepath.Join(directory, filepath.FromSlash(file)))
	if err != nil {
		return err
	}
	if strings.TrimSpace(text) == "" {
		delete(design.Other, key)
	} else {
		if design.Other == nil {
			design.Other = map[string]json.RawMessage{}
		}
		design.Other[key], _ = json.Marshal(strings.TrimSpace(text))
	}
	return design.Save(directory, file)
}

// designValues is what a design's file keeps for macOS's page.
func designValues(directory, file string) map[string]string {
	design, err := dmgdesign.Load(filepath.Join(directory, filepath.FromSlash(file)))
	if err != nil {
		return nil
	}
	values := map[string]string{}
	for _, key := range dmgKept {
		var text string
		if json.Unmarshal(design.Other[key], &text) == nil && text != "" {
			values[key] = text
		}
	}
	return values
}

// usePicture puts a chosen picture in the project as the background.
func (s *dmgState) usePicture(source string) {
	e := s.e
	data, _, err := readPicture(source)
	if err != nil {
		e.Status = "Could not use that picture: " + err.Error()
		return
	}
	name := s.design.Look.Image
	if name == "" || !strings.EqualFold(filepath.Ext(name), ".png") || name == dmgdesign.GradientPicture {
		name = dmgdesign.Picture
	}
	path := filepath.Join(configDirectory(s.config), filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		e.report(err)
		return
	}
	if err := replaceFile(path, data); err != nil {
		e.report(err)
		return
	}
	before := s.design
	s.design.Look.Type, s.design.Look.Image = dmgdesign.Image, name
	// The same name can hold another picture, so this is saved whether or not the
	// design's own words changed.
	if !reflect.DeepEqual(before, s.design) {
		s.remember(before)
	}
	s.save()
}

// name is the app as Finder names it in the window, and the window's title.
func (s *dmgState) name() string {
	if values, err := readBuildInfo(s.config); err == nil {
		if name := cmpOr(values["productName"], values["name"]); name != "" {
			return name
		}
	}
	return "App"
}

// dmgView is where a design's window is drawn in a widget: the content under the title
// bar, and how much smaller than life it is.
type dmgView struct {
	content fluidui.Rect
	scale   float64
}

// viewDiskImage fits a window into bounds. It is drawn at its real size unless that
// does not fit.
func viewDiskImage(design dmgdesign.Design, bounds fluidui.Rect, margin float64) dmgView {
	width, height := float64(design.WindowWidth), float64(design.WindowHeight)
	scale := min(1, (bounds.W-2*margin)/width, (bounds.H-2*margin)/height)
	if scale <= 0 {
		scale = 0.01
	}
	bar := dmgdesign.TitleBar * scale
	return dmgView{scale: scale, content: fluidui.Rect{
		X: bounds.X + (bounds.W-width*scale)/2,
		Y: bounds.Y + (bounds.H-height*scale)/2 + bar,
		W: width * scale, H: height*scale - bar,
	}}
}

// at is a point of the design in the widget.
func (v dmgView) at(p dmgdesign.Point) (x, y float64) {
	return v.content.X + float64(p.X)*v.scale, v.content.Y + float64(p.Y)*v.scale
}

// iconAt is the icon under a point of the widget, with its name counted as part of it.
func (s *dmgState) iconAt(view dmgView, x, y float64) string {
	design := s.design
	half := float64(design.IconSize) / 2 * view.scale
	label := float64(design.LabelHeight()) * view.scale
	// The app is drawn over the folder, so it is the one taken hold of where they meet.
	for _, icon := range []string{dmgApp, dmgFolder} {
		cx, cy := view.at(*iconPoint(&design, icon))
		if x >= cx-half && x <= cx+half && y >= cy-half && y <= cy+half+label {
			return icon
		}
	}
	return ""
}

func iconPoint(design *dmgdesign.Design, icon string) *dmgdesign.Point {
	if icon == dmgFolder {
		return &design.Applications
	}
	return &design.App
}

func otherIcon(icon string) string {
	if icon == dmgFolder {
		return dmgApp
	}
	return dmgFolder
}

// pointer selects an icon, and drags it. The design is saved when it is let go.
func (s *dmgState) pointer(ev fluidui.PointerEvent) bool {
	e := s.e
	view := viewDiskImage(s.design, ev.Bounds, dmgMargin)
	switch ev.Phase {
	case fluidui.PointerPress:
		_ = e.UI.Focus(dmgPreview)
		s.selected = s.iconAt(view, ev.X, ev.Y)
		s.drag = nil
		if s.selected == "" {
			return true
		}
		cx, cy := view.at(*iconPoint(&s.design, s.selected))
		s.drag = &dmgDrag{icon: s.selected, grabX: ev.X - cx, grabY: ev.Y - cy, before: s.design, pressed: true}
	case fluidui.PointerMove:
		if s.drag == nil {
			return true
		}
		asked := dmgdesign.Point{
			X: int(math.Round((ev.X - s.drag.grabX - view.content.X) / view.scale)),
			Y: int(math.Round((ev.Y - s.drag.grabY - view.content.Y) / view.scale)),
		}
		placed, vertical, horizontal := asked, false, false
		if !ev.Modifiers.Alt {
			placed, vertical, horizontal = s.design.Snap(asked, *iconPoint(&s.design, otherIcon(s.drag.icon)), dmgSnapReach)
		}
		kept := s.design.Clamp(placed)
		s.guideX, s.guideY = vertical && kept.X == placed.X, horizontal && kept.Y == placed.Y
		point := iconPoint(&s.design, s.drag.icon)
		s.drag.moved = s.drag.moved || *point != kept
		*point = kept
	case fluidui.PointerRelease:
		s.dropIcon(true)
	case fluidui.PointerCancel:
		s.dropIcon(false)
	}
	return true
}

// dropIcon ends a drag, keeping where the icon got to or putting it back.
func (s *dmgState) dropIcon(keep bool) {
	drag := s.drag
	s.drag, s.guideX, s.guideY = nil, false, false
	if drag == nil || !drag.moved {
		return
	}
	if !keep {
		s.design = drag.before
		return
	}
	s.remember(drag.before)
	s.save()
}

// key moves the selected icon a pixel at a time, or ten with Shift.
func (s *dmgState) key(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	step := 1
	if modifiers.Shift {
		step = 10
	}
	dx, dy := 0, 0
	switch key {
	case fluidui.KeyLeft:
		dx = -step
	case fluidui.KeyRight:
		dx = step
	case fluidui.KeyUp:
		dy = -step
	case fluidui.KeyDown:
		dy = step
	case fluidui.KeyEscape:
		if s.selected == "" {
			return false
		}
		s.selected = ""
		return true
	default:
		return false
	}
	if s.selected == "" || s.drag != nil {
		return s.selected != ""
	}
	icon := s.selected
	s.change(func(design *dmgdesign.Design) {
		point := iconPoint(design, icon)
		*point = design.Clamp(dmgdesign.Point{X: point.X + dx, Y: point.Y + dy})
	})
	return true
}

// pageWidgets is the designer: the window, and beside it what can be set.
func (s *dmgState) pageWidgets(numbers *[]fluidui.Element) []*fluidui.Widget {
	e := s.e
	facts := e.readTargetFacts()
	if !diskImageOffered(facts) {
		return []*fluidui.Widget{deployNote("target:dmg:none", targetsForm, cmpOr(facts.problem, "A disk image is designed in a project that builds with Wake. wails3 migrate moves a Taskfile project to it."), deployMuted)}
	}
	s.load(facts)
	var defs []*fluidui.Widget
	head := deployBox("target:dmg", targetsForm, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Percent(100)})
	action := func(name, tip string, icon lucide.Icon, disabled bool, do func()) *fluidui.Widget {
		return &fluidui.Widget{ID: "target:dmg:" + name, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: icon}, Tooltip: tip, Disabled: disabled, Flex: &fluidui.FlexStyle{Width: fluidui.Px(26), Height: fluidui.Px(24), NoShrink: true}, OnEvent: clicked(do)}
	}
	defs = append(defs, head)
	defs = append(defs, sectionHead("target:dmg", head.ID, "Disk image",
		action("undo", "Undo", lucide.Undo2, len(s.undo) == 0, func() { s.step(&s.undo, &s.redo) }),
		action("redo", "Redo", lucide.Redo2, len(s.redo) == 0, func() { s.step(&s.redo, &s.undo) }),
		&fluidui.Widget{ID: "target:dmg:reset", Kind: fluidui.ButtonKind, Text: "Reset", Size: 11, Variant: fluidui.Outline, Tooltip: "Back to the window a disk image has without a design", Flex: &fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true}, OnEvent: clicked(s.reset)},
		&fluidui.Widget{ID: "target:dmg:done", Kind: fluidui.ButtonKind, Text: "Done", Size: 11, Variant: fluidui.Secondary, Tooltip: "Back to macOS", Flex: &fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true}, OnEvent: clicked(func() { e.ShowTargets("darwin") })},
	)...)
	if s.problem != "" {
		defs = append(defs, deployNote("target:dmg:problem", head.ID, s.problem, deployProblem))
	}
	room := e.targets.width - 2*targetsInset
	stacked := e.targets.width < dmgStack
	body := deployBox("target:dmg:body", head.ID, fluidui.FlexStyle{Gap: dmgSideGap, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart})
	stage := &fluidui.Widget{ID: dmgPreview, Parent: body.ID, Kind: fluidui.CustomKind, Tooltip: "Drag an icon to place it. The arrow keys move the one selected",
		Paint: s.paintStage, OnPointer: s.pointer, OnKey: s.key}
	side := deployBox("target:dmg:side", body.ID, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14, Width: fluidui.Px(dmgSideWide), NoShrink: true})
	// The window has what the panel has left under its headings, and its own height
	// when that is less.
	tall := max(dmgLeastTall, s.height-targetsInset-48)
	if stacked {
		body.Flex.Direction, body.Flex.AlignItems = fluidui.Column, fluidui.AlignStretch
		tall = min(tall, float64(s.design.WindowHeight)*min(1, (room-2*dmgMargin)/float64(s.design.WindowWidth))+2*dmgMargin)
		stage.Flex = &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(max(160, tall)), NoShrink: true}
		side.Flex.Width = fluidui.Percent(100)
	} else {
		stage.Flex = &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0), Height: fluidui.Px(tall)}
	}
	defs = append(defs, body, stage, side)
	defs = append(defs, s.controls(side.ID, numbers)...)
	return defs
}

// reset goes back to the window a disk image has without a design. What the
// file keeps besides, such as the volume's icon, is not the designer's to drop.
func (s *dmgState) reset() {
	s.change(func(design *dmgdesign.Design) {
		fresh := dmgdesign.Default()
		fresh.Other = design.Other
		fresh.Look.Image = design.Look.Image
		*design = fresh
	})
}

// controls is what can be set of the window, in the order it is drawn in:
// its size, the icons, and what is behind them.
func (s *dmgState) controls(parent string, numbers *[]fluidui.Element) []*fluidui.Widget {
	e := s.e
	design := s.design
	var defs []*fluidui.Widget
	group := func(name, title string) *fluidui.Widget {
		box := deployBox("target:dmg:"+name, parent, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Percent(100)})
		defs = append(defs, box, &fluidui.Widget{ID: box.ID + ":title", Parent: box.ID, Kind: fluidui.TextKind, Text: title, Size: 12, Weight: 600, Flex: &fluidui.FlexStyle{Height: fluidui.Px(18), NoShrink: true}})
		return box
	}
	pair := func(box *fluidui.Widget, name string) *fluidui.Widget {
		row := deployBox(box.ID+":"+name, box.ID, fluidui.FlexStyle{Gap: 10, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart})
		defs = append(defs, row)
		return row
	}
	labelled := func(row *fluidui.Widget, name, label string) *fluidui.Widget {
		box := deployBox("target:dmg:"+name+":box", row.ID, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 3, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)})
		defs = append(defs, box, &fluidui.Widget{ID: "target:dmg:" + name + ":label", Parent: box.ID, Kind: fluidui.TextKind, Text: label, Size: 11, Weight: 500, Truncate: true, Flex: &fluidui.FlexStyle{Height: fluidui.Px(18), NoShrink: true}})
		return box
	}
	number := func(row *fluidui.Widget, name, label string, value, least, most int, set func(*dmgdesign.Design, int)) {
		box := labelled(row, name, label)
		id := "target:dmg:" + name
		*numbers = append(*numbers, fluidui.NewNumberInput(fluidui.NumberInputOptions{ID: id, Parent: box.ID, Label: label, Value: fluidui.NumberValue{Number: float64(value)}, Default: float64(value),
			Min: fluidui.NumberLimit(float64(least)), Max: fluidui.NumberLimit(float64(most)), Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(deployFieldTall), NoShrink: true},
			OnCommit: func(next fluidui.NumberValue) {
				if !next.Empty {
					s.change(func(d *dmgdesign.Design) { set(d, int(next.Number)) })
				}
			}}).ID(id))
	}
	window := group("window", "Window")
	row := pair(window, "size")
	number(row, "width", "Width", design.WindowWidth, dmgdesign.MinWindow, dmgdesign.MaxWindow, func(d *dmgdesign.Design, v int) { d.WindowWidth = v })
	number(row, "height", "Height", design.WindowHeight, dmgdesign.MinWindow, dmgdesign.MaxWindow, func(d *dmgdesign.Design, v int) { d.WindowHeight = v })

	icons := group("icons", "Icons")
	row = pair(icons, "size")
	number(row, "icon-size", "Icon size", design.IconSize, dmgdesign.MinIconSize, dmgdesign.MaxIconSize, func(d *dmgdesign.Design, v int) { d.IconSize = v })
	number(row, "text-size", "Text size", design.TextSize, dmgdesign.MinTextSize, dmgdesign.MaxTextSize, func(d *dmgdesign.Design, v int) { d.TextSize = v })
	defs = append(defs, &fluidui.Widget{ID: "target:dmg:places", Parent: icons.ID, Kind: fluidui.TextKind, Size: 11, Tone: fluidui.ToneMuted, Truncate: true,
		Text: fmt.Sprintf("App %d, %d · Applications %d, %d", design.App.X, design.App.Y, design.Applications.X, design.Applications.Y), Flex: &fluidui.FlexStyle{Height: fluidui.Px(16), NoShrink: true}})

	back := group("background", "Background")
	kinds := deployBox(back.ID+":kinds", back.ID, fluidui.FlexStyle{Gap: 4, Width: fluidui.Percent(100)})
	defs = append(defs, kinds)
	for _, kind := range []struct{ value, label string }{{dmgdesign.Solid, "Colour"}, {dmgdesign.Gradient, "Gradient"}, {dmgdesign.Image, "Image"}} {
		variant := fluidui.Outline
		if design.Look.Type == kind.value {
			variant = fluidui.Secondary
		}
		defs = append(defs, &fluidui.Widget{ID: "target:dmg:kind:" + kind.value, Parent: kinds.ID, Kind: fluidui.ButtonKind, Text: kind.label, Size: 11, Variant: variant,
			Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0), Height: fluidui.Px(26)}, OnEvent: clicked(func() {
				s.change(func(d *dmgdesign.Design) { d.Look.Type = kind.value })
			})})
	}
	colour := func(row *fluidui.Widget, name, label, value string, set func(*dmgdesign.Design, string)) {
		box := labelled(row, name, label)
		initial, _ := dmgdesign.ParseColor(value)
		picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{Color: initial, Compact: true,
			// The window follows the picker as it is dragged, and is saved when it is let go.
			OnChange: func(c color.NRGBA) { set(&s.design, dmgdesign.FormatColor(c)) },
			OnCommit: func(c color.NRGBA) {
				set(&s.design, value)
				s.change(func(d *dmgdesign.Design) { set(d, dmgdesign.FormatColor(c)) })
			}})
		fields := picker.Widgets(e.UI, "target:dmg:"+name, box.ID)
		fields[0].Flex = &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 6, Width: fluidui.Percent(100), Height: fluidui.Px(32), NoShrink: true}
		defs = append(defs, fields...)
	}
	switch design.Look.Type {
	case dmgdesign.Gradient:
		row = pair(back, "colours")
		colour(row, "from", "From", design.Look.From, func(d *dmgdesign.Design, v string) { d.Look.From = v })
		colour(row, "to", "To", design.Look.To, func(d *dmgdesign.Design, v string) { d.Look.To = v })
		row = pair(back, "way")
		box := labelled(row, "direction", "Direction")
		element := fluidui.NewSelect(fluidui.SelectProps{Value: design.Look.Direction, Options: []fluidui.SelectOption{
			{Value: dmgdesign.Down, Label: "Top to bottom"}, {Value: dmgdesign.Across, Label: "Left to right"},
			{Value: dmgdesign.DownRight, Label: "Top left to bottom right"}, {Value: dmgdesign.DownLeft, Label: "Top right to bottom left"},
		}, OnChange: func(value string) { s.change(func(d *dmgdesign.Design) { d.Look.Direction = value }) }}).ID("target:dmg:direction")
		element.Widget.Parent, element.Widget.Flex = box.ID, &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(deployFieldTall), NoShrink: true}
		defs = append(defs, element.Widget)
	case dmgdesign.Image:
		row = deployBox(back.ID+":picture", back.ID, fluidui.FlexStyle{Gap: 12, Width: fluidui.Percent(100), AlignItems: fluidui.AlignCenter})
		defs = append(defs, row)
		path, label := "", "Choose…"
		if design.Look.Image != "" {
			path = filepath.Join(configDirectory(s.config), filepath.FromSlash(design.Look.Image))
			if _, err := os.Stat(path); err == nil {
				label = "Change…"
			}
		}
		defs = append(defs, e.pictureSlot("target:dmg:picture", row.ID, path, backdropPreview, backdropHigh, 4)...)
		defs = append(defs, &fluidui.Widget{ID: "target:dmg:choose", Parent: row.ID, Kind: fluidui.ButtonKind, Text: label, Variant: fluidui.Outline, Disabled: e.OnChooseImage == nil,
			Tooltip: fmt.Sprintf("A PNG, JPEG or GIF. Finder shows it at its own size from the top left: %d × %d fills this window", design.WindowWidth, design.ContentHeight()),
			Flex:    &fluidui.FlexStyle{Width: fluidui.Px(92), Height: fluidui.Px(iconChooseTall), NoShrink: true}, OnEvent: clicked(func() {
				if e.OnChooseImage != nil {
					e.OnChooseImage(s.usePicture)
				}
			})})
		if note := s.pictureNote(path); note != "" {
			defs = append(defs, deployNote("target:dmg:picture-note", back.ID, note, deployMuted))
		}
	default:
		row = pair(back, "colours")
		colour(row, "color", "Colour", design.Look.Color, func(d *dmgdesign.Design, v string) { d.Look.Color = v })
	}
	if s.namesHardToRead() {
		defs = append(defs, deployNote("target:dmg:names", parent, "Finder writes the names in black in Light mode, which is hard to read on a background this dark.", deployMuted))
	}
	return append(defs, deployNote("target:dmg:saved", parent, "Saved to "+s.file+" as you change it. Package builds the disk image from it.", deployMuted))
}

// pictureNote says what Finder will do with a picture that is not the
// window's size, which is to show it as it is.
func (s *dmgState) pictureNote(path string) string {
	if path == "" {
		return "No picture yet. Until there is one the window is white."
	}
	file, err := os.Open(path)
	if err != nil {
		return "No picture yet. Until there is one the window is white."
	}
	defer file.Close()
	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return ""
	}
	design := s.design
	if config.Width == design.WindowWidth && (config.Height == design.ContentHeight() || config.Height == design.WindowHeight) {
		return ""
	}
	return fmt.Sprintf("The picture is %d × %d, and the window shows %d × %d of it.", config.Width, config.Height, design.WindowWidth, design.ContentHeight())
}

// widgets is the disk image on macOS's page: what it looks like, and the way
// into the designer.
func (s *dmgState) widgets(parent string, facts targetFacts) []*fluidui.Widget {
	e := s.e
	s.load(facts)
	design := s.design
	row := deployBox("deploy:dmg", parent, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 14, Width: fluidui.Percent(100)})
	open := func() { e.ShowTargets(pageDiskImage) }
	pointer := fluidui.CursorPointer
	thumb := &fluidui.Widget{ID: "target:dmg:thumb", Parent: row.ID, Kind: fluidui.CustomKind, Tooltip: "Design disk image", CursorOverride: &pointer,
		Flex: &fluidui.FlexStyle{Width: fluidui.Px(dmgThumbWide), Height: fluidui.Px(dmgThumbTall), NoShrink: true},
		Paint: func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Fill(b, 6, r.Theme.Muted)
			s.paint(r, viewDiskImage(s.design, b, 8), false)
		},
		OnPointer: func(ev fluidui.PointerEvent) bool {
			if ev.Phase == fluidui.PointerRelease && ev.Bounds.Contains(ev.X, ev.Y) {
				open()
			}
			return true
		}}
	column := deployBox("deploy:dmg:text", row.ID, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Grow: 1, MinWidth: fluidui.Px(0)})
	kind := map[string]string{dmgdesign.Solid: "colour", dmgdesign.Gradient: "gradient", dmgdesign.Image: "image"}[design.Look.Type]
	return []*fluidui.Widget{row, thumb, column,
		{ID: "target:dmg:summary", Parent: column.ID, Kind: fluidui.TextKind, Text: "Window, icons and background", Size: 11, Weight: 500, Truncate: true, Flex: &fluidui.FlexStyle{Height: fluidui.Px(16), NoShrink: true}},
		{ID: "target:dmg:facts", Parent: column.ID, Kind: fluidui.TextKind, Text: fmt.Sprintf("%d × %d, %s background", design.WindowWidth, design.WindowHeight, kind), Size: 11, Tone: fluidui.ToneMuted, Truncate: true, Flex: &fluidui.FlexStyle{Height: fluidui.Px(16), NoShrink: true}},
		{ID: "target:dmg:open", Parent: column.ID, Kind: fluidui.ButtonKind, Text: "Design disk image…", Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.PencilRuler},
			Flex: &fluidui.FlexStyle{Height: fluidui.Px(iconChooseTall), NoShrink: true, AlignSelf: fluidui.AlignStart}, OnEvent: clicked(open)},
	}
}

// paintStage is the designer's window, on the surface it stands on.
func (s *dmgState) paintStage(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, 8, r.Theme.Muted)
	r.Border(b, 8, 1, r.Theme.Border)
	r.Clip(b, 8, func() { s.paint(r, viewDiskImage(s.design, b, dmgMargin), true) })
}

// paint draws the window as Finder shows it. live adds what belongs to
// editing it: the selection, and the lines an icon has snapped to.
func (s *dmgState) paint(r *fluidui.Renderer, view dmgView, live bool) {
	design, scale, content := s.design, view.scale, view.content
	frame := fluidui.WindowFrame{Platform: fluidui.FrameMacOS, Title: s.name(), Dark: r.Theme.Dark}
	around := frame.Around(content, scale)
	r.Shadow(around, 10*scale, 28*scale, color.NRGBA{0, 0, 0, 70})
	r.WindowFrame(content, scale, frame)
	dark := false
	// The content has the window's corners at its foot, and none under the title bar.
	corner := 10 * scale
	r.Clip(fluidui.Rect{X: content.X, Y: content.Y - corner, W: content.W, H: content.H + corner}, corner, func() {
		r.Clip(content, 0, func() {
			dark = s.paintBackground(r, content)
			if live && s.guideX && s.drag != nil {
				x, _ := view.at(*iconPoint(&design, s.drag.icon))
				r.Stroke([][2]float64{{x, content.Y}, {x, content.Y + content.H}}, 1, r.Theme.Primary)
			}
			if live && s.guideY && s.drag != nil {
				_, y := view.at(*iconPoint(&design, s.drag.icon))
				r.Stroke([][2]float64{{content.X, y}, {content.X + content.W, y}}, 1, r.Theme.Primary)
			}
			// Finder writes the names in its own text colour, which is black in Light
			// mode whatever is behind them: seen in a Finder window, not assumed.
			ink := color.NRGBA{28, 28, 30, 255}
			_ = dark
			size := float64(design.IconSize) * scale
			text := float64(design.TextSize) * scale
			for _, icon := range []string{dmgFolder, dmgApp} {
				cx, cy := view.at(*iconPoint(&design, icon))
				box := fluidui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}
				name := "Applications"
				if icon == dmgApp {
					name = frame.Title
					s.paintAppIcon(r, box)
				} else {
					paintFolder(r, box)
				}
				wide := size + 60*scale
				label := fluidui.Rect{X: cx - wide/2, Y: box.Y + size + 4*scale, W: wide, H: text * 1.5}
				if live && s.selected == icon {
					r.Fill(fluidui.Rect{X: box.X - 4, Y: box.Y - 4, W: size + 8, H: size + 8}, 8, color.NRGBA{127, 127, 127, 60})
					r.Border(fluidui.Rect{X: box.X - 4, Y: box.Y - 4, W: size + 8, H: size + 8}, 8, 1.5, r.Theme.Primary)
					if icon == dmgApp {
						s.paintAppIcon(r, box)
					} else {
						paintFolder(r, box)
					}
				}
				r.Text(label, name, text, 400, ink, true)
			}
		})
	})
}

// paintBackground fills the content, and reports a background dark enough
// that Finder's names are hard to read on it.
func (s *dmgState) paintBackground(r *fluidui.Renderer, content fluidui.Rect) bool {
	design := s.design
	switch design.Look.Type {
	case dmgdesign.Gradient:
		from := fmt.Sprintf("gradient %s %s %s %d %d", design.Look.From, design.Look.To, design.Look.Direction, design.WindowWidth, design.WindowHeight)
		picture := s.picture("background", from, func() image.Image {
			whole := design.GradientImage()
			return whole.SubImage(image.Rect(0, 0, design.WindowWidth, design.ContentHeight()))
		})
		if picture.bitmap != nil {
			_ = r.DrawBitmap(content, picture.bitmap, fluidui.ImageFill, 0)
			return picture.dark
		}
	case dmgdesign.Image:
		path := filepath.Join(configDirectory(s.config), filepath.FromSlash(design.Look.Image))
		if info, err := os.Stat(path); err == nil && design.Look.Image != "" {
			from := fmt.Sprintf("image %s %d %d %d %d", path, info.ModTime().UnixNano(), info.Size(), design.WindowWidth, design.WindowHeight)
			picture := s.picture("background", from, func() image.Image {
				file, err := os.Open(path)
				if err != nil {
					return nil
				}
				defer file.Close()
				source, _, err := image.Decode(file)
				if err != nil {
					return nil
				}
				// Finder shows a picture at its own size from the top left, and
				// white where it stops short.
				shown := image.NewRGBA(image.Rect(0, 0, design.WindowWidth, design.ContentHeight()))
				draw.Draw(shown, shown.Bounds(), image.White, image.Point{}, draw.Src)
				draw.Draw(shown, shown.Bounds(), source, source.Bounds().Min, draw.Over)
				return shown
			})
			if picture.bitmap != nil {
				_ = r.DrawBitmap(content, picture.bitmap, fluidui.ImageFill, 0)
				return picture.dark
			}
		}
		r.Fill(content, 0, color.NRGBA{255, 255, 255, 255})
		return false
	}
	fill, _ := dmgdesign.ParseColor(design.Look.Color)
	r.Fill(content, 0, fill)
	return darkColour(fill)
}

// darkColour reports a colour that white text reads on better than black.
// namesHardToRead is a background dark enough to lose Finder's black names:
// a colour, a gradient by the middle of its two, or a picture once it has been drawn.
func (s *dmgState) namesHardToRead() bool {
	look := s.design.Look
	switch look.Type {
	case dmgdesign.Gradient:
		from, errFrom := dmgdesign.ParseColor(look.From)
		to, errTo := dmgdesign.ParseColor(look.To)
		return errFrom == nil && errTo == nil && darkColour(color.NRGBA{uint8((int(from.R) + int(to.R)) / 2), uint8((int(from.G) + int(to.G)) / 2), uint8((int(from.B) + int(to.B)) / 2), 255})
	case dmgdesign.Image:
		return s.pictures["background"].dark
	}
	solid, err := dmgdesign.ParseColor(look.Color)
	return err == nil && darkColour(solid)
}

func darkColour(c color.NRGBA) bool {
	return (int(c.R)*299+int(c.G)*587+int(c.B)*114)/1000 < 128
}

// picture keeps a drawn picture until what it was drawn from changes.
func (s *dmgState) picture(name, from string, make func() image.Image) dmgPicture {
	if kept, ok := s.pictures[name]; ok && kept.from == from {
		return kept
	}
	if s.pictures == nil {
		s.pictures = map[string]dmgPicture{}
	}
	picture := dmgPicture{from: from}
	if source := make(); source != nil {
		bounds := source.Bounds()
		// Whether the names are black or white goes by the picture as a whole.
		var red, green, blue, count int
		for y := bounds.Min.Y; y < bounds.Max.Y; y += 8 {
			for x := bounds.Min.X; x < bounds.Max.X; x += 8 {
				r, g, b, _ := source.At(x, y).RGBA()
				red, green, blue, count = red+int(r>>8), green+int(g>>8), blue+int(b>>8), count+1
			}
		}
		if count > 0 {
			picture.dark = darkColour(color.NRGBA{uint8(red / count), uint8(green / count), uint8(blue / count), 255})
		}
		picture.bitmap, _ = fluidui.NewBitmap(source)
	}
	s.pictures[name] = picture
	return picture
}

// paintAppIcon draws the project's own icon, which is the app's on every platform, or
// holds its place when the project has none yet.
func (s *dmgState) paintAppIcon(r *fluidui.Renderer, box fluidui.Rect) {
	path, _ := iconFile(configDirectory(s.config))
	if info, err := os.Stat(path); err == nil {
		from := fmt.Sprintf("%s %d %d", path, info.ModTime().UnixNano(), info.Size())
		picture := s.picture("icon", from, func() image.Image {
			file, err := os.Open(path)
			if err != nil {
				return nil
			}
			defer file.Close()
			source, _, err := image.Decode(file)
			if err != nil {
				return nil
			}
			// Twice the largest icon the designer shows, for a Retina screen.
			scaled := image.NewRGBA(image.Rect(0, 0, 2*dmgdesign.MaxIconSize, 2*dmgdesign.MaxIconSize))
			draw.CatmullRom.Scale(scaled, scaled.Bounds(), source, source.Bounds(), draw.Over, nil)
			return scaled
		})
		if picture.bitmap != nil {
			_ = r.DrawBitmap(box, picture.bitmap, fluidui.ImageContain, 0)
			return
		}
	}
	inset := box.W * 0.08
	tile := fluidui.Rect{X: box.X + inset, Y: box.Y + inset, W: box.W - 2*inset, H: box.H - 2*inset}
	r.FillVerticalGradient(tile, tile.W*0.22, color.NRGBA{250, 250, 252, 255}, color.NRGBA{214, 216, 224, 255})
	r.Border(tile, tile.W*0.22, 1, color.NRGBA{0, 0, 0, 40})
	_ = r.DrawIcon(fluidui.Rect{X: box.X + box.W*0.3, Y: box.Y + box.H*0.3, W: box.W * 0.4, H: box.H * 0.4}, lucide.AppWindow, fluidui.IconOptions{Color: color.NRGBA{90, 94, 110, 255}})
}

// paintFolder draws the Applications folder. It is a drawing and not the system's own
// icon, so that the designer is the same on Windows and Linux.
func paintFolder(r *fluidui.Renderer, box fluidui.Rect) {
	s := box.W
	back, top, bottom := color.NRGBA{52, 138, 222, 255}, color.NRGBA{120, 196, 255, 255}, color.NRGBA{66, 158, 240, 255}
	r.Fill(fluidui.Rect{X: box.X + 0.07*s, Y: box.Y + 0.17*s, W: 0.36 * s, H: 0.2 * s}, 0.05*s, back)
	r.Fill(fluidui.Rect{X: box.X + 0.07*s, Y: box.Y + 0.24*s, W: 0.86 * s, H: 0.6 * s}, 0.06*s, back)
	r.FillVerticalGradient(fluidui.Rect{X: box.X + 0.07*s, Y: box.Y + 0.31*s, W: 0.86 * s, H: 0.53 * s}, 0.06*s, top, bottom)
	_ = r.DrawIcon(fluidui.Rect{X: box.X + 0.36*s, Y: box.Y + 0.43*s, W: 0.28 * s, H: 0.28 * s}, lucide.LayoutGrid, fluidui.IconOptions{Color: color.NRGBA{255, 255, 255, 150}})
}
