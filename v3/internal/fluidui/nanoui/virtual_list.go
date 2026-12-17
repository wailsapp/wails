package nanoui

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/skinkit"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	// ListRowHeight is NanoUI's default virtualised-list row height. The
	// reference gallery uses 36 px rows with a single 13 px label line.
	ListRowHeight = 36
	// ListRowRadius is the reference row's rounded hover/selection surface.
	ListRowRadius = 6
	// ListPaddingX is the reference's 12 px row inset.
	ListPaddingX = 12
	// ListGap is the reference's 10 px gap between a leading icon and its text.
	ListGap = 10
	// ListIconSize and ListIconFrame reproduce the reference's 13 px symbol in
	// an 18 px alignment frame.
	ListIconSize  = 13
	ListIconFrame = 18
	// ListTitleSize, ListSubtitleSize and ListTrailingSize follow NanoUI's
	// 13 px body step, 11 px supporting step and 12 px monospaced metadata.
	ListTitleSize    = 13
	ListSubtitleSize = 11
	ListTrailingSize = 12
	// ListDisabledOpacity keeps disabled rows visible and discoverable.
	ListDisabledOpacity = .45
	// ListSelectionOpacity is the accent wash used for the active row. The
	// reference sidebar paints selection at full accent strength; the row keeps
	// the same treatment.
	ListSelectionOpacity = 1.0
)

// ListItem is one stable row in a NanoUI virtualised list. ID is required and
// unique: selection, hover and focus follow the ID when the collection is
// reordered, filtered or replaced. Title is the primary line; Subtitle,
// Trailing and Icon are optional.
//
// Disabled rows stay visible but cannot be selected by pointer or keyboard.
type ListItem struct {
	ID       string
	Title    string
	Subtitle string
	Trailing string
	Icon     lucide.Icon
	Disabled bool
}

// VirtualListProps configures a NanoUI virtualised list. RowHeight defaults to
// ListRowHeight. SelectedID is the initial stable row identity, not an index.
//
// Label and Description name the list for accessibility adapters. OnSelect,
// OnActivate and OnHover report stable row IDs; the empty string means no row.
// Empty is painted centred for an empty collection and defaults to "No items".
type VirtualListProps struct {
	Items       []ListItem
	RowHeight   float64
	SelectedID  string
	Disabled    bool
	Empty       string
	Parent      string
	Bounds      fluidui.Rect
	Flex        *fluidui.FlexStyle
	Label       string
	Description string
	OnSelect    func(id string)
	OnActivate  func(id string)
	OnHover     func(id string)
}

// VirtualList is NanoUI's presentation of FluidUI's native virtualised list. It
// paints only the rows intersecting the viewport, so a collection of a hundred
// thousand items costs no more than a screenful. All methods belong on the UI
// goroutine.
type VirtualList struct {
	app         *fluidui.UI
	id          string
	list        *fluidui.VirtualList
	items       []ListItem
	index       map[string]int
	rowHeight   float64
	selected    string
	hovered     string
	empty       string
	label       string
	description string
	onSelect    func(string)
	onActivate  func(string)
	onHover     func(string)
	painted     int
}

// AddVirtualList adds a NanoUI virtualised list to app. The optional parent and
// flex are expressed through the usual UI.AddVirtualList conventions: the list
// fills its parent unless the caller gives its root explicit bounds.
//
// The underlying list owns pointer, wheel, touch, keyboard and accessibility
// behaviour. NanoUI contributes the reference row treatment: 36 px rows, a 12 px
// inset, rounded 6 px hover/selection fills, a blue accent selection, muted
// metadata and a disabled row opacity.
func AddVirtualList(app *fluidui.UI, id string, props VirtualListProps) (*VirtualList, error) {
	if app == nil {
		return nil, fmt.Errorf("nanoui virtual list requires a UI")
	}
	items, index, err := indexListItems(props.Items)
	if err != nil {
		return nil, err
	}
	height := props.RowHeight
	if height == 0 {
		height = ListRowHeight
	}
	if !finitePositive(height) || height < 24 {
		return nil, fmt.Errorf("nanoui virtual list row height must be at least 24 logical pixels")
	}
	empty := props.Empty
	if empty == "" {
		empty = "No items"
	}
	v := &VirtualList{
		app: app, id: id, items: items, index: index, rowHeight: height,
		empty: empty, label: props.Label, description: props.Description,
		onSelect: props.OnSelect, onActivate: props.OnActivate, onHover: props.OnHover,
	}
	flex := props.Flex
	if flex == nil {
		flex = &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}
	}
	list, err := app.AddVirtualList(fluidui.VirtualListOptions{
		ID:         id,
		Parent:     props.Parent,
		Bounds:     props.Bounds,
		RowHeight:  height,
		Count:      len(items),
		Paint:      v.paintRow,
		Background: v.paintBackground,
		OnSelect:   v.selectIndex,
		OnActivate: v.activateIndex,
		OnHover:    v.hoverIndex,
		OnPress:    v.press,
		OnKey:      v.key,
		Flex:       flex,
	})
	if err != nil {
		return nil, err
	}
	v.list = list
	list.Root().Disabled = props.Disabled
	v.updateAccessibility()
	if props.SelectedID != "" {
		v.Select(props.SelectedID)
	}
	return v, nil
}

func indexListItems(items []ListItem) ([]ListItem, map[string]int, error) {
	index := make(map[string]int, len(items))
	for i, item := range items {
		if item.ID == "" {
			return nil, nil, fmt.Errorf("nanoui virtual list item %d needs a non-empty ID", i)
		}
		if _, exists := index[item.ID]; exists {
			return nil, nil, fmt.Errorf("nanoui virtual list item ID %q is repeated", item.ID)
		}
		index[item.ID] = i
	}
	return append([]ListItem(nil), items...), index, nil
}

// Root returns the native scroll-area widget hosting the rows.
func (v *VirtualList) Root() *fluidui.Widget { return v.list.Root() }

// Items returns a copy of the current rows.
func (v *VirtualList) Items() []ListItem { return append([]ListItem(nil), v.items...) }

// Count returns the number of rows, including off-screen rows.
func (v *VirtualList) Count() int { return len(v.items) }

// SelectedID returns the selected row's stable ID, or "" when nothing is
// selected.
func (v *VirtualList) SelectedID() string { return v.selected }

// HoveredID returns the row under the pointer, or "" when the pointer is not
// over a row.
func (v *VirtualList) HoveredID() string { return v.hovered }

// Select selects a row by stable ID and reveals it. An unknown, disabled or
// empty ID clears the selection. Select does not invoke OnSelect.
func (v *VirtualList) Select(id string) {
	if i, ok := v.index[id]; ok && !v.items[i].Disabled {
		v.list.Select(i)
		v.selected = id
	} else {
		v.list.Select(-1)
		v.selected = ""
	}
	v.updateAccessibility()
}

// Reveal scrolls a row into view without changing the selection. Unknown IDs
// are ignored.
func (v *VirtualList) Reveal(id string) {
	if i, ok := v.index[id]; ok {
		v.list.Reveal(i)
	}
}

// RowBounds returns a row's viewport rectangle, or an empty rectangle when the
// row is outside the current viewport.
func (v *VirtualList) RowBounds(id string) fluidui.Rect {
	if i, ok := v.index[id]; ok {
		return v.list.RowBounds(i)
	}
	return fluidui.Rect{}
}

// SetItems replaces the collection while preserving selection, hover and the
// current scroll offset by stable ID. It does not invoke OnSelect.
func (v *VirtualList) SetItems(items []ListItem) error {
	next, index, err := indexListItems(items)
	if err != nil {
		return err
	}
	offset := v.list.Root().ScrollY
	selected, hovered := v.selected, v.hovered
	v.items, v.index = next, index
	v.list.SetCount(len(next))
	v.selected, v.hovered = "", ""
	if i, ok := index[selected]; ok && !next[i].Disabled {
		v.list.Select(i)
		v.selected = selected
	}
	if _, ok := index[hovered]; ok {
		v.hovered = hovered
	}
	// Resizing and selecting may reveal a row; restore the previous offset so a
	// data refresh does not jump the viewport.
	_ = v.app.ScrollTo(v.id, 0, offset)
	v.updateAccessibility()
	return nil
}

// SetDisabled enables or disables pointer and keyboard interaction while
// keeping the rows visible.
func (v *VirtualList) SetDisabled(disabled bool) {
	v.list.Root().Disabled = disabled
	v.updateAccessibility()
}

func (v *VirtualList) selectIndex(index int) {
	if index < 0 || index >= len(v.items) {
		return
	}
	id := v.items[index].ID
	if id == v.selected {
		return
	}
	v.selected = id
	v.updateAccessibility()
	if v.onSelect != nil {
		v.onSelect(id)
	}
}

func (v *VirtualList) activateIndex(index int) {
	if index >= 0 && index < len(v.items) && !v.items[index].Disabled && v.onActivate != nil {
		v.onActivate(v.items[index].ID)
	}
}

func (v *VirtualList) hoverIndex(index int) {
	id := ""
	if index >= 0 && index < len(v.items) {
		id = v.items[index].ID
	}
	if id == v.hovered {
		return
	}
	v.hovered = id
	if v.onHover != nil {
		v.onHover(id)
	}
}

func (v *VirtualList) press(index int, _, _ float64) bool {
	return index >= 0 && index < len(v.items) && v.items[index].Disabled
}

// key skips disabled rows for list navigation. The native list still owns
// activation, selection and all non-navigation keys.
func (v *VirtualList) key(index int, key fluidui.Key, mods fluidui.Modifiers) bool {
	if !v.hasDisabledRows() || mods.Control || mods.Meta || mods.Alt {
		return false
	}
	page := max(1, int(v.list.Root().Bounds.H/v.rowHeight))
	target := -1
	switch key {
	case fluidui.KeyDown:
		start := index
		if v.list.Selected() >= 0 {
			start = index + 1
		}
		target = v.enabled(start, 1)
	case fluidui.KeyUp:
		start := index
		if v.list.Selected() >= 0 {
			start = index - 1
		}
		target = v.enabled(start, -1)
	case fluidui.KeyHome:
		target = v.enabled(0, 1)
	case fluidui.KeyEnd:
		target = v.enabled(len(v.items)-1, -1)
	case fluidui.KeyPageDown:
		target = v.enabled(index+page, 1)
	case fluidui.KeyPageUp:
		target = v.enabled(index-page, -1)
	default:
		return false
	}
	if target < 0 {
		return true
	}
	v.list.Select(target)
	v.selectIndex(target)
	return true
}

func (v *VirtualList) hasDisabledRows() bool {
	for _, item := range v.items {
		if item.Disabled {
			return true
		}
	}
	return false
}

// enabled finds the next enabled row from start in direction, including start.
func (v *VirtualList) enabled(start, direction int) int {
	i := start
	for i >= 0 && i < len(v.items) {
		if !v.items[i].Disabled {
			return i
		}
		i += direction
	}
	return -1
}

func (v *VirtualList) paintBackground(r *fluidui.Renderer, b fluidui.Rect) {
	if len(v.items) > 0 || b.W <= 0 || b.H <= 0 {
		return
	}
	opacity := 1.0
	if v.list.Root().Disabled {
		opacity = ListDisabledOpacity
	}
	r.WithOpacity(opacity, func() {
		text := skinkit.FitText(r, v.empty, b.W-2*ListPaddingX, ListTitleSize, 400)
		if text != "" {
			r.Text(b, text, ListTitleSize, 400, r.Theme.MutedForeground, true)
		}
	})
}

func (v *VirtualList) paintRow(r *fluidui.Renderer, index int, b fluidui.Rect, s fluidui.VirtualRowState) {
	if index < 0 || index >= len(v.items) || r == nil || b.W <= 0 || b.H <= 0 {
		return
	}
	v.painted++
	item := v.items[index]
	theme := r.Theme
	opacity := 1.0
	if item.Disabled || v.list.Root().Disabled {
		opacity = ListDisabledOpacity
	}
	r.WithOpacity(opacity, func() {
		row := fluidui.Rect{X: b.X + 2, Y: b.Y + 2, W: max(0, b.W-4), H: max(0, b.H-4)}
		if row.W <= 0 || row.H <= 0 {
			return
		}
		switch {
		case s.Selected:
			ink := theme.Accent
			ink.A = uint8(math.Round(float64(ink.A) * ListSelectionOpacity))
			r.Fill(row, ListRowRadius, ink)
		case s.Hovered:
			r.Fill(row, ListRowRadius, theme.Secondary)
		}

		titleInk := theme.Foreground
		mutedInk := theme.MutedForeground
		if s.Selected {
			titleInk = theme.AccentForeground
			mutedInk = skinkit.WithAlpha(theme.AccentForeground, .72)
		}

		x := row.X + ListPaddingX
		right := row.X + row.W - ListPaddingX
		if item.Trailing != "" {
			trailing := skinkit.FitText(r, item.Trailing, max(0, right-x), ListTrailingSize, 400)
			if trailing != "" {
				trailingWidth, _ := r.Measure(trailing, ListTrailingSize, 400)
				trailingRect := fluidui.Rect{X: right - trailingWidth, Y: row.Y, W: trailingWidth, H: row.H}
				r.WithFontFamily(fluidui.MonospaceFont, func() {
					r.Text(trailingRect, trailing, ListTrailingSize, 400, mutedInk, false)
				})
				right = trailingRect.X - ListGap
			}
		}

		if item.Icon.Valid() && row.H >= ListIconFrame {
			icon := fluidui.Rect{
				X: x,
				Y: row.Y + (row.H-ListIconFrame)/2,
				W: ListIconFrame,
				H: ListIconFrame,
			}
			iconInk := theme.MutedForeground
			if s.Selected {
				iconInk = theme.AccentForeground
			}
			_ = r.DrawIcon(fluidui.Rect{X: icon.X + (ListIconFrame-ListIconSize)/2, Y: icon.Y + (ListIconFrame-ListIconSize)/2, W: ListIconSize, H: ListIconSize},
				item.Icon, fluidui.IconOptions{Color: iconInk, StrokeWidth: IconStrokeWidth(IconWeightRegular)})
			x += ListIconFrame + ListGap
		}

		width := max(0, right-x)
		if width <= 0 {
			return
		}
		if item.Subtitle == "" {
			title := skinkit.FitText(r, item.Title, width, ListTitleSize, 400)
			if title != "" {
				r.Text(fluidui.Rect{X: x, Y: row.Y, W: width, H: row.H}, title, ListTitleSize, 400, titleInk, false)
			}
			return
		}
		lineHeight := row.H / 2
		title := skinkit.FitText(r, item.Title, width, ListTitleSize, 400)
		if title != "" {
			r.Text(fluidui.Rect{X: x, Y: row.Y, W: width, H: lineHeight}, title, ListTitleSize, 400, titleInk, false)
		}
		subtitle := skinkit.FitText(r, item.Subtitle, width, ListSubtitleSize, 400)
		if subtitle != "" {
			r.Text(fluidui.Rect{X: x, Y: row.Y + lineHeight, W: width, H: lineHeight}, subtitle, ListSubtitleSize, 400, mutedInk, false)
		}
	})
}

func (v *VirtualList) updateAccessibility() {
	if v.list == nil {
		return
	}
	description := v.description
	if description != "" {
		description += " "
	}
	description += fmt.Sprintf("%d %s", len(v.items), plural(len(v.items), "item", "items"))
	if v.selected != "" {
		description += "; selected " + v.selected
	}
	options := &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityGroup, Description: description}
	if v.label != "" {
		label := v.label
		options.Label = &label
	}
	v.list.Root().Accessibility = options
}

func plural(count int, singular, plural string) string {
	if count == 1 {
		return singular
	}
	return plural
}
