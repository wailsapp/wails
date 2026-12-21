package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func demoBreadcrumb() fluidui.Element {
	status := fluidui.NewText("Click a crumb", fluidui.TextProps{}).ID("breadcrumb-status")
	return column("breadcrumb-demo",
		fluidui.NewBreadcrumb(fluidui.BreadcrumbProps{
			Items:      []fluidui.BreadcrumbItem{{Value: "home", Text: "Home"}, {Value: "components", Text: "Components"}, {Value: "current", Text: "Breadcrumb", Current: true}},
			OnNavigate: func(v string) { status.Widget.Text = "Navigate: " + v }}).ID("breadcrumb-trail"),
		status)
}

func demoPagination() fluidui.Element {
	status := fluidui.NewText("Page 1", fluidui.TextProps{}).ID("pagination-status")
	return column("pagination-demo",
		fluidui.NewPagination(fluidui.PaginationProps{Pages: 8, OnChange: func(p int) { status.Widget.Text = fmt.Sprintf("Page %d", p) }}).ID("pagination-pages"),
		status)
}

func demoNavigationMenu() fluidui.Element {
	return column("navmenu-demo",
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(520), MinHeight: fluidui.Px(220)}).ID("navigation-menu-host"),
		fluidui.NewText("Open a menu", fluidui.TextProps{}).ID("navmenu-status"))
}

func mountNavigationMenu(u *fluidui.UI, host string) error {
	_, err := u.AddNavigationMenu(fluidui.NavigationMenuOptions{ID: "navmenu-bar", Parent: host, Items: []fluidui.NavigationItem{
		{ID: "start", Label: "Getting started", Content: []fluidui.Element{
			fluidui.NewTypography("Build native interfaces", fluidui.TypographyProps{Style: fluidui.Heading4}).ID("navmenu-heading"),
			fluidui.NewButton("Installation", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { say(u, "navmenu-status", "Installation") }}).ID("navmenu-install"),
			fluidui.NewButton("Usage", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { say(u, "navmenu-status", "Usage") }}).ID("navmenu-usage")}},
		{ID: "components", Label: "Components", Content: []fluidui.Element{fluidui.NewInput(fluidui.InputProps{Placeholder: "Search inside a popup"}).ID("navmenu-search")}},
		{ID: "docs", Label: "Documentation", OnClick: func() { say(u, "navmenu-status", "Documentation") }}}})
	return err
}

func demoCollapsible() fluidui.Element {
	return fluidui.NewCollapsible(fluidui.CollapsibleProps{},
		fluidui.NewButton("Toggle details", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "collapsible-box"}).ID("collapsible-trigger"),
		fluidui.NewCollapsibleContent(
			fluidui.NewTypography("This content keeps its state while closed.", fluidui.TypographyProps{}).ID("collapsible-text"),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Your text survives closing"}).ID("collapsible-input")).ID("collapsible-content")).ID("collapsible-box")
}

func demoResizable() fluidui.Element {
	return fluidui.NewResizable(fluidui.ResizableProps{Options: fluidui.ResizableOptions{WithHandle: true}},
		fluidui.NewCard(fluidui.CardProps{}, fluidui.NewText("Drag the divider", fluidui.TextProps{}).ID("resizable-a")).ID("resizable-one"),
		fluidui.NewCard(fluidui.CardProps{}, fluidui.NewInput(fluidui.InputProps{Placeholder: "Or use the arrow keys"}).ID("resizable-input")).ID("resizable-two")).ID("resizable-panels").
		WithWidth(fluidui.Px(520)).WithHeight(fluidui.Px(220))
}

func demoScrollArea() fluidui.Element {
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(640), Padding: fluidui.AllEdges(12)}).ID("scroll-content")
	for i := 0; i < 25; i++ {
		content = content.WithChildren(fluidui.NewButton(fmt.Sprintf("Scrollable row %02d", i+1), fluidui.ButtonProps{Variant: fluidui.Ghost}).ID(fmt.Sprintf("scroll-row-%d", i)))
	}
	return fluidui.NewScrollArea(fluidui.ScrollAreaProps{Variant: fluidui.Outline}, content).ID("scroll-area").WithWidth(fluidui.Px(420)).WithHeight(fluidui.Px(260))
}

func demoCarousel() fluidui.Element {
	var slides []fluidui.Element
	for i := 0; i < 5; i++ {
		slides = append(slides, fluidui.NewCard(fluidui.CardProps{},
			fluidui.NewTypography(fmt.Sprintf("Slide %d", i+1), fluidui.TypographyProps{Style: fluidui.Heading1}).ID(fmt.Sprintf("carousel-label-%d", i))).ID(fmt.Sprintf("carousel-slide-%d", i)))
	}
	return fluidui.NewCarousel(fluidui.CarouselProps{}, slides...).ID("carousel-box").WithWidth(fluidui.Px(440)).WithHeight(fluidui.Px(200))
}

func demoSidebar() fluidui.Element {
	return column("sidebar-demo",
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(300), Height: fluidui.Px(380)}).ID("sidebar-host"),
		fluidui.NewText("Pick a destination", fluidui.TextProps{}).ID("sidebar-status"))
}

func mountSidebar(u *fluidui.UI, host string) error {
	_, err := u.AddSidebar(fluidui.SidebarOptions{ID: "sidebar-panel", Parent: host, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)},
		Header: []fluidui.Element{fluidui.NewTypography("Workspace", fluidui.TypographyProps{Style: fluidui.Heading4}).ID("sidebar-title")},
		Items:  []fluidui.SidebarItem{{Value: "inbox", Text: "Inbox"}, {Value: "projects", Text: "Projects"}, {Value: "calendar", Text: "Calendar"}, {Value: "settings", Text: "Settings"}},
		Footer: []fluidui.Element{fluidui.NewText("Signed in as Alex", fluidui.TextProps{Size: 12}).ID("sidebar-footer")},
		Active: "inbox", OnNavigate: func(v string) { say(u, "sidebar-status", "Destination: "+v) }})
	return err
}
