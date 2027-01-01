package gallery

import (
	"fmt"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"time"
)

func (c *ComponentCatalog) example(id string) error {
	if example, ok := c.examples[id]; ok {
		element, close, err := example.Build()
		if err == nil && element.Widget == nil {
			err = fmt.Errorf("catalogue example %q returned no element", id)
		}
		if err == nil {
			err = c.add(element)
		}
		if err != nil {
			if close != nil {
				close()
			}
			return err
		}
		c.closePreview = close
		return nil
	}
	for _, factory := range []func(string) (bool, error){c.formExample, c.contentExample, c.groupExample, c.overlayExample, c.dataExample} {
		if found, err := factory(id); found {
			return err
		}
	}
	return fmt.Errorf("component %q has no example", id)
}

func (c *ComponentCatalog) formExample(id string) (bool, error) {
	changed := func(value string) { c.status("Value: " + value) }
	checked := func(value bool) { c.status(fmt.Sprintf("Checked: %t", value)) }
	var nodes []Element
	choices := []Choice{{Value: "personal", Text: "Personal"}, {Value: "team", Text: "Team"}, {Value: "enterprise", Text: "Enterprise", Disabled: true}}
	options := []SelectOption{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}, {Value: "typescript", Label: "TypeScript"}}
	switch id {
	case "button":
		for i, variant := range []Variant{Default, Secondary, Outline, Ghost, Destructive, Link} {
			nodes = append(nodes, Button(string(variant)+" button").ID(fmt.Sprintf("demo-button-%d", i)).Variant(variant).OnClick(c.report("Button activated")))
		}
		nodes = append(nodes, Button("Disabled").ID("demo-disabled").Disabled())
	case "checkbox":
		nodes = []Element{Field(Checkbox().ID("demo-checkbox").OnChange(checked)).ID("demo-field").Label("Accept the terms").Description("Tab to focus, Space to toggle.")}
	case "switch":
		nodes = []Element{Field(Switch().ID("demo-switch").OnChange(checked)).ID("demo-field").Label("Airplane mode")}
	case "toggle":
		nodes = []Element{Toggle("Bold").ID("demo-toggle").Variant(Outline).OnChange(checked)}
	case "input":
		nodes = []Element{Field(Input().ID("demo-input").Placeholder("name@example.com").OnChange(changed)).ID("demo-field").Label("Email address").Description("Selection, clipboard and editing history work natively.")}
	case "textarea":
		nodes = []Element{Field(Textarea().ID("demo-textarea").Placeholder("Type a longer message…").OnChange(changed).Height(Px(160))).ID("demo-field").Label("Your message")}
	case "slider":
		nodes = []Element{Slider().ID("demo-slider").Position(40).OnChange(func(v float64) { c.status(fmt.Sprintf("Value: %.0f", v)) }).Height(Px(24)).Width(Percent(80)).NoShrink()}
	case "select":
		nodes = []Element{Select().ID("demo-select").Placeholder("Choose a language").Options(options).OnChange(changed)}
	case "native-select":
		nodes = []Element{NewNativeSelect(NativeSelectProps{Placeholder: "Choose a language", Options: options, OnChange: changed}).ID("demo-native-select")}
	case "radio-group":
		nodes = []Element{NewRadioGroup(RadioGroupProps{Options: choices, Value: "personal", OnChange: changed}).ID("demo-radio")}
	case "toggle-group":
		nodes = []Element{NewToggleGroup(ToggleGroupProps{Options: choices, Multiple: true, Variant: Outline, OnChange: func(v []string) { c.status(fmt.Sprint(v)) }}).ID("demo-group")}
	case "input-otp":
		nodes = []Element{NewInputOTP(InputOTPProps{Options: InputOTPOptions{Groups: []int{3, 3}, Pattern: OTPDigits, OnComplete: func(v string) { c.status("Complete: " + v) }}, OnChange: changed}).ID("demo-otp")}
	case "number-input":
		units := []NumberUnit{{Value: "px", Precision: 2, Factor: 1}, {Value: "%", Precision: 2}, {Value: "rem", Step: .1, Precision: 3, Factor: 16}}
		nodes = []Element{
			NewNumberInput(NumberInputOptions{Value: NumberValue{Number: 240, Unit: "px"}, Units: units, Keywords: []string{"auto"}, Label: "Width", Min: NumberLimit(0),
				OnCommit: func(v NumberValue) { c.status(v.String()) }}).ID("demo-number").Width(Px(220)),
			NewNumberInput(NumberInputOptions{Value: NumberValue{Number: .3}, Suffix: "s", Step: .05, Label: "Duration", Min: NumberLimit(0),
				OnCommit: func(v NumberValue) { c.status(v.String()) }}).ID("demo-number-time").Width(Px(220)),
		}
	case "input-group":
		nodes = []Element{NewInputGroup(NewInputGroupAddon(InputGroupAddonOptions{}, NewInputGroupText("https://").ID("demo-prefix")).ID("demo-addon"), Input().ID("demo-input").Placeholder("example.com").OnChange(changed), NewInputGroupAddon(InputGroupAddonOptions{Align: InputGroupInlineEnd}, NewInputGroupButton("Go", InputGroupButtonProps{ButtonProps: ButtonProps{Variant: Secondary, OnClick: c.report("Address submitted")}}).ID("demo-go")).ID("demo-end")).ID("demo-inputgroup")}
	case "combobox":
		nodes = []Element{NewCombobox(ComboboxProps{Placeholder: "Search a framework…", Options: ComboboxOptions{Options: []ComboboxOption{{Value: "go", Text: "Go"}, {Value: "wails", Text: "Wails"}, {Value: "ebiten", Text: "Ebitengine"}}, ShowClear: true, AutoHighlight: true}, OnChange: func(v ComboboxSelection) { changed(v.Text) }}).ID("demo-combobox")}
	case "field":
		nodes = []Element{Field(Input().ID("demo-name").OnChange(func(v string) {
			message := ""
			if len([]rune(v)) < 3 {
				message = "Use at least three characters."
			}
			_ = c.UI.SetFieldError("demo-field", message)
		})).ID("demo-field").Label("Username").Description("At least three characters.").Required()}
	case "label":
		nodes = []Element{NewLabel("A visible label").ID("demo-label"), Input().ID("demo-input").Placeholder("Labels stay visible while you type")}
	case "date-picker":
		nodes = []Element{NewDatePicker(DatePickerProps{Options: DatePickerOptions{Calendar: CalendarOptions{Today: time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC)}}, OnChange: func(v CalendarSelection) { c.status(fmt.Sprint(v.Dates)) }}).ID("demo-date")}
	case "calendar":
		nodes = []Element{NewCalendar(CalendarProps{Options: CalendarOptions{Today: time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC), Mode: CalendarRange, FixedWeeks: true}, OnChange: func(v CalendarSelection) { c.status(fmt.Sprint(v.Dates)) }}).ID("demo-calendar")}
		nodes = append(nodes, NewLabel("Month, year and week numbers").ID("calendar-controls-label"),
			NewCalendarControls(CalendarControlsProps{StartYear: 2020, EndYear: 2030, CalendarProps: CalendarProps{
				Options:       CalendarOptions{Today: time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC), ShowWeekNumbers: true, ISOWeek: true},
				OnChange:      func(value CalendarSelection) { c.status(fmt.Sprint(value.Dates)) },
				OnMonthChange: func(month time.Time) { c.status(month.Format("January 2006")) },
			}}).ID("demo-calendar-controls").WithFlex(FlexStyle{Direction: Column, Gap: 8, Width: Px(280), NoShrink: true, AlignSelf: AlignStart}))
	default:
		return false, nil
	}
	return true, c.add(nodes...)
}

func (c *ComponentCatalog) contentExample(id string) (bool, error) {
	var nodes []Element
	switch id {
	case "alert":
		nodes = []Element{NewAlert("Your changes are saved", AlertProps{Description: "This alert is rendered with native shapes and text.", Icon: "check"}).ID("demo-alert")}
	case "badge":
		for i, v := range []Variant{Default, Secondary, Outline, Destructive} {
			nodes = append(nodes, NewBadge("Badge", v).ID(fmt.Sprintf("demo-badge-%d", i)))
		}
	case "avatar":
		nodes = []Element{NewAvatar(AvatarProps{Fallback: "CN"}).ID("demo-avatar").WithBounds(Rect{W: 64, H: 64})}
	case "card":
		nodes = []Element{Card(NewTypography("Create a workspace", TypographyProps{Style: Heading3}).ID("demo-heading"), NewTypography("Cards contain real controls with independent state.", TypographyProps{}).ID("demo-description"), Input().ID("demo-name").Placeholder("Workspace name"), Button("Create workspace").ID("demo-create").OnClick(c.report("Workspace action invoked"))).ID("demo-card")}
	case "aspect-ratio":
		nodes = []Element{NewAspectRatio(16.0/9, Card(NewTypography("16 : 9", TypographyProps{Style: Heading1}).ID("demo-ratio-label")).ID("demo-surface")).ID("demo-ratio").WithFlex(FlexStyle{Width: Percent(100), AspectRatio: 16.0 / 9, NoShrink: true})}
	case "empty":
		nodes = []Element{NewEmpty("No projects yet", EmptyProps{Description: "Create a project to get started.", Icon: "info"}).ID("demo-empty"), Button("Create project").ID("demo-create").OnClick(c.report("Create project clicked"))}
	case "item":
		nodes = []Element{NewItem("Documentation", ItemProps{Description: "Native components with typed Go APIs.", Icon: "info", Variant: Outline}).ID("demo-item"), Button("Open item").ID("demo-action").Variant(Outline).OnClick(c.report("Item opened"))}
	case "kbd":
		nodes = []Element{FlexRow(NewKbd("Ctrl").ID("demo-control"), NewKbd("K").ID("demo-key")).ID("demo-keys").Gap(4)}
	case "progress":
		progress := NewProgress(.45).ID("demo-progress").Height(Px(8)).NoShrink()
		nodes = []Element{progress, Slider().ID("demo-adjust").Position(45).OnChange(func(v float64) { progress.Widget.Value = v / 100; c.status(fmt.Sprintf("Progress: %.0f%%", v)) })}
	case "separator":
		nodes = []Element{Text("Section one").ID("demo-before"), NewSeparator().ID("demo-separator").Height(Px(1)).NoShrink(), Text("Section two").ID("demo-after")}
	case "skeleton":
		nodes = []Element{NewSkeleton().ID("demo-avatar-placeholder").WithBounds(Rect{W: 48, H: 48}), NewSkeleton().ID("demo-line-one").WithBounds(Rect{W: 280, H: 18}), NewSkeleton().ID("demo-line-two").WithBounds(Rect{W: 220, H: 18})}
	case "spinner":
		nodes = []Element{NewSpinner().ID("demo-spinner").WithBounds(Rect{W: 32, H: 32}), Text("Loading…").ID("demo-loading")}
	case "status-dot":
		agent := func(id string, dot StatusDotProps, name, state string) Element {
			return FlexRow(NewStatusDot(dot).ID("demo-dot-"+id), Text(name).ID("demo-agent-name-"+id).Weight(500), NewText(state, TextProps{Truncate: true}).ID("demo-agent-state-"+id).Muted()).ID("demo-agent-" + id).Gap(8).Align(AlignCenter).NoShrink()
		}
		var running *StatusDot
		first := agent("claude", StatusDotProps{Tone: ToneWarning, Pulse: true, Label: "Running"}, "Claude Code", "Running · editing config.go")
		first.Children[0] = first.Children[0].Into(&running)
		nodes = []Element{first,
			agent("codex", StatusDotProps{Tone: ToneSuccess, Label: "Idle"}, "Codex", "Idle · waiting for a prompt"),
			agent("review", StatusDotProps{Tone: ToneDestructive, Label: "Error"}, "Review", "Failed · exit status 1"),
			agent("deploy", StatusDotProps{Tone: ToneMuted, Label: "Offline"}, "Deploy", "Offline"),
			Button("Finish run").ID("demo-dot-toggle").Variant(Outline).OnClick(func() {
				if running.Pulse() {
					running.SetPulse(false)
					running.SetTone(ToneSuccess)
					running.SetLabel("Idle")
					c.status("Claude Code is idle")
				} else {
					running.SetPulse(true)
					running.SetTone(ToneWarning)
					running.SetLabel("Running")
					c.status("Claude Code is running")
				}
			})}
	case "typography":
		for i, style := range []TypographyStyle{Heading1, Heading2, Heading3, Heading4, Lead, Paragraph, MutedText, Blockquote, InlineCode, CodeBlock} {
			nodes = append(nodes, NewTypography("The quick brown fox jumps over the lazy dog.", TypographyProps{Style: style}).ID(fmt.Sprintf("demo-type-%d", i)))
		}
	case "direction":
		nodes = []Element{NewTypography("Directional groups reverse row flow and logical spacing.", TypographyProps{}).ID("demo-direction-info"), NewDirection(RightToLeft, FlexRow(Button("First").ID("demo-first"), Button("Second").ID("demo-second"), Button("Third").ID("demo-third")).ID("demo-rtl-row").Gap(12)).ID("demo-rtl")}
	case "bubble":
		nodes = []Element{NewBubble("A native conversation bubble.", BubbleProps{Variant: BubbleSecondary}).ID("demo-received"), NewBubble("With working reactions.", BubbleProps{End: true, Reactions: []BubbleReaction{{Label: "Like", Count: 3, OnChange: func(v bool) { c.status(fmt.Sprintf("Reaction selected: %t", v)) }}}}).ID("demo-sent")}
	case "message":
		nodes = []Element{NewMessage("Could you review this component?", MessageProps{Role: MessageUser, Initials: "ME", Author: "You", Status: "Delivered"}).ID("demo-message-one"), NewMessage("Yes. The controls here are live native Go widgets.", MessageProps{Author: "Teammate", Initials: "CN", Actions: []MessageAction{{Label: "Reply", OnClick: c.report("Reply selected")}, {Label: "Copy", OnClick: func() {
			if c.UI.Clipboard != nil {
				_ = c.UI.Clipboard.WriteText("The controls here are live native Go widgets.")
			}
		}}}}).ID("demo-message-two")}
	case "marker":
		nodes = []Element{NewMarker("Today", MarkerProps{}).ID("demo-day"), NewMarker("Unread messages", MarkerProps{Unread: true, Description: "New activity starts here."}).ID("demo-unread")}
	case "attachment":
		nodes = []Element{NewAttachment("report.pdf", AttachmentProps{Description: "PDF · 2.4 MB", Status: AttachmentDone, OnOpen: c.report("Open attachment requested"), OnRemove: func() { _ = c.UI.Remove("demo-attachment"); c.status("Attachment removed") }}).ID("demo-attachment"), NewAttachment("design-assets.zip", AttachmentProps{Description: "Uploading · 60%", Status: AttachmentUploading, Progress: .6}).ID("demo-upload"), Slider().ID("demo-upload-progress").Position(60).OnChange(func(v float64) {
			status := AttachmentUploading
			if v == 100 {
				status = AttachmentDone
			}
			_ = c.UI.SetAttachmentState("demo-upload", status, v/100, fmt.Sprintf("Upload progress: %.0f%%", v))
		})}
	default:
		return false, nil
	}
	return true, c.add(nodes...)
}

func (c *ComponentCatalog) groupExample(id string) (bool, error) {
	var nodes []Element
	switch id {
	case "accordion":
		nodes = []Element{Accordion().ID("demo-accordion").Collapsible().
			Section("native", "Is this a browser?").SectionDescription("No. Widgets use native GPU shapes, text and retained Go state.").
			Section("keyboard", "Can I use the keyboard?", Input().ID("demo-answer").Placeholder("Try typing here"))}
	case "tabs":
		nodes = []Element{Tabs().ID("demo-tabs").
			Tab("account", "Account", Field(Input().ID("demo-displayname").Value("Alex")).ID("demo-account").Label("Display name")).
			Tab("security", "Security", Switch().ID("demo-security").Checked())}
	case "button-group":
		nodes = []Element{NewButtonGroup(ButtonGroupOptions{}, Button("Undo").ID("demo-undo").Variant(Outline).OnClick(c.report("Undo invoked")), NewButtonGroupSeparator(ButtonGroupSeparatorOptions{}).ID("demo-button-rule"), Button("Redo").ID("demo-redo").Variant(Outline).OnClick(c.report("Redo invoked"))).ID("demo-buttons"),
			// a split button: the menu's half shows only an icon, so it is named
			NewButtonGroup(ButtonGroupOptions{}, Button("Save").ID("demo-save").OnClick(c.report("Save invoked")),
				NewDropdownMenu("", DropdownMenuProps{Options: []SelectOption{{Value: "as", Label: "Save As…"}, {Value: "copy", Label: "Save a Copy"}},
					OnAction: func(v string) { c.status("Save: " + v) }}).ID("demo-save-more").Icon("chevron-down").AccessibleName("More ways to save")).ID("demo-split")}
	case "breadcrumb":
		nodes = []Element{NewBreadcrumb(BreadcrumbProps{Items: []BreadcrumbItem{{Value: "home", Text: "Home"}, {Value: "components", Text: "Components"}, {Value: "current", Text: "Breadcrumb", Current: true}}, OnNavigate: func(v string) { c.status("Navigate: " + v) }}).ID("demo-breadcrumb")}
	case "pagination":
		nodes = []Element{NewPagination(PaginationProps{Pages: 8, OnChange: func(v int) { c.status(fmt.Sprintf("Page %d", v)) }}).ID("demo-pagination")}
	case "collapsible":
		nodes = []Element{NewCollapsible(CollapsibleProps{}, Button("Toggle details").ID("demo-collapse-trigger").Trigger("demo-collapse").Variant(Outline), NewCollapsibleContent(NewTypography("This content retains its state while closed.", TypographyProps{}).ID("demo-collapse-text"), Input().ID("demo-retained").Placeholder("Your text survives closing")).ID("demo-collapse-content")).ID("demo-collapse")}
	case "resizable":
		nodes = []Element{NewResizable(ResizableProps{Options: ResizableOptions{WithHandle: true}}, Card(Text("Drag the divider").ID("demo-panel-a")).ID("demo-panel-one"), Card(Input().ID("demo-panel-input").Placeholder("Or focus it and use arrows")).ID("demo-panel-two")).ID("demo-resize").Fluid().Height(Px(280)).NoShrink()}
	case "carousel":
		var slides []Element
		for i := 0; i < 5; i++ {
			slides = append(slides, Card(NewTypography(fmt.Sprintf("Slide %d", i+1), TypographyProps{Style: Heading1}).ID(fmt.Sprintf("demo-slide-label-%d", i))).ID(fmt.Sprintf("demo-slide-%d", i)))
		}
		nodes = []Element{NewCarousel(CarouselProps{OnChange: func(v CarouselState) { c.status(fmt.Sprintf("Slide %d", v.Index+1)) }}, slides...).ID("demo-carousel").Height(Px(260)).Fluid().NoShrink()}
	case "scroll-area":
		content := FlexColumn().ID("demo-scroll-content").Gap(12).Width(Px(850)).Padding(12)
		for i := 0; i < 25; i++ {
			content = content.WithChildren(Button(fmt.Sprintf("Scrollable row %02d — keyboard focus reveals this row", i+1)).ID(fmt.Sprintf("demo-row-%d", i)).Variant(Ghost).OnClick(c.report("Scrollable row clicked")))
		}
		nodes = []Element{ScrollArea(content).ID("demo-scroll").Variant(Outline).Height(Px(360)).Fluid().NoShrink()}
	default:
		return false, nil
	}
	return true, c.add(nodes...)
}

func (c *ComponentCatalog) overlayExample(id string) (bool, error) {
	app := c.UI
	options := []SelectOption{{Value: "new", Label: "New file", Shortcut: "Ctrl+N"}, {Value: "save", Label: "Save", Shortcut: "Ctrl+S"}, {Value: "sep", Kind: MenuSeparator}, {Value: "sidebar", Label: "Show sidebar", Kind: MenuCheckbox, Checked: true}, {Value: "more", Label: "More", Children: []SelectOption{{Value: "settings", Label: "Settings"}, {Value: "about", Label: "About"}}}}
	switch id {
	case "dropdown-menu":
		return true, c.add(NewDropdownMenu("Open menu", DropdownMenuProps{Options: options, Variant: Outline, OnAction: func(v string) { c.status("Selected: " + v) }}).ID("demo-menu"))
	case "context-menu":
		return true, c.add(NewContextMenu(ContextMenuProps{Options: options, OnAction: func(v string) { c.status("Selected: " + v) }}, Text("Right-click here, or focus and press Shift+F10").ID("demo-context-hint")).ID("demo-context").WithBounds(Rect{W: 500, H: 200}))
	case "tooltip":
		return true, c.tooltipExample()
	case "hover-card":
		return true, c.add(Button("@shadcn").ID("demo-hover-anchor").Variant(Link), HoverCard().ID("demo-hover").Title("Native components").Description("Hover cards preserve the same native text and input paths.").Anchor("demo-hover-anchor"))
	case "dialog", "alert-dialog", "sheet", "popover":
		close := Button("Done").ID("demo-close").CloseTarget("demo-overlay").OnClick(c.report("Dialog action completed"))
		content := FlexColumn(Input().ID("demo-overlay-input").Placeholder("A real native input"), close).ID("demo-overlay-content").Gap(12).Width(Px(280)).WithBounds(Rect{X: 24, Y: 100})
		var overlay Element
		switch id {
		case "dialog":
			overlay = Dialog(content).ID("demo-overlay").Title("Edit profile").Description("Changes are held in Go widget state.").ContentID("demo-overlay-content")
		case "alert-dialog":
			overlay = AlertDialog(content).ID("demo-overlay").Title("Continue with this action?").Description("A modal confirmation with keyboard focus management.").CancelID("demo-close").WithBounds(Rect{W: 440, H: 300})
		case "sheet":
			overlay = Sheet(content).ID("demo-overlay").Title("Settings").Description("An independently scrollable side panel.").Edge(SheetRight).Extent(380)
		case "popover":
			overlay = NewPopover(PopoverProps{Title: "Dimensions", Description: "Edit the value below.", Options: PopoverOptions{AnchorID: "demo-open", Align: PopoverStart, CollisionPadding: 8}}, content).ID("demo-overlay").WithBounds(Rect{W: 360, H: 240})
		}
		return true, c.add(Button("Open "+id).ID("demo-open").Trigger("demo-overlay").Variant(Outline), overlay)
	case "menubar":
		_, err := app.AddMenubar(MenubarOptions{ID: "demo-menubar", Parent: "catalog-page", Menus: []MenubarMenu{{ID: "file", Label: "File", Items: options}, {ID: "edit", Label: "Edit", Items: []SelectOption{{Value: "undo", Label: "Undo"}, {Value: "redo", Label: "Redo"}}}, {ID: "view", Label: "View", Items: []SelectOption{{Value: "zoom", Label: "Zoom in"}}}}, OnAction: func(v string) { c.status("Action: " + v) }})
		return true, err
	case "navigation-menu":
		_, err := app.AddNavigationMenu(NavigationMenuOptions{ID: "demo-navigation", Parent: "catalog-page", Items: []NavigationItem{{ID: "getting-started", Label: "Getting started", Content: []Element{NewTypography("Build native interfaces", TypographyProps{Style: Heading3}).ID("demo-nav-heading"), Button("Installation").ID("demo-nav-install").Variant(Ghost).OnClick(c.report("Installation selected")), Button("Usage").ID("demo-nav-usage").Variant(Ghost).OnClick(c.report("Usage selected"))}}, {ID: "components", Label: "Components", Content: []Element{Input().ID("demo-nav-search").Placeholder("Search inside a real popup")}}, {ID: "docs", Label: "Documentation", OnClick: c.report("Documentation selected")}}})
		return true, err
	case "drawer":
		drawer, err := app.AddDrawer(DrawerOptions{ID: "demo-drawer", Parent: "catalog-page", Title: "Move goal", Description: "Drag the handle or use its arrow keys to choose a snap point.", Content: []Element{NewTypography("The drawer contains native controls and a separate scroll area.", TypographyProps{}).ID("demo-drawer-copy"), Slider().ID("demo-drawer-slider").Position(65)}, Footer: []Element{Button("Done").ID("demo-drawer-close").CloseTarget("demo-drawer")}})
		if err != nil {
			return true, err
		}
		return true, c.add(Button("Open drawer").ID("demo-drawer-open").Variant(Outline).OnClick(func() { _ = drawer.Open() }))
	case "toast":
		return true, c.add(Button("Show notification").ID("demo-toast").OnClick(func() {
			_, err := c.toaster.Add(ToastOptions{Title: "Changes saved", Description: "This notification expires after five seconds. Hover to pause.", ActionLabel: "Undo", OnAction: c.report("Undo notification action invoked")})
			if err != nil {
				c.status(err.Error())
			}
		}), Button("Show error").ID("demo-toast-error").Variant(Destructive).OnClick(func() {
			_, _ = c.toaster.Add(ToastOptions{Title: "Something went wrong", Description: "Errors include a readable explanation.", Variant: Destructive})
		}))
	default:
		return false, nil
	}
}

func (c *ComponentCatalog) tooltipExample() error {
	delay := 600 * time.Millisecond
	return c.add(
		Button("Hover or focus me").ID("demo-tooltip").Variant(Outline).WithTooltip("Move onto this tooltip; Escape dismisses it"),
		Button("Delayed tooltip").ID("demo-tooltip-delayed").Variant(Outline).WithTooltip("Opens after 600ms; keyboard focus is immediate").WithTooltipOptions(TooltipOptions{OpenDelay: &delay}),
		Button("Wrapped tooltip").ID("demo-tooltip-wrapped").Variant(Outline).
			WithTooltip("Native text wraps to keep every word readable when the available width changes.").WithTooltipOptions(TooltipOptions{MaxWidth: 220, CollisionPadding: 8}),
		Button("Save changes").ID("demo-tooltip-rich").Variant(Outline).WithTooltipOptions(TooltipOptions{MaxWidth: 220, CollisionPadding: 8}).WithTooltipContent(
			Text("Save changes").ID("demo-tooltip-title").FontSize(12).Weight(600).Height(Px(16)),
			NewTypography("Keep your work safe while you move between projects.", TypographyProps{Style: SmallText}).ID("demo-tooltip-body"),
			FlexRow(
				Text("Shortcut").ID("demo-tooltip-label").FontSize(12).Height(Px(16)), NewKbd("Ctrl+S").ID("demo-tooltip-key")).ID("demo-tooltip-shortcut").Gap(8).Align(AlignCenter),
		),
	)
}
