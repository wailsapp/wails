package nanoui

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// DemoSection is one mountable NanoUI port showcase section. The dedicated
// nanoui-demo app composes the sections; port branches can add their own without
// changing the app's window or renderer setup.
type DemoSection struct {
	ID, Title, Description string
	Content                fluidui.Element
}

// TextDemoSection demonstrates the default typography, semantic tones and
// emphasis weights. It is shared by NewDemo and the native demo window.
func TextDemoSection() DemoSection {
	return DemoSection{
		ID:          "text",
		Title:       "Text",
		Description: "System typography with readable theme tones and one consistent size and weight ramp.",
		Content:     textDemoStates(),
	}
}

// TextFieldDemoSection demonstrates NanoUI's single-line field: calm card
// surface, rounded geometry, blue focus border and glow, placeholder,
// password masking and disabled and invalid edge states. Editing stays native.
func TextFieldDemoSection() DemoSection {
	return DemoSection{
		ID:          "text-field",
		Title:       "Text Field",
		Description: "A 34 px single-line field with a calm surface, blue accent focus border and glow, native selection, IME and caret behaviour.",
		Content:     textFieldDemoStates(),
	}
}

// ButtonDemoSection demonstrates NanoUI's button variants, icon spacing,
// disabled treatment and compact control geometry. Hover, focus and press
// feedback stay interactive; the section is shared by NewDemo and the native
// demo window.
func ButtonDemoSection() DemoSection {
	return DemoSection{
		ID:          "button",
		Title:       "Button",
		Description: "Rounded system controls with a blue primary accent, quiet secondary and ghost surfaces, a danger treatment and eased state feedback.",
		Content:     buttonDemoStates("button-demo"),
	}
}

// BadgeDemoSection demonstrates NanoUI's compact pill badge across its accent,
// success, warning, danger and neutral treatments, plus content edge states.
func BadgeDemoSection() DemoSection {
	return DemoSection{
		ID:          "badge",
		Title:       "Badge",
		Description: "A compact semantic pill with a 15% tinted background and an 11 px semibold label.",
		Content:     badgeDemoStates(),
	}
}

// KeycapDemoSection demonstrates NanoUI's compact shortcut keycap: the muted
// label, subtle fill and border, readable glyph combinations, the disabled
// treatment and content edge cases.
func KeycapDemoSection() DemoSection {
	return DemoSection{
		ID:          "keycap",
		Title:       "Keyboard keycap",
		Description: "Compact shortcut labels with a quiet fill and border, muted text and platform-correct shortcut glyphs.",
		Content:     keycapStates("keycap-demo"),
	}
}

// HeadingDemoSection demonstrates NanoUI's compact heading hierarchy and the
// theme-aware foreground token used by every level.
func HeadingDemoSection() DemoSection {
	return DemoSection{
		ID:          "heading",
		Title:       "Heading",
		Description: "A compact, bold hierarchy with stable line boxes and theme-aware contrast.",
		Content:     headingShowcaseSection(),
	}
}

// LabelDemoSection demonstrates the muted small-label treatment for field
// names, metadata and secondary descriptions. It is shared by NewDemo and the
// native demo window.
func LabelDemoSection() DemoSection {
	return DemoSection{
		ID:          "label",
		Title:       "Label",
		Description: "Muted small labels that stay legible on page and card surfaces in both themes.",
		Content:     labelDemoStates(),
	}
}

// IconDemoSection demonstrates the shared NanoUI icon sizing and square frame.
func IconDemoSection() DemoSection {
	return DemoSection{
		ID:          "icon",
		Title:       "Icon",
		Description: "Theme-aware symbols with optional weight and alignment frames.",
		Content:     iconDemoStates(),
	}
}

// ScrollViewDemoSection demonstrates the scroll view's normal, focused,
// scrolling, disabled and content-edge states.
func ScrollViewDemoSection() DemoSection {
	return DemoSection{
		ID:          "scroll-view",
		Title:       "Scroll View",
		Description: "Native scrolling with NanoUI's quiet, content-first presentation.",
		Content:     scrollViewStates(),
	}
}

// RichTextDemoSection demonstrates NanoUI's styled spans, wrapping, selection
// and syntax-colored presentation.
func RichTextDemoSection() DemoSection {
	return DemoSection{
		ID:          "rich-text",
		Title:       "Rich Text",
		Description: "Styled runs and syntax colour in one selectable paragraph.",
		Content:     richTextStates(),
	}
}

// CheckboxDemoSection demonstrates NanoUI's compact checkbox row, including
// unchecked, checked, disabled, invalid and long-label edge states.
func CheckboxDemoSection() DemoSection {
	return DemoSection{
		ID:          "checkbox",
		Title:       "Checkbox",
		Description: "A compact rounded box with an eased checkmark, accent fill and an aligned label.",
		Content:     checkboxDemoStates("checkbox"),
	}
}

// ImageDemoSection demonstrates native image fitting, preserved aspect ratio,
// corner clipping and group opacity.
func ImageDemoSection() DemoSection {
	return DemoSection{
		ID:          "image",
		Title:       "Image",
		Description: "Native bitmap presentation with contain, cover, rounded corners and opacity.",
		Content:     imageDemoStates("image"),
	}
}

// SliderDemoSection demonstrates the interactive range, focus, disabled and
// stepped endpoint states of NanoUI's native slider.
func SliderDemoSection() DemoSection {
	return DemoSection{
		ID:          "slider",
		Title:       "Slider",
		Description: "A slim rounded track, accent range and raised thumb with native keyboard and accessibility behaviour.",
		Content:     sliderShowcaseSection(),
	}
}

// SwitchDemoSection demonstrates NanoUI's pill switch and its labelled toggle
// form across off, on, focus and disabled states.
func SwitchDemoSection() DemoSection {
	return DemoSection{
		ID:          "switch",
		Title:       "Switch & Toggle",
		Description: "A pill track with eased knob travel, success-green selection and a 10 px label gap.",
		Content:     switchDemoStates(),
	}
}

// ProgressDemoSection demonstrates NanoUI's slim determinate progress bar
// across empty, partial, active, complete, disabled and clamped states.
func ProgressDemoSection() DemoSection {
	return DemoSection{
		ID:          "progress",
		Title:       "Progress",
		Description: "A slim rounded track with a blue accent fill and an eased determinate value transition.",
		Content:     progressDemoStates("progress"),
	}
}

// SegmentedControlDemoSection demonstrates NanoUI's inset segmented track,
// rounded selected surface, quiet hover and eased selection animation across
// normal, selected, disabled and compact edge states.
func SegmentedControlDemoSection() DemoSection {
	return DemoSection{
		ID:          "segmented-control",
		Title:       "Segmented Control",
		Description: "An inset rounded track with an eased card-colored selection, quiet hover and native arrow-key navigation.",
		Content:     segmentedControlDemoStates("segmented-control"),
	}
}

// NewDemo returns the NanoUI port showcase. Sections are kept in one column so
// later port work can append to the list without restructuring the app.
func NewDemo() fluidui.Element {
	sections := []DemoSection{TextDemoSection(), TextFieldDemoSection(), LabelDemoSection(), ButtonDemoSection(), BadgeDemoSection(), KeycapDemoSection(), HeadingDemoSection(), IconDemoSection(), ScrollViewDemoSection(), RichTextDemoSection(), SliderDemoSection(), CheckboxDemoSection(), ImageDemoSection(), SwitchDemoSection(), ProgressDemoSection(), SegmentedControlDemoSection(), VirtualListDemoSection()}
	children := make([]fluidui.Element, 0, len(sections)*2+3)
	children = append(children,
		demoText("nanoui-demo-title", "NanoUI · Native Widgets", 26, 700, false),
		demoText("nanoui-demo-subtitle", "A restrained, macOS-inspired component set rendered by FluidUI.", 13, 400, true),
	)
	for _, section := range sections {
		children = append(children,
			demoText("nanoui-demo-"+section.ID+"-title", section.Title, 17, 600, false),
			demoText("nanoui-demo-"+section.ID+"-description", section.Description, 12, 400, true),
			section.Content,
		)
	}
	content := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column,
		Padding:   fluidui.AllEdges(28),
		Gap:       14,
		Width:     fluidui.Percent(100),
	}, children...).ID("nanoui-demo-content")
	page := NewScrollView("nanoui-demo-page", ScrollViewProps{
		FadeWidth:   18,
		Label:       "NanoUI widget demo",
		Description: "Scrollable showcase of the NanoUI port",
	}, content).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)})
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column,
		Width:     fluidui.Percent(100),
		Height:    fluidui.Percent(100),
	}, page).ID("nanoui-demo")
}

func buttonDemoStates(prefix string) fluidui.Element {
	variants := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter,
	},
		NewButton(prefix+"-primary", "Continue", ButtonProps{Variant: ButtonPrimary}),
		NewButton(prefix+"-secondary", "Details", ButtonProps{Variant: ButtonSecondary}),
		NewButton(prefix+"-ghost", "Cancel", ButtonProps{Variant: ButtonGhost}),
		NewButton(prefix+"-danger", "Delete", ButtonProps{Variant: ButtonDanger}),
	).ID(prefix + "-variants")
	icons := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter,
	},
		NewButton(prefix+"-icon", "Save", ButtonProps{Variant: ButtonPrimary, Icon: lucide.Save}),
		NewButton(prefix+"-icon-secondary", "Next", ButtonProps{Variant: ButtonSecondary, Icon: lucide.ArrowRight}),
		NewButton(prefix+"-icon-only", "", ButtonProps{
			Variant: ButtonGhost, Icon: lucide.Plus, Label: "Add item", Description: "Adds an item to the list",
		}).WithTooltip("Add item"),
	).ID(prefix + "-icons")
	disabled := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter,
	},
		NewButton(prefix+"-disabled-secondary", "Unavailable", ButtonProps{Variant: ButtonSecondary, Disabled: true}),
		NewButton(prefix+"-disabled-primary", "Disabled", ButtonProps{Variant: ButtonPrimary, Disabled: true}),
		NewButton(prefix+"-disabled-icon", "", ButtonProps{
			Variant: ButtonGhost, Icon: lucide.LockKeyhole, Disabled: true, Label: "Locked",
		}).WithTooltip("Locked"),
	).ID(prefix + "-disabled")
	states := textStatePanel(prefix+"-icon-panel", "Icons and edge cases",
		"Symbols sit on the 0.4 em label gap; an icon-only button keeps a named action and a focus target.",
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10, Width: fluidui.Percent(100)}, icons, NewDivider(prefix+"-icon-rule"), disabled).ID(prefix+"-icon-stack"))
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	},
		textStatePanel(prefix+"-variant-panel", "Variants",
			"Secondary is the resting default; primary carries the system accent and danger is reserved for destructive actions.",
			variants),
		states).ID(prefix + "-states")
}

// badgeDemoStates presents the reference's tinted pill treatments and the
// content edges a badge commonly meets. Badges are static labels, so there is
// no keyboard, hover or pressed state to demonstrate.
func badgeDemoStates() fluidui.Element {
	variants := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true,
	},
		NewBadge("badge-demo-accent", "New", BadgeProps{}),
		NewBadge("badge-demo-success", "Done", BadgeProps{Variant: BadgeSuccess}),
		NewBadge("badge-demo-warning", "Pending", BadgeProps{Variant: BadgeWarning}),
		NewBadge("badge-demo-danger", "Failed", BadgeProps{Variant: BadgeDanger}),
		NewBadge("badge-demo-neutral", "Draft", BadgeProps{Variant: BadgeNeutral}),
	).ID("badge-demo-variants")
	counts := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true,
	},
		NewBadge("badge-demo-count-one", "1", BadgeProps{Label: "1 unread item"}),
		NewBadge("badge-demo-count-many", "99+", BadgeProps{Label: "More than 99 items", Description: "Unread notification count"}),
		NewBadge("badge-demo-count-total", "1,204", BadgeProps{Variant: BadgeNeutral, Label: "1,204 archived items"}),
	).ID("badge-demo-counts")
	left := textStatePanel("badge-demo-variants-panel", "Variants",
		"Each semantic colour tints the pill to 15% and keeps the label at full strength.",
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10, Width: fluidui.Percent(100), NoShrink: true},
			variants,
			NewDivider("badge-demo-variants-rule"),
			counts,
		).ID("badge-demo-variants-stack"))
	edges := textStatePanel("badge-demo-edges-panel", "Content edges",
		"A badge grows with its label, keeps a single line, and can carry a longer accessible name.",
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10, Width: fluidui.Percent(100), NoShrink: true},
			NewBadge("badge-demo-long", "Awaiting platform review", BadgeProps{Variant: BadgeNeutral}),
			NewBadge("badge-demo-empty", "", BadgeProps{Label: "Empty badge"}),
			NewBadge("badge-demo-described", "Beta", BadgeProps{Description: "This workspace uses an early preview build"}),
			demoText("badge-demo-note", "Badges do not take focus or change on hover; use a button when the label must be actionable.", 11, 400, true),
		).ID("badge-demo-edges-stack"))
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	}, left, edges).ID("badge-demo-states")
}

func keycapStates(prefix string) fluidui.Element {
	shortcuts := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true,
	},
		NewKeycap(prefix+"-command", "⌘", KeycapProps{Label: "Command"}),
		NewShortcutKeycap(prefix+"-palette", "⌘K", KeycapProps{Label: "Open command palette"}),
		NewShortcutKeycap(prefix+"-save", "⌘S", KeycapProps{Label: "Save document"}),
		NewShortcutKeycap(prefix+"-mute", "⌘⇧M", KeycapProps{Label: "Mute conversation"}),
		NewShortcutKeycap(prefix+"-force-quit", "⌥⌘Esc", KeycapProps{Label: "Force quit the frontmost app"}),
		NewKeycap(prefix+"-copy", "⌘C", KeycapProps{Label: "Copy"}),
	).ID(prefix + "-shortcuts")
	disabled := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true,
	},
		NewKeycap(prefix+"-normal", "⌘P", KeycapProps{Label: "Print", Description: "Available"}),
		NewKeycap(prefix+"-disabled-save", "⌘S", KeycapProps{
			Label: "Save document", Description: "Disabled until the document changes", Disabled: true,
		}),
		NewKeycap(prefix+"-disabled-undo", "⌘Z", KeycapProps{
			Label: "Undo", Description: "Disabled at the start of history", Disabled: true,
		}),
	).ID(prefix + "-disabled")
	edges := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true,
	},
		NewKeycap(prefix+"-single", "P", KeycapProps{Label: "P"}),
		NewKeycap(prefix+"-empty", "", KeycapProps{Label: "Empty keycap"}),
		NewKeycap(prefix+"-long", "⌘⇧⌥K", KeycapProps{Label: "Long shortcut combination"}),
		NewKeycap(prefix+"-word", "Space", KeycapProps{Label: "Space bar"}),
	).ID(prefix + "-edges")

	left := textStatePanel(prefix+"-shortcuts-panel", "Shortcuts",
		"Glyphs follow the host platform: ⌘⇧M stays symbolic on macOS and reads Ctrl+Shift+M elsewhere.",
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10, Width: fluidui.Percent(100), NoShrink: true},
			shortcuts,
			NewDivider(prefix+"-shortcuts-rule"),
			NewText(prefix+"-shortcuts-note", "Shortcut keycaps are static labels; they never enter the keyboard focus order.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		).ID(prefix+"-shortcuts-stack"))
	right := textStatePanel(prefix+"-states-panel", "States and edges",
		"The disabled treatment quiets the fill, border and ink. Width grows with the label while single keys keep a square minimum.",
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Percent(100), NoShrink: true},
			disabled,
			NewDivider(prefix+"-states-rule"),
			edges,
		).ID(prefix+"-states-stack"))
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	}, left, right).ID(prefix + "-states")
}

func textDemoStates() fluidui.Element {
	left := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0),
	},
		textStatePanel("text-panel-scale", "Type scale",
			"Large title through caption use one system ramp.",
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Percent(100)},
				NewText("text-scale-large", "Quiet by default", TextProps{Variant: TextLargeTitle}),
				NewText("text-scale-title", "Section heading", TextProps{Variant: TextTitle}),
				NewText("text-scale-headline", "Group heading", TextProps{Variant: TextHeadline}),
				NewText("text-scale-body", "Running text stays comfortable to read at the system body size.", TextProps{Variant: TextBody}),
				NewText("text-scale-caption", "Supporting detail", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
			).ID("text-scale-stack"))).ID("text-demo-left")
	right := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0),
	},
		textStatePanel("text-panel-tones", "Tones and weights",
			"Semantic theme colours stay above the 4.5:1 reading threshold.",
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Percent(100)},
				NewText("text-tone-default", "Default reading text", TextProps{Variant: TextBody, Tone: TextToneDefault}),
				NewText("text-tone-muted", "Muted supporting text", TextProps{Variant: TextBody, Tone: TextToneMuted}),
				NewText("text-tone-primary", "System accent value", TextProps{Variant: TextBody, Tone: TextTonePrimary}),
				NewText("text-tone-destructive", "Needs attention", TextProps{Variant: TextBody, Tone: TextToneDestructive}),
				NewDivider("text-tone-rule"),
				NewText("text-weight-medium", "Medium emphasis", TextProps{Variant: TextBody, Weight: 500}),
				NewText("text-weight-semibold", "Semibold emphasis", TextProps{Variant: TextBody, Weight: 600}),
			).ID("text-tone-stack"))).ID("text-demo-right")
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	}, left, right).ID("text-demo-states")
}

func textFieldDemoStates() fluidui.Element {
	editing := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 10, Width: fluidui.Percent(100), NoShrink: true,
	},
		textFieldDemoRow("textfield-demo-normal", "Normal · filled",
			TextFieldProps{Value: "Ada Lovelace", Label: "Full name"}),
		textFieldDemoRow("textfield-demo-placeholder", "Placeholder",
			TextFieldProps{Placeholder: "name@example.com", Label: "Email address"}),
		textFieldDemoRow("textfield-demo-focus", "Focus · press Tab",
			TextFieldProps{Placeholder: "Click or press Tab", Label: "Search"}),
		textFieldDemoRow("textfield-demo-password", "Password",
			TextFieldProps{Value: "correct horse", Password: true, Label: "Password"}),
	).ID("textfield-demo-editing")
	edges := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 10, Width: fluidui.Percent(100), NoShrink: true,
	},
		textFieldDemoRow("textfield-demo-disabled", "Disabled",
			TextFieldProps{Value: "Locked value", Disabled: true, Label: "Locked name"}),
		textFieldDemoRow("textfield-demo-invalid", "Invalid",
			TextFieldProps{
				Value: "ada@", Invalid: true, Label: "Email address",
				Description: "Enter a complete email address",
			}),
		textFieldDemoRow("textfield-demo-long", "Long value · horizontal scroll",
			TextFieldProps{
				Value: "A very long single-line value keeps the caret in view while the field scrolls",
				Label: "Notes",
			}),
		textFieldDemoNarrow("textfield-demo-narrow"),
	).ID("textfield-demo-edges")
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	},
		textStatePanel("textfield-demo-editing-panel", "Editable states",
			"The calm card surface keeps the 8 px corner geometry; focus mixes the border to the system accent and adds a soft glow.",
			editing),
		textStatePanel("textfield-demo-edges-panel", "Disabled and edge states",
			"Disabled fields fade without changing geometry, invalid fields use the destructive token, and narrow or long values stay single-line.",
			edges),
	).ID("textfield-demo-states")
}

func textFieldDemoRow(id, label string, props TextFieldProps) fluidui.Element {
	field := NewTextField(id, props)
	field.Widget.Flex.Width = fluidui.Percent(100)
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 4, Width: fluidui.Percent(100), NoShrink: true,
	},
		demoText(id+"-label", label, 12, 400, true),
		field,
	).ID(id + "-row")
}

func textFieldDemoNarrow(id string) fluidui.Element {
	field := NewTextField(id, TextFieldProps{Value: "Narrow", Label: "Narrow field"})
	field.Widget.Flex.Width = fluidui.Px(150)
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 4, Width: fluidui.Percent(100), NoShrink: true,
	},
		demoText(id+"-label", "Narrow · 150 px", 12, 400, true),
		field,
	).ID(id + "-row")
}

func labelDemoStates() fluidui.Element {
	left := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0),
	},
		textStatePanel("label-panel-secondary", "Secondary labels",
			"Muted labels describe nearby content without competing with it.",
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Percent(100)},
				NewLabel("label-default", "Supporting description"),
				NewLabel("label-metadata", "Updated 2 minutes ago"),
				NewLabel("label-hint", "Optional; visible to workspace members."),
				NewDivider("label-secondary-rule"),
				NewLabel("label-note", "Labels are static text; controls keep their own focus and interaction."),
			).ID("label-secondary-stack"))).ID("label-demo-left")
	right := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0),
	},
		textStatePanel("label-panel-context", "Labels in context",
			"Field names and values share a row while the label stays quiet.",
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Percent(100)},
				labelValueRow("label-row-name", "Account", "Ada Lovelace"),
				labelValueRow("label-row-plan", "Plan", "Team"),
				labelValueRow("label-row-role", "Role", "Editor"),
				NewDivider("label-context-rule"),
				NewLabel("label-context-help", "Secondary descriptions explain state without changing semantics."),
			).ID("label-context-stack"))).ID("label-demo-right")
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	}, left, right).ID("label-demo-states")
}

func iconDemoStates() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 18, AlignItems: fluidui.AlignCenter, Width: fluidui.Percent(100),
	},
		textStatePanel("icon-demo-default-panel", "Default symbols", "Icons inherit theme ink and use a compact 16 px size.",
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 18, AlignItems: fluidui.AlignCenter},
				NewIcon("icon-demo-search", lucide.Search, IconProps{}),
				NewIcon("icon-demo-bell", lucide.Bell, IconProps{Size: 20, Weight: IconWeightMedium}),
				NewIcon("icon-demo-star", lucide.Star, IconProps{Size: 24, Weight: IconWeightSemibold}),
			).ID("icon-demo-defaults")),
		textStatePanel("icon-demo-framed-panel", "Aligned frame", "The symbol stays centred inside a larger toolbar square.",
			NewIcon("icon-demo-framed", lucide.Settings, IconProps{Size: 16, Frame: 32, Label: "Settings"}),
		),
	).ID("icon-demo-states")
}

func textStatePanel(id, title, description string, content fluidui.Element) fluidui.Element {
	panel := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column,
		Padding:   fluidui.AllEdges(14),
		Gap:       8,
		Width:     fluidui.Percent(100),
		MinWidth:  fluidui.Px(0),
	},
		demoText(id+"-title", title, 13, 600, false),
		demoText(id+"-description", description, 11, 400, true),
		content,
	).ID(id)
	panel.Widget.Paint = paintDemoPanel
	return panel
}

func richTextStates() fluidui.Element {
	plain := "Run the build and read the log"
	basic := NewRichText("rich-text-basic", plain, RichTextProps{
		Label:       "Styled rich text",
		Description: "Bold and inline code runs",
	},
		RichTextSpan{Start: strings.Index(plain, "build"), End: strings.Index(plain, "build") + len("build"), Weight: 700},
		RichTextSpan{Start: strings.Index(plain, "log"), End: strings.Index(plain, "log") + len("log"), Mono: true},
	)
	wrappedText := "A paragraph with bold words long enough to wrap onto lines in a narrow column while keeping its inline code intact."
	wrapped := NewRichText("rich-text-wrap", wrappedText, RichTextProps{
		Label:       "Wrapped rich text",
		Description: "Bold and inline code across line breaks",
	},
		RichTextSpan{Start: strings.Index(wrappedText, "bold"), End: strings.Index(wrappedText, "bold") + len("bold"), Weight: 700, Italic: true},
		RichTextSpan{Start: strings.Index(wrappedText, "inline code"), End: strings.Index(wrappedText, "inline code") + len("inline code"), Mono: true},
	)
	selectionText := "This sentence is selected."
	selection := NewRichText("rich-text-selection", selectionText, RichTextProps{
		Label:       "Selected rich text",
		Description: "Initial selection with the system accent",
		Selection:   &RichTextRange{Anchor: 0, Caret: len([]rune("This sentence"))},
	})
	syntaxText := "const answer = 42"
	syntax := NewRichText("rich-text-syntax", syntaxText, RichTextProps{
		Label:       "Syntax-colored rich text",
		Description: "A Go declaration",
		Syntax:      syntax.Go,
	})
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	},
		richTextStateCard("rich-text-card-basic", "Styled runs", "Bold and inline code share the paragraph's line box.", basic),
		richTextStateCard("rich-text-card-wrap", "Wrapped runs", "Styles survive line breaks and a narrow column.", wrapped),
		richTextStateCard("rich-text-card-selection", "Selection", "Pointer drags and Shift+arrows select; Ctrl/Cmd+C copies.", selection),
		richTextStateCard("rich-text-card-syntax", "Syntax colour", "FluidUI's shared lexical palette with NanoUI typography.", syntax),
	).ID("rich-text-states")
}

func richTextStateCard(id, title, description string, body fluidui.Element) fluidui.Element {
	card := NewCard(id, CardProps{
		Label:  title,
		Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(16), Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0), NoShrink: true},
	},
		demoText(id+"-title", title, 13, 600, false),
		demoText(id+"-description", description, 11, 400, true),
		body.WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), NoShrink: true}),
	)
	return card
}

func scrollViewStates() fluidui.Element {
	left := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 16, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0),
	},
		statePanel("scroll-panel-normal", "Normal · top edge",
			"Content starts at the top; the overlay thumb appears only when needed.",
			NewScrollView("scroll-view-normal", ScrollViewProps{
				ContentHeight: 698,
				Label:         "Normal scroll view",
				Description:   "At the top edge",
			}, demoScrollContent("scroll-normal-content", false))),
		statePanel("scroll-panel-focus", "Focused",
			"Tab or click the view; the blue focus ring follows the system accent.",
			NewScrollView("scroll-view-focus", ScrollViewProps{
				ContentHeight: 698,
				Offset:        fluidui.ScrollOffset{Y: 180},
				Label:         "Focused scroll view",
				Description:   "Keyboard focus is on this scroll view",
			}, demoScrollContent("scroll-focus-content", false))),
		statePanel("scroll-panel-disabled", "Disabled",
			"Wheel, touch and keyboard input are ignored while content stays visible.",
			NewScrollView("scroll-view-disabled", ScrollViewProps{
				ContentHeight: 698,
				Disabled:      true,
				Label:         "Disabled scroll view",
				Description:   "Input is disabled",
			}, demoScrollContent("scroll-disabled-content", true))),
	).ID("scroll-states-left")
	right := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 16, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0),
	},
		statePanel("scroll-panel-active", "Active · scrolling",
			"A mid-content offset with the thumb tracking the native scroll position.",
			NewScrollView("scroll-view-active", ScrollViewProps{
				ContentHeight: 698,
				Offset:        fluidui.ScrollOffset{Y: 320},
				Label:         "Active scroll view",
			}, demoScrollContent("scroll-active-content", false))),
		statePanel("scroll-panel-bottom", "Bottom edge",
			"The offset is clamped at the final row; no extra rubber band is held.",
			NewScrollView("scroll-view-bottom", ScrollViewProps{
				ContentHeight: 698,
				Offset:        fluidui.ScrollOffset{Y: 548},
				Label:         "Bottom-edge scroll view",
				Description:   "Scrolled to the end of the content",
			}, demoScrollContent("scroll-bottom-content", false))),
	).ID("scroll-states-right")
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	}, left, right).ID("scroll-view-states")
}

func statePanel(id, title, description string, content fluidui.Element) fluidui.Element {
	panel := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column,
		Padding:   fluidui.AllEdges(14),
		Gap:       8,
		Width:     fluidui.Percent(100),
		MinWidth:  fluidui.Px(0),
	},
		demoText(id+"-title", title, 13, 600, false),
		demoText(id+"-description", description, 11, 400, true),
		content.WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(150), NoShrink: true}),
	).ID(id)
	panel.Widget.Paint = paintDemoPanel
	return panel
}

func demoScrollContent(id string, muted bool) fluidui.Element {
	rows := make([]fluidui.Element, 0, 16)
	for i := range 16 {
		rowID := fmt.Sprintf("%s-row-%02d", id, i)
		row := fluidui.NewFlex(fluidui.FlexStyle{
			Direction:  fluidui.Row,
			Height:     fluidui.Px(38),
			Padding:    fluidui.Edges{Left: 12, Right: 12},
			AlignItems: fluidui.AlignCenter,
			Width:      fluidui.Percent(100),
			NoShrink:   true,
		}, demoText(rowID+"-label", fmt.Sprintf("Content row %02d", i+1), 12, 400, muted)).ID(rowID)
		row.Widget.Paint = paintDemoRow
		rows = append(rows, row)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column,
		Gap:       6,
		Width:     fluidui.Percent(100),
	}, rows...).ID(id)
}

func demoText(id, text string, size float64, weight int, muted bool) fluidui.Element {
	tone := TextToneDefault
	if muted {
		tone = TextToneMuted
	}
	return NewText(id, text, TextProps{Size: size, Weight: weight, Tone: tone})
}

func paintDemoPanel(r *fluidui.Renderer, b fluidui.Rect) {
	shadowAlpha := 24
	if r.Theme.Dark {
		shadowAlpha = 90
	}
	r.Shadow(fluidui.Rect{X: b.X, Y: b.Y + 2, W: b.W, H: b.H}, 12, 16, color.NRGBA{A: uint8(shadowAlpha)})
	r.Fill(b, 12, r.Theme.Card)
	r.Border(b, 12, 1, r.Theme.Border)
}

func paintDemoRow(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, 6, r.Theme.Secondary)
	r.Border(b, 6, 1, r.Theme.Border)
}

// checkboxDemoStates presents every reference state in two calm panels. The
// controls are live, so hovering, focusing, clicking or pressing Space updates
// the same native state that the labels describe.
func checkboxDemoStates(prefix string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	},
		textStatePanel(prefix+"-demo-states-panel", "Selection states",
			"Unchecked, checked, disabled and invalid rows share the same 18 px box and 13 px label.",
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Percent(100)},
				NewCheckbox(prefix+"-normal", CheckboxProps{Label: "System notifications"}),
				NewCheckbox(prefix+"-checked", CheckboxProps{Label: "Include diagnostics", Checked: true}),
				NewCheckbox(prefix+"-disabled", CheckboxProps{Label: "Background sync", Checked: true, Disabled: true}),
				NewCheckbox(prefix+"-invalid", CheckboxProps{Label: "Accept terms", Invalid: true, Description: "Required to continue"}),
			).ID(prefix+"-demo-selection")),
		textStatePanel(prefix+"-demo-edge-panel", "Labels and edges",
			"Hover or focus a live row, or use a long label to see it truncate inside the pressable area.",
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Percent(100)},
				NewCheckbox(prefix+"-hover", CheckboxProps{Label: "Hover or focus this row"}),
				NewCheckbox(prefix+"-long", CheckboxProps{Label: "Send a weekly summary of every workspace activity and unread mention"}),
				NewCheckbox(prefix+"-described", CheckboxProps{Label: "Share anonymous usage data", Description: "No document contents are collected"}),
				checkboxUnlabelled(prefix+"-unlabelled"),
			).ID(prefix+"-demo-edges")),
	).ID(prefix + "-demo-states")
}

// checkboxUnlabelled shows the compact square used when no visible label is
// present. The demo supplies the accessible name explicitly, as the public API
// documentation recommends for icon-only controls.
func checkboxUnlabelled(id string) fluidui.Element {
	checkbox := NewCheckbox(id, CheckboxProps{})
	name := "Unlabelled checkbox"
	checkbox.Widget.Accessibility = &fluidui.AccessibilityOptions{
		Label:       &name,
		Description: "An 18 by 18 pixel checkbox without a visible label",
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter, Width: fluidui.Percent(100)},
		checkbox,
		demoText(id+"-caption", "Unlabelled · 18 px", 12, 400, true),
	).ID(id + "-row")
}

// imageDemoStates presents one bitmap in four treatments. Every frame shares a
// theme-aware backdrop so contained images show the configured bounds and
// transparent corners remain visible in both palettes.
func imageDemoStates(prefix string) fluidui.Element {
	bitmap := demoImageBitmap()
	opacity := 0.45
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	},
		imageStatePanel(prefix+"-contain-panel", "Fit · contain",
			"The default contain fit letterboxes the image inside its bounds without changing its 3:2 aspect ratio.",
			imageFrame(prefix+"-contain", bitmap, ImageProps{
				Label:       "Contained landscape image",
				Description: "A 3:2 gradient fitted inside a landscape frame",
				Radius:      8,
			})),
		imageStatePanel(prefix+"-cover-panel", "Fit · cover",
			"Cover fills the frame, keeps the aspect ratio and crops the overflow symmetrically.",
			imageFrame(prefix+"-cover", bitmap, ImageProps{
				Fit:         fluidui.ImageCover,
				Label:       "Covered landscape image",
				Description: "A 3:2 gradient cropped to fill its frame",
				Radius:      8,
			})),
		imageStatePanel(prefix+"-radius-panel", "Corner radius",
			"Rounded clipping follows the theme-facing frame and keeps the bitmap edges inside the radius.",
			imageFrame(prefix+"-radius", bitmap, ImageProps{
				Fit:         fluidui.ImageCover,
				Label:       "Rounded landscape image",
				Description: "A 24 pixel corner radius applied to the bitmap bounds",
				Radius:      24,
			})),
		imageStatePanel(prefix+"-opacity-panel", "Opacity",
			"Group opacity fades the image over the frame surface without changing layout.",
			imageFrame(prefix+"-opacity", bitmap, ImageProps{
				Fit:         fluidui.ImageCover,
				Opacity:     &opacity,
				Label:       "Translucent landscape image",
				Description: "A landscape image at 45 percent opacity",
				Radius:      8,
			})),
	).ID(prefix + "-states")
}

func imageStatePanel(id, title, description string, content fluidui.Element) fluidui.Element {
	panel := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column,
		Padding:   fluidui.AllEdges(14),
		Gap:       8,
		Grow:      1,
		Basis:     fluidui.Px(0),
		MinWidth:  fluidui.Px(0),
	},
		demoText(id+"-title", title, 13, 600, false),
		demoText(id+"-description", description, 11, 400, true),
		content,
	).ID(id)
	panel.Widget.Paint = paintDemoPanel
	return panel
}

// imageFrame gives an image a stable presentation box. The secondary surface
// makes contain letterboxing and rounded-corner clipping legible in light and
// dark palettes instead of blending into the surrounding card.
func imageFrame(id string, bitmap *fluidui.Bitmap, props ImageProps) fluidui.Element {
	image := NewImage(id, props).WithFlex(fluidui.FlexStyle{
		Width: fluidui.Percent(100), Height: fluidui.Percent(100),
	})
	frame := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Px(150),
		MinWidth: fluidui.Px(0), NoShrink: true,
	}, image).ID(id + "-frame")
	frame.Widget.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		r.Fill(bounds, 12, r.Theme.Secondary)
		r.Border(bounds, 12, 1, r.Theme.Border)
	}
	return frame
}

// demoImageBitmap builds a dependency-free 3:2 gradient for the shared image
// examples. Applications normally pass bitmaps decoded with fluidui.DecodeBitmap or
// fluidui.LoadBitmap from PNG, JPEG or GIF data.
func demoImageBitmap() *fluidui.Bitmap {
	const width, height = 240, 160
	source := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			mix := (float64(x)/(width-1) + float64(y)/(height-1)) / 2
			source.SetRGBA(x, y, color.RGBA{
				R: uint8(10 + 235*mix),
				G: uint8(132 + 44*(1-mix)),
				B: uint8(255 - 214*mix),
				A: 255,
			})
		}
	}
	bitmap, err := fluidui.NewBitmap(source)
	if err != nil {
		return nil
	}
	return bitmap
}

// switchDemoStates presents the standalone switch and the labelled toggle form
// side by side. The off/on/disabled rows stay interactive; Tab reaches the
// native switch controls and the theme's blue ring marks keyboard focus.
func switchDemoStates() fluidui.Element {
	switches := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 10, Width: fluidui.Percent(100), NoShrink: true,
	},
		switchDemoRow("switch-demo-off", "Off", NewSwitch("switch-off", SwitchProps{})),
		switchDemoRow("switch-demo-on", "On · active", NewSwitch("switch-on", SwitchProps{Checked: true})),
		switchDemoRow("switch-demo-focus", "Focus · press Tab", NewSwitch("switch-focus", SwitchProps{})),
		switchDemoRow("switch-demo-disabled", "Disabled", NewSwitch("switch-disabled", SwitchProps{Checked: true, Disabled: true})),
		NewDivider("switch-demo-rule"),
		demoText("switch-demo-note", "The standalone switch is a 40 × 24 pill; the knob travels 16 px with the native eased transition.", 11, 400, true),
	).ID("switch-demo-switches")
	toggles := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 12, Width: fluidui.Percent(100), NoShrink: true,
	},
		NewToggle("toggle-wifi", "Wi-Fi", ToggleProps{Checked: true}),
		NewToggle("toggle-bluetooth", "Bluetooth", ToggleProps{}),
		NewToggle("toggle-sync", "Sync on power", ToggleProps{Checked: true}),
		NewToggle("toggle-low-power", "Low Power Mode", ToggleProps{Disabled: true}),
		NewDivider("switch-demo-toggle-rule"),
		demoText("switch-demo-toggle-note", "Toggles keep switch semantics and a 10 px label gap; they are not pressed buttons.", 11, 400, true),
	).ID("switch-demo-toggles")
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	},
		textStatePanel("switch-demo-switch-panel", "Switch states",
			"Off, on, keyboard focus and disabled feedback use theme tokens only.", switches),
		textStatePanel("switch-demo-toggle-panel", "Labelled toggles",
			"The reference row pairs the pill with a quiet 13 px label and switch semantics.", toggles),
	).ID("switch-demo-states")
}

func switchDemoRow(id, label string, control fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 12, Height: fluidui.Px(32),
		AlignItems: fluidui.AlignCenter, Width: fluidui.Percent(100), NoShrink: true,
	},
		control,
		demoText(id+"::label", label, 13, 400, false),
	).ID(id)
}

// progressDemoStates presents the determinate fraction range and display-only
// states. Values outside [0,1] are shown clamped.
func progressDemoStates(prefix string) fluidui.Element {
	values := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 12, Width: fluidui.Percent(100), NoShrink: true,
	},
		progressDemoRow(prefix+"-empty", "Empty · 0%", 0, false),
		progressDemoRow(prefix+"-partial", "Partial · 35%", .35, false),
		progressDemoRow(prefix+"-active", "Active · 68%", .68, false),
		progressDemoRow(prefix+"-complete", "Complete · 100%", 1, false),
	).ID(prefix + "-values")
	edges := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 12, Width: fluidui.Percent(100), NoShrink: true,
	},
		progressDemoRow(prefix+"-disabled", "Disabled · 68%", .68, true),
		progressDemoRow(prefix+"-clamped-low", "Clamped low · −60%", -.6, false),
		progressDemoRow(prefix+"-clamped-high", "Clamped high · 160%", 1.6, false),
		progressDemoNarrowRow(prefix+"-narrow"),
	).ID(prefix + "-edges")
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	},
		textStatePanel(prefix+"-demo-values-panel", "Determinate values", "The reference's 6 px capsule track eases between fractions from empty to complete.", values),
		textStatePanel(prefix+"-demo-edges-panel", "States and edges", "Progress is display-only, so hover and focus do not apply; disabled and clamped values stay legible.", edges),
	).ID(prefix + "-demo-states")
}

func progressDemoRow(id, label string, value float64, disabled bool) fluidui.Element {
	bar := NewProgress(id, ProgressProps{Value: value, Label: label, Disabled: disabled})
	bar.Widget.Flex = &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(ProgressHeight), NoShrink: true}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Width: fluidui.Percent(100), NoShrink: true},
		demoText(id+"-label", label, 11, 400, true), bar).ID(id + "-row")
}

func progressDemoNarrowRow(id string) fluidui.Element {
	bar := NewProgress(id, ProgressProps{Value: .4, Label: "Narrow track"})
	bar.Widget.Flex = &fluidui.FlexStyle{Width: fluidui.Px(96), Height: fluidui.Px(ProgressHeight), NoShrink: true}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Width: fluidui.Percent(100), NoShrink: true},
		demoText(id+"-label", "Narrow · 96 px", 11, 400, true), bar).ID(id + "-row")
}

// segmentedControlDemoStates presents the live reference states. Each control
// keeps native selection, arrow-key navigation and eased feedback, so hovering,
// tabbing, clicking or pressing the arrow keys updates the state the captions
// describe.
func segmentedControlDemoStates(prefix string) fluidui.Element {
	states := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 14, Width: fluidui.Percent(100), NoShrink: true,
	},
		segmentedDemoRow(prefix+"-normal", "Selected · Week",
			segmentedFrame(prefix+"-normal-control", 280, SegmentedControlProps{
				Label: "Report range",
				Options: []SegmentedOption{
					{Value: "day", Text: "Day"},
					{Value: "week", Text: "Week"},
					{Value: "month", Text: "Month"},
				},
				Value: "week",
			})),
		segmentedDemoRow(prefix+"-disabled-option", "One option disabled",
			segmentedFrame(prefix+"-disabled-option-control", 280, SegmentedControlProps{
				Label: "View mode",
				Options: []SegmentedOption{
					{Value: "list", Text: "List"},
					{Value: "grid", Text: "Grid"},
					{Value: "board", Text: "Board", Disabled: true},
				},
				Value: "grid",
			})),
		segmentedDemoRow(prefix+"-disabled", "Disabled control",
			segmentedFrame(prefix+"-disabled-control", 280, SegmentedControlProps{
				Label:    "Alignment",
				Options:  []SegmentedOption{{Value: "left", Text: "Left"}, {Value: "center", Text: "Centre"}, {Value: "right", Text: "Right"}},
				Value:    "center",
				Disabled: true,
			})),
	).ID(prefix + "-states-stack")
	edges := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 14, Width: fluidui.Percent(100), NoShrink: true,
	},
		segmentedDemoRow(prefix+"-two", "Two options · compact edge",
			segmentedFrame(prefix+"-two-control", 240, SegmentedControlProps{
				Label:   "Appearance",
				Options: []SegmentedOption{{Value: "light", Text: "Light"}, {Value: "dark", Text: "Dark"}},
				Value:   "light",
			})),
		segmentedDemoRow(prefix+"-long", "Long labels truncate inside equal segments",
			segmentedFrame(prefix+"-long-control", 400, SegmentedControlProps{
				Label: "Timeline",
				Options: []SegmentedOption{
					{Value: "today", Text: "Today"},
					{Value: "last-seven", Text: "Last 7 days"},
					{Value: "last-thirty", Text: "Last 30 days"},
					{Value: "custom", Text: "Custom range"},
				},
				Value: "last-seven",
			})),
		NewDivider(prefix+"-edge-rule"),
		demoText(prefix+"-edge-note",
			"Equal segments fill the available width; hover adds a quiet 35% surface wash and selection eases over 200 ms.", 11, 400, true),
	).ID(prefix + "-edges-stack")
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	},
		textStatePanel(prefix+"-states-panel", "States",
			"The selected segment uses the card surface, semibold text and a soft lowered shadow.", states),
		textStatePanel(prefix+"-edges-panel", "Edges and interaction",
			"Hover or Tab into a control to see the shared focus ring and quiet hover feedback.", edges),
	).ID(prefix + "-states")
}

func segmentedDemoRow(id, caption string, control fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 6, Width: fluidui.Percent(100), NoShrink: true,
	},
		demoText(id+"-caption", caption, 11, 400, true),
		control,
	).ID(id)
}

func segmentedFrame(id string, width float64, props SegmentedControlProps) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Width: fluidui.Px(width), NoShrink: true,
	}, NewSegmentedControl(id, props)).ID(id + "-frame")
}
