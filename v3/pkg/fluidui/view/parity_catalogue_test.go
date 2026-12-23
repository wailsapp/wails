//go:build !production

package view

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"encoding/json"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// goForm is what a person writes for a catalogue component with the catalogue's
// default properties. It is written out by hand, and the compiler's table is not
// consulted, so a component that drifts from its public constructor fails here.
type goForm func(id string, p map[string]any) fluidui.Element

func text(p map[string]any, key string) string {
	if p[key] == nil {
		return ""
	}
	return fmt.Sprint(p[key])
}

func number(p map[string]any, key string, fallback float64) float64 {
	if value, ok := p[key].(float64); ok {
		return value
	}
	return fallback
}

func lines(p map[string]any, key string) []string {
	var items []string
	switch value := p[key].(type) {
	case []any:
		for _, item := range value {
			items = append(items, fmt.Sprint(item))
		}
	case []string:
		items = value
	}
	return items
}

func selectOptions(items []string) []fluidui.SelectOption {
	options := make([]fluidui.SelectOption, len(items))
	for i, item := range items {
		value, label, found := strings.Cut(item, "|")
		if !found {
			label = value
		}
		options[i] = fluidui.SelectOption{Value: value, Label: label}
		if item == "-" {
			options[i] = fluidui.SelectOption{Label: label, Kind: fluidui.MenuSeparator}
		}
	}
	return options
}

// goForms covers every component that compiles to a public constructor.
var goForms = map[string]goForm{
	"column": func(id string, _ map[string]any) fluidui.Element { return fluidui.FlexColumn().ID(id) },
	"row":    func(id string, _ map[string]any) fluidui.Element { return fluidui.FlexRow().ID(id) },
	"card":   func(id string, _ map[string]any) fluidui.Element { return fluidui.Card().ID(id) },
	"sidebar": func(id string, _ map[string]any) fluidui.Element {
		return fluidui.Card().ID(id)
	},
	"link": func(id string, p map[string]any) fluidui.Element {
		return fluidui.Button(text(p, "text")).ID(id).Variant(fluidui.Link)
	},
	"badge": func(id string, p map[string]any) fluidui.Element {
		return fluidui.NewBadge(text(p, "text"), fluidui.Secondary).ID(id)
	},
	"button": func(id string, p map[string]any) fluidui.Element {
		return fluidui.Button(text(p, "label")).ID(id)
	},
	"iconbutton": func(id string, p map[string]any) fluidui.Element {
		return fluidui.NewButton("", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lookup(text(p, "icon"))}}).ID(id)
	},
	"input": func(id string, p map[string]any) fluidui.Element {
		return fluidui.Input().ID(id).Placeholder(text(p, "placeholder"))
	},
	"search": func(id string, p map[string]any) fluidui.Element {
		return fluidui.Input().ID(id).Placeholder(text(p, "placeholder"))
	},
	"textarea": func(id string, p map[string]any) fluidui.Element {
		return fluidui.Textarea().ID(id).Placeholder(text(p, "placeholder"))
	},
	"checkbox": func(id string, _ map[string]any) fluidui.Element { return fluidui.Checkbox().ID(id) },
	"switch":   func(id string, _ map[string]any) fluidui.Element { return fluidui.Switch().ID(id) },
	"slider": func(id string, p map[string]any) fluidui.Element {
		return fluidui.NewSlider(fluidui.SliderProps{Value: number(p, "value", 50), Min: number(p, "min", 0), Max: number(p, "max", 100), Step: number(p, "step", 1)}).ID(id)
	},
	"select": func(id string, p map[string]any) fluidui.Element {
		e := fluidui.Select().ID(id).Options(selectOptions(lines(p, "options"))).Placeholder(text(p, "placeholder"))
		e.Widget.Choice = text(p, "value")
		if e.Widget.Choice == "" && e.Widget.Placeholder == "" && len(e.Widget.Options) > 0 {
			e.Widget.Choice = e.Widget.Options[0].Value
		}
		return e
	},
	"avatar": func(id string, p map[string]any) fluidui.Element {
		return fluidui.NewAvatar(fluidui.AvatarProps{Fallback: initials(text(p, "name")), Fit: fluidui.ImageCover}).ID(id)
	},
	"progress": func(id string, p map[string]any) fluidui.Element {
		return fluidui.NewProgress(number(p, "value", 40) / number(p, "max", 100)).ID(id)
	},
	"spinner":      func(id string, _ map[string]any) fluidui.Element { return fluidui.NewSpinner().ID(id) },
	"divider":      func(id string, _ map[string]any) fluidui.Element { return fluidui.NewSeparator().ID(id) },
	"toolbar":      func(id string, _ map[string]any) fluidui.Element { return fluidui.FlexRow().ID(id) },
	"titlebar":     func(id string, _ map[string]any) fluidui.Element { return fluidui.FlexRow().ID(id) },
	"statusbar":    func(id string, _ map[string]any) fluidui.Element { return fluidui.FlexRow().ID(id) },
	"form":         func(id string, _ map[string]any) fluidui.Element { return fluidui.FlexColumn().ID(id) },
	"grid":         func(id string, _ map[string]any) fluidui.Element { return fluidui.FlexColumn().ID(id) },
	"spacer":       func(id string, _ map[string]any) fluidui.Element { return fluidui.FlexColumn().ID(id) },
	"aspect-ratio": func(id string, _ map[string]any) fluidui.Element { return fluidui.FlexColumn().ID(id) },
	"output": func(id string, p map[string]any) fluidui.Element {
		e := fluidui.Textarea().ID(id).Placeholder(text(p, "placeholder"))
		e.Widget.ReadOnly = true
		return e
	},
	"event-log": func(id string, p map[string]any) fluidui.Element {
		e := fluidui.Textarea().ID(id).Placeholder(text(p, "emptyText"))
		e.Widget.ReadOnly = true
		return e
	},
	"calendar": func(id string, _ map[string]any) fluidui.Element {
		return fluidui.NewCalendar(fluidui.CalendarProps{}).ID(id)
	},
	"combobox": func(id string, p map[string]any) fluidui.Element {
		return fluidui.NewCombobox(fluidui.ComboboxProps{Placeholder: text(p, "placeholder")}).ID(id)
	},
	"command": func(id string, _ map[string]any) fluidui.Element {
		return fluidui.NewCommand(fluidui.CommandProps{}).ID(id)
	},
	"input-otp": func(id string, p map[string]any) fluidui.Element {
		return fluidui.NewInputOTP(fluidui.InputOTPProps{Value: text(p, "value")}).ID(id)
	},
	"alert": func(id string, p map[string]any) fluidui.Element {
		e := fluidui.NewAlert(text(p, "title"), fluidui.AlertProps{Description: text(p, "message")}).ID(id).Tone(fluidui.ToneInfo)
		e.Widget.Icons.Leading = lucide.Info
		return e
	},
	"dropdown": func(id string, p map[string]any) fluidui.Element {
		e := fluidui.NewDropdownMenu(text(p, "label"), fluidui.DropdownMenuProps{Options: selectOptions(lines(p, "items")), Variant: fluidui.Outline}).ID(id)
		e.Widget.Icons.Leading = lookup(text(p, "icon"))
		e.Widget.Choice = e.Widget.Options[0].Value
		return e
	},
	"icon": func(id string, p map[string]any) fluidui.Element {
		return fluidui.NewIcon(lookup(text(p, "name")), fluidui.IconOptions{}).ID(id)
	},
	"toggle": func(id string, p map[string]any) fluidui.Element {
		return fluidui.NewToggle(text(p, "label"), fluidui.ToggleProps{Pressed: p["checked"] == true}).ID(id)
	},
}

func lookup(name string) lucide.Icon {
	glyph, _ := lucide.Lookup(name)
	return glyph
}

func initials(name string) string {
	var out []string
	for _, part := range strings.Fields(name) {
		out = append(out, strings.ToUpper(part[:1]))
		if len(out) == 2 {
			break
		}
	}
	return strings.Join(out, "")
}

// ownParts lists the components that are not one public constructor, with why, and
// a test fails if one of these turns out to have a form, so the list can only shrink.
var ownParts = map[string]string{
	"data-source": "draws nothing: datasource.Bind is what it does in Go",
	"go-element":  "is the Go itself", "page": "the window's root", "skeleton": "lines of its own, in its default text shape",
	"tab": "a panel of tabs", "tabs": "panels are nodes of the file", "pages": "pages are nodes of the file, as fluidui.Pages takes its pages",
	"scroll": "sizes its content by the catalogue", "accordion": "a collapsible with a title", "collapsible": "a title of its own",
	"dialog": "a panel with the file's own body", "sheet": "a panel with the file's own body", "popover": "a trigger of its own", "hover-card": "a trigger of its own",
	"context-menu": "only has a form once it has children",
	"heading":      "painted text", "text": "painted text", "label": "painted text", "code": "painted text",
	"radio-group": "parts named by position", "toggle-group": "parts named by position", "breadcrumb": "parts named by position", "pagination": "a moving window of pages",
	"date": "starts with its own text", "color-picker": "a picker object, not an Element",
	"image": "a placeholder until it has a source", "stat": "parts", "list": "parts, or a fluidui.List with a template",
	"table": "parts, rather than a DataTable", "empty-state": "holds its message",
	"window-controls": "buttons the window answers", "theme-toggle": "follows the theme", "system-info": "parts", "clock": "painted",
	"resizable": "panels from its children", "carousel": "slides from its children", "chart": "built from its text form", "menubar": "built from its text form", "app-menu": "submenus built from its text form", "navigation-menu": "built from its text form",
	"toaster": "a placeholder until a toast",
}

// shape is what must match of a control. A widget's size is not in it: the catalogue
// sets those as modifiers on top of the constructor, and the pictures hold them.
type shape struct {
	Kind                     fluidui.Kind
	Text, Content            string
	Placeholder, Choice      string
	Variant                  fluidui.Variant
	Tone                     fluidui.Tone
	Checked, Disabled        bool
	Value, Min, Max, Step    float64
	Options                  []fluidui.SelectOption
	Leading                  lucide.Icon
	Glyph                    lucide.Icon
	HasCalendar, HasCombobox bool
}

func shapeOf(w *fluidui.Widget) shape {
	return shape{Kind: w.Kind, Text: w.Text, Content: w.Content, Placeholder: w.Placeholder, Choice: w.Choice, Variant: w.Variant, Tone: w.Tone,
		Checked: w.Checked, Disabled: w.Disabled, Value: w.Value, Min: w.Min, Max: w.Max, Step: w.Step, Options: w.Options, Leading: w.Icons.Leading, Glyph: w.Glyph,
		HasCalendar: w.Calendar != nil, HasCombobox: w.Combobox != nil}
}

func viewOf(t *testing.T, family, node string, bindings *Bindings) (*View, *fluidui.UI) {
	t.Helper()
	data := `{"version": 1, "requires": ["wails.native-views/1"], "name": "T", "theme": {"family": "` + family + `", "mode": "light"},
	  "windows": [{"id": "main", "name": "Main", "title": "T", "width": 900, "height": 700,
	    "root": {"id": "root", "type": "page", "props": {"scroll": false}, "children": [` + node + `]}}]}`
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(data)}}, "a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	return view, native.UI
}

func nodeJSON(t *testing.T, node *viewdoc.Node, bindings string) string {
	t.Helper()
	props, err := json.Marshal(node.Props)
	if err != nil {
		t.Fatal(err)
	}
	extra := ""
	if bindings != "" {
		extra = `, "bindings": {` + bindings + `}`
	}
	return fmt.Sprintf(`{"id": "n", "type": %q, "props": %s%s}`, node.Type, props, extra)
}

func parityFamilies(t *testing.T, run func(t *testing.T, family string, skin fluidui.Skin)) {
	for _, family := range []string{skins.Borealis, skins.Australis} {
		found, _ := skins.Lookup(family)
		t.Run(family, func(t *testing.T) { run(t, family, found.Skin) })
	}
}

// Every component of the catalogue either has a Go form that builds the same control
// from the same values, in both skins, or says here why it does not.
func TestEveryComponentBuildsWhatGoWouldBuild(t *testing.T) {
	parityFamilies(t, func(t *testing.T, family string, skin fluidui.Skin) {
		for _, spec := range viewdoc.Components() {
			form, written := goForms[spec.Type]
			reason, excused := ownParts[spec.Type]
			switch {
			case !spec.Runtime:
				continue
			case written && excused:
				t.Errorf("%s has a Go form, so it should leave ownParts", spec.Type)
				continue
			case !written && !excused:
				t.Errorf("%s has no Go form and no reason: add it to goForms or ownParts", spec.Type)
				continue
			case !written:
				if reason == "" {
					t.Errorf("%s gives no reason", spec.Type)
				}
				continue
			}
			t.Run(spec.Type, func(t *testing.T) {
				node, err := viewdoc.NewNode(spec.Type, "n")
				if err != nil {
					t.Fatal(err)
				}
				node.Children = nil
				view, _ := viewOf(t, family, nodeJSON(t, node, ""), NewBindings())
				compiled := view.control("n")
				built := form(compiled.ID, viewdoc.NodeProps(node))
				got, want := shapeOf(compiled), shapeOf(built.Widget)
				if got.Variant == "" {
					got.Variant = fluidui.Default
				}
				if want.Variant == "" {
					want.Variant = fluidui.Default
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("view %+v\ngo   %+v", got, want)
				}
				if built.Widget.Flex == nil {
					return
				}
				if compiled.Flex.Direction != built.Widget.Flex.Direction {
					t.Errorf("direction %v and %v", compiled.Flex.Direction, built.Widget.Flex.Direction)
				}
			})
		}
	})
}

func TestOwnPartsNameTheCatalogue(t *testing.T) {
	for name := range ownParts {
		if _, ok := viewdoc.Component(name); !ok {
			t.Errorf("%s is not a component", name)
		}
	}
}

// sent is one Go change and what it should reach, for one binding target.
func sent(kind string) (any, bool) {
	switch kind {
	case viewdoc.KindString:
		return "from Go", true
	case viewdoc.KindBool:
		return true, true
	case viewdoc.KindNumber:
		return .5, true
	case viewdoc.KindList:
		return []string{"one", "two"}, true
	}
	return nil, false
}

// catalogueTerms are the targets whose value means something only the catalogue
// knows, which view.catalogueValues says too.
var catalogueTerms = map[string]bool{"tabs/value": true, "pagination/value": true, "list/value": true, "color-picker/value": true, "resizable/value": true,
	"menubar/value": true, "navigation-menu/value": true, "chart/value": true, "breadcrumb/value": true,
	"list/items": true, "select/items": true, "dropdown/items": true, "chart/items": true, "menubar/items": true, "navigation-menu/items": true,
	"combobox/items": true, "command/items": true, "context-menu/items": true,
	"progress/value": true} // a share of the file's maximum

func goTarget[T any](t *testing.T, view *fluidui.UI, id, name string, property *fluidui.Property[T]) {
	t.Helper()
	if _, err := fluidui.Bind[T](view, id, property, fluidui.Target[T]{Name: name, OneWay: true}); err != nil {
		t.Fatal(err)
	}
}

// A value set from Go reaches the same control the same way, for every target of
// every component with a Go form, in both skins. The table of targets is the one
// the editor uses, so a target added later is covered.
func TestEveryTargetShowsWhatGoWouldShow(t *testing.T) {
	parityFamilies(t, func(t *testing.T, family string, skin fluidui.Skin) {
		for _, spec := range viewdoc.Components() {
			form, written := goForms[spec.Type]
			if !written || !spec.Runtime {
				continue
			}
			for _, target := range viewdoc.BindingTargetsFor(spec.Type) {
				value, plain := sent(target.Kind)
				// How a component looks has no binding of the toolkit's own: Go sets it with
				// Variant or Background. TestAppearanceBinding covers those.
				if !plain || catalogueTerms[spec.Type+"/"+target.Name] || target.Name == "open" || target.Name == "error" || target.Name == "state" ||
					viewdoc.IsAppearanceTarget(target.Name, spec.Type) {
					continue
				}
				t.Run(spec.Type+"/"+target.Name, func(t *testing.T) {
					node, err := viewdoc.NewNode(spec.Type, "n")
					if err != nil {
						t.Fatal(err)
					}
					node.Children = nil
					props := viewdoc.NodeProps(node)
					bindings := NewBindings()
					source := func() (shown *fluidui.Widget, built *fluidui.UI) {
						spec := fmt.Sprintf(`%q: {"source": "t.value", "mode": "oneWay"}`, target.Name)
						goUI := fluidui.NewUI()
						goUI.SetSkin(skin)
						t.Cleanup(goUI.Close)
						element := form("go", props)
						if err := goUI.AddTree(element); err != nil {
							t.Fatal(err)
						}
						var change func()
						switch typed := value.(type) {
						case string:
							viewSide, goSide := fluidui.NewProperty(""), fluidui.NewProperty("")
							Bind(bindings, "t.value", viewSide)
							goTarget(t, goUI, "go", target.Name, goSide)
							change = func() { viewSide.Set(typed); goSide.Set(typed) }
						case bool:
							viewSide, goSide := fluidui.NewProperty(false), fluidui.NewProperty(false)
							Bind(bindings, "t.value", viewSide)
							goTarget(t, goUI, "go", target.Name, goSide)
							change = func() { viewSide.Set(typed); goSide.Set(typed) }
						case float64:
							viewSide, goSide := fluidui.NewProperty(0.), fluidui.NewProperty(0.)
							Bind(bindings, "t.value", viewSide)
							goTarget(t, goUI, "go", target.Name, goSide)
							change = func() { viewSide.Set(typed); goSide.Set(typed) }
						case []string:
							viewSide, goSide := fluidui.NewProperty[[]string](nil), fluidui.NewProperty[[]string](nil)
							Bind(bindings, "t.value", viewSide)
							goTarget(t, goUI, "go", target.Name, goSide)
							change = func() { viewSide.Set(typed); goSide.Set(typed) }
						}
						view, viewUI := viewOf(t, family, nodeJSON(t, node, spec), bindings)
						change()
						deadline := time.Now().Add(time.Second)
						for time.Now().Before(deadline) {
							viewUI.Flush()
							goUI.Flush()
							if view.native.Update(); !goUI.Flush() {
								break
							}
						}
						return view.control("n"), goUI
					}
					shown, goUI := source()
					built, _ := goUI.Lookup("go")
					got, want := shapeOf(shown), shapeOf(built)
					got.Variant, want.Variant = "", ""
					if !reflect.DeepEqual(got, want) {
						t.Errorf("view %+v\ngo   %+v", got, want)
					}
					if shown.Hidden != built.Hidden {
						t.Errorf("hidden %v and %v", shown.Hidden, built.Hidden)
					}
				})
			}
		}
	})
}

// Each catalogueTerms entry is honest: the view really keeps it to itself.
func TestCatalogueTermsAreTheViewsOwn(t *testing.T) {
	for key := range catalogueTerms {
		typeName, target, _ := strings.Cut(key, "/")
		if typeName == "progress" {
			continue
		}
		if !catalogueOwned(target, typeName) {
			t.Errorf("%s binds through the toolkit, so it should leave catalogueTerms", key)
		}
	}
}
