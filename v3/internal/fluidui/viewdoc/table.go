package viewdoc

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// compile builds one catalogue component into w, the widget its node owns, and
// returns where the node's children go.
type compile func(b *widgetCompiler, n *Node, w *fluidui.Widget, p Props) string

// compilers is the table of catalogue type to what builds it. A leaf or container
// is the public constructor a person would call, through adopt, with the catalogue's
// sizes as modifiers on top, so a view file and Go build the same control. The few
// that are parts of their own say why beside their function. It is filled by init,
// because a compiler reaches the table again through its children.
var compilers map[string]compile

func init() {
	compilers = map[string]compile{
		// Layout: a view's flex nodes are fluidui.NewFlex, which node builds.
		"page": flexNode((*widgetCompiler).page), "column": flexNode(plainFlex), "form": flexNode(plainFlex), "grid": flexNode(plainFlex), "tab": flexNode(plainFlex), PagesType: flexNode((*widgetCompiler).pages),
		"row": flexNode(flexRow), "toolbar": flexNode(flexRow), "titlebar": flexNode(flexRow), "statusbar": flexNode(flexRow),
		"card": flexNode((*widgetCompiler).card), "sidebar": flexNode((*widgetCompiler).card),
		"dialog": flexNode((*widgetCompiler).overlayPanel), "sheet": flexNode((*widgetCompiler).overlayPanel),
		"empty-state": flexNode((*widgetCompiler).emptyState), "tabs": flexNode((*widgetCompiler).tabs),
		"accordion": flexNode((*widgetCompiler).collapsible), "collapsible": flexNode((*widgetCompiler).collapsible),
		"scroll":       flexNode((*widgetCompiler).scroll),
		"aspect-ratio": flexNode(aspectRatio), "resizable": flexNode(leaf((*widgetCompiler).resizable)),
		"carousel": flexNode(func(b *widgetCompiler, n *Node, w *fluidui.Widget, p Props) string { return b.carousel(n, w, p).ID }),
		"popover":  (*widgetCompiler).triggeredPanel, "hover-card": (*widgetCompiler).triggeredPanel,
		"context-menu": (*widgetCompiler).contextMenu,

		// Go inside a view: the view puts the Element in w once it is registered.
		"go-element": leaf((*widgetCompiler).goElement),

		// Data: registers names, and draws nothing.
		DataSourceType: leaf((*widgetCompiler).dataSource),

		// Text.
		"heading": leaf((*widgetCompiler).text), "text": leaf((*widgetCompiler).text), "label": leaf((*widgetCompiler).text), "code": leaf((*widgetCompiler).text),
		"link": leaf((*widgetCompiler).link), "badge": leaf((*widgetCompiler).badge),

		// Input.
		"button": leaf((*widgetCompiler).input), "iconbutton": leaf((*widgetCompiler).input), "input": leaf((*widgetCompiler).input), "search": leaf((*widgetCompiler).input),
		"textarea": leaf((*widgetCompiler).input), "checkbox": leaf((*widgetCompiler).input), "switch": leaf((*widgetCompiler).input), "slider": leaf((*widgetCompiler).input),
		"date": leaf((*widgetCompiler).input), "color-picker": leaf((*widgetCompiler).colorPicker),
		"select": leaf((*widgetCompiler).selectControl), "dropdown": leaf((*widgetCompiler).selectControl),
		"radio-group": leaf((*widgetCompiler).choiceGroup), "toggle-group": leaf((*widgetCompiler).choiceGroup),
		"breadcrumb": leaf(onWidget((*widgetCompiler).breadcrumb)), "pagination": leaf(onWidget((*widgetCompiler).pagination)),
		"calendar": leaf((*widgetCompiler).calendar), "combobox": leaf((*widgetCompiler).combobox), "command": leaf((*widgetCompiler).command),
		"toggle": leaf(onWidget((*widgetCompiler).toggle)), "input-otp": leaf((*widgetCompiler).inputOTP), "toaster": leaf((*widgetCompiler).toasterPlaceholder),

		// Display.
		"icon": leaf((*widgetCompiler).icon), "avatar": leaf((*widgetCompiler).avatar), "image": leaf((*widgetCompiler).image),
		"progress": leaf(onWidget((*widgetCompiler).progress)), "spinner": leaf((*widgetCompiler).spinner), "divider": leaf((*widgetCompiler).divider),
		"spacer": leaf((*widgetCompiler).spacer), "skeleton": leaf(onWidget((*widgetCompiler).skeleton)), "alert": leaf(onWidget((*widgetCompiler).alert)),
		"stat": leaf((*widgetCompiler).stat), "list": leaf((*widgetCompiler).list), "table": leaf((*widgetCompiler).table),
		"chart": leaf((*widgetCompiler).chart), "menubar": leaf((*widgetCompiler).menubar), "navigation-menu": leaf((*widgetCompiler).navigationMenu),
		"database-form": leaf((*widgetCompiler).databaseForm),

		// System.
		"clock": leaf((*widgetCompiler).clock), "system-info": leaf((*widgetCompiler).systemInfo), "event-log": leaf((*widgetCompiler).logBox), "output": leaf((*widgetCompiler).logBox),
		"dropzone": leaf((*widgetCompiler).dropzone), "theme-toggle": leaf(onWidget((*widgetCompiler).themeToggle)), "window-controls": leaf((*widgetCompiler).windowControls),
		"app-menu": leaf((*widgetCompiler).appMenu),
	}
}

// leaf is a component whose children, if it could have any, would be its own.
func leaf(build func(*widgetCompiler, *Node, *fluidui.Widget, Props)) compile {
	return func(b *widgetCompiler, n *Node, w *fluidui.Widget, p Props) string {
		build(b, n, w, p)
		return w.ID
	}
}

// onWidget is a leaf that does not need its node.
func onWidget(build func(*widgetCompiler, *fluidui.Widget, Props)) func(*widgetCompiler, *Node, *fluidui.Widget, Props) {
	return func(b *widgetCompiler, _ *Node, w *fluidui.Widget, p Props) { build(b, w, p) }
}

// flexNode is a container that takes the catalogue's flex properties.
func flexNode(build compile) compile {
	return func(b *widgetCompiler, n *Node, w *fluidui.Widget, p Props) string {
		w.Flex.Padding = parseEdges(p.str("padding"))
		w.Flex.Gap = cssPixels(p.str("gap"), 8)
		w.Flex.AlignItems = flexAlign(p.str("align"))
		w.Flex.Justify = flexJustify(p.str("justify"))
		if p.flag("wrap") {
			w.Flex.Wrap = fluidui.Wrap
		}
		return build(b, n, w, p)
	}
}

func (b *widgetCompiler) goElement(_ *Node, w *fluidui.Widget, p Props) {
	if b.design || b.options.SampleRows {
		w.Variant = fluidui.Outline
		w.Flex.MinHeight = fluidui.Px(48)
		b.part(w, "placeholder", fluidui.LabelKind, "Go element · "+p.str("slot"), 24)
	}
}

// DataSourceType is the node that connects a data object to a view.
const DataSourceType = "data-source"

// dataSource shows only in the editor, as a Delphi TDataSource does on its form.
func (b *widgetCompiler) dataSource(_ *Node, w *fluidui.Widget, p Props) {
	if !b.design {
		w.Hidden = true
		return
	}
	w.Variant = fluidui.Outline
	w.Flex.MinHeight = fluidui.Px(32)
	b.part(w, "placeholder", fluidui.LabelKind, "Data source · "+p.str("object"), 24)
}

func plainFlex(_ *widgetCompiler, _ *Node, w *fluidui.Widget, _ Props) string { return w.ID }

func flexRow(_ *widgetCompiler, _ *Node, w *fluidui.Widget, p Props) string {
	w.Flex.Direction = fluidui.Row
	if p.str("align") == "" {
		w.Flex.AlignItems = fluidui.AlignCenter
	}
	return w.ID
}

func aspectRatio(_ *widgetCompiler, _ *Node, w *fluidui.Widget, p Props) string {
	w.Flex.AspectRatio = parseRatio(p.str("ratio"))
	return w.ID
}

// adopt makes w the widget a public constructor built, so what a node compiles to
// is what the same call makes in Go. w keeps what every node has: its ID and place,
// its layout, and whether the file disabled or hid it. An element with no layout of
// its own takes w's.
func (b *widgetCompiler) adopt(w *fluidui.Widget, e fluidui.Element) {
	built, node := e.Widget, *w
	*w = *built
	w.ID, w.Parent, w.Tooltip, w.Hidden, w.Opacity, w.Bounds = node.ID, node.Parent, node.Tooltip, node.Hidden, node.Opacity, node.Bounds
	w.Disabled = w.Disabled || node.Disabled
	if built.Flex == nil {
		w.Flex = node.Flex
	}
	if err := e.Err(); err != nil {
		b.issues = append(b.issues, Issue{NodeID: node.ID, Message: err.Error()})
	}
}
