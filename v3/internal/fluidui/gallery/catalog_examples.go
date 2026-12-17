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
			nodes = append(nodes, Button(fmt.Sprintf("demo-button-%d", i), string(variant)+" button").Variant(variant).OnClick(c.report("Button activated")))
		}
		nodes = append(nodes, Button("demo-disabled", "Disabled").Disabled())
	case "checkbox":
		nodes = []Element{Field("demo-field", Checkbox("demo-checkbox").OnChange(checked)).Label("Accept the terms").Description("Tab to focus, Space to toggle.")}
	case "switch":
		nodes = []Element{Field("demo-field", Switch("demo-switch").OnChange(checked)).Label("Airplane mode")}
	case "toggle":
		nodes = []Element{Toggle("demo-toggle", "Bold").Variant(Outline).OnChange(checked)}
	case "input":
		nodes = []Element{Field("demo-field", Input("demo-input").Placeholder("name@example.com").OnChange(changed)).Label("Email address").Description("Selection, clipboard and editing history work natively.")}
	case "textarea":
		nodes = []Element{Field("demo-field", Textarea("demo-textarea").Placeholder("Type a longer message…").OnChange(changed).Height(Px(160))).Label("Your message")}
	case "slider":
		nodes = []Element{Slider("demo-slider").Position(40).OnChange(func(v float64) { c.status(fmt.Sprintf("Value: %.0f", v)) }).Height(Px(24)).Width(Percent(80)).NoShrink()}
	case "select":
		nodes = []Element{Select("demo-select").Placeholder("Choose a language").Options(options).OnChange(changed)}
	case "native-select":
		nodes = []Element{NewNativeSelect("demo-native-select", NativeSelectProps{Placeholder: "Choose a language", Options: options, OnChange: changed})}
	case "radio-group":
		nodes = []Element{NewRadioGroup("demo-radio", RadioGroupProps{Options: choices, Value: "personal", OnChange: changed})}
	case "toggle-group":
		nodes = []Element{NewToggleGroup("demo-group", ToggleGroupProps{Options: choices, Multiple: true, Variant: Outline, OnChange: func(v []string) { c.status(fmt.Sprint(v)) }})}
	case "input-otp":
		nodes = []Element{NewInputOTP("demo-otp", InputOTPProps{Options: InputOTPOptions{Groups: []int{3, 3}, Pattern: OTPDigits, OnComplete: func(v string) { c.status("Complete: " + v) }}, OnChange: changed})}
	case "number-input":
		units := []NumberUnit{{Value: "px", Precision: 2, Factor: 1}, {Value: "%", Precision: 2}, {Value: "rem", Step: .1, Precision: 3, Factor: 16}}
		nodes = []Element{
			NewNumberInput("demo-number", NumberInputOptions{Value: NumberValue{Number: 240, Unit: "px"}, Units: units, Keywords: []string{"auto"}, Label: "Width", Min: NumberLimit(0),
				OnCommit: func(v NumberValue) { c.status(v.String()) }}).Width(Px(220)),
			NewNumberInput("demo-number-time", NumberInputOptions{Value: NumberValue{Number: .3}, Suffix: "s", Step: .05, Label: "Duration", Min: NumberLimit(0),
				OnCommit: func(v NumberValue) { c.status(v.String()) }}).Width(Px(220)),
		}
	case "input-group":
		nodes = []Element{NewInputGroup("demo-inputgroup", NewInputGroupAddon("demo-addon", InputGroupAddonOptions{}, NewInputGroupText("demo-prefix", "https://")), Input("demo-input").Placeholder("example.com").OnChange(changed), NewInputGroupAddon("demo-end", InputGroupAddonOptions{Align: InputGroupInlineEnd}, NewInputGroupButton("demo-go", "Go", InputGroupButtonProps{ButtonProps: ButtonProps{Variant: Secondary, OnClick: c.report("Address submitted")}})))}
	case "combobox":
		nodes = []Element{NewCombobox("demo-combobox", ComboboxProps{Placeholder: "Search a framework…", Options: ComboboxOptions{Options: []ComboboxOption{{Value: "go", Text: "Go"}, {Value: "wails", Text: "Wails"}, {Value: "ebiten", Text: "Ebitengine"}}, ShowClear: true, AutoHighlight: true}, OnChange: func(v ComboboxSelection) { changed(v.Text) }})}
	case "field":
		nodes = []Element{Field("demo-field", Input("demo-name").OnChange(func(v string) {
			message := ""
			if len([]rune(v)) < 3 {
				message = "Use at least three characters."
			}
			_ = c.UI.SetFieldError("demo-field", message)
		})).Label("Username").Description("At least three characters.").Required()}
	case "label":
		nodes = []Element{NewLabel("demo-label", "A visible label"), Input("demo-input").Placeholder("Labels stay visible while you type")}
	case "date-picker":
		nodes = []Element{NewDatePicker("demo-date", DatePickerProps{Options: DatePickerOptions{Calendar: CalendarOptions{Today: time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC)}}, OnChange: func(v CalendarSelection) { c.status(fmt.Sprint(v.Dates)) }})}
	case "calendar":
		nodes = []Element{NewCalendar("demo-calendar", CalendarProps{Options: CalendarOptions{Today: time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC), Mode: CalendarRange, FixedWeeks: true}, OnChange: func(v CalendarSelection) { c.status(fmt.Sprint(v.Dates)) }})}
		nodes = append(nodes, NewLabel("calendar-controls-label", "Month, year and week numbers"),
			NewCalendarControls("demo-calendar-controls", CalendarControlsProps{StartYear: 2020, EndYear: 2030, CalendarProps: CalendarProps{
				Options:       CalendarOptions{Today: time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC), ShowWeekNumbers: true, ISOWeek: true},
				OnChange:      func(value CalendarSelection) { c.status(fmt.Sprint(value.Dates)) },
				OnMonthChange: func(month time.Time) { c.status(month.Format("January 2006")) },
			}}).WithFlex(FlexStyle{Direction: Column, Gap: 8, Width: Px(280), NoShrink: true, AlignSelf: AlignStart}))
	default:
		return false, nil
	}
	return true, c.add(nodes...)
}

func (c *ComponentCatalog) contentExample(id string) (bool, error) {
	var nodes []Element
	switch id {
	case "alert":
		nodes = []Element{NewAlert("demo-alert", "Your changes are saved", AlertProps{Description: "This alert is rendered with native shapes and text.", Icon: "check"})}
	case "badge":
		for i, v := range []Variant{Default, Secondary, Outline, Destructive} {
			nodes = append(nodes, NewBadge(fmt.Sprintf("demo-badge-%d", i), "Badge", v))
		}
	case "avatar":
		nodes = []Element{NewAvatar("demo-avatar", AvatarProps{Fallback: "CN"}).WithBounds(Rect{W: 64, H: 64})}
	case "card":
		nodes = []Element{Card("demo-card", NewTypography("demo-heading", "Create a workspace", TypographyProps{Style: Heading3}), NewTypography("demo-description", "Cards contain real controls with independent state.", TypographyProps{}), Input("demo-name").Placeholder("Workspace name"), Button("demo-create", "Create workspace").OnClick(c.report("Workspace action invoked")))}
	case "aspect-ratio":
		nodes = []Element{NewAspectRatio("demo-ratio", 16.0/9, Card("demo-surface", NewTypography("demo-ratio-label", "16 : 9", TypographyProps{Style: Heading1}))).WithFlex(FlexStyle{Width: Percent(100), AspectRatio: 16.0 / 9, NoShrink: true})}
	case "empty":
		nodes = []Element{NewEmpty("demo-empty", "No projects yet", EmptyProps{Description: "Create a project to get started.", Icon: "info"}), Button("demo-create", "Create project").OnClick(c.report("Create project clicked"))}
	case "item":
		nodes = []Element{NewItem("demo-item", "Documentation", ItemProps{Description: "Native components with typed Go APIs.", Icon: "info", Variant: Outline}), Button("demo-action", "Open item").Variant(Outline).OnClick(c.report("Item opened"))}
	case "kbd":
		nodes = []Element{FlexRow("demo-keys", NewKbd("demo-control", "Ctrl"), NewKbd("demo-key", "K")).Gap(4)}
	case "progress":
		progress := NewProgress("demo-progress", .45).Height(Px(8)).NoShrink()
		nodes = []Element{progress, Slider("demo-adjust").Position(45).OnChange(func(v float64) { progress.Widget.Value = v / 100; c.status(fmt.Sprintf("Progress: %.0f%%", v)) })}
	case "separator":
		nodes = []Element{Text("demo-before", "Section one"), NewSeparator("demo-separator").Height(Px(1)).NoShrink(), Text("demo-after", "Section two")}
	case "skeleton":
		nodes = []Element{NewSkeleton("demo-avatar-placeholder").WithBounds(Rect{W: 48, H: 48}), NewSkeleton("demo-line-one").WithBounds(Rect{W: 280, H: 18}), NewSkeleton("demo-line-two").WithBounds(Rect{W: 220, H: 18})}
	case "spinner":
		nodes = []Element{NewSpinner("demo-spinner").WithBounds(Rect{W: 32, H: 32}), Text("demo-loading", "Loading…")}
	case "status-dot":
		agent := func(id string, dot StatusDotProps, name, state string) Element {
			return FlexRow("demo-agent-"+id, NewStatusDot("demo-dot-"+id, dot), Text("demo-agent-name-"+id, name).Weight(500), NewText("demo-agent-state-"+id, state, TextProps{Truncate: true}).Muted()).Gap(8).Align(AlignCenter).NoShrink()
		}
		var running *StatusDot
		first := agent("claude", StatusDotProps{Tone: ToneWarning, Pulse: true, Label: "Running"}, "Claude Code", "Running · editing config.go")
		first.Children[0] = first.Children[0].Into(&running)
		nodes = []Element{first,
			agent("codex", StatusDotProps{Tone: ToneSuccess, Label: "Idle"}, "Codex", "Idle · waiting for a prompt"),
			agent("review", StatusDotProps{Tone: ToneDestructive, Label: "Error"}, "Review", "Failed · exit status 1"),
			agent("deploy", StatusDotProps{Tone: ToneMuted, Label: "Offline"}, "Deploy", "Offline"),
			Button("demo-dot-toggle", "Finish run").Variant(Outline).OnClick(func() {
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
			nodes = append(nodes, NewTypography(fmt.Sprintf("demo-type-%d", i), "The quick brown fox jumps over the lazy dog.", TypographyProps{Style: style}))
		}
	case "direction":
		nodes = []Element{NewTypography("demo-direction-info", "Directional groups reverse row flow and logical spacing.", TypographyProps{}), NewDirection("demo-rtl", RightToLeft, FlexRow("demo-rtl-row", Button("demo-first", "First"), Button("demo-second", "Second"), Button("demo-third", "Third")).Gap(12))}
	case "bubble":
		nodes = []Element{NewBubble("demo-received", "A native conversation bubble.", BubbleProps{Variant: BubbleSecondary}), NewBubble("demo-sent", "With working reactions.", BubbleProps{End: true, Reactions: []BubbleReaction{{Label: "Like", Count: 3, OnChange: func(v bool) { c.status(fmt.Sprintf("Reaction selected: %t", v)) }}}})}
	case "message":
		nodes = []Element{NewMessage("demo-message-one", "Could you review this component?", MessageProps{Role: MessageUser, Initials: "ME", Author: "You", Status: "Delivered"}), NewMessage("demo-message-two", "Yes. The controls here are live native Go widgets.", MessageProps{Author: "Teammate", Initials: "CN", Actions: []MessageAction{{Label: "Reply", OnClick: c.report("Reply selected")}, {Label: "Copy", OnClick: func() {
			if c.UI.Clipboard != nil {
				_ = c.UI.Clipboard.WriteText("The controls here are live native Go widgets.")
			}
		}}}})}
	case "marker":
		nodes = []Element{NewMarker("demo-day", "Today", MarkerProps{}), NewMarker("demo-unread", "Unread messages", MarkerProps{Unread: true, Description: "New activity starts here."})}
	case "attachment":
		nodes = []Element{NewAttachment("demo-attachment", "report.pdf", AttachmentProps{Description: "PDF · 2.4 MB", Status: AttachmentDone, OnOpen: c.report("Open attachment requested"), OnRemove: func() { _ = c.UI.Remove("demo-attachment"); c.status("Attachment removed") }}), NewAttachment("demo-upload", "design-assets.zip", AttachmentProps{Description: "Uploading · 60%", Status: AttachmentUploading, Progress: .6}), Slider("demo-upload-progress").Position(60).OnChange(func(v float64) {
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
		nodes = []Element{Accordion("demo-accordion").Collapsible().
			Section("native", "Is this a browser?").SectionDescription("No. Widgets use native GPU shapes, text and retained Go state.").
			Section("keyboard", "Can I use the keyboard?", Input("demo-answer").Placeholder("Try typing here"))}
	case "tabs":
		nodes = []Element{Tabs("demo-tabs").
			Tab("account", "Account", Field("demo-account", Input("demo-displayname").Value("Alex")).Label("Display name")).
			Tab("security", "Security", Switch("demo-security").Checked())}
	case "button-group":
		nodes = []Element{NewButtonGroup("demo-buttons", ButtonGroupOptions{}, Button("demo-undo", "Undo").Variant(Outline).OnClick(c.report("Undo invoked")), NewButtonGroupSeparator("demo-button-rule", ButtonGroupSeparatorOptions{}), Button("demo-redo", "Redo").Variant(Outline).OnClick(c.report("Redo invoked"))),
			// a split button: the menu's half shows only an icon, so it is named
			NewButtonGroup("demo-split", ButtonGroupOptions{}, Button("demo-save", "Save").OnClick(c.report("Save invoked")),
				NewDropdownMenu("demo-save-more", "", DropdownMenuProps{Options: []SelectOption{{Value: "as", Label: "Save As…"}, {Value: "copy", Label: "Save a Copy"}},
					OnAction: func(v string) { c.status("Save: " + v) }}).Icon("chevron-down").AccessibleName("More ways to save"))}
	case "breadcrumb":
		nodes = []Element{NewBreadcrumb("demo-breadcrumb", BreadcrumbProps{Items: []BreadcrumbItem{{Value: "home", Text: "Home"}, {Value: "components", Text: "Components"}, {Value: "current", Text: "Breadcrumb", Current: true}}, OnNavigate: func(v string) { c.status("Navigate: " + v) }})}
	case "pagination":
		nodes = []Element{NewPagination("demo-pagination", PaginationProps{Pages: 8, OnChange: func(v int) { c.status(fmt.Sprintf("Page %d", v)) }})}
	case "collapsible":
		nodes = []Element{NewCollapsible("demo-collapse", CollapsibleProps{}, Button("demo-collapse-trigger", "Toggle details").Trigger("demo-collapse").Variant(Outline), NewCollapsibleContent("demo-collapse-content", NewTypography("demo-collapse-text", "This content retains its state while closed.", TypographyProps{}), Input("demo-retained").Placeholder("Your text survives closing")))}
	case "resizable":
		nodes = []Element{NewResizable("demo-resize", ResizableProps{Options: ResizableOptions{WithHandle: true}}, Card("demo-panel-one", Text("demo-panel-a", "Drag the divider")), Card("demo-panel-two", Input("demo-panel-input").Placeholder("Or focus it and use arrows"))).Fluid().Height(Px(280)).NoShrink()}
	case "carousel":
		var slides []Element
		for i := 0; i < 5; i++ {
			slides = append(slides, Card(fmt.Sprintf("demo-slide-%d", i), NewTypography(fmt.Sprintf("demo-slide-label-%d", i), fmt.Sprintf("Slide %d", i+1), TypographyProps{Style: Heading1})))
		}
		nodes = []Element{NewCarousel("demo-carousel", CarouselProps{OnChange: func(v CarouselState) { c.status(fmt.Sprintf("Slide %d", v.Index+1)) }}, slides...).Height(Px(260)).Fluid().NoShrink()}
	case "scroll-area":
		content := FlexColumn("demo-scroll-content").Gap(12).Width(Px(850)).Padding(12)
		for i := 0; i < 25; i++ {
			content = content.WithChildren(Button(fmt.Sprintf("demo-row-%d", i), fmt.Sprintf("Scrollable row %02d — keyboard focus reveals this row", i+1)).Variant(Ghost).OnClick(c.report("Scrollable row clicked")))
		}
		nodes = []Element{ScrollArea("demo-scroll", content).Variant(Outline).Height(Px(360)).Fluid().NoShrink()}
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
		return true, c.add(NewDropdownMenu("demo-menu", "Open menu", DropdownMenuProps{Options: options, Variant: Outline, OnAction: func(v string) { c.status("Selected: " + v) }}))
	case "context-menu":
		return true, c.add(NewContextMenu("demo-context", ContextMenuProps{Options: options, OnAction: func(v string) { c.status("Selected: " + v) }}, Text("demo-context-hint", "Right-click here, or focus and press Shift+F10")).WithBounds(Rect{W: 500, H: 200}))
	case "tooltip":
		return true, c.tooltipExample()
	case "hover-card":
		return true, c.add(Button("demo-hover-anchor", "@shadcn").Variant(Link), HoverCard("demo-hover").Title("Native components").Description("Hover cards preserve the same native text and input paths.").Anchor("demo-hover-anchor"))
	case "dialog", "alert-dialog", "sheet", "popover":
		close := Button("demo-close", "Done").CloseTarget("demo-overlay").OnClick(c.report("Dialog action completed"))
		content := FlexColumn("demo-overlay-content", Input("demo-overlay-input").Placeholder("A real native input"), close).Gap(12).Width(Px(280)).WithBounds(Rect{X: 24, Y: 100})
		var overlay Element
		switch id {
		case "dialog":
			overlay = Dialog("demo-overlay", content).Title("Edit profile").Description("Changes are held in Go widget state.").ContentID("demo-overlay-content")
		case "alert-dialog":
			overlay = AlertDialog("demo-overlay", content).Title("Continue with this action?").Description("A modal confirmation with keyboard focus management.").CancelID("demo-close").WithBounds(Rect{W: 440, H: 300})
		case "sheet":
			overlay = Sheet("demo-overlay", content).Title("Settings").Description("An independently scrollable side panel.").Edge(SheetRight).Extent(380)
		case "popover":
			overlay = NewPopover("demo-overlay", PopoverProps{Title: "Dimensions", Description: "Edit the value below.", Options: PopoverOptions{AnchorID: "demo-open", Align: PopoverStart, CollisionPadding: 8}}, content).WithBounds(Rect{W: 360, H: 240})
		}
		return true, c.add(Button("demo-open", "Open "+id).Trigger("demo-overlay").Variant(Outline), overlay)
	case "menubar":
		_, err := app.AddMenubar(MenubarOptions{ID: "demo-menubar", Parent: "catalog-page", Menus: []MenubarMenu{{ID: "file", Label: "File", Items: options}, {ID: "edit", Label: "Edit", Items: []SelectOption{{Value: "undo", Label: "Undo"}, {Value: "redo", Label: "Redo"}}}, {ID: "view", Label: "View", Items: []SelectOption{{Value: "zoom", Label: "Zoom in"}}}}, OnAction: func(v string) { c.status("Action: " + v) }})
		return true, err
	case "navigation-menu":
		_, err := app.AddNavigationMenu(NavigationMenuOptions{ID: "demo-navigation", Parent: "catalog-page", Items: []NavigationItem{{ID: "getting-started", Label: "Getting started", Content: []Element{NewTypography("demo-nav-heading", "Build native interfaces", TypographyProps{Style: Heading3}), Button("demo-nav-install", "Installation").Variant(Ghost).OnClick(c.report("Installation selected")), Button("demo-nav-usage", "Usage").Variant(Ghost).OnClick(c.report("Usage selected"))}}, {ID: "components", Label: "Components", Content: []Element{Input("demo-nav-search").Placeholder("Search inside a real popup")}}, {ID: "docs", Label: "Documentation", OnClick: c.report("Documentation selected")}}})
		return true, err
	case "drawer":
		drawer, err := app.AddDrawer(DrawerOptions{ID: "demo-drawer", Parent: "catalog-page", Title: "Move goal", Description: "Drag the handle or use its arrow keys to choose a snap point.", Content: []Element{NewTypography("demo-drawer-copy", "The drawer contains native controls and a separate scroll area.", TypographyProps{}), Slider("demo-drawer-slider").Position(65)}, Footer: []Element{Button("demo-drawer-close", "Done").CloseTarget("demo-drawer")}})
		if err != nil {
			return true, err
		}
		return true, c.add(Button("demo-drawer-open", "Open drawer").Variant(Outline).OnClick(func() { _ = drawer.Open() }))
	case "toast":
		return true, c.add(Button("demo-toast", "Show notification").OnClick(func() {
			_, err := c.toaster.Add(ToastOptions{Title: "Changes saved", Description: "This notification expires after five seconds. Hover to pause.", ActionLabel: "Undo", OnAction: c.report("Undo notification action invoked")})
			if err != nil {
				c.status(err.Error())
			}
		}), Button("demo-toast-error", "Show error").Variant(Destructive).OnClick(func() {
			_, _ = c.toaster.Add(ToastOptions{Title: "Something went wrong", Description: "Errors include a readable explanation.", Variant: Destructive})
		}))
	default:
		return false, nil
	}
}

func (c *ComponentCatalog) tooltipExample() error {
	delay := 600 * time.Millisecond
	return c.add(
		Button("demo-tooltip", "Hover or focus me").Variant(Outline).WithTooltip("Move onto this tooltip; Escape dismisses it"),
		Button("demo-tooltip-delayed", "Delayed tooltip").Variant(Outline).WithTooltip("Opens after 600ms; keyboard focus is immediate").WithTooltipOptions(TooltipOptions{OpenDelay: &delay}),
		Button("demo-tooltip-wrapped", "Wrapped tooltip").Variant(Outline).
			WithTooltip("Native text wraps to keep every word readable when the available width changes.").WithTooltipOptions(TooltipOptions{MaxWidth: 220, CollisionPadding: 8}),
		Button("demo-tooltip-rich", "Save changes").Variant(Outline).WithTooltipOptions(TooltipOptions{MaxWidth: 220, CollisionPadding: 8}).WithTooltipContent(
			Text("demo-tooltip-title", "Save changes").FontSize(12).Weight(600).Height(Px(16)),
			NewTypography("demo-tooltip-body", "Keep your work safe while you move between projects.", TypographyProps{Style: SmallText}),
			FlexRow("demo-tooltip-shortcut",
				Text("demo-tooltip-label", "Shortcut").FontSize(12).Height(Px(16)), NewKbd("demo-tooltip-key", "Ctrl+S")).Gap(8).Align(AlignCenter),
		),
	)
}
