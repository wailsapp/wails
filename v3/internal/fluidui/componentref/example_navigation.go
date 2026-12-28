package componentref

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func tabsExample() fluidui.Element {
	return fluidui.NewTabs(fluidui.TabsProps{
		Value: "account",
		Items: []fluidui.TabItem{
			{Value: "account", Text: "Account", Children: []fluidui.Element{
				fluidui.NewCard(fluidui.CardProps{Title: "Account", Description: "Change how you appear to others."},
					fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}))}},
			{Value: "password", Text: "Password", Children: []fluidui.Element{
				fluidui.NewText("Change your password here.", fluidui.TextProps{})}},
			{Value: "billing", Text: "Billing", Disabled: true},
		},
	})
}

func accordionExample() fluidui.Element {
	return fluidui.NewAccordion(fluidui.AccordionProps{
		Collapsible: true,
		Values:      []string{"shipping"},
		Items: []fluidui.AccordionItem{
			{Value: "shipping", Title: "How long does shipping take?", Children: []fluidui.Element{
				fluidui.NewText("Orders leave the warehouse within two working days and arrive in three to five.", fluidui.TextProps{})}},
			{Value: "returns", Title: "Can I return an order?", Children: []fluidui.Element{
				fluidui.NewText("Yes, within 30 days, as long as it is unused.", fluidui.TextProps{})}},
			{Value: "gift", Title: "Do you wrap gifts?", Children: []fluidui.Element{
				fluidui.NewText("We do, for a small fee at checkout.", fluidui.TextProps{})}},
		},
	})
}

func collapsibleExample() fluidui.Element {
	return fluidui.NewCollapsible(fluidui.CollapsibleProps{Open: true},
		fluidui.NewButton("Show changed files", fluidui.ButtonProps{
			Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.ChevronsUpDown}, Trigger: "repo-files",
		}).WithFlex(fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}),
		// The content keeps its state while it is closed.
		fluidui.NewCollapsibleContent(
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(8)},
				fluidui.NewText("README.md", fluidui.TextProps{}),
				fluidui.NewText("docs/install.md", fluidui.TextProps{}),
				fluidui.NewText("cmd/server/main.go", fluidui.TextProps{})))).ID("repo-files")
}

func breadcrumbExample() fluidui.Element {
	status := fluidui.NewText("Click a crumb", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewBreadcrumb(fluidui.BreadcrumbProps{
			Items: []fluidui.BreadcrumbItem{
				{Value: "home", Text: "Home"},
				{Value: "components", Text: "Components"},
				{Value: "breadcrumb", Text: "Breadcrumb", Current: true},
			},
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}

func pathBarExample() fluidui.Element {
	status := fluidui.NewText("Click a folder", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPathBar(&fluidui.PathBar{
			Items: []fluidui.PathStep{
				{ID: "home", Text: "Home"},
				{ID: "projects", Text: "Projects"},
				{ID: "website", Text: "website"},
				{ID: "assets", Text: "assets"},
				{ID: "images", Text: "images"},
			},
			Active:   "images",
			OnSelect: func(id string) { status.Widget.Text = "Open " + id },
		}),
		status)
}

func paginationExample() fluidui.Element {
	status := fluidui.NewText("Page 4 of 12", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewPagination(fluidui.PaginationProps{
			Pages: 12,
			Page:  4,
			OnChange: func(page int) {
				status.Widget.Text = fmt.Sprintf("Page %d of 12", page)
			},
		}),
		status)
}

func navigationMenuExample() fluidui.Element {
	status := fluidui.NewText("Open a menu", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Height: fluidui.Px(300)},
		fluidui.NewNavigationMenu(fluidui.NavigationMenuOptions{
			Items: []fluidui.NavigationItem{
				// An item with Content opens a popup when it is hovered or pressed.
				{ID: "guides", Label: "Guides", Content: []fluidui.Element{
					fluidui.NewTypography("Learn the toolkit", fluidui.TypographyProps{Style: fluidui.Heading4}),
					fluidui.NewButton("Installation", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "Installation" }}),
					fluidui.NewButton("First app", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "First app" }}),
				}},
				{ID: "components", Label: "Components", Content: []fluidui.Element{
					fluidui.NewInput(fluidui.InputProps{Placeholder: "Search components"})}},
				// An item with OnClick and no Content is a plain link.
				{ID: "changelog", Label: "Changelog", OnClick: func() { status.Widget.Text = "Changelog" }},
			},
		}).ID("site-menu"),
		status)
}

func sidebarExample() fluidui.Element {
	status := fluidui.NewText("Pick a destination", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16},
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Flex: &fluidui.FlexStyle{Height: fluidui.Px(300)},
			Header: []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewTypography("Acme", fluidui.TypographyProps{Style: fluidui.Heading4}))},
			Items: []fluidui.SidebarItem{
				{Value: "inbox", Text: "Inbox"},
				{Value: "projects", Text: "Projects"},
				{Value: "calendar", Text: "Calendar"},
				{Value: "settings", Text: "Settings"},
			},
			Footer: []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewText("Signed in as Alex", fluidui.TextProps{Size: 12}))},
			Active: "inbox",
			// Below this window width the sidebar collapses; the default is 768.
			Breakpoint: 320,
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}

func sourceListExample() fluidui.Element {
	status := fluidui.NewText("Recents", fluidui.TextProps{})
	list, err := fluidui.NewSourceList("places", fluidui.SourceListProps{
		Sections: []fluidui.SourceListSection{
			{Title: "Favourites", Items: []fluidui.SourceListItem{
				{ID: "recents", Title: "Recents", Icon: lucide.Clock},
				{ID: "documents", Title: "Documents", Icon: lucide.FileText},
				{ID: "downloads", Title: "Downloads", Icon: lucide.Download},
			}},
			{Title: "Locations", Items: []fluidui.SourceListItem{
				{ID: "disk", Title: "Macintosh HD", Icon: lucide.HardDrive},
				{ID: "cloud", Title: "Cloud", Icon: lucide.Cloud},
			}},
		},
		Selected: "recents",
		OnSelect: func(id string) { status.Widget.Text = id },
	})
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(260)},
		list.Element,
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, Padding: fluidui.AllEdges(16)}, status))
}

func carouselExample() fluidui.Element {
	var slides []fluidui.Element
	for i, title := range []string{"Mountains", "Lakes", "Forests", "Deserts"} {
		slides = append(slides, fluidui.NewCard(fluidui.CardProps{Title: title, Description: fmt.Sprintf("Photo %d of 4", i+1)},
			fluidui.NewText("Drag, use the arrow keys or press a button.", fluidui.TextProps{}).ID(fmt.Sprintf("caption-%d", i))).ID(fmt.Sprintf("slide-%d", i)))
	}
	// The buttons sit 16px outside the slides, so leave room for them.
	return fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.Edges{Left: 48, Right: 48}},
		fluidui.NewCarousel(fluidui.CarouselProps{Options: fluidui.CarouselOptions{Loop: true}}, slides...).
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(160)}))
}

func cardStackExample() fluidui.Element {
	return fluidui.NewCardStack(fluidui.CardStackProps{Label: "Setup steps", Height: 200},
		fluidui.CardStackCard{Title: "Create an account", Description: "Step 1 of 3",
			Content: []fluidui.Element{fluidui.NewText("Choose a name and a password.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Verify your email", Description: "Step 2 of 3",
			Content: []fluidui.Element{fluidui.NewText("Follow the link we sent you.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Invite your team", Description: "Step 3 of 3",
			Content: []fluidui.Element{fluidui.NewText("Add colleagues by email address.", fluidui.TextProps{})}})
}
