package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func demoBreadcrumb() fluidui.Element {
	status := fluidui.NewText("breadcrumb-status", "Click a crumb", fluidui.TextProps{})
	return column("breadcrumb-demo",
		fluidui.NewBreadcrumb("breadcrumb-trail", fluidui.BreadcrumbProps{
			Items:      []fluidui.BreadcrumbItem{{Value: "home", Text: "Home"}, {Value: "components", Text: "Components"}, {Value: "current", Text: "Breadcrumb", Current: true}},
			OnNavigate: func(v string) { status.Widget.Text = "Navigate: " + v }}),
		status)
}

func demoPagination() fluidui.Element {
	status := fluidui.NewText("pagination-status", "Page 1", fluidui.TextProps{})
	return column("pagination-demo",
		fluidui.NewPagination("pagination-pages", fluidui.PaginationProps{Pages: 8, OnChange: func(p int) { status.Widget.Text = fmt.Sprintf("Page %d", p) }}),
		status)
}

func demoNavigationMenu() fluidui.Element {
	return column("navmenu-demo",
		fluidui.NewFlex("navigation-menu-host", fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(520), MinHeight: fluidui.Px(220)}),
		fluidui.NewText("navmenu-status", "Open a menu", fluidui.TextProps{}))
}

func mountNavigationMenu(u *fluidui.UI, host string) error {
	_, err := u.AddNavigationMenu(fluidui.NavigationMenuOptions{ID: "navmenu-bar", Parent: host, Items: []fluidui.NavigationItem{
		{ID: "start", Label: "Getting started", Content: []fluidui.Element{
			fluidui.NewTypography("navmenu-heading", "Build native interfaces", fluidui.TypographyProps{Style: fluidui.Heading4}),
			fluidui.NewButton("navmenu-install", "Installation", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { say(u, "navmenu-status", "Installation") }}),
			fluidui.NewButton("navmenu-usage", "Usage", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { say(u, "navmenu-status", "Usage") }})}},
		{ID: "components", Label: "Components", Content: []fluidui.Element{fluidui.NewInput("navmenu-search", fluidui.InputProps{Placeholder: "Search inside a popup"})}},
		{ID: "docs", Label: "Documentation", OnClick: func() { say(u, "navmenu-status", "Documentation") }}}})
	return err
}

func demoCollapsible() fluidui.Element {
	return fluidui.NewCollapsible("collapsible-box", fluidui.CollapsibleProps{},
		fluidui.NewButton("collapsible-trigger", "Toggle details", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "collapsible-box"}),
		fluidui.NewCollapsibleContent("collapsible-content",
			fluidui.NewTypography("collapsible-text", "This content keeps its state while closed.", fluidui.TypographyProps{}),
			fluidui.NewInput("collapsible-input", fluidui.InputProps{Placeholder: "Your text survives closing"})))
}

func demoResizable() fluidui.Element {
	return fluidui.NewResizable("resizable-panels", fluidui.ResizableProps{Options: fluidui.ResizableOptions{WithHandle: true}},
		fluidui.NewCard("resizable-one", fluidui.CardProps{}, fluidui.NewText("resizable-a", "Drag the divider", fluidui.TextProps{})),
		fluidui.NewCard("resizable-two", fluidui.CardProps{}, fluidui.NewInput("resizable-input", fluidui.InputProps{Placeholder: "Or use the arrow keys"}))).
		WithWidth(fluidui.Px(520)).WithHeight(fluidui.Px(220))
}

func demoScrollArea() fluidui.Element {
	content := fluidui.NewFlex("scroll-content", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(640), Padding: fluidui.AllEdges(12)})
	for i := 0; i < 25; i++ {
		content = content.WithChildren(fluidui.NewButton(fmt.Sprintf("scroll-row-%d", i), fmt.Sprintf("Scrollable row %02d", i+1), fluidui.ButtonProps{Variant: fluidui.Ghost}))
	}
	return fluidui.NewScrollArea("scroll-area", fluidui.ScrollAreaProps{Variant: fluidui.Outline}, content).WithWidth(fluidui.Px(420)).WithHeight(fluidui.Px(260))
}

func demoCarousel() fluidui.Element {
	var slides []fluidui.Element
	for i := 0; i < 5; i++ {
		slides = append(slides, fluidui.NewCard(fmt.Sprintf("carousel-slide-%d", i), fluidui.CardProps{},
			fluidui.NewTypography(fmt.Sprintf("carousel-label-%d", i), fmt.Sprintf("Slide %d", i+1), fluidui.TypographyProps{Style: fluidui.Heading1})))
	}
	return fluidui.NewCarousel("carousel-box", fluidui.CarouselProps{}, slides...).WithWidth(fluidui.Px(440)).WithHeight(fluidui.Px(200))
}

func demoSidebar() fluidui.Element {
	return column("sidebar-demo",
		fluidui.NewFlex("sidebar-host", fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(300), Height: fluidui.Px(380)}),
		fluidui.NewText("sidebar-status", "Pick a destination", fluidui.TextProps{}))
}

func mountSidebar(u *fluidui.UI, host string) error {
	_, err := u.AddSidebar(fluidui.SidebarOptions{ID: "sidebar-panel", Parent: host, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)},
		Header: []fluidui.Element{fluidui.NewTypography("sidebar-title", "Workspace", fluidui.TypographyProps{Style: fluidui.Heading4})},
		Items:  []fluidui.SidebarItem{{Value: "inbox", Text: "Inbox"}, {Value: "projects", Text: "Projects"}, {Value: "calendar", Text: "Calendar"}, {Value: "settings", Text: "Settings"}},
		Footer: []fluidui.Element{fluidui.NewText("sidebar-footer", "Signed in as Alex", fluidui.TextProps{Size: 12})},
		Active: "inbox", OnNavigate: func(v string) { say(u, "sidebar-status", "Destination: "+v) }})
	return err
}
