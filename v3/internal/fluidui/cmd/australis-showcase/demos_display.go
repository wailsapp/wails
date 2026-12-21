package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strconv"
)

func demoAvatar() fluidui.Element {
	return row("avatar-demo",
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "CN"}).ID("avatar-cn").WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "LA"}).ID("avatar-la").WithWidth(fluidui.Px(40)).WithHeight(fluidui.Px(40)),
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "GO"}).ID("avatar-sm").WithWidth(fluidui.Px(28)).WithHeight(fluidui.Px(28)))
}

func demoAspectRatio() fluidui.Element {
	return fluidui.NewAspectRatio(16.0/9, fluidui.NewCard(fluidui.CardProps{},
		fluidui.NewTypography("16 : 9", fluidui.TypographyProps{Style: fluidui.Heading2}).ID("ratio-label")).ID("ratio-card")).ID("ratio-box").
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(360), AspectRatio: 16.0 / 9, NoShrink: true})
}

func demoEmpty() fluidui.Element {
	status := fluidui.NewText("", fluidui.TextProps{}).ID("empty-status")
	return column("empty-demo",
		fluidui.NewEmpty("No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "info"}).ID("empty-box"),
		fluidui.NewButton("Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}).ID("empty-create"),
		status)
}

func demoItem() fluidui.Element {
	return column("item-demo",
		fluidui.NewItem("Documentation", fluidui.ItemProps{Description: "Native components with typed Go APIs.", Icon: "info", Variant: fluidui.Outline}).ID("item-docs").WithWidth(fluidui.Px(380)),
		fluidui.NewItem("Release notes", fluidui.ItemProps{Description: "What changed in this version."}).ID("item-plain").WithWidth(fluidui.Px(380)))
}

func demoKbd() fluidui.Element {
	return row("kbd-demo",
		fluidui.NewKbd("⌘").ID("kbd-meta"), fluidui.NewKbd("⇧").ID("kbd-shift"), fluidui.NewKbd("K").ID("kbd-k"),
		fluidui.NewText("or", fluidui.TextProps{}).ID("kbd-or"),
		fluidui.NewKbd("Ctrl").ID("kbd-ctrl"), fluidui.NewKbd("P").ID("kbd-p"))
}

func demoSeparator() fluidui.Element {
	return column("separator-demo",
		fluidui.NewText("Section one", fluidui.TextProps{}).ID("separator-before"),
		fluidui.NewSeparator().ID("separator-line").WithWidth(fluidui.Px(320)).WithHeight(fluidui.Px(1)),
		fluidui.NewText("Section two", fluidui.TextProps{}).ID("separator-after"))
}

func demoSkeleton() fluidui.Element {
	return row("skeleton-demo",
		fluidui.NewSkeleton().ID("skeleton-avatar").WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		column("skeleton-lines",
			fluidui.NewSkeleton().ID("skeleton-line-one").WithWidth(fluidui.Px(260)).WithHeight(fluidui.Px(16)),
			fluidui.NewSkeleton().ID("skeleton-line-two").WithWidth(fluidui.Px(200)).WithHeight(fluidui.Px(16))))
}

func demoSpinner() fluidui.Element {
	return row("spinner-demo",
		fluidui.NewSpinner().ID("spinner-icon").WithWidth(fluidui.Px(32)).WithHeight(fluidui.Px(32)),
		fluidui.NewText("Loading…", fluidui.TextProps{}).ID("spinner-text"))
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
	demo := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10, Width: fluidui.Px(560)}).ID("type-demo")
	for _, s := range styles {
		demo = demo.WithChildren(fluidui.NewTypography("The quick brown fox jumps over the lazy dog.", fluidui.TypographyProps{Style: s.style}).ID("type-" + s.name))
	}
	return demo
}

func demoHoverCard() fluidui.Element {
	return row("hovercard-demo",
		fluidui.NewButton("@shadcn", fluidui.ButtonProps{Variant: fluidui.Link}).ID("hovercard-anchor"),
		fluidui.NewHoverCard(fluidui.HoverCardProps{
			Title: "Native components", Description: "Hover cards keep the same native text and input paths.",
			Options: fluidui.HoverCardOptions{AnchorID: "hovercard-anchor"}}).ID("hovercard-card"))
}

func demoChart() fluidui.Element {
	labels := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}
	series := []fluidui.ChartSeries{
		{Key: "desktop", Label: "Desktop", Values: []float64{186, 305, 237, 173, 209, 314}},
		{Key: "mobile", Label: "Mobile", Values: []float64{80, 200, 120, 190, 130, 140}},
	}
	card := func(id, title string, kind fluidui.ChartType, s []fluidui.ChartSeries) fluidui.Element {
		chart := fluidui.NewChart(fluidui.ChartProps{Options: fluidui.ChartOptions{Type: kind, Labels: labels, Series: s, Title: title}}).ID(id).
			WithWidth(fluidui.Px(440)).WithHeight(fluidui.Px(240))
		return chart
	}
	return column("chart-demo",
		card("chart-line", "Monthly activity", fluidui.ChartLine, series),
		card("chart-bar", "Visitors", fluidui.ChartBar, series),
		card("chart-donut", "Share", fluidui.ChartDonut, series[:1]))
}

func demoTable() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(480)}).ID("table-host")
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
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(520)}).ID("data-table-host"),
		fluidui.NewText("Sort, filter, page and select rows", fluidui.TextProps{}).ID("datatable-status"))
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
