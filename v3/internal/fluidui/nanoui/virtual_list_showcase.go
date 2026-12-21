package nanoui

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	// VirtualListDemoNormalID is the demo's quiet list with a selected row.
	VirtualListDemoNormalID = "nanoui-virtual-list-normal"
	// VirtualListDemoFocusID is the demo list that receives keyboard focus.
	VirtualListDemoFocusID = "nanoui-virtual-list-focus"
	// VirtualListDemoDisabledID shows the list-level disabled treatment.
	VirtualListDemoDisabledID = "nanoui-virtual-list-disabled"
	// VirtualListDemoEmptyID shows the empty-collection edge state.
	VirtualListDemoEmptyID = "nanoui-virtual-list-empty"
	// VirtualListDemoLargeID is the ten-thousand-row virtualisation proof.
	VirtualListDemoLargeID = "nanoui-virtual-list-large"
)

// VirtualListDemoSection describes NanoUI's virtualised list for the shared
// native demo app. The host containers are part of the element tree; call
// MountVirtualListDemo after AddTree to attach the native virtual lists.
func VirtualListDemoSection() DemoSection {
	return DemoSection{
		ID:          "virtual-list",
		Title:       "Virtualised List",
		Description: "Uniform 36 px rows painted on demand with stable identities, a quiet hover wash, an accent selection and keyboard navigation.",
		Content:     virtualListStates(),
	}
}

func virtualListStates() fluidui.Element {
	left := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 16, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0),
	},
		virtualListPanel("nanoui-virtual-list-panel-normal", "Normal · selected row",
			"Hover a row for the quiet surface wash; the selected row keeps the system accent.",
			VirtualListDemoNormalID, 184),
		virtualListPanel("nanoui-virtual-list-panel-focus", "Focused",
			"Tab or click the list and use the arrow, Home, End and Page keys.",
			VirtualListDemoFocusID, 184),
	).ID("nanoui-virtual-list-left")
	right := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 16, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0),
	},
		virtualListPanel("nanoui-virtual-list-panel-disabled", "Disabled",
			"Input is ignored while the selected row and muted metadata stay legible.",
			VirtualListDemoDisabledID, 100),
		virtualListPanel("nanoui-virtual-list-panel-empty", "Empty collection",
			"The viewport keeps its geometry and paints a centred empty label.",
			VirtualListDemoEmptyID, 64),
		virtualListPanel("nanoui-virtual-list-panel-large", "Large collection · end",
			"Ten thousand rows share one viewport; only the visible rows are painted.",
			VirtualListDemoLargeID, 188),
	).ID("nanoui-virtual-list-right")
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	}, left, right).ID("nanoui-virtual-list-states")
}

func virtualListPanel(id, title, description, hostID string, height float64) fluidui.Element {
	host := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column,
		Width:     fluidui.Percent(100),
		Height:    fluidui.Px(height),
		MinWidth:  fluidui.Px(0),
		NoShrink:  true,
	}).ID(hostID + "-host")
	return textStatePanel(id, title, description, host)
}

// MountVirtualListDemo attaches the demo's native virtual lists to the host
// containers created by VirtualListDemoSection. The lists are UI-level
// components (like FluidUI's data grid), so they are mounted after AddTree.
func MountVirtualListDemo(view *fluidui.UI) error {
	if _, err := AddVirtualList(view, VirtualListDemoNormalID, VirtualListProps{
		Parent:      VirtualListDemoNormalID + "-host",
		Items:       demoVirtualListItems("normal", 8),
		SelectedID:  "normal-item-2",
		Label:       "Project files",
		Description: "Rows with a selected item.",
	}); err != nil {
		return err
	}
	if _, err := AddVirtualList(view, VirtualListDemoFocusID, VirtualListProps{
		Parent:      VirtualListDemoFocusID + "-host",
		Items:       demoVirtualListItems("focus", 24),
		Label:       "Recent activity",
		Description: "Rows reachable with the keyboard.",
	}); err != nil {
		return err
	}
	if _, err := AddVirtualList(view, VirtualListDemoDisabledID, VirtualListProps{
		Parent:      VirtualListDemoDisabledID + "-host",
		Items:       demoVirtualListItems("disabled", 4),
		SelectedID:  "disabled-item-1",
		Disabled:    true,
		Label:       "Unavailable list",
		Description: "Input is disabled.",
	}); err != nil {
		return err
	}
	if _, err := AddVirtualList(view, VirtualListDemoEmptyID, VirtualListProps{
		Parent:      VirtualListDemoEmptyID + "-host",
		Empty:       "No files to show",
		Label:       "Empty list",
		Description: "No items are available.",
	}); err != nil {
		return err
	}
	if _, err := AddVirtualList(view, VirtualListDemoLargeID, VirtualListProps{
		Parent:      VirtualListDemoLargeID + "-host",
		Items:       demoVirtualListItems("large", 10000),
		Label:       "Large virtualised list",
		Description: "Ten thousand rows.",
	}); err != nil {
		return err
	}
	return nil
}

func demoVirtualListItems(prefix string, count int) []ListItem {
	titles := []string{
		"Design review", "Release checklist", "Platform notes", "Roadmap",
		"API proposal", "Customer feedback", "Weekly digest", "Security audit",
	}
	icons := []lucide.Icon{
		lucide.Star, lucide.FileText, lucide.Folder, lucide.Search,
		lucide.Bell, lucide.Settings, lucide.Cloud, lucide.Image,
	}
	items := make([]ListItem, count)
	for i := range items {
		items[i] = ListItem{
			ID:       fmt.Sprintf("%s-item-%d", prefix, i),
			Title:    fmt.Sprintf("%s · %02d", titles[i%len(titles)], i+1),
			Icon:     icons[i%len(icons)],
			Trailing: fmt.Sprintf("#%04d", i),
			Disabled: prefix == "disabled" && i == 2,
		}
	}
	return items
}

// PrepareVirtualListDemo focuses the keyboard-state list, hovers a row in the
// normal list and scrolls the large collection to its final row. Call after the
// demo's layout so row bounds and scroll limits are known.
func PrepareVirtualListDemo(view *fluidui.UI) {
	if view == nil {
		return
	}
	view.FocusWidget(VirtualListDemoFocusID)
	_ = view.ScrollTo(VirtualListDemoLargeID, 0, 1<<40)
	if bounds, ok := view.Bounds(VirtualListDemoNormalID); ok {
		view.PointerMove(bounds.X+bounds.W/2, bounds.Y+4*ListRowHeight+ListRowHeight/2)
	}
}
