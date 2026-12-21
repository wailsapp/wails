package fluidui

import (
	"reflect"
	"slices"
)

// Fluent compound constructors. Dialog, Sheet, AlertDialog, Popover, Tabs,
// Accordion and Field arrange their children when built, so each returns a
// shell that modifiers fill in and that becomes the real element when it is
// registered (AddTree / AddChildTree). For example
//
//	Dialog(body, footer).Title("Delete?").FooterID("footer").OnOpenChange(f)
//	Tabs().Tab("a", "Account", form).Tab("b", "Password", pw).Value("a")
//	Field(Input()).Label("Name").Required()

// built resolves a shell into its real element; other elements pass through.
func (e Element) built() Element {
	if e.build == nil || e.Widget == nil {
		return e
	}
	shell := e.Widget
	real := e.build(e)
	if real.Widget == nil {
		return real
	}
	w := real.Widget
	if shell.Flex != nil {
		w.Flex = overlayFlex(w.Flex, shell.Flex)
	}
	if shell.Parent != "" {
		w.Parent = shell.Parent
	}
	w.Hidden = w.Hidden || shell.Hidden
	if shell.Bounds != (Rect{}) {
		w.Bounds = shell.Bounds
	}
	if shell.Tooltip != "" {
		w.Tooltip, w.TooltipOptions = shell.Tooltip, shell.TooltipOptions
	}
	if shell.Motion != nil {
		w.Motion = shell.Motion
	}
	if shell.Presence != nil {
		w.Presence = shell.Presence
	}
	if shell.Opacity != nil {
		w.Opacity = shell.Opacity
	}
	if shell.Surface != nil {
		w.Surface, w.SurfaceParts = shell.Surface, shell.SurfaceParts
	}
	w.ClipContent = w.ClipContent || shell.ClipContent
	if shell.FontFamily != "" {
		w.FontFamily = shell.FontFamily
	}
	if shell.OnEvent != nil {
		w.OnEvent = shell.OnEvent
	}
	real.build, real.spec = nil, nil
	return real
}

func shell(id string, kind Kind, children []Element, build func(Element) Element) Element {
	return Element{Widget: &Widget{ID: id, Kind: kind}, Children: children, build: build}
}

// Dialog is a modal panel in the middle of the window. Its children stack under the
// title and description, and it is as tall as they are, up to the window; past that
// they scroll between the title and the footer. Height sets a height of its own. A
// last child that is a row of buttons is its footer, set apart at the bottom and
// arranged for the window's width; FooterID names another:
//
//	open := fluidui.NewProperty(false)
//	fluidui.Dialog(
//		fluidui.Input().BindValue(name).Fluid(),
//		fluidui.FlexRow(
//			fluidui.Button("Cancel").Variant(fluidui.Outline).CloseTarget("rename"),
//			fluidui.Button("Save").CloseTarget("rename").Do(save),
//		),
//	).ID("rename").Title("Rename").Description("Choose a new name.").BindOpen(open)
//
// Pressing outside it or Escape closes it, unless StayOpen is set on NewDialog's
// options. A footer that is missing, or is not a flex row, stops AddTree. Open it with
// Open, BindOpen or a Button's Trigger, and close it from a Button with CloseTarget.
func Dialog(children ...Element) Element {
	return idDialog(placeholderID(), children...)
}

// idDialog is Dialog with the ID it is given.
func idDialog(id string, children ...Element) Element {
	e := shell(id, DialogKind, children, nil)
	e.Widget.Dialog = &DialogOptions{}
	e.build = func(s Element) Element {
		w := s.Widget
		return idNewDialog(s.Widget.ID, DialogProps{Title: w.Text, Description: w.Content, Options: *w.Dialog, Open: w.Open, HideClose: w.HideClose}, s.Children...)
	}
	return e
}

func Sheet(children ...Element) Element {
	return idSheet(placeholderID(), children...)
}

// idSheet is Sheet with the ID it is given.
func idSheet(id string, children ...Element) Element {
	e := shell(id, SheetKind, children, nil)
	e.Widget.Sheet = &SheetOptions{}
	e.build = func(s Element) Element {
		w := s.Widget
		return idNewSheet(s.Widget.ID, SheetProps{Title: w.Text, Description: w.Content, Options: *w.Sheet, Open: w.Open, HideClose: w.HideClose}, s.Children...)
	}
	return e
}

// AlertDialog asks for a decision: a title, a description and buttons, in the middle
// of the window. Pressing outside it does not close it. It has no body, so its child
// is the row of buttons, which becomes its footer:
//
//	fluidui.AlertDialog(
//		fluidui.FlexRow(fluidui.Button("Keep").ID("no").Variant(fluidui.Outline).CloseTarget("confirm"),
//			fluidui.Button("Delete").Variant(fluidui.Destructive).CloseTarget("confirm").Do(remove),
//		)).ID("confirm").Title("Delete this note?").Description("This cannot be undone.").CancelID("no").BindOpen(open)
//
// Buttons with no row get one. Anything else under the title stops AddTree, as it
// would draw over the title: use a Dialog, or give it Bounds below the header. CancelID
// names the button that takes focus when it opens, so that Enter does not confirm.
func AlertDialog(children ...Element) Element {
	return idAlertDialog(placeholderID(), children...)
}

// idAlertDialog is AlertDialog with the ID it is given.
func idAlertDialog(id string, children ...Element) Element {
	e := shell(id, AlertDialogKind, children, nil)
	e.Widget.AlertDialog = &AlertDialogOptions{}
	e.build = func(s Element) Element {
		w := s.Widget
		return idNewAlertDialog(s.Widget.ID, AlertDialogProps{Title: w.Text, Description: w.Content, Options: *w.AlertDialog, Open: w.Open}, s.Children...)
	}
	return e
}

func HoverCard(children ...Element) Element {
	return idHoverCard(placeholderID(), children...)
}

// idHoverCard is HoverCard with the ID it is given.
func idHoverCard(id string, children ...Element) Element {
	e := shell(id, HoverCardKind, children, nil)
	e.Widget.HoverCard = &HoverCardOptions{}
	e.build = func(s Element) Element {
		w := s.Widget
		return idNewHoverCard(s.Widget.ID, HoverCardProps{Title: w.Text, Description: w.Content, Options: HoverCardOptions{
			AnchorID: w.HoverCard.AnchorID, Side: w.HoverCard.Side, Align: w.HoverCard.Align}}, s.Children...)
	}
	return e
}

func Popover(children ...Element) Element {
	return idPopover(placeholderID(), children...)
}

// idPopover is Popover with the ID it is given.
func idPopover(id string, children ...Element) Element {
	e := shell(id, PopoverKind, children, nil)
	e.Widget.Popover = &PopoverOptions{}
	e.build = func(s Element) Element {
		w := s.Widget
		return idNewPopover(s.Widget.ID, PopoverProps{Title: w.Text, Description: w.Content, Options: *w.Popover, Open: w.Open}, s.Children...)
	}
	return e
}

// Title, Open, HideClose and OnOpenChange apply to Dialog, Sheet, AlertDialog
// and Popover.
func (e Element) Title(s string) Element { return e.mutate(func(w *Widget) { w.Text = s }) }
func (e Element) Open(v ...bool) Element { return e.mutate(func(w *Widget) { w.Open = flag(v) }) }
func (e Element) HideClose(v ...bool) Element {
	return e.mutate(func(w *Widget) { w.HideClose = flag(v) })
}
func (e Element) OnOpenChange(fn func(bool)) Element { return e.handle(elementValue(OpenChange, fn)) }

// ContentID names the direct child of a Dialog that fills the space between its
// header and footer, a flex or scroll area, in place of the usual stack of children.
// A flex goes into a scroll area, so that it scrolls in a dialog that reaches the
// window's height.
// Manual leaves a Dialog's children and Bounds as supplied.
func (e Element) ContentID(id string) Element {
	return e.mutate(func(w *Widget) {
		if w.Dialog != nil {
			w.Dialog.ContentID = id
		}
	})
}

// FooterID names the direct child of a Dialog, Sheet or AlertDialog to place along the
// bottom, a flex row whose buttons it arranges for the window's width. A Dialog or
// AlertDialog finds a row of buttons by itself, so it is needed for a footer that is
// not the last child, and for a Sheet. An ID that is no direct child, or a child that
// is not a flex row, stops AddTree.
func (e Element) FooterID(id string) Element {
	return e.mutate(func(w *Widget) {
		switch {
		case w.Dialog != nil:
			w.Dialog.FooterID = id
		case w.Sheet != nil:
			w.Sheet.FooterID = id
		case w.AlertDialog != nil:
			w.AlertDialog.FooterID = id
		}
	})
}
func (e Element) Manual() Element {
	return e.mutate(func(w *Widget) {
		if w.Dialog != nil {
			w.Dialog.ManualPosition = true
		}
	})
}

// Edge and Extent place a Sheet; Small and CancelID refine an AlertDialog.
func (e Element) Edge(side SheetSide) Element {
	return e.mutate(func(w *Widget) {
		if w.Sheet != nil {
			w.Sheet.Side = side
		}
	})
}
func (e Element) Extent(extent float64) Element {
	return e.mutate(func(w *Widget) {
		if w.Sheet != nil {
			w.Sheet.Extent = extent
		}
	})
}
func (e Element) Small() Element {
	return e.mutate(func(w *Widget) {
		if w.AlertDialog != nil {
			w.AlertDialog.Small = true
		}
	})
}

// CancelID names the control inside an AlertDialog that takes focus when it opens, so
// a stray Enter does not confirm. Without one the dialog itself takes focus. An ID
// that is not inside it stops AddTree. It applies only to an AlertDialog.
func (e Element) CancelID(id string) Element {
	return e.mutate(func(w *Widget) {
		if w.AlertDialog != nil {
			w.AlertDialog.CancelID = id
		}
	})
}

// Anchor, PopoverSide and PopoverAlign position a Popover next to another widget.
func (e Element) Anchor(id string) Element {
	return e.mutate(func(w *Widget) {
		switch {
		case w.Popover != nil:
			w.Popover.AnchorID = id
		case w.HoverCard != nil:
			w.HoverCard.AnchorID = id
		}
	})
}
func (e Element) PopoverSide(side PopoverSide) Element {
	return e.mutate(func(w *Widget) {
		if w.Popover != nil {
			w.Popover.Side = side
		}
	})
}
func (e Element) PopoverAlign(align PopoverAlign) Element {
	return e.mutate(func(w *Widget) {
		if w.Popover != nil {
			w.Popover.Align = align
		}
	})
}

type tabsSpec struct {
	items    []TabItem
	toolbar  []Element
	onChange func(string)
}

// Tabs keeps every panel mounted. Add panels with Tab; Value selects the
// initial one (default: the first enabled tab).
func Tabs() Element {
	return idTabs(placeholderID())
}

// idTabs is Tabs with the ID it is given.
func idTabs(id string) Element {
	spec := &tabsSpec{}
	e := shell(id, TabsKind, nil, nil)
	e.spec = spec
	e.Widget.Tabs = &TabsOptions{}
	e.build = func(s Element) Element {
		w := s.Widget
		return idNewTabs(s.Widget.ID, TabsProps{Items: spec.items, Toolbar: spec.toolbar, Value: w.Text, Variant: w.Variant, OnChange: spec.onChange,
			Orientation: w.Tabs.Orientation, ActivationMode: w.Tabs.ActivationMode})
	}
	return e
}

// Tab appends a panel to a Tabs element.
func (e Element) Tab(value, text string, children ...Element) Element {
	if spec, ok := e.spec.(*tabsSpec); ok {
		spec.items = append(spec.items, TabItem{Value: value, Text: text, Children: children})
	}
	return e
}

// TabsToolbar puts buttons in a Tabs element's strip, after its tabs.
func (e Element) TabsToolbar(children ...Element) Element {
	if spec, ok := e.spec.(*tabsSpec); ok {
		spec.toolbar = append(spec.toolbar, children...)
	}
	return e
}

// TabDisabled disables the most recently added tab.
func (e Element) TabDisabled() Element {
	if spec, ok := e.spec.(*tabsSpec); ok && len(spec.items) > 0 {
		spec.items[len(spec.items)-1].Disabled = true
	}
	return e
}

func (e Element) Orientation(o TabsOrientation) Element {
	return e.mutate(func(w *Widget) {
		if w.Tabs != nil {
			w.Tabs.Orientation = o
		}
	})
}
func (e Element) ActivationMode(m TabsActivationMode) Element {
	return e.mutate(func(w *Widget) {
		if w.Tabs != nil {
			w.Tabs.ActivationMode = m
		}
	})
}

type accordionSpec struct {
	items    []AccordionItem
	values   []string
	onChange func([]string)
}

// Accordion shows one section at a time unless Multiple is set. Add sections
// with Section and start some open with Expanded.
func Accordion() Element {
	return idAccordion(placeholderID())
}

// idAccordion is Accordion with the ID it is given.
func idAccordion(id string) Element {
	spec := &accordionSpec{}
	e := shell(id, FlexKind, nil, nil)
	e.spec = spec
	e.build = func(s Element) Element {
		return idNewAccordion(s.Widget.ID, AccordionProps{Items: spec.items, Values: spec.values,
			Multiple: s.Widget.Multiple, Collapsible: s.Widget.Collapsible, OnChange: spec.onChange})
	}
	return e
}

// Section appends a section to an Accordion.
func (e Element) Section(value, title string, children ...Element) Element {
	if spec, ok := e.spec.(*accordionSpec); ok {
		spec.items = append(spec.items, AccordionItem{Value: value, Title: title, Children: children})
	}
	return e
}

// Expanded lists the sections that start open.
func (e Element) Expanded(values ...string) Element {
	if spec, ok := e.spec.(*accordionSpec); ok {
		spec.values = slices.Clone(values)
	}
	return e
}
func (e Element) Multiple(v ...bool) Element {
	return e.mutate(func(w *Widget) { w.Multiple = flag(v) })
}
func (e Element) Collapsible(v ...bool) Element {
	return e.mutate(func(w *Widget) { w.Collapsible = flag(v) })
}

// Field wraps a control with a label, description and error text.
func Field(control Element) Element {
	return idField(placeholderID(), control)
}

// idField is Field with the ID it is given.
func idField(id string, control Element) Element {
	props := &FieldProps{}
	e := shell(id, FlexKind, nil, nil)
	e.spec = props
	e.build = func(s Element) Element { return idNewField(s.Widget.ID, *props, control) }
	return e
}

// Label sets a Field's visible label. It does nothing to any other element: to
// name a control for assistive technology, use AccessibleName.
func (e Element) Label(s string) Element {
	if p, ok := e.spec.(*FieldProps); ok {
		p.Label = s
	}
	return e
}
func (e Element) Error(s string) Element {
	if p, ok := e.spec.(*FieldProps); ok {
		p.Error = s
	}
	return e
}
func (e Element) Required(v ...bool) Element {
	if p, ok := e.spec.(*FieldProps); ok {
		p.Required = flag(v)
	}
	return e
}
func (e Element) Horizontal(v ...bool) Element {
	if p, ok := e.spec.(*FieldProps); ok {
		p.Horizontal = flag(v)
	}
	return e
}

// overlayFlex applies the non-zero fields of over to base, so modifiers on a
// shell refine the built element's own layout instead of replacing it. A zero
// value (such as Direction Row) cannot be requested this way.
func overlayFlex(base, over *FlexStyle) *FlexStyle {
	merged := FlexStyle{}
	if base != nil {
		merged = *base
	}
	dst, src := reflect.ValueOf(&merged).Elem(), reflect.ValueOf(over).Elem()
	for i := 0; i < src.NumField(); i++ {
		if !src.Field(i).IsZero() {
			dst.Field(i).Set(src.Field(i))
		}
	}
	return &merged
}

func (e Element) HoverSide(side HoverCardSide) Element {
	return e.mutate(func(w *Widget) {
		if w.HoverCard != nil {
			w.HoverCard.Side = side
		}
	})
}
func (e Element) HoverAlign(align HoverCardAlign) Element {
	return e.mutate(func(w *Widget) {
		if w.HoverCard != nil {
			w.HoverCard.Align = align
		}
	})
}

// SectionDescription adds body text to the most recently added Accordion section.
func (e Element) SectionDescription(text string) Element {
	if spec, ok := e.spec.(*accordionSpec); ok && len(spec.items) > 0 {
		spec.items[len(spec.items)-1].Description = text
	}
	return e
}

// Then runs fn on the finished element: immediately for an ordinary element,
// or after the real element is built for a Dialog, Tabs and the other fluent
// compounds. Skin packages use it to restyle a fluent element once its
// options are known.
func (e Element) Then(fn func(Element) Element) Element {
	if e.build == nil {
		return fn(e)
	}
	inner := e.build
	e.build = func(s Element) Element { return fn(inner(s)) }
	return e
}
