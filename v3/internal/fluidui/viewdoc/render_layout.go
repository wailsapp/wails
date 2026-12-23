package viewdoc

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"math"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

const (
	aspectRatioFallback = 16. / 9
	carouselControlRoom = 48. // The engine's buttons sit 16px outside the viewport.
)

func parseRatio(value string) float64 {
	width, height, _ := strings.Cut(value, "/")
	x, errX := strconv.ParseFloat(width, 64)
	y, errY := strconv.ParseFloat(height, 64)
	if errX != nil || errY != nil || x <= 0 || y <= 0 {
		return aspectRatioFallback
	}
	return x / y
}

func (b *widgetCompiler) carousel(n *Node, w *fluidui.Widget, p Props) *fluidui.Widget {
	vertical := p.str("orientation") == "vertical"
	control := b.part(w, "control", fluidui.CarouselKind, "", cssPixels(p.str("height"), 200))
	control.Disabled = w.Disabled
	control.Flex.Width = fluidui.Percent(100)
	control.Carousel = &fluidui.CarouselOptions{Vertical: vertical, Loop: p.flag("loop"), HideControls: !p.flag("controls"),
		Gap: cssPixels(p.str("gap"), 16), Index: ActivePane(n, p, b.options.designPanes()),
		Align: map[string]fluidui.CarouselAlign{"start": fluidui.CarouselStart, "end": fluidui.CarouselEnd}[p.str("align")]}
	if p.flag("controls") {
		// The controls lie outside the viewport, so the room for them is inside this node.
		if vertical {
			w.Flex.Padding = fluidui.Edges{Top: carouselControlRoom, Bottom: carouselControlRoom}
			w.Flex.MinHeight = fluidui.Px(control.Flex.Height.Value + 2*carouselControlRoom)
		} else {
			w.Flex.Padding = fluidui.Edges{Left: carouselControlRoom, Right: carouselControlRoom}
		}
	}
	return control
}

func (b *widgetCompiler) resizable(n *Node, w *fluidui.Widget, p Props) {
	w.Kind = fluidui.ResizableKind
	w.Flex.Height = fluidui.Px(cssPixels(p.str("height"), 240))
	options := &fluidui.ResizableOptions{Vertical: p.str("orientation") == "vertical", WithHandle: p.flag("handle"),
		KeyboardStep: p.num("keyboardStep", 5), Panels: map[string]fluidui.ResizablePanelOptions{}}
	w.Resizable = options
	if len(n.Children) == 0 {
		return
	}
	shares := panelShares(p.list("sizes"), len(n.Children))
	if shares == nil && len(p.list("sizes")) > 0 {
		b.issueOn(n, "sizes", fmt.Sprintf("Sizes need one positive number per panel; there are %d panels", len(n.Children)))
	}
	smallest := min(p.num("minSize", 0), 100/float64(len(n.Children)))
	for i, child := range n.Children {
		panel := fluidui.ResizablePanelOptions{MinSize: smallest}
		if shares != nil {
			panel.Size = shares[i]
		}
		options.Panels[WidgetID(child.ID)] = panel
	}
}

// panelShares turns sizes into percentages, or nil unless each panel has one.
func panelShares(sizes []string, panels int) []float64 {
	if len(sizes) != panels {
		return nil
	}
	shares := make([]float64, panels)
	total := 0.
	for i, size := range sizes {
		share, err := strconv.ParseFloat(strings.TrimSpace(size), 64)
		if err != nil || share <= 0 || math.IsInf(share, 0) {
			return nil
		}
		shares[i], total = share, total+share
	}
	for i := range shares {
		shares[i] *= 100 / total
	}
	return shares
}

// layoutChild fits a child to the layout component that holds it.
func (b *widgetCompiler) layoutChild(n *Node, child *Node, cw *fluidui.Widget, p Props) {
	switch n.Type {
	case "aspect-ratio":
		// The ratio decides the height, so the content takes it all.
		if child.Style["height"] == "" {
			cw.Flex.Height = fluidui.Length{}
		}
		cw.Flex.Grow, cw.Flex.Basis, cw.Flex.NoShrink = 1, fluidui.Px(0), false
	case "carousel":
		if perView := p.num("perView", 1); perView > 1 {
			cw.Flex.Basis = fluidui.Percent(100 / perView)
		}
	case PagesType:
		// Each page fills the node, and one shows at a time.
		cw.Flex.Width, cw.Flex.Grow, cw.Flex.MinHeight = fluidui.Percent(100), 1, fluidui.Px(0)
		cw.Hidden = Panes(n)[ActivePane(n, p, b.options.designPanes())] != child
	}
}

// pages is a column whose children take turns, as fluidui.Pages: see ShowPage.
func (b *widgetCompiler) pages(_ *Node, w *fluidui.Widget, _ Props) string {
	w.Flex.Direction = fluidui.Column
	if w.Flex.Width == (fluidui.Length{}) {
		w.Flex.Width = fluidui.Percent(100)
	}
	w.Flex.Grow, w.Flex.MinHeight = 1, fluidui.Px(0)
	return w.ID
}

// Panes are the children of a tabs or carousel node that take turns to show: a
// tabs node's tabs, and not the toolbar in its strip.
func Panes(n *Node) []*Node {
	if n.Type != "tabs" {
		return n.Children
	}
	var panes []*Node
	for _, child := range n.Children {
		if child.Type == "tab" {
			panes = append(panes, child)
		}
	}
	return panes
}

// ActivePane is the index among Panes of the one that shows: the one chosen on the
// canvas, or else the node's active property.
func ActivePane(n *Node, p Props, chosen map[string]string) int {
	panes := Panes(n)
	if index := slices.IndexFunc(panes, func(child *Node) bool { return child.ID == chosen[n.ID] }); index >= 0 {
		return index
	}
	if active := int(p.num("active", 0)); active >= 0 && active < len(panes) {
		return active
	}
	return 0
}

func (o RenderOptions) designPanes() map[string]string {
	if o.Design {
		return o.DesignPanes
	}
	return nil
}

func (b *widgetCompiler) chart(n *Node, w *fluidui.Widget, p Props) {
	kind := fluidui.ChartType(p.str("chartType"))
	circular := kind == fluidui.ChartPie || kind == fluidui.ChartDonut
	limit := 4096
	if circular {
		limit = 64
	}
	labels, rows := chartRows(p.list("items"))
	if bad := slices.IndexFunc(rows, func(row []float64) bool { return row == nil }); bad >= 0 {
		b.issueOn(n, "items", fmt.Sprintf("Line %d of the data has no number; write Label: value", bad+1))
	}
	if len(labels) > limit {
		b.issueOn(n, "items", fmt.Sprintf("A %s chart shows at most %d values", kind, limit))
		labels, rows = labels[:limit], rows[:limit]
	}
	names := p.list("series")
	count := 1
	if !circular {
		for _, row := range rows {
			count = max(count, min(len(row), 16))
		}
	}
	chart := &fluidui.ChartOptions{Type: kind, Title: p.str("title"), Description: p.str("description"),
		HideAxes: !p.flag("axes"), HideLegend: !p.flag("legend"), HideTooltip: !p.flag("tooltip")}
	if len(labels) > 0 {
		chart.Labels = labels
		for s := range count {
			series := fluidui.ChartSeries{Key: "series" + strconv.Itoa(s), Label: "Value", Values: make([]float64, len(labels))}
			if s < len(names) {
				series.Label = names[s]
			} else if count > 1 {
				series.Label = "Series " + strconv.Itoa(s+1)
			}
			for i, row := range rows {
				if s < len(row) {
					series.Values[i] = row[s]
					if circular {
						series.Values[i] = max(0, row[s])
					}
				}
			}
			chart.Series = append(chart.Series, series)
		}
	}
	if !circular {
		chart.Max = RoundedScale(rows)
	}
	b.adopt(w, fluidui.NewChart(fluidui.ChartProps{Options: *chart}).ID(w.ID))
	w.Flex.Height = fluidui.Px(cssPixels(p.str("height"), 240))
}

// RoundedScale tops the value axis at a number whose four divisions read well, or
// returns nil for data the chart's own scale handles.
func RoundedScale(rows [][]float64) *float64 {
	highest := 0.
	for _, row := range rows {
		for _, value := range row {
			if value < 0 {
				return nil
			}
			highest = max(highest, value)
		}
	}
	if highest == 0 {
		return nil
	}
	magnitude := math.Pow(10, math.Floor(math.Log10(highest/4)))
	for _, step := range []float64{1, 2, 2.5, 5, 10} {
		if top := step * magnitude * 4; top >= highest {
			return &top
		}
	}
	return nil
}

// chartRows reads `Label: 1, 2` lines. A bare number takes its position as its
// label, and a row without a number is nil.
func chartRows(items []string) ([]string, [][]float64) {
	labels, rows := make([]string, 0, len(items)), make([][]float64, 0, len(items))
	for i, item := range items {
		label, values, found := strings.Cut(item, ":")
		if !found {
			label, values = strconv.Itoa(i+1), item
		}
		var row []float64
		for _, part := range strings.Split(values, ",") {
			value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
			if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
				row = nil
				break
			}
			row = append(row, value)
		}
		if row == nil && !found {
			label = item
		}
		labels, rows = append(labels, strings.TrimSpace(label)), append(rows, row)
	}
	return labels, rows
}

// menuItems reads a `Name: entry, entry` line.
func menuItems(line string) (string, []string) {
	name, entries, _ := strings.Cut(line, ":")
	var items []string
	for _, entry := range strings.Split(entries, ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			items = append(items, entry)
		}
	}
	return strings.TrimSpace(name), items
}

func (b *widgetCompiler) menubar(n *Node, w *fluidui.Widget, p Props) {
	var menus []fluidui.MenubarMenu
	for i, line := range p.list("items") {
		name, entries := menuItems(line)
		options := selectOptions("dropdown", entries)
		for j := range options {
			if options[j].Kind != fluidui.MenuSeparator {
				options[j].Value = name + "/" + options[j].Value
			}
		}
		menus = append(menus, fluidui.MenubarMenu{ID: "menu" + strconv.Itoa(i), Label: name, Items: options})
	}
	if len(menus) == 0 {
		b.note(n, "items", "A menubar with no menus shows nothing")
		return
	}
	_, children, err := fluidui.AdoptMenubar(uihost.Key{}, w, fluidui.MenubarOptions{Parent: w.Parent, Menus: menus})
	if err != nil {
		b.issueOn(n, "items", err.Error())
		return
	}
	b.widgets = append(b.widgets, children...)
}

// appMenu is the application's menu behind a button: a submenu for each menu. On
// macOS the menu bar has it instead, so a running view hides the button there.
func (b *widgetCompiler) appMenu(n *Node, w *fluidui.Widget, p Props) {
	var options []fluidui.SelectOption
	for _, line := range p.list("items") {
		name, entries := menuItems(line)
		items := selectOptions("dropdown", entries)
		for j := range items {
			if items[j].Kind != fluidui.MenuSeparator {
				items[j].Value = name + "/" + items[j].Value
			}
		}
		options = append(options, fluidui.SelectOption{Value: name, Label: name, Children: items})
	}
	if len(options) == 0 {
		b.note(n, "items", "An app menu with no menus shows nothing")
	}
	w.Kind, w.Variant, w.Text, w.Tooltip = fluidui.DropdownKind, fluidui.Ghost, "", "Menu"
	w.Options = options
	w.Icons.Leading = lucide.Menu
	size := skinSize(b.metrics().ButtonHeight, 36)
	w.Flex.Width, w.Flex.Height, w.Flex.NoShrink = fluidui.Px(size), fluidui.Px(size), true
	if !b.design && b.targetPlatform() == "macos" && !p.flag("showOnMac") {
		w.Hidden = true
	}
}

// targetPlatform is the platform a view is shown for: the one a design previews, or
// the one it runs on, as logic names them.
func (b *widgetCompiler) targetPlatform() string {
	platform := b.options.TargetPlatform
	if platform == "" {
		platform = runtime.GOOS
	}
	if platform == "darwin" {
		platform = "macos"
	}
	return platform
}

func (b *widgetCompiler) navigationMenu(n *Node, w *fluidui.Widget, p Props) {
	var items []fluidui.NavigationItem
	var menu *fluidui.NavigationMenu
	for i, line := range p.list("items") {
		name, links := menuItems(line)
		item := fluidui.NavigationItem{ID: "item" + strconv.Itoa(i), Label: name}
		if len(links) == 0 {
			item.Choice = name
		}
		for j, link := range links {
			value, label := OptionParts(link)
			button := &fluidui.Widget{ID: fmt.Sprintf("%s::%s::link%d", w.ID, item.ID, j), Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Text: label, Choice: name + "/" + value,
				Flex: &fluidui.FlexStyle{Height: fluidui.Px(skinSize(b.metrics().ButtonHeight, 36)), AlignSelf: fluidui.AlignStart, NoShrink: true}}
			button.OnEvent = func(event fluidui.Event) {
				if event.Type == fluidui.Click {
					menu.Close()
				}
			}
			item.Content = append(item.Content, fluidui.Element{Widget: button})
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		b.note(n, "items", "A navigation menu with no links shows nothing")
		return
	}
	created, children, err := fluidui.AdoptNavigationMenu(uihost.Key{}, w, fluidui.NavigationMenuOptions{Parent: w.Parent, Items: items, ContentWidth: p.num("contentWidth", 240)})
	if err != nil {
		b.issueOn(n, "items", err.Error())
		return
	}
	menu = created
	b.widgets = append(b.widgets, children...)
}

// LayoutEventValue returns what an event of this file's components reports.
// handled is false for any other component.
func LayoutEventValue(view *fluidui.UI, n *Node, event fluidui.Event) (value any, reported, handled bool) {
	switch n.Type {
	case "menubar":
		picked, ok := event.Value.(string)
		return picked, ok && event.Type == fluidui.Click, true
	case "navigation-menu":
		item, ok := view.Lookup(event.ID)
		if !ok || event.Type != fluidui.Click || item.Choice == "" {
			return nil, false, true
		}
		return item.Choice, true, true
	case "collapsible":
		open, ok := event.Value.(bool)
		return open, ok && event.Type == fluidui.OpenChange, true
	case "carousel":
		state, ok := event.Value.(fluidui.CarouselState)
		return float64(state.Index), ok && event.Type == fluidui.Change, true
	case "chart":
		selection, _ := event.Value.(fluidui.ChartSelection)
		return selection.Label, event.Type == fluidui.Change, true
	case "resizable":
		panels, ok := event.Value.([]fluidui.ResizablePanelSize)
		if !ok || event.Type != fluidui.Commit {
			return nil, false, true
		}
		sizes := make([]string, len(panels))
		for i, panel := range panels {
			sizes[i] = strconv.FormatFloat(panel.Size, 'f', 1, 64)
		}
		return strings.Join(sizes, ","), true, true
	}
	return nil, false, false
}

// ApplyLayoutValue shows a bound value on this file's components, and reports
// whether the component is one of them.
func ApplyLayoutValue(view *fluidui.UI, n *Node, value any) bool {
	id := WidgetID(n.ID)
	switch n.Type {
	case "carousel":
		if number, ok := value.(float64); ok && !math.IsNaN(number) {
			_ = view.SetCarouselIndex(id+"::control", int(number))
		}
	case "resizable":
		text, _ := value.(string)
		if shares := panelShares(strings.Split(text, ","), len(n.Children)); shares != nil {
			sizes := make(map[string]float64, len(shares))
			for i, child := range n.Children {
				sizes[WidgetID(child.ID)] = shares[i]
			}
			_ = view.SetResizableLayout(id, sizes)
		}
	case PagesType:
		text, _ := value.(string)
		_ = ShowPage(view, n, text)
	case "menubar", "navigation-menu", "chart":
		// These report a pick and show no selection.
	default:
		return false
	}
	return true
}

// recompiledOnItems reports the components whose items are their whole structure.
func recompiledOnItems(typeName string) bool {
	return typeName == "chart" || typeName == "menubar" || typeName == "navigation-menu"
}
