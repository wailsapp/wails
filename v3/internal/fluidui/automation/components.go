package automation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"io"
	"math"
	"slices"
)

// Bounds uses logical app coordinates, independent of capture pixel density.
type Bounds struct {
	X float64 `json:"x,omitempty"`
	Y float64 `json:"y,omitempty"`
	W float64 `json:"w,omitempty"`
	H float64 `json:"h,omitempty"`
}

// WidgetSpec is the declarative part of a component. Callbacks remain in Go;
// existing components outside a replaced subtree keep their callbacks and state.
// Nested style/option objects use the corresponding fluidui Go field names.
type WidgetSpec struct {
	ID            string                     `json:"id"`
	Kind          fluidui.Kind               `json:"kind"`
	Parent        string                     `json:"parent,omitempty"`
	Bounds        Bounds                     `json:"bounds,omitempty"`
	Text          string                     `json:"text,omitempty"`
	Placeholder   string                     `json:"placeholder,omitempty"`
	Content       string                     `json:"content,omitempty"`
	Variant       fluidui.Variant            `json:"variant,omitempty"`
	Disabled      bool                       `json:"disabled,omitempty"`
	Hidden        bool                       `json:"hidden,omitempty"`
	Checked       bool                       `json:"checked,omitempty"`
	Indeterminate bool                       `json:"indeterminate,omitempty"`
	Open          bool                       `json:"open,omitempty"`
	HideClose     bool                       `json:"hide_close,omitempty"`
	Multiple      bool                       `json:"multiple,omitempty"`
	Collapsible   bool                       `json:"collapsible,omitempty"`
	Value         float64                    `json:"value,omitempty"`
	Min           float64                    `json:"min,omitempty"`
	Max           float64                    `json:"max,omitempty"`
	Step          float64                    `json:"step,omitempty"`
	Group         string                     `json:"group,omitempty"`
	Choice        string                     `json:"choice,omitempty"`
	Trigger       string                     `json:"trigger,omitempty"`
	CloseTarget   string                     `json:"close_target,omitempty"`
	PopupBounds   Bounds                     `json:"popup_bounds,omitempty"`
	Tooltip       string                     `json:"tooltip,omitempty"`
	Icon          string                     `json:"icon,omitempty"`
	Size          float64                    `json:"size,omitempty"`
	Weight        int                        `json:"weight,omitempty"`
	ContentWidth  float64                    `json:"content_width,omitempty"`
	ContentHeight float64                    `json:"content_height,omitempty"`
	Options       []fluidui.SelectOption     `json:"options,omitempty"`
	Flex          *fluidui.FlexStyle         `json:"flex,omitempty"`
	Surface       *fluidui.SurfaceStyle      `json:"surface,omitempty"`
	Glass         *fluidui.GlassOptions      `json:"glass,omitempty"`
	Transform     *fluidui.Transform         `json:"transform,omitempty"`
	Opacity       *float64                   `json:"opacity,omitempty"`
	ScrollArea    *fluidui.ScrollAreaOptions `json:"scroll_area,omitempty"`
}

func (s WidgetSpec) widget() *fluidui.Widget {
	return &fluidui.Widget{ID: s.ID, Kind: s.Kind, Parent: s.Parent, Bounds: fluidui.Rect(s.Bounds),
		Text: s.Text, Placeholder: s.Placeholder, Content: s.Content, Variant: s.Variant,
		Disabled: s.Disabled, Hidden: s.Hidden, Checked: s.Checked, Indeterminate: s.Indeterminate, Open: s.Open,
		HideClose: s.HideClose, Multiple: s.Multiple, Collapsible: s.Collapsible,
		Value: s.Value, Min: s.Min, Max: s.Max, Step: s.Step, Group: s.Group, Choice: s.Choice,
		Trigger: s.Trigger, CloseTarget: s.CloseTarget, PopupBounds: fluidui.Rect(s.PopupBounds), Tooltip: s.Tooltip, Icon: s.Icon, Size: s.Size, Weight: s.Weight,
		ContentWidth: s.ContentWidth, ContentHeight: s.ContentHeight, Options: s.Options,
		Flex: s.Flex, Surface: s.Surface, Glass: s.Glass, Transform: s.Transform,
		Opacity: s.Opacity, ScrollArea: s.ScrollArea}
}

type componentArgs struct {
	ID      string       `json:"id,omitempty"`
	Widgets []WidgetSpec `json:"widgets"`
	Inspect string       `json:"inspect,omitempty"`
}

// supportedKinds is what add_components takes. Only the inspect tool lists them.
var supportedKinds = []fluidui.Kind{
	fluidui.FlexKind, fluidui.ButtonKind, fluidui.CheckboxKind, fluidui.SwitchKind, fluidui.InputKind, fluidui.TextareaKind,
	fluidui.SliderKind, fluidui.ToggleKind, fluidui.RadioKind, fluidui.TabKind, fluidui.AccordionKind, fluidui.SelectKind,
	fluidui.DropdownKind, fluidui.ScrollAreaKind, fluidui.DialogKind, fluidui.PopoverKind, fluidui.LabelKind, fluidui.TextKind,
	fluidui.BadgeKind, fluidui.CardKind, fluidui.SeparatorKind, fluidui.ProgressKind, fluidui.SkeletonKind, fluidui.AlertKind,
	fluidui.AvatarKind, fluidui.BreadcrumbKind, fluidui.PaginationKind, fluidui.ToggleGroupKind, fluidui.KbdKind,
	fluidui.SpinnerKind, fluidui.EmptyKind, fluidui.ItemKind, fluidui.CollapsibleKind, fluidui.CollapsibleContentKind}

// How much of the tree a reply that follows a change carries.
const (
	inspectNone    = "none"
	inspectChanged = "changed"
	inspectFull    = "full"
)

// inspectData is the inspect tool's reply, read without noting what the client saw.
func inspectData(app *fluidui.UI, infos []fluidui.WidgetInfo) map[string]any {
	return map[string]any{"widgets": infos, "viewport": app.Viewport, "settled": !app.Scrolling(), "supported_kinds": supportedKinds}
}

// inspectTool answers inspect, and is what "changed" replies are measured against.
func (s *Session) inspectTool(app *fluidui.UI) map[string]any {
	infos := app.Inspect()
	s.noteSeen(infos)
	return inspectData(app, infos)
}

func (s *Session) noteSeen(infos []fluidui.WidgetInfo) {
	s.baseline = make(map[string]fluidui.WidgetInfo, len(infos))
	for _, info := range infos {
		s.baseline[info.ID] = info
	}
}

// inspectReply is what input and the component edits answer with: whether it
// worked, the viewport, the focused widget and whether scrolling has settled, and by
// mode the whole tree, or the widgets that differ from what the client last saw.
func (s *Session) inspectReply(app *fluidui.UI, mode string, settled bool) (map[string]any, error) {
	if mode == "" {
		mode = inspectNone
	}
	infos := app.Inspect()
	reply := map[string]any{"ok": true, "viewport": app.Viewport, "settled": settled}
	for _, info := range infos {
		if info.Focused {
			reply["focused"] = info.ID
			break
		}
	}
	switch mode {
	case inspectNone:
		return reply, nil
	case inspectFull:
		reply["widgets"] = infos
	case inspectChanged:
		changed := []fluidui.WidgetInfo{}
		present := make(map[string]bool, len(infos))
		for _, info := range infos {
			present[info.ID] = true
			if before, seen := s.baseline[info.ID]; !seen || before != info {
				changed = append(changed, info)
			}
		}
		reply["widgets"] = changed
		var removed []string
		for id := range s.baseline {
			if !present[id] {
				removed = append(removed, id)
			}
		}
		if len(removed) > 0 {
			slices.Sort(removed)
			reply["removed"] = removed
		}
	}
	s.noteSeen(infos)
	return reply, nil
}

func checkInspectMode(mode string) error {
	switch mode {
	case "", inspectNone, inspectChanged, inspectFull:
		return nil
	}
	return fmt.Errorf("inspect must be none, changed or full")
}

// editInspectMode is the inspect argument of add_components and replace_components.
// Their reply shows what the edit did, so it defaults to the widgets that changed.
func editInspectMode(raw json.RawMessage) string {
	var args struct {
		Inspect string `json:"inspect"`
	}
	_ = json.Unmarshal(raw, &args)
	if args.Inspect == "" {
		return inspectChanged
	}
	return args.Inspect
}

func editComponents(app *fluidui.UI, method string, raw json.RawMessage) error {
	var args componentArgs
	if err := decode(raw, &args); err != nil {
		return err
	}
	if err := checkInspectMode(args.Inspect); err != nil {
		return err
	}
	if len(args.Widgets) == 0 || len(args.Widgets) > 256 {
		return fmt.Errorf("supply 1–256 widgets")
	}
	widgets := make([]*fluidui.Widget, len(args.Widgets))
	for i, spec := range args.Widgets {
		if err := spec.validate(); err != nil {
			return fmt.Errorf("widget %d: %w", i, err)
		}
		widgets[i] = spec.widget()
	}
	if method == "replace_components" {
		return app.Replace(args.ID, widgets...)
	}
	return app.AddWidgets(widgets...)
}

func (s WidgetSpec) validate() error {
	for _, bounds := range []Bounds{s.Bounds, s.PopupBounds} {
		for _, n := range []float64{bounds.X, bounds.Y, bounds.W, bounds.H} {
			if math.IsNaN(n) || math.IsInf(n, 0) || math.Abs(n) > 1e6 {
				return fmt.Errorf("bounds must be finite and within 1,000,000")
			}
		}
		if bounds.W < 0 || bounds.H < 0 {
			return fmt.Errorf("bounds dimensions must be nonnegative")
		}
	}
	return nil
}

func decode(raw json.RawMessage, out any) error {
	if len(raw) == 0 {
		raw = json.RawMessage(`{}`)
	}
	if len(raw) > 1<<20 {
		return fmt.Errorf("arguments exceed 1 MiB")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected one JSON object")
	}
	return nil
}
