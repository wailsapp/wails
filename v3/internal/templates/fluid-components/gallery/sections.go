package gallery

import (
	"fmt"
	"image/color"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func (d *Demo) shell() fluidui.Element {
	menu := fluidui.NewDropdownMenu("File", fluidui.DropdownMenuProps{Variant: fluidui.Ghost, Options: []fluidui.SelectOption{{Value: "new", Label: "New document"}, {Value: "settings", Label: "Document settings…"}}, OnAction: func(v string) {
		if v == "settings" {
			_ = d.UI.OpenOverlay("settings")
		} else {
			d.status("New document selected")
		}
	}}).ID("shell-file")
	tools := []fluidui.Element{menu, fluidui.Button("Settings").ID("shell-settings").Variant(fluidui.Ghost).Trigger("settings")}
	for _, name := range []string{"Select", "Move", "Crop", "Brush", "Text"} {
		tools = append(tools, fluidui.Toggle(name).ID("tool-"+name).Pressed(name == "Select").OnChange(func(on bool) { d.status(fmt.Sprintf("%s tool: %t", name, on)) }))
	}
	return section("shell", "Window & App Shell", "Document tabs, menus and tool controls", 550, 304,
		fluidui.NewCard(fluidui.CardProps{Layout: &fluidui.FlexStyle{Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, Gap: 6, Padding: fluidui.AllEdges(8)}}, tools...).ID("app-toolbar"),
		fluidui.NewTabs(fluidui.TabsProps{Items: []fluidui.TabItem{
			{Value: "landscape", Text: "Landscape", Children: []fluidui.Element{fluidui.Textarea().ID("landscape-notes").Value("Landscape study\nA native, editable document.\nSwitch tabs: the text and selection are retained.")}},
			{Value: "portrait", Text: "Portrait", Children: []fluidui.Element{fluidui.Textarea().ID("portrait-notes").Value("Portrait notes\nUse the toolbar to explore control states.")}},
			{Value: "product", Text: "Product", Children: []fluidui.Element{fluidui.Textarea().ID("product-notes").Value("Product notes")}},
		}}).ID("documents"))
}
func (d *Demo) colors() fluidui.Element {
	return section("colors", "Colour", "Saturation and value, hue and a hex field", 280, 304,
		colorEditor("color-editor", fluidui.RGB(0x3a7bff), func(c color.NRGBA) { d.status(fmt.Sprintf("Color: #%02X%02X%02X", c.R, c.G, c.B)) }))
}
func (d *Demo) disclosures() fluidui.Element {
	return section("states", "Panel States", "Retained contents and collapsible sections", 270, 304,
		disclosure("layers", "Layers", true,
			row("layer-one", fluidui.Checkbox().ID("layer-visible").Checked(), fluidui.NewText("Background", fluidui.TextProps{Truncate: true}).ID("layer-title")),
			row("layer-two", fluidui.Checkbox().ID("layer-two-visible").Checked(), fluidui.NewText("Color adjustments", fluidui.TextProps{Truncate: true}).ID("layer-two-title"))),
		disclosure("properties", "Properties", false, fluidui.Input().ID("layer-name").Value("Background")),
		disclosure("history", "History", false, fluidui.NewText("Created document", fluidui.TextProps{Truncate: true}).ID("history-entry")))
}
func (d *Demo) buttons() fluidui.Element {
	var children []fluidui.Element
	for i, v := range []fluidui.Variant{fluidui.Default, fluidui.Secondary, fluidui.Outline, fluidui.Ghost} {
		name := []string{"Primary", "Secondary", "Outline", "Tertiary"}[i]
		children = append(children, row("button-row-"+name,
			grow(fluidui.Button(name).ID("button-"+name).Variant(v).OnClick(d.action(name+" action"))),
			grow(fluidui.Button("Disabled").ID("disabled-"+name).Variant(v).Disabled())))
	}
	return section("buttons", "Buttons", "Hover, press, focus and disabled states", 290, 252, children...)
}
func (d *Demo) holdConfirm() fluidui.Element {
	var hold *fluidui.HoldToConfirm
	holdElement := fluidui.NewHoldToConfirm("Delete project", fluidui.HoldToConfirmProps{
		Variant:  fluidui.Destructive,
		Duration: 1200 * time.Millisecond,
		OnConfirm: func() {
			d.status("Project deleted")
		},
		OnCancel: func() {
			d.status("Delete cancelled")
		},
	}).ID("hold-confirm-demo").Into(&hold)
	return section("hold-confirm", "Hold to Confirm", "Sustained pointer or keyboard activation with visible progress", 330, 224,
		row("hold-confirm-row", grow(holdElement)),
		fluidui.Text("Press and hold, or hold Enter/Space for 1.2s. Release early to cancel.").ID("hold-confirm-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
}
func (d *Demo) avatars() fluidui.Element {
	members := []fluidui.AvatarMember{
		{Name: "Ada Lovelace", Fallback: "AL"},
		{Name: "Grace Hopper", Fallback: "GH"},
		{Name: "Alan Turing", Fallback: "AT"},
		{Name: "Katherine Johnson", Fallback: "KJ"},
		{Name: "Margaret Hamilton", Fallback: "MH"},
		{Name: "Barbara Liskov", Fallback: "BL"},
		{Name: "Nia Young", Fallback: "NY"},
	}
	return section("avatars", "Avatar Groups", "Overlapping stacks, spaced rows and a focusable count", 320, 252,
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{
			Label: "Project contributors", Size: 40, Max: 4,
			OnOverflow: func() { d.status("Overflow indicator: 4 more project members") },
		}, members...).ID("project-members"),
		fluidui.Text("Seven members · three avatars and the remaining count").ID("avatar-stack-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{
			Label: "Reviewers", Layout: fluidui.AvatarGroupRow, Size: 28, Gap: 6,
		}, members[:3]...).ID("reviewers"),
		fluidui.Text("Tab to the count: its accessible name lists every hidden member.").ID("avatar-row-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
}

func (d *Demo) inputs() fluidui.Element {
	return section("inputs", "Inputs & Controls", "Native editing and retained selection", 320, 252,
		fluidui.Input().ID("search").Placeholder("Search components…").OnChange(func(s string) { d.status("Search field: " + s) }),
		row("input-second", grow(fluidui.Select().ID("blend").Value("normal").Options([]fluidui.SelectOption{{Value: "normal", Label: "Normal"}, {Value: "multiply", Label: "Multiply"}, {Value: "screen", Label: "Screen"}}).OnChange(func(v string) { d.status("Blend mode: " + v) }))),
		row("checks", fluidui.Checkbox().ID("snap").Checked(), fluidui.NewText("Snap", fluidui.TextProps{Truncate: true}).ID("snap-label"), fluidui.Checkbox().ID("guides"), fluidui.NewText("Guides", fluidui.TextProps{Truncate: true}).ID("guides-label"), fluidui.Switch().ID("enabled").Checked()),
		numberField("opacity", 100, 0, 100, 1, d.value("Opacity")))
}
func (d *Demo) tagInput() fluidui.Element {
	return section("tags", "Tag Input", "Tokens with separators, validation and keyboard removal", 380, 240,
		fluidui.Text("Enter or comma adds a tag.").ID("tag-input-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.Text("Backspace selects, then removes.").ID("tag-input-caption-two").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.Text("Unique single words · up to 8 tags.").ID("tag-input-caption-three").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
}

func (d *Demo) addTagInput() error {
	_, err := d.UI.AddTagInput(fluidui.TagInputOptions{
		ID: "tag-input", Parent: "tags::body",
		Tags:        []string{"gpu", "native", "go"},
		Placeholder: "Add a tag…",
		Label:       "Tags",
		Description: "Enter or comma adds a tag. Backspace at the start removes the last tag.",
		MaxTags:     8,
		Validate: func(value string) error {
			if strings.Contains(value, " ") {
				return fmt.Errorf("use single words for tags")
			}
			return nil
		},
		Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100)},
		OnChange: func(state fluidui.TagInputState) {
			if len(state.Errors) > 0 {
				d.status("Tag input: " + state.Errors[0].Error())
				return
			}
			d.status("Tags: " + strings.Join(state.Tags, ", "))
		},
	})
	return err
}

func (d *Demo) dateTime() fluidui.Element {
	day := time.Date(2026, time.October, 19, 0, 0, 0, 0, time.UTC)
	date := fluidui.NewDatePicker(fluidui.DatePickerProps{
		Options: fluidui.DatePickerOptions{Calendar: fluidui.CalendarOptions{Month: day, Today: day, Selected: []time.Time{day}}},
		OnChange: func(value fluidui.CalendarSelection) {
			if len(value.Dates) > 0 {
				d.status("Date: " + value.Dates[0].Format("January 2, 2006"))
			}
		},
	}).ID("demo-date").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	clock12 := fluidui.NewTimePicker(fluidui.TimePickerProps{
		Options: fluidui.TimePickerOptions{Value: fluidui.TimeOfDay{Hour: 14, Minute: 30}, Hour12: true},
		OnChange: func(value fluidui.TimeOfDay) {
			d.status("Time (12-hour): " + value.String())
		},
	}).ID("demo-time-12").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	clock24 := fluidui.NewTimePicker(fluidui.TimePickerProps{
		Options: fluidui.TimePickerOptions{Value: fluidui.TimeOfDay{Hour: 14, Minute: 30}, Precision: fluidui.TimePrecisionSecond},
		OnChange: func(value fluidui.TimeOfDay) {
			d.status("Time (24-hour, seconds): " + value.String())
		},
	}).ID("demo-time-24").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	return section("date-time", "Date & Time", "Calendar selection beside 12/24-hour clock entry", 380, 252,
		fluidui.NewField(fluidui.FieldProps{Label: "Date", Horizontal: true}, date).ID("date-row"),
		row("time-row", clock12, clock24),
		fluidui.Text("Type a time, press Enter, or use Up/Down and the stepper.").ID("time-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
}
func (d *Demo) sliders() fluidui.Element {
	children := []fluidui.Element{}
	for i, name := range []string{"Exposure", "Contrast", "Highlights"} {
		children = append(children, fluidui.NewField(fluidui.FieldProps{Label: name, Horizontal: true}, fluidui.Slider().ID("slider-"+name).Position([]float64{25, 12, -20}[i]).OnChange(d.value(name)).Range(-100, 100)).ID("adjust-"+name))
	}
	children = append(children, row("dial-row", fluidui.NewDial(fluidui.SliderProps{Value: 50, OnChange: d.value("Brush size")}).ID("size"), fluidui.NewText("Brush size · drag / arrow keys", fluidui.TextProps{Truncate: true}).ID("dial-caption")))
	return section("sliders", "Sliders & Dials", "Continuous values with keyboard control", 280, 252, children...)
}
func (d *Demo) menus() fluidui.Element {
	options := []fluidui.SelectOption{
		{Value: "new", Label: "New", Children: []fluidui.SelectOption{{Value: "project", Label: "Project…"}, {Value: "template", Label: "From template…"}}},
		{Value: "open", Label: "Open…", Shortcut: "Ctrl+O"},
		{Value: "separator", Kind: fluidui.MenuSeparator},
		{Value: "grid", Label: "Show grid", Kind: fluidui.MenuCheckbox, Checked: true},
		{Value: "rulers", Label: "Show rulers", Kind: fluidui.MenuCheckbox},
		{Value: "settings", Label: "Settings…"},
	}
	props := fluidui.DropdownMenuProps{Variant: fluidui.Secondary, Options: options, OnAction: func(v string) {
		d.status("Menu action: " + v)
		if v == "settings" {
			_ = d.UI.OpenOverlay("settings")
		}
	}, OnChange: func(v fluidui.MenuChange) { d.status(fmt.Sprintf("%s: %t", v.Value, v.Checked)) }}
	panel := section("menus", "Menus & Context Menus", "Nested menus and persistent check items", 280, 304,
		fluidui.NewCard(fluidui.CardProps{Layout: &fluidui.FlexStyle{Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, Gap: 6, Padding: fluidui.AllEdges(8)}}, fluidui.NewDropdownMenu("File", props).ID("file"), fluidui.NewDropdownMenu("View", props).ID("view")).ID("menu-bar"),
		fluidui.NewContextMenu(props,
			fluidui.NewCard(fluidui.CardProps{Title: "Right-click here"}, fluidui.Text("Arrows navigate · Esc dismisses").ID("context-help").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})).ID("context-target").WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Percent(100)})).ID("context").WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(112), NoShrink: true}),
		fluidui.Text("Checks keep the menu open.").ID("menu-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
	panel.Widget.Flex.Height = fluidui.TextPx(304)
	return panel
}
func (d *Demo) tree() fluidui.Element {
	return section("tree", "Lists & Trees", "Arrow keys, type to select, collapse branches", 320, 284)
}
func (d *Demo) terminal() fluidui.Element {
	return section("terminal", "Terminal", "Scrollback, ANSI colours and live FluidUI theming", 500, 320,
		fluidui.Text("Native GPU text · 16-color, 256-color and truecolor output").ID("terminal-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
}
func (d *Demo) addTree() error {
	style := fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(192)}
	_, err := d.UI.AddTreeView(fluidui.TreeViewOptions{ID: "project-tree", Parent: "tree::body", Flex: &style, RowHeight: 26, Selected: "mountains", Expanded: []string{"project", "landscapes"}, Nodes: []fluidui.TreeNode{
		{ID: "project", Text: "Project", Branch: true}, {ID: "landscapes", Parent: "project", Text: "Landscapes", Branch: true}, {ID: "mountains", Parent: "landscapes", Text: "Mountains"}, {ID: "lakes", Parent: "landscapes", Text: "Lakes"}, {ID: "forest", Parent: "landscapes", Text: "Forests"}, {ID: "portraits", Parent: "project", Text: "Portraits", Branch: true}, {ID: "studio", Parent: "portraits", Text: "Studio"}, {ID: "textures", Parent: "project", Text: "Textures", Branch: true}, {ID: "paper", Parent: "textures", Text: "Paper"}}, OnSelect: func(s string) { d.status("Tree selection: " + s) }})
	return err
}
func (d *Demo) addTerminal() error {
	style := fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
	terminal, err := d.UI.AddTerminal(fluidui.TerminalOptions{ID: "fluidui-terminal", Parent: "terminal::body", Columns: 54, Rows: 9, Scrollback: 120, Flex: &style})
	if err != nil {
		return err
	}
	_, err = terminal.Write([]byte(
		"\x1b[1mFluidUI native terminal\x1b[0m\r\n" +
			"ANSI stream · persistent scrollback · GPU text\r\n\r\n" +
			fmt.Sprintf("Go runtime: %s\r\n", runtime.Version()) +
			fmt.Sprintf("Host target: %s/%s\r\n\r\n", runtime.GOOS, runtime.GOARCH) +
			"ANSI palette\r\n" +
			"\x1b[40m  \x1b[41m  \x1b[42m  \x1b[43m  \x1b[44m  \x1b[45m  \x1b[46m  \x1b[47m  \x1b[100m  \x1b[101m  \x1b[102m  \x1b[103m  \x1b[104m  \x1b[105m  \x1b[106m  \x1b[107m  \x1b[0m\r\n" +
			"\x1b[48;5;220m  \x1b[0m 256-color warning   " +
			"\x1b[48;2;111;196;255m  \x1b[0m truecolor accent\r\n"))
	return err
}
func (d *Demo) icons() fluidui.Element {
	var icons []fluidui.Element
	glyphs := []lucide.Icon{lucide.Plus, lucide.X, lucide.Folder, lucide.Layers, lucide.Search, lucide.Upload, lucide.Check, lucide.Expand, lucide.Crop, lucide.Move}
	for i, name := range []string{"Add", "Close", "Folder", "Layers", "Search", "Export", "Check", "Expand", "Crop", "Move"} {
		icons = append(icons, fluidui.NewButton(name, fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: d.action(name + " icon action"), Icons: fluidui.IconSlots{Leading: glyphs[i]}, IconOnly: true}).ID(fmt.Sprintf("icon-%d", i)))
	}
	return section("icons", "Icons & Tools", "GPU vector outlines, named actions and tooltips", 270, 316, row("icon-grid", icons...),
		fluidui.Text("Each icon is a focusable native button.").ID("icon-info").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		row("icon-toggles",
			fluidui.NewToggle("Show grid", fluidui.ToggleProps{Pressed: true, OnChange: func(on bool) { d.status(fmt.Sprintf("Show grid: %t", on)) }, Icons: fluidui.IconSlots{Leading: lucide.LayoutGrid}, IconOnly: true}).ID("icon-grid-toggle"),
			fluidui.NewToggle("Show overlays", fluidui.ToggleProps{OnChange: func(on bool) { d.status(fmt.Sprintf("Show overlays: %t", on)) }, Icons: fluidui.IconSlots{Leading: lucide.Eye}, IconOnly: true}).ID("icon-eye-toggle"),
			fluidui.NewText("Toggle tools", fluidui.TextProps{Truncate: true}).ID("icon-toggle-label")),
		fluidui.NewRadioGroup(fluidui.RadioGroupProps{Options: []fluidui.Choice{{Value: "precise", Text: "Precise"}, {Value: "free", Text: "Freeform"}}, Value: "precise", OnChange: func(s string) { d.status("Tool mode: " + s) }}).ID("tool-mode"))
}
func (d *Demo) dialogs() fluidui.Element {
	return section("dialogs", "Modals & Dialogs", "Focus trapping, Escape and scrollable content", 280, 284,
		fluidui.NewText("Edit the document's settings.", fluidui.TextProps{Truncate: true}).ID("dialog-description"),
		fluidui.NewField(fluidui.FieldProps{Label: "Format", Horizontal: true}, grow(fluidui.Select().ID("inline-format").Value("PNG").Options([]fluidui.SelectOption{{Value: "PNG", Label: "PNG"}, {Value: "JPEG", Label: "JPEG"}, {Value: "WebP", Label: "WebP"}}))).ID("format-row"),
		fluidui.NewField(fluidui.FieldProps{Label: "Quality", Horizontal: true}, fluidui.Slider().ID("quality").Position(90).OnChange(d.value("Quality"))).ID("quality-row"),
		row("metadata-row", fluidui.Checkbox().ID("metadata").Checked(), fluidui.NewText("Include metadata", fluidui.TextProps{Truncate: true}).ID("metadata-text")),
		fluidui.Button("Open document settings").ID("open-settings").Trigger("settings"))
}
func (d *Demo) settings() fluidui.Element {
	return fluidui.NewDialog(fluidui.DialogProps{Title: "Document settings", Description: "These are retained native controls. Edits survive closing the dialog."},
		fluidui.Input().ID("document-name").Value("Landscape study"),
		fluidui.Select().ID("document-space").Value("srgb").Options([]fluidui.SelectOption{{Value: "srgb", Label: "sRGB"}, {Value: "p3", Label: "Display P3"}}),
		fluidui.Button("Apply settings").ID("save-settings").CloseTarget("settings").OnClick(d.action("Document settings applied"))).ID("settings")
}
func (d *Demo) notices() fluidui.Element {
	return section("notices", "Notifications", "Semantic feedback with dismiss actions", 390, 284,
		fluidui.NewNotification(fluidui.NotificationProps{Title: "Changes applied", Description: "Success notification example.", Severity: fluidui.ToneSuccess}).ID("notice-success"),
		fluidui.NewNotification(fluidui.NotificationProps{Title: "Check your selection", Description: "Warning notification example.", Severity: fluidui.ToneWarning}).ID("notice-warning"),
		fluidui.NewNotification(fluidui.NotificationProps{Title: "Invalid configuration", Description: "Error notification example.", Severity: fluidui.ToneDestructive}).ID("notice-error"))
}
func (d *Demo) progress() fluidui.Element {
	progress := fluidui.NewProgress(.66).ID("live-progress")
	slider := fluidui.Slider().ID("progress-slider").Position(66).OnChange(func(v float64) { progress.Widget.Value = v / 100; d.value("Progress")(v) })
	return section("progress", "Progress & Activity", "Scrub the slider to update progress", 350, 220,
		progress, slider, fluidui.Text("Progress is driven by the slider above.").ID("progress-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		row("steps", fluidui.NewIcon(lucide.Check, fluidui.IconOptions{}).ID("step-done"), fluidui.NewText("Import", fluidui.TextProps{Truncate: true}).ID("step-import"), fluidui.NewIcon(lucide.ChevronDown, fluidui.IconOptions{}).ID("step-arrow"), fluidui.NewText("Process", fluidui.TextProps{Truncate: true}).ID("step-process"), fluidui.NewIcon(lucide.ChevronDown, fluidui.IconOptions{}).ID("step-arrow-two"), fluidui.NewText("Export", fluidui.TextProps{Truncate: true}).ID("step-export")))
}
func (d *Demo) cardStack() fluidui.Element {
	cards := []fluidui.CardStackCard{
		{Title: "Ordered cards", Description: "Move through cards in order.", Content: []fluidui.Element{
			fluidui.Text("Nearby cards stay in view.").ID("card-stack-body-one").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})}},
		{Title: "Input & focus", Description: "Use arrow keys or drag a card.", Content: []fluidui.Element{
			fluidui.Text("Tab reaches the controls.").ID("card-stack-body-two").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})}},
		{Title: "Reduced motion", Description: "Motion follows your preferences.", Content: []fluidui.Element{
			fluidui.Text("Switch instantly with motion off.").ID("card-stack-body-three").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})}},
		{Title: "Accessible position", Description: "The active position is announced.", Content: []fluidui.Element{
			fluidui.Text("Each card has a name and description.").ID("card-stack-body-four").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})}},
	}
	var stack *fluidui.CardStack
	stackElement := fluidui.NewCardStack(fluidui.CardStackProps{
		Label: "Card stack demo", Depth: 3,
		OnChange: func(state fluidui.CardStackState) {
			d.status(fmt.Sprintf("Card %d of %d: %s", state.Index+1, state.Count, state.Title))
		},
	}, cards...).ID("card-stack-widget").Into(&stack)
	panel := section("card-stack", "Card Stack", "Browse with pointer or keyboard", 360, 368,
		stackElement.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(224), Width: fluidui.Percent(100), NoShrink: true}),
		fluidui.Text("Drag a card · Arrow keys to switch").ID("card-stack-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
	panel.Widget.Flex.Height = fluidui.TextPx(368)
	return panel
}

func (d *Demo) typography() fluidui.Element {
	return section("type", "Typography & Foundations", "Inter · semantic colours · compact spacing", 380, 220,
		fluidui.NewText("Designed for focus", fluidui.TextProps{Size: 26, Weight: 600}).ID("heading-one"),
		fluidui.NewText("A precise, quieter workspace", fluidui.TextProps{Size: 18, Weight: 500}).ID("heading-two"),
		fluidui.NewText("Inter shapes every label and editable field.", fluidui.TextProps{Truncate: true}).ID("body-type"),
		row("swatches", swatch("primary", func(t fluidui.Theme) color.NRGBA { return t.Primary }), swatch("secondary", func(t fluidui.Theme) color.NRGBA { return t.Secondary }), swatch("ring", func(t fluidui.Theme) color.NRGBA { return t.Ring }), swatch("error", func(t fluidui.Theme) color.NRGBA { return t.Destructive })))
}
func (d *Demo) conversation() fluidui.Element {
	composerElement := fluidui.NewComposer(fluidui.ComposerProps{
		Placeholder: "Ask about the native components…",
		OnSubmit:    d.sendChat,
	}).ID("chat-composer").Into(&d.composer)
	return section("conversation", "Conversation & Composer", "Retained turns, activity rows and a multiline composer", 500, 430,
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}).ID("conversation::messages"),
		composerElement)
}

func (d *Demo) addConversation() error {
	host, ok := d.UI.Lookup("conversation::messages")
	if !ok {
		return fmt.Errorf("conversation host is missing")
	}
	conversation, err := d.UI.AddConversation(fluidui.ConversationOptions{
		ID: "chat-conversation", Parent: host.ID, Follow: true,
		Flex: &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)},
		Messages: []fluidui.ConversationMessage{
			{ID: "chat-user-0", Role: fluidui.MessageUser, Text: "Can the conversation use application-owned data?", Author: "You", Initials: "ME", Status: "Delivered"},
			{ID: "chat-assistant-0", Role: fluidui.MessageAssistant, Text: "Yes. Each reply is a plain value that the application appends.", Author: "FluidUI", Initials: "AU",
				Activities: []fluidui.ConversationActivity{{Label: "Read the component catalogue", Detail: "Native message primitives", Status: fluidui.ConversationActivityComplete}}},
		},
	})
	if err != nil {
		return err
	}
	d.chat = conversation
	return nil
}

func (d *Demo) sendChat(text string) {
	if d.chat == nil || d.composer == nil {
		return
	}
	d.chatCount++
	d.composer.SetValue("")
	d.composer.SetBusy(true)
	_ = d.chat.Append(fluidui.ConversationMessage{
		ID: fmt.Sprintf("chat-user-%d", d.chatCount), Role: fluidui.MessageUser, Text: text,
		Author: "You", Initials: "ME", Status: "Delivered",
	})
	_ = d.chat.Append(fluidui.ConversationMessage{
		ID: fmt.Sprintf("chat-assistant-%d", d.chatCount), Role: fluidui.MessageAssistant,
		Text:   "The demo service received your message. A real service would supply this reply.",
		Author: "FluidUI", Initials: "AU",
		Activities: []fluidui.ConversationActivity{{Label: "Demo service reply", Detail: "Synchronous callback", Status: fluidui.ConversationActivityComplete}},
	})
	d.composer.SetBusy(false)
	d.status("Conversation appended")
}
func swatch(id string, ink func(fluidui.Theme) color.NRGBA) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 4, ink(r.Theme)) }).ID("swatch-" + id).WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(24)})
}

func (d *Demo) charts() fluidui.Element {
	regions := []string{"North", "South", "East", "West", "Central", "Northeast", "Northwest", "Southeast", "Southwest", "Coast", "Valley", "Ridge"}
	main := fluidui.NewChart(fluidui.ChartProps{
		Options: fluidui.ChartOptions{
			Type: fluidui.ChartBar, Title: "Weekly activity", Description: "Relative volume by region", Labels: regions,
			Series:      []fluidui.ChartSeries{{Key: "volume", Label: "Volume", Values: []float64{42, 18, 73, 51, 96, 27, 64, 35, 81, 58, 22, 47}}},
			ValueFormat: func(value float64) string { return fmt.Sprintf("%.0f", value) },
		},
		OnChange: func(selection fluidui.ChartSelection) {
			d.status(fmt.Sprintf("Activity: %s %.0f", selection.Label, selection.Value))
		},
		OnClear: func() { d.status("Activity selection cleared") },
	}).ID("demo-regions").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(286), Width: fluidui.Percent(100), NoShrink: true})
	small := fluidui.NewChart(fluidui.ChartProps{
		Options: fluidui.ChartOptions{
			Type: fluidui.ChartDonut, Title: "Small dataset", Labels: []string{"Low", "Mid", "High"},
			Series: []fluidui.ChartSeries{{Key: "share", Label: "Share", Values: []float64{8, 24, 40}}},
		},
	}).ID("demo-share").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(178), Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0), NoShrink: true})
	empty := fluidui.NewChart(fluidui.ChartProps{
		Options: fluidui.ChartOptions{Type: fluidui.ChartBar, Title: "Empty dataset"},
	}).ID("demo-empty").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(178), Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0), NoShrink: true})
	edge := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Height: fluidui.Px(178), Width: fluidui.Percent(100), NoShrink: true}, small, empty).ID("chart-edge-cases")
	treemap := fluidui.NewChart(fluidui.ChartProps{
		Options: fluidui.ChartOptions{
			Type:        fluidui.ChartTreemap,
			Title:       "Workspace storage",
			Description: "Hierarchical usage; branch headers group their nested project rectangles.",
			Nodes: []fluidui.ChartNode{
				{Key: "product", Label: "Product", Children: []fluidui.ChartNode{
					{Key: "engineering", Label: "Engineering", Children: []fluidui.ChartNode{
						{Key: "runtime", Label: "Runtime", Value: 52},
						{Key: "tooling", Label: "Tooling", Value: 24},
						{Key: "archived", Label: "Archived", Value: 0},
					}},
					{Key: "design", Label: "Design", Value: 38},
				}},
				{Key: "operations", Label: "Operations", Children: []fluidui.ChartNode{
					{Key: "support", Label: "Support", Value: 18},
					{Key: "sales", Label: "Sales", Value: 27},
				}},
				{Key: "infrastructure", Label: "Infrastructure", Value: 44},
				{Key: "research", Label: "Research", Children: []fluidui.ChartNode{
					{Key: "experiments", Label: "Experiments", Value: 12},
					{Key: "prototypes", Label: "Prototypes", Value: 9},
				}},
			},
			ValueFormat: func(value float64) string { return fmt.Sprintf("%.0f GB", value) },
		},
		OnChange: func(selection fluidui.ChartSelection) {
			d.status(fmt.Sprintf("Treemap: %s %.0f GB", selection.Path, selection.Value))
		},
		OnClear: func() { d.status("Treemap selection cleared") },
	}).ID("demo-treemap").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(300), Width: fluidui.Percent(100), NoShrink: true})
	return section("charts", "Charts", "Bars, a donut and a hierarchical treemap with hover, selection and value legends", 560, 860,
		main, edge, treemap,
		fluidui.Text("The small and empty charts keep a stable frame. Treemap zero values are omitted; arrow keys move between nested nodes.").ID("chart-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
}

func (d *Demo) relationshipGraph() fluidui.Element {
	return section("graph", "Relationship Graph", "Click graph for wheel zoom · drag to pan · arrow keys select", 460, 360)
}

func (d *Demo) virtualGrid() fluidui.Element {
	return section("virtual-grid", "Virtual Grid", "A responsive, virtualised collection of 1,200 cards", 560, 360,
		fluidui.Text("Arrow keys move by card or row · Enter opens · resize the window to reflow").ID("virtual-grid-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
}

func (d *Demo) editableGrid() fluidui.Element {
	return section("editable-grid", "Editable Grid", "In-place cell editors with validation, keyboard navigation and virtualised scrolling", 560, 380,
		fluidui.Text("Arrow keys move · Enter or F2 edits · Enter commits · Escape cancels · double-click a cell to edit").ID("editable-grid-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
}

func (d *Demo) addEditableGrid() error {
	rows := make([]fluidui.DataGridRow, 1200)
	for i := range rows {
		rows[i] = fluidui.DataGridRow{ID: fmt.Sprintf("record-%04d", i), Cells: []string{
			fmt.Sprintf("record-%04d", i),
			fmt.Sprintf("Project %02d", i%100),
			fmt.Sprintf("%d", i%97+1),
			[]string{"Draft", "Review", "Ready"}[i%3],
		}}
	}
	d.editableRows = rows
	validateName := func(value string) error {
		value = strings.TrimSpace(value)
		if value == "" {
			return fmt.Errorf("name is required")
		}
		if len([]rune(value)) > 40 {
			return fmt.Errorf("name must be at most 40 characters")
		}
		return nil
	}
	validateQuantity := func(value string) error {
		number, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || number < 0 {
			return fmt.Errorf("quantity must be a whole number of 0 or more")
		}
		return nil
	}
	style := fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
	grid, err := d.UI.AddDataGrid(fluidui.DataGridOptions{
		ID: "editable-grid-data", Parent: "editable-grid::body", Flex: &style,
		PageSize: 100, PageSizes: []int{25, 50, 100},
		Columns: []fluidui.DataGridColumn{
			{ID: "id", Title: "Record", Width: 120, Muted: true, FontFamily: fluidui.MonospaceFont},
			{ID: "name", Title: "Name", Width: 170, Editor: fluidui.DataGridTextEditor, Validate: validateName},
			{ID: "quantity", Title: "Qty", Width: 70, Right: true, Editor: fluidui.DataGridNumberEditor, Validate: validateQuantity},
			{ID: "state", Title: "State", Width: 80},
		},
		Rows: rows,
		OnCellCommit: func(id, column, value string) {
			for i := range d.editableRows {
				if d.editableRows[i].ID != id {
					continue
				}
				cells := append([]string(nil), d.editableRows[i].Cells...)
				switch column {
				case "name":
					cells[1] = value
				case "quantity":
					cells[2] = value
				}
				d.editableRows[i].Cells = cells
			}
			d.dataGrid.SetRows(d.editableRows)
			d.status(fmt.Sprintf("Grid edit: %s %s = %s", id, column, value))
		},
		OnSelect: func(id string) { d.status("Grid row: " + id) },
	})
	if err != nil {
		return err
	}
	d.dataGrid = grid
	return nil
}

func (d *Demo) dataGridSection() fluidui.Element {
	return section("data-grid", "Data Grid", "Virtualised rows with resizable, reorderable columns", 760, 420,
		fluidui.Text("Drag a separator to resize · drag a header grip to reorder · arrows choose a column · Shift+arrows resize · Alt+arrows reorder · Enter sorts").ID("data-grid-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		row("data-grid-actions", fluidui.Button("Reset columns").ID("data-grid-reset").Variant(fluidui.Outline).OnClick(func() {
			if d.columnGrid != nil {
				d.columnGrid.ResetColumnLayout()
				d.columnGridCols = nil
				d.status("Data grid columns reset")
			}
		})))
}

func (d *Demo) addDataGrid() error {
	kinds := []string{"design", "script", "image", "audio", "video", "font"}
	names := []string{"command palette", "render pass", "text layout", "dock layout", "component tree", "timeline", "asset browser", "theme tokens"}
	rows := make([]fluidui.DataGridRow, 800)
	for i := range rows {
		kind := kinds[i%len(kinds)]
		ext := map[string]string{"design": "fig", "script": "go", "image": "png", "audio": "wav", "video": "mp4", "font": "ttf"}[kind]
		bytes := ((i*7919)%240000 + 900)
		days := i % 28
		rows[i] = fluidui.DataGridRow{
			ID: fmt.Sprintf("grid-file-%04d", i),
			Cells: []string{
				fmt.Sprintf("%s-%03d.%s", names[i%len(names)], i, ext),
				kind,
				humanGridBytes(bytes),
				fmt.Sprintf("Oct %02d, 2026", days+1),
			},
			SortKeys: []string{"", "", fmt.Sprint(bytes), ""},
			Link:     i%7 == 0,
		}
	}
	style := fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
	grid, err := d.UI.AddDataGrid(fluidui.DataGridOptions{
		ID: "data-grid-table", Parent: "data-grid::body", Flex: &style,
		Columns: []fluidui.DataGridColumn{
			{ID: "name", Title: "Name", Width: 220, MinWidth: 120, MaxWidth: 420},
			{ID: "kind", Title: "Kind", Width: 90, MinWidth: 64, MaxWidth: 180},
			{ID: "size", Title: "Size", Width: 90, MinWidth: 64, MaxWidth: 180, Right: true},
			{ID: "modified", Title: "Modified", Width: 120, MinWidth: 96, MaxWidth: 220},
		},
		Rows: rows, PageSize: 100, PageSizes: []int{50, 100, 250},
		ColumnLayout: d.columnGridCols,
		OnColumnsChange: func(layout []fluidui.DataGridColumnLayout) {
			d.columnGridCols = layout
			var order []string
			for _, col := range layout {
				order = append(order, col.ID)
			}
			d.status("Data grid columns: " + strings.Join(order, " · "))
		},
		OnSelect:   func(id string) { d.status("Data grid selection: " + id) },
		OnActivate: func(id string) { d.status("Data grid opened: " + id) },
	})
	if err != nil {
		return err
	}
	d.columnGrid = grid
	return nil
}

func humanGridBytes(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1f MB", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1f kB", float64(n)/1_000)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func (d *Demo) pixelArt() fluidui.Element {
	palette := []struct {
		name string
		ink  color.NRGBA
	}{
		{"Rose", fluidui.RGB(0xe05263)}, {"Gold", fluidui.RGB(0xf2b84b)},
		{"Teal", fluidui.RGB(0x3fb8af)}, {"Ink", fluidui.RGB(0x30343b)},
	}
	var swatches []fluidui.Element
	for _, swatch := range palette {
		swatch := swatch
		swatches = append(swatches, fluidui.Button(swatch.name).ID("pixel-ink-"+fmt.Sprint(len(swatches))).Variant(fluidui.Outline).OnClick(func() {
			if d.pixelGrid != nil {
				d.pixelGrid.SetInk(swatch.ink)
			}
			d.status("Pixel ink: " + swatch.name)
		}))
	}
	return section("pixel-grid", "Pixel Grid", "Zoomable cells with application-controlled text, clear and paint edits", 340, 340,
		fluidui.Text("Arrows move · Shift+arrows select · type to label · Space paints · Delete clears · numpad +/− zoom").ID("pixel-grid-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		row("pixel-palette", swatches...),
		row("pixel-zoom",
			fluidui.Button("− Zoom").ID("pixel-zoom-out").Variant(fluidui.Ghost).OnClick(func() {
				if d.pixelGrid != nil {
					_ = d.pixelGrid.ZoomBy(.8)
				}
			}),
			fluidui.Button("+ Zoom").ID("pixel-zoom-in").Variant(fluidui.Ghost).OnClick(func() {
				if d.pixelGrid != nil {
					_ = d.pixelGrid.ZoomBy(1.25)
				}
			})))
}

func (d *Demo) addPixelGrid() error {
	pattern := []string{
		"........",
		".RR..RR.",
		"RRlRRlRR",
		"RRRRRRRR",
		".RRRRRR.",
		"..lRRl..",
		"...RR...",
		"........",
	}
	rose, light := fluidui.RGB(0xe05263), fluidui.RGB(0xf28da0)
	cells := make([]fluidui.PixelGridCell, 8*8)
	for row, line := range pattern {
		for col, value := range line {
			switch value {
			case 'R':
				cells[row*8+col].Color = rose
			case 'l':
				cells[row*8+col].Color = light
			}
		}
	}
	style := fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
	grid, err := d.UI.AddPixelGrid(fluidui.PixelGridOptions{
		ID: "pixel-editor", Parent: "pixel-grid::body", Flex: &style,
		Rows: 8, Cols: 8, CellSize: 18, Cells: cells, Label: "Editable pixel art",
		OnSelect: func(s fluidui.PixelGridSelection) {
			if s.Region.CellCount() > 1 {
				d.status(fmt.Sprintf("Pixel selection: rows %d–%d, columns %d–%d", s.Region.MinRow+1, s.Region.MaxRow+1, s.Region.MinCol+1, s.Region.MaxCol+1))
				return
			}
			d.status(fmt.Sprintf("Pixel cursor: row %d, column %d", s.Cursor.Row+1, s.Cursor.Col+1))
		},
		OnActivate: func(s fluidui.PixelGridSelection) {
			if d.pixelGrid == nil {
				return
			}
			cell, _ := d.pixelGrid.Cell(s.Cursor.Row, s.Cursor.Col)
			d.status(fmt.Sprintf("Inspect pixel R%d C%d: %s", s.Cursor.Row+1, s.Cursor.Col+1, pixelCellText(cell)))
		},
		OnInspect: func(p fluidui.PixelGridPoint, cell fluidui.PixelGridCell, ok bool) {
			if !ok {
				d.status("Pixel grid: pointer left")
				return
			}
			d.status(fmt.Sprintf("Pixel R%d C%d: %s", p.Row+1, p.Col+1, pixelCellText(cell)))
		},
		OnEdit: func(e fluidui.PixelGridEdit) (fluidui.PixelGridCell, bool) {
			d.status(fmt.Sprintf("Pixel edit %s at row %d, column %d", e.Kind, e.Row+1, e.Col+1))
			return e.Cell, true
		},
		OnZoom: func(zoom float64) {
			d.status(fmt.Sprintf("Pixel grid zoom: %.0f%%", zoom*100))
		},
	})
	if err != nil {
		return err
	}
	d.pixelGrid = grid
	return nil
}

func pixelCellText(cell fluidui.PixelGridCell) string {
	if cell.Text != "" {
		return fmt.Sprintf("text %q", cell.Text)
	}
	if cell.Color.A == 0 {
		return "empty"
	}
	return fmt.Sprintf("#%02X%02X%02X", cell.Color.R, cell.Color.G, cell.Color.B)
}

func (d *Demo) addVirtualGrid() error {
	items := make([]fluidui.GridItem, 1200)
	for i := range items {
		items[i] = fluidui.GridItem{ID: fmt.Sprintf("asset-%04d", i), Data: i}
	}
	style := fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
	grid, err := d.UI.AddVirtualGrid(fluidui.VirtualGridOptions{
		ID: "asset-grid", Parent: "virtual-grid::body", Flex: &style,
		MinItemWidth: 132, ItemHeight: 92, Gap: 10, Items: items,
		Label: "Asset library", Empty: "No assets",
		Paint: func(r *fluidui.Renderer, item fluidui.GridItem, index int, b fluidui.Rect, s fluidui.GridItemState) {
			paintAssetCard(r, item, index, b, s)
		},
		OnSelect:   func(id string) { d.status("Grid selection: " + id) },
		OnActivate: func(id string) { d.status("Grid opened: " + id) },
	})
	if err != nil {
		return err
	}
	d.assetGrid = grid
	return nil
}

func paintAssetCard(r *fluidui.Renderer, item fluidui.GridItem, index int, b fluidui.Rect, s fluidui.GridItemState) {
	t := r.Theme
	radius := min(10, b.H/4)
	accent := t.Chart[index%len(t.Chart)]
	fill := t.Card
	switch {
	case s.Selected:
		fill = t.Accent
	case s.Hovered:
		fill = t.Secondary
	}
	r.Fill(b, radius, fill)
	band := fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: b.H * .52}
	r.FillVerticalGradient(band, radius, accent, t.Card)
	r.Border(b, radius, 1, t.Border)
	padding := 9.0
	title := fmt.Sprintf("Asset %04d", index+1)
	r.Text(fluidui.Rect{X: b.X + padding, Y: b.Y + band.H + 5, W: max(0, b.W-2*padding), H: 17},
		title, 12.5, 600, t.Foreground, false)
	detail := fmt.Sprintf("%d × %d · %s", 32+(index*8)%192, 24+(index*8)%128, item.ID)
	r.Text(fluidui.Rect{X: b.X + padding, Y: b.Y + band.H + 22, W: max(0, b.W-2*padding), H: 14},
		detail, 10.5, 400, t.MutedForeground, false)
}

func (d *Demo) addRelationshipGraph() error {
	style := fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
	d.graph = fluidui.NewForceGraph("relationship-graph", fluidui.ForceGraphProps{
		Label:       "FluidUI relationship graph",
		Description: "Arrow keys move between related components. Enter opens the selected component, Escape clears selection, drag pans and the wheel zooms while the graph has focus.",
		Selected:    "fluidui",
		OnSelect: func(id string) {
			if id == "" {
				d.status("Graph selection cleared")
				return
			}
			d.status("Graph selection: " + id)
		},
		OnActivate: func(id string) { d.status("Graph opened: " + id) },
		Nodes: []fluidui.ForceGraphNode{
			{ID: "fluidui", Label: "FluidUI", Group: "engine"},
			{ID: "renderer", Label: "Renderer", Group: "engine"},
			{ID: "html", Label: "HTML engine", Group: "documents"},
			{ID: "window", Label: "Window", Group: "integration"},
			{ID: "constructor", Label: "Constructor", Group: "tools"},
			{ID: "widgets", Label: "Widgets", Group: "components"},
			{ID: "wails", Label: "Wails", Group: "integration"},
			{ID: "javascript", Label: "JavaScript", Group: "documents"},
		},
		Edges: []fluidui.ForceGraphEdge{
			{From: "fluidui", To: "renderer"},
			{From: "fluidui", To: "widgets"},
			{From: "fluidui", To: "window"},
			{From: "fluidui", To: "constructor"},
			{From: "widgets", To: "constructor"},
			{From: "window", To: "html"},
			{From: "window", To: "wails"},
			{From: "html", To: "javascript", Label: "runs"},
			{From: "constructor", To: "renderer"},
		},
	})
	d.graph.Element.Widget.Parent = "graph::body"
	d.graph.Element.Widget.Flex = &style
	return d.UI.AddTree(d.graph.Element)
}
