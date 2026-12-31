package fluidui

import (
	"fmt"
	"slices"
)

// NewFlex arranges its children with the existing flex layout engine.
func NewFlex(style FlexStyle, children ...Element) Element {
	return idNewFlex(placeholderID(), style, children...)
}

// idNewFlex is NewFlex with the ID it is given.
func idNewFlex(id string, style FlexStyle, children ...Element) Element {
	return Element{Widget: &Widget{ID: id, Kind: FlexKind, Flex: &style}, Children: children}
}

// CardProps controls the card's header and content layout.
//
// With a Title, Description or Actions the card has a header: the title, the
// description in muted text below it and the actions at its end, over a hairline. Nil
// Layout then lays the content out in a column with 16px padding and an 8px gap; without
// a header, in a column with 24px padding and a 16px gap. A supplied layout is used as
// written.
type CardProps struct {
	Title, Description string
	Actions            []Element
	Layout             *FlexStyle
}

// NewCard is a container: its children participate in layout and interaction.
func NewCard(props CardProps, children ...Element) Element {
	return idNewCard(placeholderID(), props, children...)
}

// idNewCard is NewCard with the ID it is given.
func idNewCard(id string, props CardProps, children ...Element) Element {
	if props.Title != "" || props.Description != "" || len(props.Actions) > 0 {
		return newTitledCard(id, props, children...)
	}
	style := FlexStyle{Direction: Column, Padding: AllEdges(24), Gap: 16}
	if props.Layout != nil {
		style = *props.Layout
	}
	e := idNewFlex(id, style, children...)
	e.Widget.Variant = Outline
	return e
}

// newTitledCard is a card with a header: its title, the description below it and the
// actions at its end, over a hairline, then the content. Layout is the content's.
func newTitledCard(id string, props CardProps, children ...Element) Element {
	titles := idNewFlex(id+"::titles", FlexStyle{Direction: Column, Gap: 2, Grow: 1, MinWidth: Px(0)}, idNewText(id+"::title", props.Title, TextProps{Size: 16, Weight: 600, Truncate: true}))
	if props.Description != "" {
		titles = titles.WithChildren(caption(id+"::description", props.Description))
	}
	header := idNewFlex(id+"::header", FlexStyle{Padding: AllEdges(16), Gap: 8, AlignItems: AlignCenter, NoShrink: true}, append([]Element{titles}, props.Actions...)...)
	header.Widget.Paint = func(r *Renderer, b Rect) {
		r.Fill(Rect{X: b.X + 16, Y: b.Y + b.H - 1, W: max(0, b.W-32), H: 1}, 0, mixInk(r.Theme.Border, r.Theme.Background, .55))
	}
	registerPurePaint(header.Widget.Paint)
	style := FlexStyle{Direction: Column, Padding: AllEdges(16), Gap: 8, Grow: 1}
	if props.Layout != nil {
		style = *props.Layout
	}
	e := idNewFlex(id, FlexStyle{Direction: Column}, header, idNewFlex(id+"::body", style, children...))
	e.Widget.Variant = Outline
	return e
}

func NewAspectRatio(ratio float64, children ...Element) Element {
	return idNewAspectRatio(placeholderID(), ratio, children...)
}

// idNewAspectRatio is NewAspectRatio with the ID it is given.
func idNewAspectRatio(id string, ratio float64, children ...Element) Element {
	return idNewFlex(id, FlexStyle{AspectRatio: ratio}, children...)
}

type ScrollAreaProps struct {
	ContentWidth, ContentHeight float64
	Offset                      ScrollOffset
	Variant                     Variant
	OnScroll                    func(ScrollOffset)
}

// NewScrollArea starts with a 300x200 viewport; use WithBounds/WithFlex to size
// it. Content dimensions can be omitted when retained children define them.
func NewScrollArea(props ScrollAreaProps, children ...Element) Element {
	return idNewScrollArea(placeholderID(), props, children...)
}

// idNewScrollArea is NewScrollArea with the ID it is given.
func idNewScrollArea(id string, props ScrollAreaProps, children ...Element) Element {
	return Element{Widget: &Widget{ID: id, Kind: ScrollAreaKind, Bounds: Rect{W: 300, H: 200}, Variant: props.Variant,
		ContentWidth: props.ContentWidth, ContentHeight: props.ContentHeight, ScrollX: props.Offset.X, ScrollY: props.Offset.Y,
		OnEvent: elementValue(Scroll, props.OnScroll)}, Children: children}
}

type DialogProps struct {
	Title, Description string
	Options            DialogOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}

// NewDialog centres on the viewport. Its ordinary children form a vertical
// content stack with a 16px gap. ContentID selects a custom content container;
// FooterID keeps a named footer outside that stack, and without one a last child that
// is a row of buttons is the footer. ManualPosition uses children and Bounds as
// supplied.
//
// The dialog is as tall as its title, content and footer, up to the window less a
// 16px margin. Past that the content scrolls, inside a scroll area ID::scroll that
// becomes Options.ContentID, and the title and footer stay put. A Height on the
// dialog sets its height instead.
func NewDialog(props DialogProps, children ...Element) Element {
	return idNewDialog(placeholderID(), props, children...)
}

// idNewDialog is NewDialog with the ID it is given.
func idNewDialog(id string, props DialogProps, children ...Element) Element {
	if props.Options.ManualPosition {
		return Element{Widget: &Widget{ID: id, Kind: DialogKind, Text: props.Title, Content: props.Description, Open: props.Open,
			Dialog: &props.Options, HideClose: props.HideClose, OnEvent: elementValue(OpenChange, props.OnOpenChange)}, Children: children}
	}
	if props.Options.ContentID == "" && props.Options.FooterID == "" && len(children) > 0 && isButtonRow(children[len(children)-1]) {
		props.Options.FooterID = children[len(children)-1].Widget.ID
	}
	failure := checkFooter("dialog", id, props.Options.FooterID, children)
	if props.Options.ContentID == "" && len(children) > 0 {
		var content, footer []Element
		for _, child := range children {
			if child.Widget != nil && child.Widget.ID == props.Options.FooterID {
				footer = append(footer, child)
			} else {
				content = append(content, child)
			}
		}
		children = footer
		if len(content) > 0 {
			props.Options.ContentID = id + "::content"
			children = append([]Element{idFlexColumn(props.Options.ContentID, content...).Gap(16)}, footer...)
		}
	}
	children, props.Options.ContentID = scrollDialogContent(id, props.Options.ContentID, children)
	return Element{Widget: &Widget{ID: id, Kind: DialogKind, Text: props.Title, Content: props.Description, Open: props.Open,
		Dialog: &props.Options, HideClose: props.HideClose, OnEvent: elementValue(OpenChange, props.OnOpenChange)}, Children: children, err: failure}
}

// scrollDialogContent puts a dialog's flex content in a scroll area, which the
// dialog sizes to the content and which scrolls when the dialog reaches the
// window's height. The scroll area is the dialog's content now.
func scrollDialogContent(id, contentID string, children []Element) ([]Element, string) {
	for i, child := range children {
		if contentID == "" || child.Widget == nil || child.Widget.ID != contentID || child.Widget.Kind != FlexKind {
			continue
		}
		scrollID := id + "::scroll"
		children = slices.Clone(children)
		children[i] = idNewScrollArea(scrollID, ScrollAreaProps{}, child)
		return children, scrollID
	}
	return children, contentID
}

// scrollSheetContent puts a sheet's named content, when it is a flex container and
// not the scroll area the sheet lays out, in a scroll area with the sheet's side
// padding, and names that area as the content, as a sheet does with content it
// arranges itself.
func scrollSheetContent(id, contentID string, children []Element) ([]Element, string) {
	for i, child := range children {
		if contentID == "" || child.Widget == nil || child.Widget.ID != contentID || child.Widget.Kind != FlexKind {
			continue
		}
		scrollID := id + "::content"
		children = slices.Clone(children)
		children[i] = idNewScrollArea(scrollID, ScrollAreaProps{}, idFlexColumn(id+"::body", child).Padding(4, 16))
		return children, scrollID
	}
	return children, contentID
}

// isButtonRow reports whether an element is a row with only buttons in it.
// placedByHand is true when a child was given a position with Bounds, so the
// children are laid out as given rather than stacked.
func placedByHand(children []Element) bool {
	for _, child := range children {
		if child.Widget != nil && (child.Widget.Bounds.X != 0 || child.Widget.Bounds.Y != 0) {
			return true
		}
	}
	return false
}

func isButtonRow(e Element) bool {
	w := e.Widget
	if w == nil || w.Kind != FlexKind || w.Flex == nil || w.Flex.Direction != Row || len(e.Children) == 0 {
		return false
	}
	return allButtons(e.Children)
}

func allButtons(children []Element) bool {
	for _, child := range children {
		if child.Widget == nil || child.Widget.Kind != ButtonKind {
			return false
		}
	}
	return true
}

// checkFooter stops a footer that would quietly be drawn as something else.
func checkFooter(kind, id, footer string, children []Element) error {
	if footer == "" {
		return nil
	}
	for _, child := range children {
		if child.Widget == nil || child.Widget.ID != footer {
			continue
		}
		if child.Widget.Kind != FlexKind {
			return fmt.Errorf("%s %q: footer %q must be a fluidui.FlexRow, not a %s", kind, id, footer, kindName(child.Widget))
		}
		return nil
	}
	return fmt.Errorf("%s %q: FooterID %q is not one of its children", kind, id, footer)
}

// holds reports whether an element is id or has it among its descendants.
func holds(e Element, id string) bool {
	e = e.built()
	if e.Widget != nil && e.Widget.ID == id {
		return true
	}
	return slices.ContainsFunc(e.Children, func(child Element) bool { return holds(child, id) })
}

// checkAlertDialog stops what cannot be read: an alert dialog has no body, so a child
// that is not the footer and gives no position starts at the top, over the title.
func checkAlertDialog(id string, props AlertDialogProps, children []Element) error {
	options := props.Options
	failure := checkFooter("alert dialog", id, options.FooterID, children)
	if failure != nil {
		return failure
	}
	if options.CancelID != "" && !slices.ContainsFunc(children, func(child Element) bool { return holds(child, options.CancelID) }) {
		return fmt.Errorf("alert dialog %q: CancelID %q is not inside it", id, options.CancelID)
	}
	if props.Title == "" && props.Description == "" {
		return nil
	}
	for _, child := range children {
		if child.Widget == nil || child.Widget.ID == options.FooterID || child.Widget.Bounds.X != 0 || child.Widget.Bounds.Y != 0 {
			continue
		}
		return fmt.Errorf("alert dialog %q: child %q would draw over the title. An alert dialog holds only buttons: put them in one fluidui.FlexRow, which becomes its footer, and use fluidui.Dialog for anything else", id, child.Widget.ID)
	}
	return nil
}

type PopoverProps struct {
	Title, Description string
	Options            PopoverOptions
	Open               bool
	OnOpenChange       func(bool)
}

// NewPopover is a panel anchored to Options.AnchorID, opened by a button whose
// Trigger names it. With a Title or Description, its ordinary children are
// stacked under them with a 12px gap; children placed with Bounds keep their
// place, measured from the panel's corner.
func NewPopover(props PopoverProps, children ...Element) Element {
	return idNewPopover(placeholderID(), props, children...)
}

// idNewPopover is NewPopover with the ID it is given.
func idNewPopover(id string, props PopoverProps, children ...Element) Element {
	if (props.Title != "" || props.Description != "") && len(children) > 0 && !placedByHand(children) {
		top := 49. // below the title
		if props.Description != "" {
			top = 73
		}
		children = []Element{idFlexColumn(id+"::content", children...).Gap(12).WithBounds(Rect{X: 17, Y: top})}
	}
	return Element{Widget: &Widget{ID: id, Kind: PopoverKind, Text: props.Title, Content: props.Description, Open: props.Open,
		Popover: &props.Options, OnEvent: elementValue(OpenChange, props.OnOpenChange)}, Children: children}
}

type SheetProps struct {
	Title, Description string
	Options            SheetOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}

// NewSheet is a panel that slides in from an edge of the window. Its ordinary
// children are stacked under the title and description with a 16px gap, and
// scroll when they are taller than the room; a last child that is a row of
// buttons, or the child named by FooterID, is the footer at its foot. Name a
// scroll area as Options.ContentID to arrange the content yourself, or place
// children with Bounds to put them exactly.
func NewSheet(props SheetProps, children ...Element) Element {
	return idNewSheet(placeholderID(), props, children...)
}

// idNewSheet is NewSheet with the ID it is given.
func idNewSheet(id string, props SheetProps, children ...Element) Element {
	if props.Options.ContentID == "" && len(children) > 0 && !placedByHand(children) {
		if props.Options.FooterID == "" && isButtonRow(children[len(children)-1]) {
			props.Options.FooterID = children[len(children)-1].Widget.ID
		}
		var content, footer []Element
		for _, child := range children {
			if child.Widget != nil && child.Widget.ID == props.Options.FooterID {
				footer = append(footer, child)
			} else {
				content = append(content, child)
			}
		}
		if len(content) > 0 {
			props.Options.ContentID = id + "::content"
			// The panel's side padding, and room for a focus ring at the top.
			body := idFlexColumn(id+"::body", content...).Gap(16).Padding(4, 16)
			children = append([]Element{idNewScrollArea(props.Options.ContentID, ScrollAreaProps{}, body)}, footer...)
		}
	} else {
		children, props.Options.ContentID = scrollSheetContent(id, props.Options.ContentID, children)
	}
	return Element{Widget: &Widget{ID: id, Kind: SheetKind, Text: props.Title, Content: props.Description, Sheet: &props.Options,
		Open: props.Open, HideClose: props.HideClose, OnEvent: elementValue(OpenChange, props.OnOpenChange)}, Children: children,
		err: checkFooter("sheet", id, props.Options.FooterID, children)}
}

type AlertDialogProps struct {
	Title, Description string
	Options            AlertDialogOptions
	Open               bool
	OnOpenChange       func(bool)
}

// NewAlertDialog is a confirmation: a title, a description and buttons. Without a
// FooterID, a sole row is the footer, as is a last row of buttons, and buttons with no
// row get one. See AlertDialog.
func NewAlertDialog(props AlertDialogProps, children ...Element) Element {
	return idNewAlertDialog(placeholderID(), props, children...)
}

// idNewAlertDialog is NewAlertDialog with the ID it is given.
func idNewAlertDialog(id string, props AlertDialogProps, children ...Element) Element {
	if props.Options.FooterID == "" && len(children) > 0 {
		last := children[len(children)-1]
		switch {
		case allButtons(children):
			footer := idFlexRow(id+"::footer", children...).Gap(8)
			props.Options.FooterID, children = footer.Widget.ID, []Element{footer}
		case isButtonRow(last) || len(children) == 1 && last.Widget != nil && last.Widget.Kind == FlexKind && last.Widget.Flex != nil && last.Widget.Flex.Direction == Row:
			props.Options.FooterID = last.Widget.ID
		}
	}
	return Element{Widget: &Widget{ID: id, Kind: AlertDialogKind, Text: props.Title, Content: props.Description,
		AlertDialog: &props.Options, Open: props.Open, OnEvent: elementValue(OpenChange, props.OnOpenChange)}, Children: children,
		err: checkAlertDialog(id, props, children)}
}

type HoverCardProps struct {
	Title, Description string
	Options            HoverCardOptions
	OnOpenChange       func(bool)
}

func NewHoverCard(props HoverCardProps, children ...Element) Element {
	return idNewHoverCard(placeholderID(), props, children...)
}

// idNewHoverCard is NewHoverCard with the ID it is given.
func idNewHoverCard(id string, props HoverCardProps, children ...Element) Element {
	return Element{Widget: &Widget{ID: id, Kind: HoverCardKind, Text: props.Title, Content: props.Description, HoverCard: &props.Options,
		OnEvent: elementValue(OpenChange, props.OnOpenChange)}, Children: children}
}

type CarouselProps struct {
	Options  CarouselOptions
	OnChange func(CarouselState)
}

func NewCarousel(props CarouselProps, slides ...Element) Element {
	return idNewCarousel(placeholderID(), props, slides...)
}

// idNewCarousel is NewCarousel with the ID it is given.
func idNewCarousel(id string, props CarouselProps, slides ...Element) Element {
	return Element{Widget: &Widget{ID: id, Kind: CarouselKind, Carousel: &props.Options,
		OnEvent: elementValue(Change, props.OnChange)}, Children: slides}
}

type ResizableProps struct {
	Options            ResizableOptions
	OnChange, OnCommit func([]ResizablePanelSize)
}

func NewResizable(props ResizableProps, panels ...Element) Element {
	return idNewResizable(placeholderID(), props, panels...)
}

// idNewResizable is NewResizable with the ID it is given.
func idNewResizable(id string, props ResizableProps, panels ...Element) Element {
	options := *cloneElementWidget(&Widget{Resizable: &props.Options}).Resizable
	return Element{Widget: &Widget{ID: id, Kind: ResizableKind, Resizable: &options,
		OnEvent: elementEvents(elementValue(Change, props.OnChange), elementValue(Commit, props.OnCommit))}, Children: panels}
}

type CollapsibleProps struct {
	Open         bool
	OnOpenChange func(bool)
}

func NewCollapsible(props CollapsibleProps, children ...Element) Element {
	return idNewCollapsible(placeholderID(), props, children...)
}

// idNewCollapsible is NewCollapsible with the ID it is given.
func idNewCollapsible(id string, props CollapsibleProps, children ...Element) Element {
	return Element{Widget: &Widget{ID: id, Kind: CollapsibleKind, Open: props.Open, Flex: &FlexStyle{Direction: Column, Gap: 8},
		OnEvent: elementValue(OpenChange, props.OnOpenChange)}, Children: children}
}

func NewCollapsibleContent(children ...Element) Element {
	return idNewCollapsibleContent(placeholderID(), children...)
}

// idNewCollapsibleContent is NewCollapsibleContent with the ID it is given.
func idNewCollapsibleContent(id string, children ...Element) Element {
	return Element{Widget: &Widget{ID: id, Kind: CollapsibleContentKind, Flex: &FlexStyle{Direction: Column, Gap: 8}}, Children: children}
}

// NewButtonGroup joins related buttons into one control: the children share their
// borders, and only the group's outer corners are rounded. Each button stays its
// own Tab stop with its own events. Children are buttons, toggles,
// NewButtonGroupText labels and NewButtonGroupSeparator rules; a nested group
// keeps its own joins. Vertical stacks them.
func NewButtonGroup(options ButtonGroupOptions, children ...Element) Element {
	return idNewButtonGroup(placeholderID(), options, children...)
}

// idNewButtonGroup is NewButtonGroup with the ID it is given.
func idNewButtonGroup(id string, options ButtonGroupOptions, children ...Element) Element {
	return Element{Widget: &Widget{ID: id, Kind: ButtonGroupKind, ButtonGroup: &options}, Children: children}
}

// NewButtonGroupText is a label inside a button group, such as a unit or a
// caption for the buttons beside it.
func NewButtonGroupText(text string) Element {
	return idNewButtonGroupText(placeholderID(), text)
}

// idNewButtonGroupText is NewButtonGroupText with the ID it is given.
func idNewButtonGroupText(id, text string) Element {
	return Element{Widget: &Widget{ID: id, Kind: ButtonGroupTextKind, Text: text}}
}

// NewButtonGroupSeparator is a thin rule between buttons of a group, for buttons
// whose variant has no border of its own to divide them.
func NewButtonGroupSeparator(options ButtonGroupSeparatorOptions) Element {
	return idNewButtonGroupSeparator(placeholderID(), options)
}

// idNewButtonGroupSeparator is NewButtonGroupSeparator with the ID it is given.
func idNewButtonGroupSeparator(id string, options ButtonGroupSeparatorOptions) Element {
	return Element{Widget: &Widget{ID: id, Kind: ButtonGroupSeparatorKind, ButtonGroupSeparator: &options}}
}

func NewInputGroup(children ...Element) Element {
	return idNewInputGroup(placeholderID(), children...)
}

// idNewInputGroup is NewInputGroup with the ID it is given.
func idNewInputGroup(id string, children ...Element) Element {
	return Element{Widget: &Widget{ID: id, Kind: InputGroupKind}, Children: children}
}

func NewInputGroupAddon(options InputGroupAddonOptions, children ...Element) Element {
	return idNewInputGroupAddon(placeholderID(), options, children...)
}

// idNewInputGroupAddon is NewInputGroupAddon with the ID it is given.
func idNewInputGroupAddon(id string, options InputGroupAddonOptions, children ...Element) Element {
	return Element{Widget: &Widget{ID: id, Kind: InputGroupAddonKind, InputGroupAddon: &options}, Children: children}
}

func NewInputGroupText(text string) Element {
	return idNewInputGroupText(placeholderID(), text)
}

// idNewInputGroupText is NewInputGroupText with the ID it is given.
func idNewInputGroupText(id, text string) Element {
	return Element{Widget: &Widget{ID: id, Kind: InputGroupTextKind, Text: text}}
}

type InputGroupButtonProps struct {
	ButtonProps
	Size InputGroupButtonSize
}

func NewInputGroupButton(text string, props InputGroupButtonProps) Element {
	return idNewInputGroupButton(placeholderID(), text, props)
}

// idNewInputGroupButton is NewInputGroupButton with the ID it is given.
func idNewInputGroupButton(id, text string, props InputGroupButtonProps) Element {
	e := idNewButton(id, text, props.ButtonProps)
	e.Widget.Kind, e.Widget.InputGroupButton = InputGroupButtonKind, &InputGroupButtonOptions{Size: props.Size}
	return e
}
