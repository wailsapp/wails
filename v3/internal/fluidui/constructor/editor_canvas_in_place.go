package constructor

import (
	"maps"
	"math"
	"reflect"
	"strings"
	"sync"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A property edit changes a few widgets of the page. The whole page is compiled again
// (BuildWidgetsWithOptions), so that whatever else the edit reaches is in the new
// widgets too, but only the widgets that changed go into the canvas, in place
// (fluidui.UI.UpdateWidgets). Replacing the canvas copies every widget of the editor to
// validate the replacement and lays the editor out twice, and its hits are laid again.
//
// The canvas is built whole, as before, whenever the edit could reach further than the
// widgets it changed: see updateCanvasInPlace.

// rebuildWholeCanvas makes every build of the canvas replace it whole, for the tests
// and benchmarks that compare the two ways. Leave it false.
var rebuildWholeCanvas bool

// canvasBuild is what the last build of the canvas compiled and put on it.
type canvasBuild struct {
	root   *viewdoc.Node // the page compiled; an edit copies the project, so this one stays as it was
	inputs canvasInputs
	defs   []*fluidui.Widget
	// whole is why this build replaced the canvas, or empty when it updated it in place.
	whole string
}

// canvasInputs are what a build of the canvas reads besides the page's components.
type canvasInputs struct {
	path, window  string
	width, height int
	stage         stage
	preview       bool
	wiring        bool
	theme         fluidui.Theme
	skin          fluidui.Skin
	schema        any
	platform      string
	panes         map[string]string
	rows          map[string][]map[string]string
	formats       map[string]map[string]viewdoc.CellFormat
	lists         map[string][]string
	view          string
}

func (e *Editor) canvasInputs(window *viewdoc.Window, options viewdoc.RenderOptions) canvasInputs {
	in := canvasInputs{path: e.Path, window: window.ID, width: window.Width, height: window.Height, stage: e.stage, preview: e.Preview, wiring: e.wiringOn(),
		skin: options.Skin, platform: options.TargetPlatform, panes: maps.Clone(options.DesignPanes),
		rows: options.BoundRows, formats: options.BoundFormats, lists: options.BoundLists, view: options.View}
	if options.Theme != nil {
		in.theme = *options.Theme
	}
	if options.DatabaseSchema != nil {
		in.schema = *options.DatabaseSchema
	}
	return in
}

func sameCanvasInputs(a, b canvasInputs) bool {
	skinA, skinB := reflect.ValueOf(&a.skin).Elem(), reflect.ValueOf(&b.skin).Elem()
	same := sameValue(skinA, skinB, 0)
	a.skin, b.skin = nil, nil
	return same && reflect.DeepEqual(a, b)
}

// updateCanvasInPlace puts the widgets of defs that differ from the last build's into
// the canvas in place, or says why it can't. It does nothing, for the canvas to be
// built whole, unless all of these hold:
//   - the last build was of this page, with the same inputs, in design mode, with no
//     motion or scene playing on it;
//   - the page has the same components in the same places, with the same widgets in
//     the same order;
//   - nothing else names a component the edit changed (such a reference may be
//     compiled into another widget's callbacks, which can't be compared);
//   - no changed component is a tabs or pages component, whose properties choose the
//     pane the hits are laid on, and none was locked or unlocked;
//   - every widget that changed, and every widget of a changed component, is of a kind
//     that UpdateWidgets updates in place (the others are compared whole, apart from
//     their callbacks).
func (e *Editor) updateCanvasInPlace(window *viewdoc.Window, defs []*fluidui.Widget, inputs canvasInputs) (whole string) {
	last := e.canvasBuilt
	switch {
	case rebuildWholeCanvas:
		return "asked to"
	case last == nil || len(defs) == 0 || defs[0].ID != e.canvasRoot:
		return "first build of the canvas"
	case e.Preview:
		return "Preview"
	case e.motionPlay != nil || e.scenePreview != nil && e.scenePreview.started:
		return "motion playing"
	case window.Root == nil || last.root == window.Root:
		return "page changed where it is"
	case !sameCanvasInputs(last.inputs, inputs):
		return "inputs changed"
	case len(defs) != len(last.defs):
		return "widgets added or taken away"
	}
	changed, ok := changedNodes(last.root, window.Root)
	if !ok {
		return "components added, taken away or moved"
	}
	if len(changed) == 0 {
		return "no component changed"
	}
	owners := map[string]bool{}
	for _, pair := range changed {
		before, after := pair[0], pair[1]
		if before.Locked != after.Locked {
			return after.ID + " locked or unlocked"
		}
		if after.Type == "tabs" || after.Type == viewdoc.PagesType {
			return after.ID + " chooses a pane"
		}
		if namedElsewhere(window.Root, after, before.Name) {
			return after.ID + " is named elsewhere"
		}
		owners[viewdoc.WidgetID(after.ID)] = true
	}
	var update []*fluidui.Widget
	for i, now := range defs {
		was := last.defs[i]
		if now.ID != was.ID || now.Parent != was.Parent || now.Kind != was.Kind {
			return now.ID + " is another widget"
		}
		owner, _, _ := strings.Cut(now.ID, "::")
		if !owners[owner] && sameValue(reflect.ValueOf(was).Elem(), reflect.ValueOf(now).Elem(), 0) {
			continue
		}
		if !updatesInPlace(now.Kind) {
			return now.ID + " is a " + string(now.Kind)
		}
		update = append(update, now)
	}
	if err := e.UI.UpdateWidgets(update...); err != nil {
		return err.Error() // and the canvas is as it was
	}
	return ""
}

// updatesInPlace are the kinds fluidui.UI.UpdateWidgets updates, of those a page compiles to.
func updatesInPlace(kind fluidui.Kind) bool {
	switch kind {
	case fluidui.FlexKind, fluidui.ButtonKind, fluidui.CheckboxKind, fluidui.SwitchKind, fluidui.InputKind, fluidui.TextareaKind, fluidui.ToggleKind,
		fluidui.LabelKind, fluidui.TextKind, fluidui.BadgeKind, fluidui.CardKind, fluidui.SeparatorKind, fluidui.ProgressKind, fluidui.SkeletonKind,
		fluidui.AlertKind, fluidui.AvatarKind, fluidui.CustomKind, fluidui.BreadcrumbKind, fluidui.KbdKind, fluidui.SpinnerKind, fluidui.EmptyKind,
		fluidui.ItemKind, fluidui.ImageKind, fluidui.IconKind:
		return true
	}
	return false
}

// changedNodes pairs the components whose own fields differ between two trees, before
// and after, when the trees have the same components in the same places.
func changedNodes(before, after *viewdoc.Node) ([][2]*viewdoc.Node, bool) {
	var changed [][2]*viewdoc.Node
	var walk func(a, b *viewdoc.Node) bool
	walk = func(a, b *viewdoc.Node) bool {
		if a == nil || b == nil || a.ID != b.ID || a.Type != b.Type || len(a.Children) != len(b.Children) {
			return false
		}
		if !sameNodeFields(a, b) {
			changed = append(changed, [2]*viewdoc.Node{a, b})
		}
		for i := range a.Children {
			if !walk(a.Children[i], b.Children[i]) {
				return false
			}
		}
		return true
	}
	if !walk(before, after) {
		return nil, false
	}
	return changed, true
}

func sameNodeFields(a, b *viewdoc.Node) bool {
	return a.Name == b.Name && a.Tooltip == b.Tooltip && a.Hidden == b.Hidden && a.Locked == b.Locked && a.Instance == b.Instance &&
		(len(a.Props) == 0 && len(b.Props) == 0 || reflect.DeepEqual(a.Props, b.Props)) &&
		(len(a.Style) == 0 && len(b.Style) == 0 || maps.Equal(a.Style, b.Style)) &&
		(len(a.Extra) == 0 && len(b.Extra) == 0 || reflect.DeepEqual(a.Extra, b.Extra))
}

// namedElsewhere reports whether another component of the page could name n in its
// properties: a string that holds n's ID, or is one of its names, or holds one quoted,
// as a condition written as JSON text does. A label's for, a list's or table's search
// box and a condition's node name a component this way (nodeReferenceProps,
// viewdoc.PropVisibleWhen). A name in words, as a button's text may be, is not taken to
// name it.
func namedElsewhere(root, n *viewdoc.Node, oldName string) bool {
	var names []string
	for _, name := range []string{strings.TrimSpace(n.Name), strings.TrimSpace(oldName)} {
		if name != "" {
			names = append(names, name)
		}
	}
	names = append(names, n.ID)
	found := false
	var look func(value any)
	look = func(value any) {
		switch v := value.(type) {
		case string:
			text := strings.TrimSpace(v)
			for _, name := range names {
				if text == name || strings.Contains(v, `"`+name+`"`) || name == n.ID && strings.Contains(v, name) {
					found = true
				}
			}
		case []any:
			for _, item := range v {
				look(item)
			}
		case map[string]any:
			for key, item := range v {
				look(key)
				look(item)
			}
		}
	}
	root.Walk(func(other *viewdoc.Node) bool {
		if other.ID != n.ID {
			for _, value := range other.Props {
				look(value)
			}
			for _, value := range other.Extra {
				look(string(value))
			}
		}
		return !found
	})
	return found
}

// sameValue compares two compilations of a widget: everything they hold, what they
// don't export too, apart from functions, which can only be told apart by being there
// or not. A component's hooks hold the caches of the live widget they were given to,
// so they are told apart the same way. What goes deeper than sameDepth is taken to
// differ: a compiled widget holds no cycles, and a widget that differs is updated.
func sameValue(a, b reflect.Value, depth int) bool {
	if depth > sameDepth {
		return false
	}
	switch a.Kind() {
	case reflect.Func:
		return a.IsNil() == b.IsNil()
	case reflect.Pointer:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		return a.Pointer() == b.Pointer() || sameValue(a.Elem(), b.Elem(), depth+1)
	case reflect.Interface:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		x, y := a.Elem(), b.Elem()
		return x.Type() == y.Type() && sameValue(x, y, depth+1)
	case reflect.Struct:
		addressable := a.CanAddr() && b.CanAddr()
		for _, field := range structPlan(a.Type()) {
			if field.plain != nil {
				if addressable {
					if !samePlain(unsafe.Add(a.Addr().UnsafePointer(), field.offset), unsafe.Add(b.Addr().UnsafePointer(), field.offset), field.size) {
						return false
					}
					continue
				}
				for _, i := range field.plain {
					if !sameValue(a.Field(i), b.Field(i), depth+1) {
						return false
					}
				}
				continue
			}
			x, y := a.Field(field.index), b.Field(field.index)
			if field.hooks {
				if x.IsNil() != y.IsNil() {
					return false
				}
			} else if !sameValue(x, y, depth+1) {
				return false
			}
		}
		return true
	case reflect.Slice:
		if a.IsNil() != b.IsNil() || a.Len() != b.Len() {
			return false
		}
		if a.Len() > 0 && a.Pointer() == b.Pointer() {
			return true
		}
		fallthrough
	case reflect.Array:
		for i := range a.Len() {
			if !sameValue(a.Index(i), b.Index(i), depth+1) {
				return false
			}
		}
		return true
	case reflect.Map:
		if a.IsNil() != b.IsNil() || a.Len() != b.Len() {
			return false
		}
		if a.Pointer() == b.Pointer() {
			return true
		}
		iter := a.MapRange()
		for iter.Next() {
			other := b.MapIndex(iter.Key())
			if !other.IsValid() || !sameValue(iter.Value(), other, depth+1) {
				return false
			}
		}
		return true
	case reflect.String:
		return a.String() == b.String()
	case reflect.Bool:
		return a.Bool() == b.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return a.Int() == b.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return a.Uint() == b.Uint()
	case reflect.Float32, reflect.Float64:
		x, y := a.Float(), b.Float()
		return x == y || math.IsNaN(x) && math.IsNaN(y)
	case reflect.Complex64, reflect.Complex128:
		return a.Complex() == b.Complex()
	case reflect.Chan, reflect.UnsafePointer:
		return a.Pointer() == b.Pointer()
	}
	return false
}

// sameDepth is as deep as sameValue looks.
const sameDepth = 24

// planField is what sameValue compares of a struct: a field, or a run of fields that
// hold no pointers (plain), compared as the memory they take when both structs are
// addressable. hooks marks a component's hooks.
type planField struct {
	index        int
	hooks        bool
	plain        []int
	offset, size uintptr
}

var structPlans sync.Map // reflect.Type: []planField

// structPlan lists what sameValue compares of a struct type, worked out once a type.
func structPlan(t reflect.Type) []planField {
	if plan, ok := structPlans.Load(t); ok {
		return plan.([]planField)
	}
	var plan []planField
	for i := range t.NumField() {
		f := t.Field(i)
		if !holdsPointers(f.Type) && f.Type.Size() > 0 {
			if n := len(plan); n > 0 && plan[n-1].plain != nil {
				run := &plan[n-1]
				run.plain = append(run.plain, i)
				run.size = f.Offset + f.Type.Size() - run.offset
				continue
			}
			plan = append(plan, planField{plain: []int{i}, offset: f.Offset, size: f.Type.Size()})
			continue
		}
		plan = append(plan, planField{index: i, hooks: t == widgetType && f.Name == "component"})
	}
	structPlans.Store(t, plan)
	return plan
}

// holdsPointers reports whether a value of type t holds anything but numbers and flags.
func holdsPointers(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		return false
	case reflect.Array:
		return holdsPointers(t.Elem())
	case reflect.Struct:
		for i := range t.NumField() {
			if holdsPointers(t.Field(i).Type) {
				return true
			}
		}
		return false
	}
	return true
}

// samePlain compares size bytes at a and b. The padding between fields is zero in a
// widget that was made and copied whole, as compiled widgets are; one that isn't is
// taken to differ, and is updated.
func samePlain(a, b unsafe.Pointer, size uintptr) bool {
	return string(unsafe.Slice((*byte)(a), size)) == string(unsafe.Slice((*byte)(b), size))
}

var widgetType = reflect.TypeFor[fluidui.Widget]()
