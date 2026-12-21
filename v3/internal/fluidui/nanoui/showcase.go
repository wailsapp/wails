package nanoui

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// ShowcaseWidth and ShowcaseHeight preserve a comfortable desktop scale for
// the NanoUI component set's native demonstration window.
const ShowcaseWidth, ShowcaseHeight = 1180, 1040

// NewShowcase builds the NanoUI landmark demo. It shows the heading hierarchy
// and card surface at their reference proportions, alongside focus, hover,
// disabled and content edge cases, scroll views and dividers. Press T in
// cmd/nanoui-demo to compare the light and dark palettes.
func NewShowcase() fluidui.Element {
	board := fluidui.NewFlex(fluidui.FlexStyle{
		Width:     fluidui.Px(ShowcaseWidth),
		NoShrink:  true,
		Direction: fluidui.Column,
		Padding:   fluidui.AllEdges(32),
		Gap:       20,
	}).ID("nanoui-board")
	board.Widget.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		r.Fill(bounds, 0, r.Theme.Background)
	}

	header := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		sized(text("nanoui-title", "Card surface", 28, 700), 0, 34),
		paragraph("nanoui-subtitle", "A calm macOS-inspired grouping surface with rounded geometry, a 16 px inset and an understated lowered shadow.", 720),
	).ID("nanoui-header")

	row1 := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 20, NoShrink: true},
		overviewCard(),
		statesCard(),
		nestedCard(),
	).ID("nanoui-row-1")
	row2 := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 20, NoShrink: true},
		edgeCard(),
		longCopyCard(),
		tokensCard(),
	).ID("nanoui-row-2")

	scrollHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		sized(text("nanoui-scrollview-title", "Scroll view", 28, 700), 0, 34),
		paragraph("nanoui-scrollview-subtitle", "Quiet native scrolling with overlay indicators, keyboard focus and disabled states.", 720),
	).ID("nanoui-scrollview-header")

	textHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewText("nanoui-text-title", "Text", TextProps{Variant: TextLargeTitle}),
		NewText("nanoui-text-subtitle", "System typography with one consistent size and weight ramp, semantic theme tones and readable contrast.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-text-header")

	textFieldHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewHeading("nanoui-textfield-title", "Text Field", HeadingProps{Level: HeadingLevel1}),
		NewText("nanoui-textfield-subtitle", "A 34 px single-line field with a calm card surface, rounded geometry, a blue accent focus border and glow, and native selection, IME and caret behaviour.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-textfield-header")

	richHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewHeading("nanoui-rich-text-title", "Rich text", HeadingProps{Level: HeadingLevel1}),
		NewText("nanoui-rich-text-subtitle", "Styled runs, selection and syntax colour in a single native paragraph.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-rich-text-header")
	labelHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewText("nanoui-label-title", "Label", TextProps{Variant: TextLargeTitle}),
		NewLabel("nanoui-label-subtitle", "NanoUI's muted small-label treatment for secondary descriptions, legible in light and dark themes."),
	).ID("nanoui-label-header")

	iconHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewText("nanoui-icon-title", "Icons", TextProps{Variant: TextLargeTitle}),
		NewText("nanoui-icon-subtitle", "A 16 px default symbol with proportional weights, theme ink and an optional square frame for alignment.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-icon-header")

	imageHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewHeading("nanoui-image-title", "Image", HeadingProps{Level: HeadingLevel1}),
		NewText("nanoui-image-subtitle", "Native bitmap fitting with preserved aspect ratio, rounded clipping and group opacity.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-image-header")
	sliderHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewHeading("nanoui-slider-title", "Slider", HeadingProps{Level: HeadingLevel1}),
		NewText("nanoui-slider-subtitle", "A slim accent range and raised thumb with native pointer, keyboard and accessibility behaviour.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-slider-header")
	buttonHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewText("nanoui-button-title", "Buttons", TextProps{Variant: TextLargeTitle}),
		NewText("nanoui-button-subtitle", "NanoUI's rounded control geometry, subdued secondary and ghost surfaces, blue primary accent and eased interaction states.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-button-header")

	badgeHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewText("nanoui-badge-title", "Badge", TextProps{Variant: TextLargeTitle}),
		NewText("nanoui-badge-subtitle", "A compact pill with softly tinted semantic surfaces, semibold coloured labels and no interaction state by design.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-badge-header")

	keycapHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewHeading("nanoui-keycap-title", "Keyboard keycap", HeadingProps{Level: HeadingLevel1}),
		NewText("nanoui-keycap-subtitle", "A compact shortcut label with a 6% foreground fill, a 12% border, muted 10.5 px text and platform-correct glyphs.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-keycap-header")

	checkboxHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewHeading("nanoui-checkbox-title", "Checkbox", HeadingProps{Level: HeadingLevel1}),
		NewText("nanoui-checkbox-subtitle", "A compact 18 px rounded box with an eased checkmark, hover tint, accent fill and an aligned label.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-checkbox-header")

	switchHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewHeading("nanoui-switch-title", "Switch & Toggle", HeadingProps{Level: HeadingLevel1}),
		NewText("nanoui-switch-subtitle", "NanoUI's 40 × 24 pill switch with eased knob travel, success-green selection and a 10 px label gap.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-switch-header")
	progressHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewHeading("nanoui-progress-title", "Progress", HeadingProps{Level: HeadingLevel1}),
		NewText("nanoui-progress-subtitle", "A slim rounded track, blue accent fill and eased determinate value transition, with clamped values and progress accessibility semantics.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-progress-header")

	segmentedHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewHeading("nanoui-segmented-title", "Segmented Control", HeadingProps{Level: HeadingLevel1}),
		NewText("nanoui-segmented-subtitle", "An inset rounded track with an eased card-colored selection, quiet hover and native arrow-key navigation.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-segmented-header")

	virtualListHeader := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true},
		NewHeading("nanoui-virtual-list-title", "Virtualised List", HeadingProps{Level: HeadingLevel1}),
		NewText("nanoui-virtual-list-subtitle", "Uniform 36 px rows painted on demand, with stable identities, an accent selection and native keyboard navigation.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
	).ID("nanoui-virtual-list-header")

	board = board.WithChildren(header, headingShowcaseSection(), row1, row2, buttonHeader, buttonShowcaseSection(), badgeHeader, badgeShowcaseSection(), keycapHeader, keycapStates("nanoui-keycap"), textFieldHeader, textFieldShowcaseSection(), scrollHeader, scrollViewStates(), dividerShowcaseSection(),
		iconHeader, iconShowcaseSection(), textHeader, textShowcaseSection(), labelHeader, labelShowcaseSection(), richHeader, richTextShowcaseSection(),
		sliderHeader, sliderShowcaseSection(), imageHeader, imageDemoStates("nanoui-image"), checkboxHeader, checkboxShowcaseSection(), switchHeader, switchShowcaseSection(), progressHeader, progressShowcaseSection(), segmentedHeader, segmentedControlShowcaseSection(), virtualListHeader, VirtualListDemoSection().Content)
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, board).ID("nanoui-scroll")
	return fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)},
		scroll.WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)})).ID("nanoui-root")
}

func overviewCard() fluidui.Element {
	card := NewCard("nanoui-card-overview", CardProps{
		Label:       "Overview card",
		Description: "A white or dark surface with a soft shadow.",
		Layout:      cardLayout(358, 340),
	},
		sized(text("nanoui-card-overview::eyebrow", "NANOUI · SURFACE", 11, 600), 0, 16),
		sized(text("nanoui-card-overview::title", "Quiet by default", 20, 600), 0, 26),
		paragraph("nanoui-card-overview::body", "Cards group related content without competing with it. The surface, radius and shadow come from the active NanoUI theme.", 0),
		sized(fluidui.NewSeparator().ID("nanoui-card-overview::rule"), 0, 1),
		paragraph("nanoui-card-overview::caption", "Padding stays at 16 logical pixels at every density.", 0),
		sized(fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, NoShrink: true},
			fluidui.NewButton("Continue", fluidui.ButtonProps{}).ID("nanoui-card-overview::primary").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(34), NoShrink: true}),
			fluidui.NewButton("Details", fluidui.ButtonProps{Variant: fluidui.Secondary}).ID("nanoui-card-overview::secondary").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(34), NoShrink: true}),
		).ID("nanoui-card-overview::actions"), 0, 34),
	)
	card.Widget.Flex.AlignItems = fluidui.AlignStart
	return card
}

func statesCard() fluidui.Element {
	card := NewCard("nanoui-card-states", CardProps{
		Label:       "Surface state card",
		Description: "Focus, hover and disabled controls inside an unchanged card surface.",
		Layout:      cardLayout(358, 340),
	},
		sized(text("nanoui-card-states::title", "States around the surface", 20, 600), 0, 26),
		paragraph("nanoui-card-states::body", "The card itself is a grouping surface. Controls inside it keep their native focus, hover and disabled feedback.", 0),
		sized(text("nanoui-card-states::focus-label", "Keyboard focus", 12, 500), 0, 18),
		sized(fluidui.NewButton("Focused action", fluidui.ButtonProps{}).ID("nanoui-card-states::focus").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(170), Height: fluidui.Px(34), NoShrink: true}), 0, 34),
		sized(text("nanoui-card-states::hover-label", "Pointer hover", 12, 500), 0, 18),
		sized(fluidui.NewButton("Hovered action", fluidui.ButtonProps{Variant: fluidui.Secondary}).ID("nanoui-card-states::hover").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(170), Height: fluidui.Px(34), NoShrink: true}), 0, 34),
		sized(text("nanoui-card-states::disabled-label", "Disabled", 12, 500), 0, 18),
		sized(fluidui.NewButton("Unavailable", fluidui.ButtonProps{Variant: fluidui.Outline, Disabled: true}).ID("nanoui-card-states::disabled").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(170), Height: fluidui.Px(34), NoShrink: true}), 0, 34),
	)
	card.Widget.Flex.AlignItems = fluidui.AlignStart
	return card
}

func nestedCard() fluidui.Element {
	inner := NewCard("nanoui-card-nested::inner", CardProps{
		Label:  "Inner card",
		Layout: &fluidui.FlexStyle{Width: fluidui.Percent(100), Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(14)},
	},
		sized(text("nanoui-card-nested::inner-title", "Inner card", 15, 600), 0, 20),
		paragraph("nanoui-card-nested::inner-body", "Nested surfaces keep the same corner family and step down in elevation.", 0),
	)
	card := NewCard("nanoui-card-nested", CardProps{
		Label:       "Nested cards",
		Description: "A card surface containing another card surface.",
		Layout:      cardLayout(358, 340),
	},
		sized(text("nanoui-card-nested::title", "Surfaces compose", 20, 600), 0, 26),
		paragraph("nanoui-card-nested::body", "Use the card as a composable container; lower-level FluidUI layout still owns the arrangement.", 0),
		sized(inner, 0, 116),
	)
	card.Widget.Flex.AlignItems = fluidui.AlignStart
	return card
}

func edgeCard() fluidui.Element {
	empty := NewCard("nanoui-card-edge::empty", CardProps{
		Label:  "Empty card",
		Layout: &fluidui.FlexStyle{Width: fluidui.Px(158), Height: fluidui.Px(126), MinWidth: fluidui.Px(0), Padding: fluidui.AllEdges(CardPadding)},
	})
	narrow := NewCard("nanoui-card-edge::narrow", CardProps{
		Label:  "Narrow card",
		Layout: &fluidui.FlexStyle{Width: fluidui.Px(158), Height: fluidui.Px(126), MinWidth: fluidui.Px(0), Direction: fluidui.Column, Gap: 4, Padding: fluidui.AllEdges(CardPadding)},
	},
		sized(text("nanoui-card-edge::narrow-title", "Narrow", 14, 600), 0, 18),
		sized(mutedText("nanoui-card-edge::narrow-body", "Corners stay rounded.", 11, 400), 0, 18),
	)
	card := NewCard("nanoui-card-edge", CardProps{
		Label:       "Edge states",
		Description: "Empty and narrow card surfaces.",
		Layout:      cardLayout(358, 340),
	},
		sized(text("nanoui-card-edge::title", "Edge sizes", 20, 600), 0, 26),
		paragraph("nanoui-card-edge::body", "An empty card is still a visible surface. Narrow cards preserve the corner radius and inset without clipping their content.", 0),
		sized(fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 10, NoShrink: true}, empty, narrow).ID("nanoui-card-edge::pair"), 0, 126),
	)
	card.Widget.Flex.AlignItems = fluidui.AlignStart
	return card
}

func longCopyCard() fluidui.Element {
	card := NewCard("nanoui-card-copy", CardProps{
		Label:       "Long copy card",
		Description: "A card with multiple pieces of supporting content.",
		Layout:      cardLayout(358, 340),
	},
		sized(text("nanoui-card-copy::title", "Supporting content", 20, 600), 0, 26),
		paragraph("nanoui-card-copy::body", "The reference card has no border: separation comes from the elevated surface, generous spacing and the muted text token.", 0),
		sized(text("nanoui-card-copy::item-1", "12 px corner geometry", 13, 500), 0, 19),
		sized(text("nanoui-card-copy::item-2", "16 px content inset", 13, 500), 0, 19),
		sized(text("nanoui-card-copy::item-3", "4 px lowered shadow", 13, 500), 0, 19),
		sized(fluidui.NewSeparator().ID("nanoui-card-copy::rule"), 0, 1),
		paragraph("nanoui-card-copy::note", "Text wraps are owned by the hosting layout; the card only contributes its surface and inset.", 0),
	)
	card.Widget.Flex.AlignItems = fluidui.AlignStart
	return card
}

func tokensCard() fluidui.Element {
	card := NewCard("nanoui-card-tokens", CardProps{
		Label:       "Theme token card",
		Description: "NanoUI card tokens for light and dark appearance.",
		Layout:      cardLayout(358, 340),
	},
		sized(text("nanoui-card-tokens::title", "Theme tokens", 20, 600), 0, 26),
		paragraph("nanoui-card-tokens::body", "Surfaces use semantic tokens, so switching the renderer to the dark palette keeps child text legible.", 0),
		sized(swatchRow("nanoui-card-tokens::light", "Light", false), 0, 34),
		sized(swatchRow("nanoui-card-tokens::dark", "Dark", true), 0, 34),
		sized(fluidui.NewSeparator().ID("nanoui-card-tokens::rule"), 0, 1),
		paragraph("nanoui-card-tokens::hint", "Press T in the demo window to toggle the system palette.", 0),
	)
	card.Widget.Flex.AlignItems = fluidui.AlignStart
	return card
}

func swatchRow(id, label string, dark bool) fluidui.Element {
	surface := fluidui.RGB(0xffffff)
	background := fluidui.RGB(0xf5f5f7)
	if dark {
		surface, background = fluidui.RGB(0x2c2c2e), fluidui.RGB(0x1c1c1e)
	}
	swatch := fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
		r.Fill(bounds, 6, surface)
		r.Border(bounds, 6, 1, r.Theme.Border)
	}).ID(id + "::surface")
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 10, AlignItems: fluidui.AlignCenter, NoShrink: true},
		text(id+"::label", label, 12, 500).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(38), Height: fluidui.Px(18)}),
		swatch.WithFlex(fluidui.FlexStyle{Width: fluidui.Px(54), Height: fluidui.Px(26)}),
		fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
			r.Fill(bounds, 6, background)
			r.Border(bounds, 6, 1, r.Theme.Border)
		}).ID(id+"::background").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(54), Height: fluidui.Px(26)}),
		mutedText(id+"::hint", "surface / background", 11, 400).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(130), Height: fluidui.Px(18)}),
	).ID(id)
}

// textFieldShowcaseSection frames the reference's single-line field states in
// two unchanged NanoUI cards. The fields are live, so hovering, clicking or
// tabbing to them updates the same native editing state as the demo app.
func textFieldShowcaseSection() fluidui.Element {
	cardStyle := &fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 10, Padding: fluidui.AllEdges(18),
		Width: fluidui.Px(548), Height: fluidui.Px(340), NoShrink: true,
	}
	editing := NewCard("nanoui-textfield-card-editing", CardProps{
		Label:       "Text field states",
		Description: "NanoUI single-line fields in normal, placeholder, focus and password states.",
		Layout:      cardStyle,
	},
		NewText("nanoui-textfield-card-editing::title", "Editable states", TextProps{Variant: TextTitle}),
		NewText("nanoui-textfield-card-editing::caption", "The 8 px rounded surface rests on the card token; focus mixes the border to the system accent and adds a soft 25 percent glow.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		textFieldShowcaseRow("nanoui-textfield-normal", "Normal · filled",
			TextFieldProps{Value: "Ada Lovelace", Label: "Full name"}),
		textFieldShowcaseRow("nanoui-textfield-placeholder", "Placeholder",
			TextFieldProps{Placeholder: "name@example.com", Label: "Email address"}),
		textFieldShowcaseRow("nanoui-textfield-focus", "Focus · press Tab",
			TextFieldProps{Placeholder: "Click or press Tab", Label: "Search"}),
		textFieldShowcaseRow("nanoui-textfield-password", "Password",
			TextFieldProps{Value: "correct horse", Password: true, Label: "Password"}),
	)
	edges := NewCard("nanoui-textfield-card-edges", CardProps{
		Label:       "Text field states and edges",
		Description: "Disabled, invalid, long-value and narrow NanoUI text fields.",
		Layout:      cardStyle,
	},
		NewText("nanoui-textfield-card-edges::title", "Disabled and edge states", TextProps{Variant: TextTitle}),
		NewText("nanoui-textfield-card-edges::caption", "Disabled fields keep their geometry at half opacity; invalid fields use the destructive token and long values scroll horizontally.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		textFieldShowcaseRow("nanoui-textfield-disabled", "Disabled",
			TextFieldProps{Value: "Locked value", Disabled: true, Label: "Locked name"}),
		textFieldShowcaseRow("nanoui-textfield-invalid", "Invalid",
			TextFieldProps{
				Value: "ada@", Invalid: true, Label: "Email address",
				Description: "Enter a complete email address",
			}),
		textFieldShowcaseRow("nanoui-textfield-long", "Long value · horizontal scroll",
			TextFieldProps{
				Value: "A very long single-line value keeps the caret in view while the field scrolls",
				Label: "Notes",
			}),
		textFieldShowcaseNarrow("nanoui-textfield-narrow"),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 20, AlignItems: fluidui.AlignStart, NoShrink: true,
	}, editing, edges).ID("nanoui-textfield-section")
}

func textFieldShowcaseRow(id, label string, props TextFieldProps) fluidui.Element {
	field := NewTextField(id, props)
	field.Widget.Flex.Width = fluidui.Percent(100)
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 4, Width: fluidui.Percent(100), NoShrink: true,
	},
		NewText(id+"-label", label, TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		field,
	).ID(id + "-row")
}

func textFieldShowcaseNarrow(id string) fluidui.Element {
	field := NewTextField(id, TextFieldProps{Value: "Narrow", Label: "Narrow field"})
	field.Widget.Flex.Width = fluidui.Px(150)
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 4, Width: fluidui.Percent(100), NoShrink: true,
	},
		NewText(id+"-label", "Narrow · 150 px", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		field,
	).ID(id + "-row")
}

// checkboxShowcaseSection frames the reference's selection states in two
// unchanged NanoUI cards. The rows are live controls; hover, keyboard focus,
// Space activation and the eased checkmark use the same native state as the
// demo app.
func checkboxShowcaseSection() fluidui.Element {
	states := NewCard("nanoui-checkbox-states", CardProps{
		Label:       "Checkbox states",
		Description: "NanoUI checkbox selection, disabled and invalid states.",
		Layout:      cardLayout(548, 330),
	},
		NewText("nanoui-checkbox-states-title", "Selection states", TextProps{Variant: TextHeadline}),
		NewText("nanoui-checkbox-states-copy", "The checked box fills with the system accent while the checkmark eases in over 220 ms.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
		NewCheckbox("nanoui-checkbox-normal", CheckboxProps{Label: "System notifications"}),
		NewCheckbox("nanoui-checkbox-hover", CheckboxProps{Label: "Hover or focus this row"}),
		NewCheckbox("nanoui-checkbox-checked", CheckboxProps{Label: "Include diagnostics", Checked: true}),
		NewCheckbox("nanoui-checkbox-disabled", CheckboxProps{Label: "Background sync", Checked: true, Disabled: true}),
		NewCheckbox("nanoui-checkbox-invalid", CheckboxProps{Label: "Accept terms", Invalid: true, Description: "Required to continue"}),
	)
	edges := NewCard("nanoui-checkbox-edges", CardProps{
		Label:       "Checkbox label edge cases",
		Description: "Long, described, invalid and unlabelled checkbox rows.",
		Layout:      cardLayout(548, 330),
	},
		NewText("nanoui-checkbox-edges-title", "Labels and edges", TextProps{Variant: TextHeadline}),
		NewText("nanoui-checkbox-edges-copy", "Long labels truncate inside the pressable row and an empty label keeps the box compact.", TextProps{Variant: TextBody, Tone: TextToneMuted}),
		NewCheckbox("nanoui-checkbox-long", CheckboxProps{Label: "Send a weekly summary of every workspace activity and unread mention"}),
		NewCheckbox("nanoui-checkbox-described", CheckboxProps{Label: "Share anonymous usage data", Description: "No document contents are collected"}),
		NewCheckbox("nanoui-checkbox-invalid-checked", CheckboxProps{Label: "Renew licence", Checked: true, Invalid: true}),
		checkboxShowcaseUnlabelled(),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 20, NoShrink: true}, states, edges).ID("nanoui-checkbox-showcase")
}

func checkboxShowcaseUnlabelled() fluidui.Element {
	checkbox := NewCheckbox("nanoui-checkbox-unlabelled", CheckboxProps{})
	name := "Unlabelled checkbox"
	checkbox.Widget.Accessibility = &fluidui.AccessibilityOptions{
		Label:       &name,
		Description: "An 18 by 18 pixel checkbox without a visible label",
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter, Width: fluidui.Percent(100)},
		checkbox,
		NewText("nanoui-checkbox-unlabelled-caption", "Unlabelled · 18 px", TextProps{Size: 12, Tone: TextToneMuted}),
	).ID("nanoui-checkbox-unlabelled-row")
}

func cardLayout(width, height float64) *fluidui.FlexStyle {
	return &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(CardPadding), Width: fluidui.Px(width), Height: fluidui.Px(height), MinWidth: fluidui.Px(0), NoShrink: true}
}

func text(id, value string, size float64, weight int) fluidui.Element {
	return NewText(id, value, TextProps{Size: size, Weight: weight})
}

func mutedText(id, value string, size float64, weight int) fluidui.Element {
	return NewText(id, value, TextProps{Size: size, Weight: weight, Tone: TextToneMuted})
}

func paragraph(id, value string, width float64) fluidui.Element {
	style := fluidui.FlexStyle{NoShrink: true}
	if width > 0 {
		style.Width = fluidui.Px(width)
	} else {
		style.Width = fluidui.Percent(100)
	}
	return fluidui.NewTypography(value, fluidui.TypographyProps{Style: fluidui.MutedText}).ID(id).WithFlex(style)
}

func sized(e fluidui.Element, width, height float64) fluidui.Element {
	style := fluidui.FlexStyle{}
	if e.Widget.Flex != nil {
		style = *e.Widget.Flex
	}
	if width > 0 {
		style.Width = fluidui.Px(width)
	}
	if height > 0 {
		style.Height = fluidui.Px(height)
	}
	style.NoShrink = true
	return e.WithFlex(style)
}

func headingShowcaseSection() fluidui.Element {
	hierarchy := NewCard("nanoui-heading-hierarchy", CardProps{
		Label:       "Heading hierarchy",
		Description: "Six compact heading steps with fixed line boxes.",
		Layout: &fluidui.FlexStyle{
			Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(18),
			Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0),
		},
	},
		headingSample("nanoui-heading-level-1", "Display heading", HeadingLevel1),
		headingSample("nanoui-heading-level-2", "Section heading", HeadingLevel2),
		headingSample("nanoui-heading-level-3", "Grouped content", HeadingLevel3),
		headingSample("nanoui-heading-level-4", "Card heading", HeadingLevel4),
		headingSample("nanoui-heading-level-5", "Inline heading", HeadingLevel5),
		headingSample("nanoui-heading-level-6", "Compact label", HeadingLevel6),
	)

	context := NewCard("nanoui-heading-context", CardProps{
		Label:       "Headings in context",
		Description: "Theme-aware heading ink and consistent vertical rhythm.",
		Layout: &fluidui.FlexStyle{
			Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(18),
			Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0),
		},
	},
		NewHeading("nanoui-heading-context::title", "Headings in context", HeadingProps{Level: HeadingLevel3}),
		paragraph("nanoui-heading-context::body", "Heading ink comes from the active theme's foreground token. Switching to the dark palette keeps the same hierarchy legible without hard-coded colours.", 0),
		sized(NewDivider("nanoui-heading-context::rule"), 0, DividerThickness),
		headingSample("nanoui-heading-context::card-title", "A card title", HeadingLevel4),
		headingSample("nanoui-heading-context::body-title", "A supporting heading", HeadingLevel5),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 20, AlignItems: fluidui.AlignStart, NoShrink: true,
	}, hierarchy, context).ID("nanoui-heading-section")
}

func headingSample(id, value string, level HeadingLevel) fluidui.Element {
	metrics := HeadingStyle(level)
	heading := NewHeading(id, value, HeadingProps{Level: level}).
		WithFlex(fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0), Height: fluidui.Px(metrics.LineHeight), NoShrink: true})
	caption := mutedText(id+"::metrics",
		fmt.Sprintf("%g px · %g px line · %d", metrics.Size, metrics.LineHeight, metrics.Weight), 11, 400)
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Height: fluidui.Px(metrics.LineHeight), Gap: 16,
		AlignItems: fluidui.AlignCenter, Width: fluidui.Percent(100), NoShrink: true,
	}, heading, caption).ID(id + "::row")
}

func richTextShowcaseSection() fluidui.Element {
	basicText := "Run the build and read the log"
	basic := NewRichText("nanoui-rich-text-basic", basicText, RichTextProps{
		Label:       "Rich text styles",
		Description: "Bold and inline code runs",
	},
		RichTextSpan{Start: strings.Index(basicText, "build"), End: strings.Index(basicText, "build") + len("build"), Weight: 700},
		RichTextSpan{Start: strings.Index(basicText, "log"), End: strings.Index(basicText, "log") + len("log"), Mono: true},
	)
	selectedText := "Selected words keep the paragraph intact."
	selected := NewRichText("nanoui-rich-text-selection", selectedText, RichTextProps{
		Label:       "Rich text selection",
		Description: "An initial range with the system accent",
		Selection:   &RichTextRange{Anchor: 0, Caret: len([]rune("Selected words"))},
	})
	wrappedText := "Bold and inline code runs wrap across lines while staying selectable."
	wrapped := NewRichText("nanoui-rich-text-wrap", wrappedText, RichTextProps{
		Label:       "Wrapped rich text",
		Description: "Styles across wrapped lines",
	},
		RichTextSpan{Start: strings.Index(wrappedText, "Bold"), End: strings.Index(wrappedText, "Bold") + len("Bold"), Weight: 700},
		RichTextSpan{Start: strings.Index(wrappedText, "inline code"), End: strings.Index(wrappedText, "inline code") + len("inline code"), Mono: true},
	)
	syntaxText := "const answer = 42"
	syntaxView := NewRichText("nanoui-rich-text-syntax", syntaxText, RichTextProps{
		Label:       "Syntax-colored rich text",
		Description: "A Go declaration",
		Syntax:      syntax.Go,
	})
	cardStyle := &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(18), Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0), NoShrink: true}
	styles := NewCard("nanoui-rich-text-card-styles", CardProps{Label: "Rich text styles", Layout: cardStyle},
		text("nanoui-rich-text-card-styles::title", "Styled runs", 16, 600),
		basic,
		fluidui.NewSeparator().ID("nanoui-rich-text-card-styles::rule"),
		selected,
	)
	colors := NewCard("nanoui-rich-text-card-colors", CardProps{Label: "Rich text syntax and wrapping", Layout: cardStyle},
		text("nanoui-rich-text-card-colors::title", "Wrapping and syntax", 16, 600),
		wrapped,
		fluidui.NewSeparator().ID("nanoui-rich-text-card-colors::rule"),
		syntaxView,
	)
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 20, NoShrink: true}, styles, colors).ID("nanoui-rich-text-section")
}

func dividerShowcaseSection() fluidui.Element {
	inContext := NewCard("nanoui-divider-context", CardProps{
		Label:  "Divider context",
		Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(18)},
	},
		text("nanoui-divider-context::title", "Structural separators", 16, 600),
		text("nanoui-divider-context::account", "Account", 13, 400),
		NewDivider("nanoui-divider-horizontal"),
		text("nanoui-divider-context::notifications", "Notifications", 13, 400),
		NewDivider("nanoui-divider-horizontal-two"),
		text("nanoui-divider-context::privacy", "Privacy", 13, 400),
	)
	inline := NewCard("nanoui-divider-inline", CardProps{
		Label:  "Inline separators",
		Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(18)},
	},
		text("nanoui-divider-inline::title", "Inline separators", 16, 600),
		fluidui.NewFlex(fluidui.FlexStyle{
			Direction: fluidui.Row, Height: fluidui.Px(28), Gap: 14, AlignItems: fluidui.AlignCenter, NoShrink: true,
		},
			text("nanoui-divider-inline::overview", "Overview", 13, 400),
			NewVerticalDivider("nanoui-divider-vertical"),
			text("nanoui-divider-inline::activity", "Activity", 13, 400),
			NewVerticalDivider("nanoui-divider-vertical-two"),
			text("nanoui-divider-inline::settings", "Settings", 13, 400),
		).ID("nanoui-divider-inline::row"),
		text("nanoui-divider-inline::note", "Dividers are presentation-only; interaction and focus belong to neighboring controls.", 12, 400),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 20, NoShrink: true}, inContext, inline).ID("nanoui-divider-section")
}

func labelShowcaseSection() fluidui.Element {
	treatments := NewCard("nanoui-label-treatments", CardProps{
		Label:       "Label treatments",
		Description: "Muted small labels for field names, metadata and secondary descriptions.",
		Layout: &fluidui.FlexStyle{
			Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(18),
			Width: fluidui.Px(548), Height: fluidui.Px(300), NoShrink: true,
		},
	},
		NewText("nanoui-label-treatments::title", "Secondary labels", TextProps{Variant: TextTitle}),
		NewLabel("nanoui-label-treatments::intro", "Labels use the muted system colour at the small type step."),
		labelValueRow("nanoui-label-field", "Field label", "Display name"),
		labelValueRow("nanoui-label-description", "Secondary description", "Visible to workspace members"),
		labelValueRow("nanoui-label-metadata", "Metadata", "Updated 2 minutes ago"),
		NewDivider("nanoui-label-treatments::rule"),
		NewLabel("nanoui-label-treatments::note", "Labels stay legible on the page background and inside card surfaces."),
		NewLabel("nanoui-label-treatments::hint", "Press T to compare the light and dark palettes."),
	)
	context := NewCard("nanoui-label-context", CardProps{
		Label:       "Labels in context",
		Description: "Labels paired with the values they describe.",
		Layout: &fluidui.FlexStyle{
			Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(18),
			Width: fluidui.Px(548), Height: fluidui.Px(300), NoShrink: true,
		},
	},
		NewText("nanoui-label-context::title", "Labels in context", TextProps{Variant: TextTitle}),
		NewLabel("nanoui-label-context::intro", "A label names a nearby value without competing with it."),
		labelValueRow("nanoui-label-context::account", "Account", "Ada Lovelace"),
		labelValueRow("nanoui-label-context::plan", "Plan", "Team"),
		labelValueRow("nanoui-label-context::role", "Role", "Editor"),
		NewDivider("nanoui-label-context::rule"),
		NewLabel("nanoui-label-context::help", "Descriptions explain secondary state; interaction stays with the associated control."),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 20, NoShrink: true}, treatments, context).ID("nanoui-label-section")
}

func labelValueRow(id, label, value string) fluidui.Element {
	name := NewLabel(id+"::label", label)
	style := fluidui.FlexStyle{Width: fluidui.Px(150), NoShrink: true}
	if name.Widget.Flex != nil {
		style.Height = name.Widget.Flex.Height
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 12, AlignItems: fluidui.AlignCenter, NoShrink: true},
		name.WithFlex(style),
		NewText(id+"::value", value, TextProps{Size: 13}),
	).ID(id)
}

func iconShowcaseSection() fluidui.Element {
	metrics := NewCard("nanoui-icon-metrics", CardProps{
		Label:       "Icon sizes and weights",
		Description: "NanoUI icon sizing, proportional weights and theme ink.",
		Layout: &fluidui.FlexStyle{
			Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(18),
			Width: fluidui.Px(548), Height: fluidui.Px(376), NoShrink: true,
		},
	},
		NewText("nanoui-icon-metrics::title", "Sizes and weights", TextProps{Variant: TextTitle}),
		NewText("nanoui-icon-metrics::caption", "The default 16 px symbol sits on the label rhythm; weights thicken the line without changing its box.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		iconExampleRow("nanoui-icon-size-12", "Small", "12 px", NewIcon("nanoui-icon-size-12::icon", lucide.Search, IconProps{Size: 12})),
		iconExampleRow("nanoui-icon-size-16", "Default", "16 px · theme foreground", NewIcon("nanoui-icon-size-16::icon", lucide.Settings, IconProps{})),
		iconExampleRow("nanoui-icon-size-24", "Large", "24 px", NewIcon("nanoui-icon-size-24::icon", lucide.House, IconProps{Size: 24})),
		NewDivider("nanoui-icon-metrics::rule"),
		iconExampleRow("nanoui-icon-weight-regular", "Regular", "default", NewIcon("nanoui-icon-weight-regular::icon", lucide.Bell, IconProps{Weight: IconWeightRegular})),
		iconExampleRow("nanoui-icon-weight-medium", "Medium", "slightly heavier", NewIcon("nanoui-icon-weight-medium::icon", lucide.Bell, IconProps{Weight: IconWeightMedium})),
		iconExampleRow("nanoui-icon-weight-semibold", "Semibold", "emphasis", NewIcon("nanoui-icon-weight-semibold::icon", lucide.Bell, IconProps{Weight: IconWeightSemibold})),
		iconExampleRow("nanoui-icon-weight-bold", "Bold", "strongest", NewIcon("nanoui-icon-weight-bold::icon", lucide.Bell, IconProps{Weight: IconWeightBold})),
	)

	toolbar := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 6, AlignItems: fluidui.AlignCenter, NoShrink: true},
		iconFrameCell("nanoui-icon-toolbar-search", NewIcon("nanoui-icon-toolbar-search::icon", lucide.Search, IconProps{Frame: 28}), 28),
		iconFrameCell("nanoui-icon-toolbar-bell", NewIcon("nanoui-icon-toolbar-bell::icon", lucide.Bell, IconProps{Frame: 28}), 28),
		iconFrameCell("nanoui-icon-toolbar-settings", NewIcon("nanoui-icon-toolbar-settings::icon", lucide.Settings, IconProps{Frame: 28}), 28),
	).ID("nanoui-icon-toolbar")
	colors := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 6, AlignItems: fluidui.AlignCenter, NoShrink: true},
		NewIcon("nanoui-icon-color-default", lucide.Heart, IconProps{Frame: 24}),
		NewIcon("nanoui-icon-color-accent", lucide.Heart, IconProps{Frame: 24, Color: Light().Primary}),
		NewIcon("nanoui-icon-color-muted", lucide.Heart, IconProps{Frame: 24, Color: Light().MutedForeground}),
	).ID("nanoui-icon-colors")

	frames := NewCard("nanoui-icon-frames", CardProps{
		Label:       "Icon square frames",
		Description: "Optional square frames that keep symbols aligned beside text and controls.",
		Layout: &fluidui.FlexStyle{
			Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(18),
			Width: fluidui.Px(548), Height: fluidui.Px(376), NoShrink: true,
		},
	},
		NewText("nanoui-icon-frames::title", "Square frames", TextProps{Variant: TextTitle}),
		NewText("nanoui-icon-frames::caption", "A frame sizes the icon's box while the glyph keeps its own size, so unequal symbols share one alignment edge.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		iconExampleRow("nanoui-icon-frame-none", "No frame", "glyph is the box", NewIcon("nanoui-icon-frame-none::icon", lucide.Star, IconProps{})),
		iconExampleRow("nanoui-icon-frame-24", "24 frame", "16 px glyph", iconFrameCell("nanoui-icon-frame-24::icon", NewIcon("nanoui-icon-frame-24::glyph", lucide.Star, IconProps{Size: 16, Frame: 24}), 24)),
		iconExampleRow("nanoui-icon-frame-32", "32 frame", "20 px glyph", iconFrameCell("nanoui-icon-frame-32::icon", NewIcon("nanoui-icon-frame-32::glyph", lucide.Star, IconProps{Size: 20, Frame: 32}), 32)),
		NewDivider("nanoui-icon-frames::rule"),
		iconExampleRow("nanoui-icon-toolbar-row", "Toolbar", "3 × 28 frames", toolbar),
		iconExampleRow("nanoui-icon-colors-row", "Ink", "foreground · accent · muted", colors),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 20, AlignItems: fluidui.AlignStart, NoShrink: true}, metrics, frames).ID("nanoui-icon-section")
}

func iconExampleRow(id, label, note string, slot fluidui.Element) fluidui.Element {
	labelText := NewText(id+"::label", label, TextProps{Variant: TextCaption, Tone: TextToneMuted}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(72), Height: fluidui.Px(18), NoShrink: true})
	slotBox := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Width: fluidui.Px(84), Height: fluidui.Px(34),
		AlignItems: fluidui.AlignCenter, Justify: fluidui.JustifyStart, NoShrink: true,
	}, slot).ID(id + "::slot")
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 10, Height: fluidui.Px(34), AlignItems: fluidui.AlignCenter, NoShrink: true,
	},
		labelText,
		slotBox,
		NewText(id+"::note", note, TextProps{Variant: TextCaption, Tone: TextToneMuted}),
	).ID(id)
}

// iconFrameCell draws the frame bounds behind a framed icon so the showcase can
// show alignment explicitly. The icon widget itself paints only the symbol.
func iconFrameCell(id string, icon fluidui.Element, frame float64) fluidui.Element {
	cell := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Width: fluidui.Px(frame), Height: fluidui.Px(frame),
		AlignItems: fluidui.AlignCenter, Justify: fluidui.JustifyCenter, NoShrink: true,
	}, icon).ID(id)
	cell.Widget.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		r.Fill(bounds, 7, r.Theme.Secondary)
		r.Border(bounds, 7, 1, r.Theme.Border)
	}
	return cell
}
func textShowcaseSection() fluidui.Element {
	scale := NewCard("nanoui-text-scale", CardProps{
		Label:       "Type scale",
		Description: "NanoUI system text sizes and weights.",
		Layout: &fluidui.FlexStyle{
			Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(18),
			Width: fluidui.Px(548), Height: fluidui.Px(320), NoShrink: true,
		},
	},
		NewText("nanoui-text-scale::title", "Type scale", TextProps{Variant: TextTitle}),
		NewText("nanoui-text-scale::caption", "One ramp keeps headings, labels and running text in proportion.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		textVariantRow("nanoui-text-large-title", "Large title", TextLargeTitle, "Quiet by default"),
		textVariantRow("nanoui-text-title-sample", "Title", TextTitle, "Section heading"),
		textVariantRow("nanoui-text-headline", "Headline", TextHeadline, "Group heading"),
		textVariantRow("nanoui-text-body", "Body", TextBody, "Running text stays comfortable to read."),
		textVariantRow("nanoui-text-caption", "Caption", TextCaption, "Supporting detail"),
	)
	tones := NewCard("nanoui-text-tones", CardProps{
		Label:       "Text tones and weights",
		Description: "Semantic theme colours and consistent emphasis weights.",
		Layout: &fluidui.FlexStyle{
			Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(18),
			Width: fluidui.Px(548), Height: fluidui.Px(320), NoShrink: true,
		},
	},
		NewText("nanoui-text-tones::title", "Tones and weights", TextProps{Variant: TextTitle}),
		NewText("nanoui-text-tones::caption", "Every tone clears the 4.5:1 reading contrast threshold on background and card surfaces.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		textToneRow("nanoui-text-tone-default", "Default", "Primary reading text", TextProps{Tone: TextToneDefault}),
		textToneRow("nanoui-text-tone-muted", "Muted", "Supporting detail", TextProps{Tone: TextToneMuted}),
		textToneRow("nanoui-text-tone-primary", "Primary", "System accent value", TextProps{Tone: TextTonePrimary}),
		textToneRow("nanoui-text-tone-destructive", "Destructive", "Needs attention", TextProps{Tone: TextToneDestructive}),
		NewDivider("nanoui-text-tones::rule"),
		textToneRow("nanoui-text-weight-regular", "Regular", "400 · running text", TextProps{Weight: 400}),
		textToneRow("nanoui-text-weight-medium", "Medium", "500 · labels", TextProps{Weight: 500}),
		textToneRow("nanoui-text-weight-semibold", "Semibold", "600 · headings", TextProps{Weight: 600}),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 20, NoShrink: true}, scale, tones).ID("nanoui-text-section")
}

func textVariantRow(id, label string, variant TextVariant, sample string) fluidui.Element {
	return textRow(id, label,
		NewText(id+"::sample", sample, TextProps{Variant: variant}))
}

func textToneRow(id, label, sample string, props TextProps) fluidui.Element {
	return textRow(id, label, NewText(id+"::sample", sample, props))
}

func textRow(id, label string, sample fluidui.Element) fluidui.Element {
	name := NewText(id+"::label", label, TextProps{Variant: TextCaption, Tone: TextToneMuted})
	labelStyle := fluidui.FlexStyle{Width: fluidui.Px(94), NoShrink: true}
	if name.Widget.Flex != nil {
		labelStyle.Height = name.Widget.Flex.Height
	}
	sampleStyle := fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0), NoShrink: true}
	if sample.Widget.Flex != nil {
		sampleStyle.Height = sample.Widget.Flex.Height
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 12, AlignItems: fluidui.AlignCenter, NoShrink: true},
		name.WithFlex(labelStyle),
		sample.WithFlex(sampleStyle),
	).ID(id)
}

func buttonShowcaseSection() fluidui.Element {
	variants := NewCard("nanoui-button-variants", CardProps{
		Label:       "Button variants",
		Description: "Primary, secondary, ghost and danger button treatments.",
		Layout: &fluidui.FlexStyle{
			Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(18),
			Width: fluidui.Px(548), Height: fluidui.Px(292), NoShrink: true,
		},
	},
		NewText("nanoui-button-variants::title", "Variants", TextProps{Variant: TextTitle}),
		NewText("nanoui-button-variants::caption", "Secondary is the resting default. Primary uses the system blue, ghost stays quiet until interaction and danger is reserved for destructive actions.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true},
			NewButton("nanoui-button-primary", "Continue", ButtonProps{Variant: ButtonPrimary}),
			NewButton("nanoui-button-secondary", "Details", ButtonProps{Variant: ButtonSecondary}),
			NewButton("nanoui-button-ghost", "Cancel", ButtonProps{Variant: ButtonGhost}),
			NewButton("nanoui-button-danger", "Delete", ButtonProps{Variant: ButtonDanger}),
		).ID("nanoui-button-variants::row"),
		NewDivider("nanoui-button-variants::rule"),
		NewText("nanoui-button-variants::icon-title", "Icon spacing", TextProps{Variant: TextLabel}),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true},
			NewButton("nanoui-button-icon", "Save", ButtonProps{Variant: ButtonPrimary, Icon: lucide.Save}),
			NewButton("nanoui-button-icon-secondary", "Next", ButtonProps{Variant: ButtonSecondary, Icon: lucide.ArrowRight}),
			NewButton("nanoui-button-icon-only", "", ButtonProps{
				Variant: ButtonGhost, Icon: lucide.Plus, Label: "Add item", Description: "Adds an item to the list",
			}).WithTooltip("Add item"),
		).ID("nanoui-button-variants::icons"),
	)

	states := NewCard("nanoui-button-states", CardProps{
		Label:       "Button states",
		Description: "Focused, disabled and compact edge states.",
		Layout: &fluidui.FlexStyle{
			Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(18),
			Width: fluidui.Px(548), Height: fluidui.Px(292), NoShrink: true,
		},
	},
		NewText("nanoui-button-states::title", "States and edges", TextProps{Variant: TextTitle}),
		NewText("nanoui-button-states::caption", "Tab reaches every action. Hover, focus and press ease in and out; disabled controls fade and stop responding.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter, NoShrink: true},
			NewButton("nanoui-button-focus", "Focused action", ButtonProps{Variant: ButtonPrimary}),
			NewButton("nanoui-button-hover", "Hovered action", ButtonProps{Variant: ButtonSecondary}),
		).ID("nanoui-button-states::focus-row"),
		NewDivider("nanoui-button-states::rule"),
		NewText("nanoui-button-states::disabled-title", "Disabled", TextProps{Variant: TextLabel}),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true},
			NewButton("nanoui-button-disabled-secondary", "Unavailable", ButtonProps{Variant: ButtonSecondary, Disabled: true}),
			NewButton("nanoui-button-disabled-primary", "Disabled", ButtonProps{Variant: ButtonPrimary, Disabled: true}),
			NewButton("nanoui-button-disabled-icon", "", ButtonProps{
				Variant: ButtonGhost, Icon: lucide.LockKeyhole, Disabled: true, Label: "Locked action",
			}).WithTooltip("Locked action"),
		).ID("nanoui-button-states::disabled-row"),
		NewText("nanoui-button-states::hint", "An icon-only button keeps its accessible name and tooltip, so the compact edge state stays operable.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 20, AlignItems: fluidui.AlignStart, NoShrink: true}, variants, states).ID("nanoui-button-section")
}

func badgeShowcaseSection() fluidui.Element {
	cardStyle := &fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(18),
		Width: fluidui.Px(548), Height: fluidui.Px(300), NoShrink: true,
	}
	variants := NewCard("nanoui-badge-variants", CardProps{
		Label:       "Badge variants",
		Description: "Accent, success, warning, danger and neutral pill treatments.",
		Layout:      cardStyle,
	},
		NewText("nanoui-badge-variants::title", "Semantic variants", TextProps{Variant: TextTitle}),
		NewText("nanoui-badge-variants::caption", "Every variant uses the same 8 × 2 inset, 10 px corners and 11 px semibold label; only the theme token changes.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true},
			NewBadge("nanoui-badge-accent", "New", BadgeProps{}),
			NewBadge("nanoui-badge-success", "Done", BadgeProps{Variant: BadgeSuccess}),
			NewBadge("nanoui-badge-warning", "Pending", BadgeProps{Variant: BadgeWarning}),
			NewBadge("nanoui-badge-danger", "Failed", BadgeProps{Variant: BadgeDanger}),
			NewBadge("nanoui-badge-neutral", "Draft", BadgeProps{Variant: BadgeNeutral}),
		).ID("nanoui-badge-variants::row"),
		NewDivider("nanoui-badge-variants::rule"),
		NewText("nanoui-badge-variants::counts-title", "Counts", TextProps{Variant: TextLabel}),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true},
			NewBadge("nanoui-badge-count-one", "1", BadgeProps{Label: "1 unread item"}),
			NewBadge("nanoui-badge-count-many", "99+", BadgeProps{Label: "More than 99 items", Description: "Unread notification count"}),
			NewBadge("nanoui-badge-count-total", "1,204", BadgeProps{Variant: BadgeNeutral, Label: "1,204 archived items"}),
		).ID("nanoui-badge-variants::counts"),
		NewText("nanoui-badge-variants::note", "The background is the variant color at 15% opacity; the label keeps the full token color.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
	)

	edges := NewCard("nanoui-badge-edges", CardProps{
		Label:       "Badge content edges",
		Description: "Long labels, empty content and an explicit accessible name.",
		Layout:      cardStyle,
	},
		NewText("nanoui-badge-edges::title", "Content edges", TextProps{Variant: TextTitle}),
		NewText("nanoui-badge-edges::caption", "Auto layout measures each pill from its label. Badges stay on one line and never enter the focus order.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		NewBadge("nanoui-badge-long", "Awaiting platform review", BadgeProps{Variant: BadgeNeutral}),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true},
			NewBadge("nanoui-badge-empty", "", BadgeProps{Label: "Empty badge"}),
			NewBadge("nanoui-badge-described", "Beta", BadgeProps{Description: "This workspace uses an early preview build"}),
			NewText("nanoui-badge-edges::hint", "empty · described", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		).ID("nanoui-badge-edges::row"),
		NewDivider("nanoui-badge-edges::rule"),
		NewText("nanoui-badge-edges::note", "Static labels have no hover, press or disabled treatment. Pair the badge with a button when the label must be actionable.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 20, AlignItems: fluidui.AlignStart, NoShrink: true,
	}, variants, edges).ID("nanoui-badge-section")
}

func switchShowcaseSection() fluidui.Element {
	cardStyle := &fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 10, Padding: fluidui.AllEdges(18),
		Width: fluidui.Px(548), Height: fluidui.Px(320), NoShrink: true,
	}
	switches := NewCard("nanoui-switch-card", CardProps{
		Label:       "Switch states",
		Description: "Standalone NanoUI switches in off, on, focus and disabled states.",
		Layout:      cardStyle,
	},
		NewText("nanoui-switch-card::title", "Switch states", TextProps{Variant: TextTitle}),
		NewText("nanoui-switch-card::caption", "The pill keeps its reference proportions; only the knob position and track color change with state.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		switchShowcaseRow("nanoui-switch-off-row", "Off", NewSwitch("nanoui-switch-off", SwitchProps{})),
		switchShowcaseRow("nanoui-switch-on-row", "On · active", NewSwitch("nanoui-switch-on", SwitchProps{Checked: true})),
		switchShowcaseRow("nanoui-switch-focus-row", "Focus · press Tab", NewSwitch("nanoui-switch-focus", SwitchProps{})),
		switchShowcaseRow("nanoui-switch-disabled-row", "Disabled", NewSwitch("nanoui-switch-disabled", SwitchProps{Checked: true, Disabled: true})),
		NewDivider("nanoui-switch-card::rule"),
		NewText("nanoui-switch-card::note", "Disabled switches paint at half opacity while retaining their checked geometry.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
	)
	toggles := NewCard("nanoui-toggle-card", CardProps{
		Label:       "Labelled toggles",
		Description: "NanoUI toggle rows with a 10 px gap and switch accessibility semantics.",
		Layout:      cardStyle,
	},
		NewText("nanoui-toggle-card::title", "Labelled toggles", TextProps{Variant: TextTitle}),
		NewText("nanoui-toggle-card::caption", "The reference pairs the pill with quiet 13 px text; the whole row is not a pressed button.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		NewToggle("nanoui-toggle-wifi", "Wi-Fi", ToggleProps{Checked: true}),
		NewToggle("nanoui-toggle-bluetooth", "Bluetooth", ToggleProps{}),
		NewToggle("nanoui-toggle-sync", "Sync on power", ToggleProps{Checked: true}),
		NewToggle("nanoui-toggle-low-power", "Low Power Mode", ToggleProps{Disabled: true}),
		NewDivider("nanoui-toggle-card::rule"),
		NewText("nanoui-toggle-card::note", "Labels name the switch for assistive technology; the visual text is presentational.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 20, AlignItems: fluidui.AlignStart, NoShrink: true,
	}, switches, toggles).ID("nanoui-switch-section")
}

func switchShowcaseRow(id, label string, control fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 12, Height: fluidui.Px(32),
		AlignItems: fluidui.AlignCenter, Width: fluidui.Percent(100), NoShrink: true,
	},
		control,
		NewText(id+"::label", label, TextProps{Size: 13}),
	).ID(id)
}

// progressShowcaseSection frames the determinate value range and the states
// that apply to a display-only bar in two NanoUI cards.
func progressShowcaseSection() fluidui.Element {
	cardStyle := &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(18), Width: fluidui.Px(548), Height: fluidui.Px(330), NoShrink: true}
	values := NewCard("nanoui-progress-card-values", CardProps{Label: "Progress values", Description: "Empty, partial, active and complete determinate states.", Layout: cardStyle},
		NewText("nanoui-progress-card-values::title", "Determinate values", TextProps{Variant: TextTitle}),
		NewText("nanoui-progress-card-values::caption", "The 6 px capsule track eases toward each new fraction; the accent fill never leaves the track.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		progressShowcaseRow("nanoui-progress-empty", "Empty · 0%", 0, false),
		progressShowcaseRow("nanoui-progress-partial", "Partial · 35%", .35, false),
		progressShowcaseRow("nanoui-progress-active", "Active · 68%", .68, false),
		progressShowcaseRow("nanoui-progress-complete", "Complete · 100%", 1, false),
	)
	edges := NewCard("nanoui-progress-card-edges", CardProps{Label: "Progress states and edges", Description: "Disabled, clamped and short-track progress treatments.", Layout: cardStyle},
		NewText("nanoui-progress-card-edges::title", "States and edges", TextProps{Variant: TextTitle}),
		NewText("nanoui-progress-card-edges::caption", "Progress is display-only, so there is no hover, focus or keyboard state. Disabled fades the whole bar; out-of-range values stay clamped.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		progressShowcaseRow("nanoui-progress-disabled", "Disabled · 68%", .68, true),
		progressShowcaseRow("nanoui-progress-clamped-low", "Clamped low · −60%", -.6, false),
		progressShowcaseRow("nanoui-progress-clamped-high", "Clamped high · 160%", 1.6, false),
		progressShowcaseNarrowRow("nanoui-progress-narrow"),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 20, AlignItems: fluidui.AlignStart, NoShrink: true}, values, edges).ID("nanoui-progress-section")
}

func progressShowcaseRow(id, label string, value float64, disabled bool) fluidui.Element {
	bar := NewProgress(id, ProgressProps{Value: value, Label: label, Disabled: disabled})
	bar.Widget.Flex = &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(ProgressHeight), NoShrink: true}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Width: fluidui.Percent(100), NoShrink: true},
		NewText(id+"-label", label, TextProps{Variant: TextCaption, Tone: TextToneMuted}), bar).ID(id + "-row")
}

func progressShowcaseNarrowRow(id string) fluidui.Element {
	bar := NewProgress(id, ProgressProps{Value: .4, Label: "Narrow progress track"})
	bar.Widget.Flex = &fluidui.FlexStyle{Width: fluidui.Px(96), Height: fluidui.Px(ProgressHeight), NoShrink: true}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Width: fluidui.Percent(100), NoShrink: true},
		NewText(id+"-label", "Narrow · 96 px", TextProps{Variant: TextCaption, Tone: TextToneMuted}), bar).ID(id + "-row")
}

// segmentedControlShowcaseSection frames the reference's state set in two
// unchanged NanoUI cards. The controls are live: hover, Tab, pointer selection
// and arrow keys use the same native group state as the dedicated demo app.
func segmentedControlShowcaseSection() fluidui.Element {
	cardStyle := &fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 10, Padding: fluidui.AllEdges(18),
		Width: fluidui.Px(548), Height: fluidui.Px(330), NoShrink: true,
	}
	states := NewCard("nanoui-segmented-states", CardProps{
		Label:       "Segmented control states",
		Description: "Selected, disabled-option and fully disabled NanoUI segmented controls.",
		Layout:      cardStyle,
	},
		NewText("nanoui-segmented-states::title", "States", TextProps{Variant: TextTitle}),
		NewText("nanoui-segmented-states::caption", "The selected segment carries the card surface, semibold text and a 3 px lowered shadow over the muted track.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		segmentedFrame("nanoui-segmented-normal", 300, SegmentedControlProps{
			Label: "Report range",
			Options: []SegmentedOption{
				{Value: "day", Text: "Day"},
				{Value: "week", Text: "Week"},
				{Value: "month", Text: "Month"},
			},
			Value: "week",
		}),
		segmentedFrame("nanoui-segmented-disabled-option", 300, SegmentedControlProps{
			Label: "View mode",
			Options: []SegmentedOption{
				{Value: "list", Text: "List"},
				{Value: "grid", Text: "Grid"},
				{Value: "board", Text: "Board", Disabled: true},
			},
			Value: "grid",
		}),
		segmentedFrame("nanoui-segmented-disabled", 300, SegmentedControlProps{
			Label:    "Alignment",
			Options:  []SegmentedOption{{Value: "left", Text: "Left"}, {Value: "center", Text: "Centre"}, {Value: "right", Text: "Right"}},
			Value:    "center",
			Disabled: true,
		}),
		NewDivider("nanoui-segmented-states::rule"),
		NewText("nanoui-segmented-states::note", "Disabled controls paint at 45% opacity and leave the focus order intact.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
	)

	edges := NewCard("nanoui-segmented-edges", CardProps{
		Label:       "Segmented control edges",
		Description: "Compact two-option, long-label and fully disabled segmented controls.",
		Layout:      cardStyle,
	},
		NewText("nanoui-segmented-edges::title", "Edges and interaction", TextProps{Variant: TextTitle}),
		NewText("nanoui-segmented-edges::caption", "Segments divide the available width equally; hover adds a quiet 35% surface wash and selection eases in.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
		segmentedFrame("nanoui-segmented-two", 240, SegmentedControlProps{
			Label:   "Appearance",
			Options: []SegmentedOption{{Value: "light", Text: "Light"}, {Value: "dark", Text: "Dark"}},
			Value:   "light",
		}),
		segmentedFrame("nanoui-segmented-long", 420, SegmentedControlProps{
			Label: "Timeline",
			Options: []SegmentedOption{
				{Value: "today", Text: "Today"},
				{Value: "last-seven", Text: "Last 7 days"},
				{Value: "last-thirty", Text: "Last 30 days"},
				{Value: "custom", Text: "Custom range"},
			},
			Value: "last-seven",
		}),
		NewDivider("nanoui-segmented-edges::rule"),
		NewText("nanoui-segmented-edges::note", "Tab enters the group once; arrow keys, Home and End move and select without leaving the track.", TextProps{Variant: TextCaption, Tone: TextToneMuted}),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 20, AlignItems: fluidui.AlignStart, NoShrink: true,
	}, states, edges).ID("nanoui-segmented-section")
}
