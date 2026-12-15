package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strconv"
)

func demoAvatar() fluidui.Element {
	return row("avatar-demo",
		fluidui.NewAvatar("avatar-cn", fluidui.AvatarProps{Fallback: "CN"}).WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		fluidui.NewAvatar("avatar-la", fluidui.AvatarProps{Fallback: "LA"}).WithWidth(fluidui.Px(40)).WithHeight(fluidui.Px(40)),
		fluidui.NewAvatar("avatar-sm", fluidui.AvatarProps{Fallback: "GO"}).WithWidth(fluidui.Px(28)).WithHeight(fluidui.Px(28)))
}

func demoAspectRatio() fluidui.Element {
	return fluidui.NewAspectRatio("ratio-box", 16.0/9, fluidui.NewCard("ratio-card", fluidui.CardProps{},
		fluidui.NewTypography("ratio-label", "16 : 9", fluidui.TypographyProps{Style: fluidui.Heading2}))).
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(360), AspectRatio: 16.0 / 9, NoShrink: true})
}

func demoEmpty() fluidui.Element {
	status := fluidui.NewText("empty-status", "", fluidui.TextProps{})
	return column("empty-demo",
		fluidui.NewEmpty("empty-box", "No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "info"}),
		fluidui.NewButton("empty-create", "Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}),
		status)
}

func demoItem() fluidui.Element {
	return column("item-demo",
		fluidui.NewItem("item-docs", "Documentation", fluidui.ItemProps{Description: "Native components with typed Go APIs.", Icon: "info", Variant: fluidui.Outline}).WithWidth(fluidui.Px(380)),
		fluidui.NewItem("item-plain", "Release notes", fluidui.ItemProps{Description: "What changed in this version."}).WithWidth(fluidui.Px(380)))
}

func demoKbd() fluidui.Element {
	return row("kbd-demo",
		fluidui.NewKbd("kbd-meta", "⌘"), fluidui.NewKbd("kbd-shift", "⇧"), fluidui.NewKbd("kbd-k", "K"),
		fluidui.NewText("kbd-or", "or", fluidui.TextProps{}),
		fluidui.NewKbd("kbd-ctrl", "Ctrl"), fluidui.NewKbd("kbd-p", "P"))
}

func demoSeparator() fluidui.Element {
	return column("separator-demo",
		fluidui.NewText("separator-before", "Section one", fluidui.TextProps{}),
		fluidui.NewSeparator("separator-line").WithWidth(fluidui.Px(320)).WithHeight(fluidui.Px(1)),
		fluidui.NewText("separator-after", "Section two", fluidui.TextProps{}))
}

func demoSkeleton() fluidui.Element {
	return row("skeleton-demo",
		fluidui.NewSkeleton("skeleton-avatar").WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		column("skeleton-lines",
			fluidui.NewSkeleton("skeleton-line-one").WithWidth(fluidui.Px(260)).WithHeight(fluidui.Px(16)),
			fluidui.NewSkeleton("skeleton-line-two").WithWidth(fluidui.Px(200)).WithHeight(fluidui.Px(16))))
}

func demoSpinner() fluidui.Element {
	return row("spinner-demo",
		fluidui.NewSpinner("spinner-icon").WithWidth(fluidui.Px(32)).WithHeight(fluidui.Px(32)),
		fluidui.NewText("spinner-text", "Loading…", fluidui.TextProps{}))
}

func demoTypography() fluidui.Element {
	styles := []struct {
		name  string
		style fluidui.TypographyStyle
	}{
		{"h1", fluidui.Heading1}, {"h2", fluidui.Heading2}, {"h3", fluidui.Heading3}, {"h4", fluidui.Heading4}, {"lead", fluidui.Lead},
		{"paragraph", fluidui.Paragraph}, {"muted", fluidui.MutedText}, {"small", fluidui.SmallText}, {"quote", fluidui.Blockquote},
		{"code", fluidui.InlineCode},
	}
	demo := fluidui.NewFlex("type-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10, Width: fluidui.Px(560)})
	for _, s := range styles {
		demo = demo.WithChildren(fluidui.NewTypography("type-"+s.name, "The quick brown fox jumps over the lazy dog.", fluidui.TypographyProps{Style: s.style}))
	}
	return demo
}

func demoHoverCard() fluidui.Element {
	return row("hovercard-demo",
		fluidui.NewButton("hovercard-anchor", "@shadcn", fluidui.ButtonProps{Variant: fluidui.Link}),
		fluidui.NewHoverCard("hovercard-card", fluidui.HoverCardProps{
			Title: "Native components", Description: "Hover cards keep the same native text and input paths.",
			Options: fluidui.HoverCardOptions{AnchorID: "hovercard-anchor"}}))
}

func demoChart() fluidui.Element {
	labels := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}
	series := []fluidui.ChartSeries{
		{Key: "desktop", Label: "Desktop", Values: []float64{186, 305, 237, 173, 209, 314}},
		{Key: "mobile", Label: "Mobile", Values: []float64{80, 200, 120, 190, 130, 140}},
	}
	card := func(id, title string, kind fluidui.ChartType, s []fluidui.ChartSeries) fluidui.Element {
		chart := fluidui.NewChart(id, fluidui.ChartProps{Options: fluidui.ChartOptions{Type: kind, Labels: labels, Series: s, Title: title}}).
			WithWidth(fluidui.Px(440)).WithHeight(fluidui.Px(240))
		return chart
	}
	return column("chart-demo",
		card("chart-line", "Monthly activity", fluidui.ChartLine, series),
		card("chart-bar", "Visitors", fluidui.ChartBar, series),
		card("chart-donut", "Share", fluidui.ChartDonut, series[:1]))
}

func demoTable() fluidui.Element {
	return fluidui.NewFlex("table-host", fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(480)})
}

func mountTable(u *fluidui.UI, host string) error {
	_, err := u.AddTable(fluidui.TableOptions{ID: "table-invoices", Parent: host,
		Columns: []fluidui.TableColumn{{Label: "Invoice", Width: 150}, {Label: "Status", Width: 150}, {Label: "Amount", Width: 140, Right: true}},
		Flex:    &fluidui.FlexStyle{Width: fluidui.Percent(100)},
		Rows:    [][]string{{"INV-001", "Paid", "$250.00"}, {"INV-002", "Pending", "$150.00"}, {"INV-003", "Paid", "$350.00"}}})
	return err
}

func demoDataTable() fluidui.Element {
	return column("datatable-demo",
		fluidui.NewFlex("data-table-host", fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(520)}),
		fluidui.NewText("datatable-status", "Sort, filter, page and select rows", fluidui.TextProps{}))
}

func mountDataTable(u *fluidui.UI, host string) error {
	rows := make([]fluidui.DataTableRow, 23)
	for i := range rows {
		status := "Paid"
		if i%4 == 0 {
			status = "Pending"
		}
		rows[i] = fluidui.DataTableRow{ID: fmt.Sprintf("inv-%03d", i+1), Cells: map[string]string{
			"invoice": fmt.Sprintf("INV-%03d", i+1), "status": status, "amount": strconv.Itoa(100 + i*37)}}
	}
	_, err := u.AddDataTable(fluidui.DataTableOptions{ID: "datatable-invoices", Parent: host, PageSize: 5, Selectable: true, Rows: rows, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100)},
		Columns: []fluidui.DataTableColumn{
			{ID: "invoice", Label: "Invoice", Width: 150, Sortable: true, Filterable: true},
			{ID: "status", Label: "Status", Width: 150, Sortable: true, Filterable: true},
			{ID: "amount", Label: "Amount", Width: 130, Right: true, Sortable: true, Compare: func(a, b string) int {
				x, _ := strconv.Atoi(a)
				y, _ := strconv.Atoi(b)
				return x - y
			}}},
		OnChange: func(v fluidui.DataTableState) {
			say(u, "datatable-status", fmt.Sprintf("%d results · %d selected · page %d", v.FilteredRows, len(v.SelectedIDs), v.Page+1))
		}})
	return err
}
