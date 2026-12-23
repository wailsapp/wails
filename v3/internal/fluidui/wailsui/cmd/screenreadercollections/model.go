package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func newCollections() (*fluidui.UI, error) {
	model := fluidui.NewUI()
	model.SetSkin(borealis.Skin())
	var list *fluidui.VirtualList
	menu := fluidui.NewDropdownMenu("Collection actions", fluidui.DropdownMenuProps{Options: []fluidui.SelectOption{
		{Value: "refresh", Label: "Refresh collection"},
		{Value: "details", Label: "Show details", Kind: fluidui.MenuCheckbox},
		{Value: "unavailable", Label: "Unavailable action", Disabled: true},
		{Value: "export", Label: "Export", Children: []fluidui.SelectOption{{Value: "text", Label: "Text report"}, {Value: "table", Label: "Table report"}}},
		{Value: "compact", Label: "Compact view", Kind: fluidui.MenuRadio, Group: "density", Checked: true},
		{Value: "comfortable", Label: "Comfortable view", Kind: fluidui.MenuRadio, Group: "density"},
	}, OnAction: func(value string) { log.Printf("MENU action=%s", value) }, OnChange: func(value fluidui.MenuChange) { log.Printf("MENU checked=%s state=%t", value.Value, value.Checked) }}).ID("actions")
	disable := fluidui.NewButton("Toggle list availability", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
		list.Root().Disabled = !list.Root().Disabled
		log.Printf("LIST disabled=%t", list.Root().Disabled)
	}}).ID("disable-list")
	reduce := fluidui.NewButton("Toggle short list", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
		count := 10000
		if list.Count() > 5 {
			count = 5
		}
		list.SetCount(count)
		log.Printf("LIST count=%d", count)
	}}).ID("reduce-list")
	slot := func(id, title string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0), Gap: 8}, fluidui.NewText(title, fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID(id+"-heading")).ID(id)
	}
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(24), Gap: 16},
		fluidui.NewText("Native collection reader acceptance", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("title"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, NoShrink: true}, menu, disable, reduce).ID("toolbar"),
		fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(280), NoShrink: true, Gap: 24}, slot("list-slot", "Virtual list · 10,000 items"), slot("tree-slot", "Tree · nested projects")).ID("upper"),
		slot("table-slot", "Table · 300 records")).ID("root")
	if err := model.AddTree(root); err != nil {
		return nil, err
	}
	grow := fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0), Width: fluidui.Percent(100)}
	var err error
	list, err = model.AddVirtualList(fluidui.VirtualListOptions{ID: "audit-list", Parent: "list-slot", Flex: &grow, Count: 10000, RowHeight: 28,
		AccessibleLabel: func(i int) string { return fmt.Sprintf("Record %05d", i+1) },
		Paint: func(r *fluidui.Renderer, index int, b fluidui.Rect, state fluidui.VirtualRowState) {
			foreground := r.Theme.Foreground
			if state.Selected {
				r.Fill(b, 0, r.Theme.Primary)
				foreground = r.Theme.PrimaryForeground
			} else if state.Hovered {
				r.Fill(b, 0, r.Theme.Muted)
			}
			b.X += 8
			b.W -= 16
			r.Text(b, fmt.Sprintf("Record %05d", index+1), 14, 400, foreground, false)
		}, OnSelect: func(index int) { log.Printf("LIST selected=%d", index) }, OnActivate: func(index int) { log.Printf("LIST activated=%d", index) }})
	if err != nil {
		return nil, err
	}
	listLabel := "Audit records"
	list.Root().Accessibility = &fluidui.AccessibilityOptions{Label: &listLabel}
	nodes := []fluidui.TreeNode{{ID: "projects", Text: "Projects", Branch: true}, {ID: "archive", Text: "Archive", Branch: true}, {ID: "locked", Text: "Locked project", Disabled: true}}
	for i := range 40 {
		nodes = append(nodes, fluidui.TreeNode{ID: fmt.Sprintf("project-%02d", i+1), Parent: "projects", Text: fmt.Sprintf("Project %02d", i+1)})
	}
	nodes = append(nodes, fluidui.TreeNode{ID: "archived", Parent: "archive", Text: "Archived project"})
	tree, err := model.AddTreeView(fluidui.TreeViewOptions{ID: "audit-tree", Parent: "tree-slot", Flex: &grow, Nodes: nodes, OnSelect: func(id string) { log.Printf("TREE selected=%s", id) }, OnExpand: func(e fluidui.TreeExpansion) { log.Printf("TREE expanded=%s state=%t", e.ID, e.Expanded) }})
	if err != nil {
		return nil, err
	}
	treeLabel := "Audit projects"
	tree.Root().Accessibility = &fluidui.AccessibilityOptions{Label: &treeLabel}
	rows := make([]fluidui.DataGridRow, 300)
	for i := range rows {
		rows[i] = fluidui.DataGridRow{ID: fmt.Sprintf("row-%03d", i+1), Cells: []string{fmt.Sprintf("Document %03d", i+1), fmt.Sprintf("%d", i+1), "Ready"}}
	}
	grid, err := model.AddDataGrid(fluidui.DataGridOptions{ID: "audit-table", Parent: "table-slot", Flex: &grow, Columns: []fluidui.DataGridColumn{{ID: "name", Title: "Document", Grow: 3, Editor: fluidui.DataGridTextEditor}, {ID: "number", Title: "Number", Grow: 1}, {ID: "state", Title: "State", Grow: 1}}, Rows: rows, PageSize: 25, OnSelect: func(id string) { log.Printf("TABLE selected=%s", id) }, OnCellCommit: func(row, column, value string) { log.Printf("TABLE edited=%s column=%s", row, column) }})
	if err != nil {
		return nil, err
	}
	tableLabel := "Audit documents"
	grid.Root().Accessibility.Label = &tableLabel
	return model, nil
}
