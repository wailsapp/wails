package gallery

import (
	"fmt"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"runtime"
	"strings"
)

// ComponentInfo identifies one family in the official shadcn/ui catalogue.
// Family coverage is separate from variant and pixel-fidelity coverage.
type ComponentInfo struct{ ID, Name string }

var componentCatalog = []ComponentInfo{
	{"accordion", "Accordion"}, {"alert", "Alert"}, {"approval-request", "Approval Request"}, {"alert-dialog", "Alert Dialog"}, {"aspect-ratio", "Aspect Ratio"},
	{"attachment", "Attachment"}, {"avatar", "Avatar"}, {"badge", "Badge"}, {"breadcrumb", "Breadcrumb"}, {"bubble", "Bubble"},
	{"button", "Button"}, {"button-group", "Button Group"}, {"calendar", "Calendar"}, {"card", "Card"}, {"carousel", "Carousel"},
	{"chart", "Chart"}, {"checkbox", "Checkbox"}, {"collapsible", "Collapsible"}, {"combobox", "Combobox"}, {"command", "Command"},
	{"context-menu", "Context Menu"}, {"data-table", "Data Table"}, {"date-picker", "Date Picker"}, {"dialog", "Dialog"},
	{"direction", "Direction"}, {"drawer", "Drawer"}, {"dropdown-menu", "Dropdown Menu"}, {"empty", "Empty"}, {"field", "Field"}, {"form-of", "Form on a Struct"},
	{"hover-card", "Hover Card"}, {"input", "Input"}, {"input-group", "Input Group"}, {"input-otp", "Input OTP"}, {"item", "Item"},
	{"kbd", "Kbd"}, {"label", "Label"}, {"list", "List"}, {"marker", "Marker"}, {"menubar", "Menubar"}, {"message", "Message"},
	{"message-scroller", "Message Scroller"}, {"native-select", "Native Select"}, {"navigation-menu", "Navigation Menu"}, {"number-input", "Number Input"},
	{"pages", "Pages"}, {"pagination", "Pagination"}, {"plan-card", "Plan Card"}, {"popover", "Popover"}, {"progress", "Progress"}, {"prompt-input", "Prompt Input"}, {"questionnaire", "Questionnaire"},
	{"radio-group", "Radio Group"}, {"reasoning", "Reasoning"}, {"resizable", "Resizable"}, {"scroll-area", "Scroll Area"}, {"select", "Select"},
	{"separator", "Separator"}, {"sheet", "Sheet"}, {"sidebar", "Sidebar"}, {"skeleton", "Skeleton"}, {"slider", "Slider"},
	{"spinner", "Spinner"}, {"status-dot", "Status Dot"}, {"switch", "Switch"}, {"table", "Table"}, {"table-of", "Table of Structs"}, {"tabs", "Tabs"}, {"task-list", "Task List"}, {"textarea", "Textarea"}, {"toast", "Toast"},
	{"toggle", "Toggle"}, {"toggle-group", "Toggle Group"}, {"tool-call", "Tool Call"}, {"tooltip", "Tooltip"}, {"typography", "Typography"}, {"work-group", "Work Group"},
}

func Components() []ComponentInfo { return append([]ComponentInfo(nil), componentCatalog...) }

// ComponentExample adds an application-owned preview to the shared catalogue shell.
// Close releases workers or resources when the preview is replaced or closed.
type ComponentExample struct {
	ComponentInfo
	Build func() (element Element, close func(), err error)
}

// ComponentCatalog is the interactive native reference application. Every
// preview is built from the public Go API and uses the supplied Renderer.
type ComponentCatalog struct {
	UI    *UI
	Theme Theme
	// OnThemeChange applies a validated theme to the host before the catalogue updates.
	OnThemeChange func(Theme) error
	OnSelect      func(string)
	selected      string
	toaster       *Toaster
	entries       []ComponentInfo
	examples      map[string]ComponentExample
	closePreview  func()
}

func NewComponentCatalog(theme Theme) (*ComponentCatalog, error) {
	return NewComponentCatalogWithExamples(theme)
}

func NewComponentCatalogWithExamples(theme Theme, examples ...ComponentExample) (*ComponentCatalog, error) {
	if err := theme.Validate(); err != nil {
		return nil, err
	}
	c := &ComponentCatalog{UI: NewUI(), Theme: theme, entries: Components(), examples: make(map[string]ComponentExample)}
	seen := make(map[string]bool)
	for _, entry := range c.entries {
		seen[entry.ID] = true
	}
	for _, example := range examples {
		if example.ID == "" || example.Name == "" || example.Build == nil || seen[example.ID] {
			return nil, fmt.Errorf("invalid or duplicate catalogue example %q", example.ID)
		}
		seen[example.ID] = true
		c.entries = append(c.entries, example.ComponentInfo)
		c.examples[example.ID] = example
	}
	app := c.UI
	choices := make([]SelectOption, len(c.entries))
	for i, entry := range c.entries {
		choices[i] = SelectOption{Value: entry.ID, Label: entry.Name}
	}
	picker := Select().ID("catalog-picker").Options(choices).Value("button").OnChange(func(id string) {
		if err := c.Select(id); err != nil {
			c.status(err.Error())
		}
	}).Fluid().Height(Px(36)).NoShrink()
	search := Input().ID("catalog-search").Placeholder("Find a component…").OnChange(c.Filter).Width(Px(250)).Height(Px(36)).NoShrink()

	headerChildren := []Element{
		Text("Australis / Go").ID("catalog-brand").FontSize(20).Weight(600).Grow(1), search,
	}
	headerChildren = append(headerChildren, c.themeControls()...)
	headerChildren = append(headerChildren, picker)
	header := FlexRow(headerChildren...).ID("catalog-header").Wrap().Gap(12).Padding(16).Align(AlignCenter).NoShrink()
	nav := FlexColumn().ID("catalog-nav").Gap(2).Fluid().Padding(8)
	for _, entry := range c.entries {
		button := Button(entry.Name).ID("catalog-nav::" + entry.ID).Variant(Ghost).OnClick(func() {
			if err := c.Select(entry.ID); err != nil {
				c.status(err.Error())
			}
		}).Height(Px(34)).Fluid().NoShrink()
		nav = nav.WithChildren(button)
	}
	side := ScrollArea(nav).ID("catalog-navigation").Width(Px(210)).Height(Percent(100)).NoShrink()
	viewport := ScrollArea().ID("catalog-preview").WithFlex(FlexStyle{Grow: 1, Height: Percent(100), MinWidth: Px(0)})
	main := NewFlex(FlexStyle{Direction: Row, Grow: 1, MinHeight: Px(0)}, side, viewport).ID("catalog-main")
	footer := Text(fmt.Sprintf("%d native component examples · Tab to navigate · all controls are live", len(c.entries))).ID("catalog-status").FontSize(12).WithFlex(FlexStyle{Height: Px(32), NoShrink: true, Margin: Edges{Left: 16}})
	root := FlexColumn(header, NewSeparator().ID("catalog-rule").Height(Px(1)).NoShrink(), main, footer).ID("catalog").Fluid().Height(Percent(100))
	root = root.WithBeforeLayout(func(app *UI, _ *Widget) {
		compact := app.Viewport.W < 700
		byID(app, "catalog-navigation").Hidden = compact
		picker.Widget.Hidden = !compact
		search.Widget.Hidden = compact
		if page := byID(app, "catalog-page"); page != nil {
			padding := 28.
			if compact {
				padding = 16
			}
			page.Flex.Padding = AllEdges(padding)
		}
	})
	if err := app.AddTree(root); err != nil {
		return nil, err
	}
	toaster, err := app.AddToaster(ToasterOptions{ID: "catalog-notifications"})
	if err != nil {
		return nil, err
	}
	c.toaster = toaster
	if err := c.Select("button"); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *ComponentCatalog) Selected() string { return c.selected }
func (c *ComponentCatalog) status(message string) {
	if w := byID(c.UI, "catalog-status"); w != nil {
		w.Text = message
	}
}
func (c *ComponentCatalog) report(label string) func() { return func() { c.status(label) } }
func (c *ComponentCatalog) Select(id string) error {
	var entry ComponentInfo
	for _, candidate := range c.entries {
		if candidate.ID == id {
			entry = candidate
			break
		}
	}
	if entry.ID == "" {
		return fmt.Errorf("unknown component %q", id)
	}
	c.Close()
	if byID(c.UI, "catalog-page") != nil {
		if err := c.UI.Remove("catalog-page"); err != nil {
			return err
		}
	}
	page := FlexColumn(
		NewTypography(entry.Name, TypographyProps{Style: Heading2}).ID("catalog-title"),
		NewTypography("Native widgets, real state and typed Go callbacks. Try the controls below.", TypographyProps{Style: MutedText}).ID("catalog-description")).ID("catalog-page").Gap(20).Padding(28).Fluid()
	page.Widget.Parent = "catalog-preview"
	if err := c.UI.AddTree(page); err != nil {
		return err
	}
	if err := c.example(id); err != nil {
		return err
	}
	c.selected = id
	byID(c.UI, "catalog-picker").Choice = id
	for _, info := range c.entries {
		w := byID(c.UI, "catalog-nav::"+info.ID)
		w.Variant = Ghost
		if info.ID == id {
			w.Variant = Secondary
		}
	}
	byID(c.UI, "catalog-preview").ScrollY = 0
	c.status(entry.Name + " · native GPU component preview")
	if c.OnSelect != nil {
		c.OnSelect(id)
	}
	return nil
}

func (c *ComponentCatalog) add(elements ...Element) error {
	pc, file, line, _ := runtime.Caller(1)
	source := SourceLocation{File: file, Line: line}
	if function := runtime.FuncForPC(pc); function != nil {
		source.Function = function.Name()
	}
	for i := range elements {
		w := elements[i].Widget
		if w.Source.File == "" {
			w.Source = source
		}
		w.Parent = "catalog-page"
		// Inline controls keep their intrinsic size in the vertical preview.
		// Content containers and text editors intentionally fill its width.
		switch w.Kind {
		case ButtonKind, ToggleKind, DropdownKind, AvatarKind, BadgeKind, SkeletonKind, SpinnerKind, CalendarKind, KbdKind:
			if w.Flex == nil {
				w.Flex = &FlexStyle{}
			}
			w.Flex.AlignSelf = AlignStart
			w.Flex.NoShrink = true
		}
	}
	return c.UI.AddTree(elements...)
}

func (c *ComponentCatalog) Filter(query string) {
	byID(c.UI, "catalog-search").Text = query
	matches := map[string]bool{}
	for _, entry := range SearchCatalogue(query, CatalogueAustralis) {
		matches[entry.ID] = true
	}
	for _, entry := range c.entries {
		if !matches[entry.ID] {
			matched := true
			text := strings.ToLower(entry.ID + " " + entry.Name)
			for _, word := range strings.Fields(strings.ToLower(query)) {
				matched = matched && strings.Contains(text, word)
			}
			matches[entry.ID] = matched
		}
		byID(c.UI, "catalog-nav::"+entry.ID).Hidden = !matches[entry.ID]
	}
}

// Close releases the active preview. The catalogue can still select another example.
func (c *ComponentCatalog) Close() {
	if c.closePreview != nil {
		c.closePreview()
		c.closePreview = nil
	}
}
