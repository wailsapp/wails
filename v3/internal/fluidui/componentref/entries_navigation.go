package componentref

import "github.com/wailsapp/wails/v3/pkg/fluidui"

var navigationEntries = []Entry{
	{
		ID: "tabs", Name: "Tabs",
		Summary: "Tabs show one panel of related content at a time, chosen from a row of labels. The arrow keys move between tabs, and a tab can be disabled or carry an icon.",
		Alt:     "A row of three tabs, Account, Password and a dimmed Billing, with the Account tab selected and its card, holding a display name field, below",
		API:     []string{"NewTabs", "TabsProps", "TabItem", "TabsOrientation", "TabsActivationMode"},
		Example: tabsExample,
	},
	{
		ID: "accordion", Name: "Accordion",
		Summary: "An accordion is a stack of headings that each open to reveal their content. Open one section at a time or several, and let the open one be closed again.",
		Alt:     "A list of three questions with disclosure chevrons; the first, about shipping, is open and shows its answer, and the other two are closed",
		API:     []string{"NewAccordion", "AccordionProps", "AccordionItem"},
		Example: accordionExample,
	},
	{
		ID: "collapsible", Name: "Collapsible",
		Summary: "A collapsible shows or hides one region of content when its trigger is pressed. The content keeps its state, such as typed text, while it is hidden.",
		Alt:     "An outlined button labelled Show changed files with an expand icon, and below it an open list of three file names",
		API:     []string{"NewCollapsible", "NewCollapsibleContent", "CollapsibleProps"},
		Example: collapsibleExample,
	},
	{
		ID: "breadcrumb", Name: "Breadcrumb",
		Summary: "A breadcrumb shows where the user is in a hierarchy as a trail of links, and takes them back up it. The item marked Current is the current page.",
		Alt:     "A trail reading Home, Components and Breadcrumb separated by chevrons, with the last one in strong text, above a line saying to click a crumb",
		API:     []string{"NewBreadcrumb", "BreadcrumbProps", "BreadcrumbItem"},
		Example: breadcrumbExample,
	},
	{
		ID: "path-bar", Name: "Path bar",
		Summary: "A path bar is a trail for a file path or other deep location, like the one in a file manager. It keeps its end in view when the path is longer than the space, and each step can be chosen.",
		Alt:     "A trail of five steps, Home, Projects, website, assets and images, separated by chevrons with the last step highlighted, above a line saying to click a folder",
		API:     []string{"NewPathBar", "PathBar", "PathStep"},
		Example: pathBarExample,
	},
	{
		ID: "pagination", Name: "Pagination",
		Summary: "Pagination lets the user move through a long list one page at a time, with numbered pages. Pages are numbered from one.",
		Alt:     "A row of page numbers 1 to 12 with page 4 outlined as the current page, above a line reading Page 4 of 12",
		API:     []string{"NewPagination", "PaginationProps"},
		Example: paginationExample,
	},
	{
		ID: "navigation-menu", Name: "Navigation menu",
		Summary: "A navigation menu is a bar of site-level links, where some open a popup of richer content when hovered or pressed. Keyboard users move between the links and into the popup with the arrow keys.",
		Alt:     "A menu bar with Guides, Components and Changelog; the Guides popup is open under it with a heading, Learn the toolkit, and two ghost buttons, Installation and First app",
		API:     []string{"NewNavigationMenu", "NavigationMenuOptions", "NavigationItem", "UI.AddNavigationMenu", "NavigationMenu"},
		Example: navigationMenuExample,
		Open:    openNavigationMenu,
		Height:  260,
		Frames:  30,
	},
	{
		ID: "sidebar", Name: "Sidebar",
		Summary: "A sidebar is the main navigation of an application: a list of destinations with an optional header and footer. It collapses to icons, and on a narrow window it moves into a sheet.",
		Alt:     "A tall sidebar headed Acme listing Inbox, Projects, Calendar and Settings with Inbox active and a footer reading Signed in as Alex, beside a line of text saying to pick a destination",
		API:     []string{"NewSidebar", "SidebarOptions", "SidebarItem", "SidebarState", "UI.AddSidebar", "Sidebar"},
		Example: sidebarExample,
	},
	{
		ID: "source-list", Name: "Source list",
		Summary: "A source list is a macOS-style sidebar: a tinted panel with small section headings and rows that each have an icon, with a rounded selection. It collapses away completely, as in Finder.",
		Alt:     "A tinted sidebar with a Favourites section holding Recents, Documents and Downloads and a Locations section holding Macintosh HD and Cloud, with Recents selected, beside the name of the selection",
		API:     []string{"NewSourceList", "SourceListProps", "SourceListSection", "SourceListItem", "SourceList"},
		Example: sourceListExample,
	},
	{
		ID: "carousel", Name: "Carousel",
		Summary: "A carousel is a row of slides that scrolls sideways by dragging, with the arrow keys or with its buttons. It can loop, run vertically, or show several slides at a time.",
		Alt:     "A card titled Mountains, Photo 1 of 4, in a carousel, with a round previous and a round next arrow button on either side of it",
		API:     []string{"NewCarousel", "CarouselProps", "CarouselOptions", "CarouselState", "CarouselAlign"},
		Example: carouselExample,
	},
	{
		ID: "card-stack", Name: "Card stack",
		Summary: "A card stack shows one card in front with the next ones peeking out behind it, and moves through them with its buttons, the keyboard or a swipe. It suits a short sequence, such as the steps of a setup.",
		Alt:     "A card titled Create an account, Step 1 of 3, with the edges of two more cards showing behind it, and a 1 / 3 counter with previous and next arrows at its bottom right",
		API:     []string{"NewCardStack", "CardStackProps", "CardStackCard", "CardStackState", "CardStack"},
		Example: cardStackExample,
	},
}

// openNavigationMenu focuses the Guides trigger and presses Down, which opens its popup.
func openNavigationMenu(u *fluidui.UI) error {
	if err := u.Focus("site-menu::guides"); err != nil {
		return err
	}
	u.KeyDown(fluidui.KeyDown, false)
	return nil
}
