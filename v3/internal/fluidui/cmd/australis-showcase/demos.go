package main

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Every function below is one showcase demo built from base Australis components.
// The Code tab shows each function's own source (see source.go), so what you
// read is exactly what runs. Widget IDs only need to be unique per demo.

func demoButton() fluidui.Element {
	clicks := 0
	status := fluidui.NewText("button-status", "Press any button", fluidui.TextProps{})
	click := func() {
		clicks++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", clicks)
	}
	return fluidui.NewFlex("button-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex("button-row", fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("button-default", "Default", fluidui.ButtonProps{OnClick: click}),
			fluidui.NewButton("button-secondary", "Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: click}),
			fluidui.NewButton("button-outline", "Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: click}),
			fluidui.NewButton("button-ghost", "Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: click}),
			fluidui.NewButton("button-destructive", "Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: click}),
			fluidui.NewButton("button-disabled", "Disabled", fluidui.ButtonProps{Disabled: true})),
		fluidui.NewFlex("button-icons", fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("button-download", "Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: click}),
			fluidui.NewButton("button-mail", "Send email", fluidui.ButtonProps{Variant: fluidui.Secondary, Icons: fluidui.IconSlots{Leading: lucide.Mail}, OnClick: click}),
			fluidui.NewButton("button-next", "Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: click}),
			fluidui.NewButton("button-add", "", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, OnClick: click})),
		status)
}

func demoToggle() fluidui.Element {
	status := fluidui.NewText("toggle-status", "Bold is off", fluidui.TextProps{})
	row := fluidui.NewFlex("toggle-tones", fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter})
	for _, tone := range fluidui.Tones() {
		name := string(tone)
		row = row.WithChildren(fluidui.NewToggle("toggle-"+name, strings.ToUpper(name[:1])+name[1:], fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true}).Tone(tone))
	}
	return fluidui.NewFlex("toggle-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14, AlignItems: fluidui.AlignStart},
		fluidui.NewToggle("toggle-bold", "Bold", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Bold}, OnChange: func(on bool) {
			status.Widget.Text = map[bool]string{true: "Bold is on", false: "Bold is off"}[on]
		}}),
		status,
		fluidui.NewLabel("toggle-tones-label", "Tones: Tone(...) or your own Color(...)"),
		row,
		fluidui.NewToggleGroup("toggle-tone-group", fluidui.ToggleGroupProps{
			Variant: fluidui.Outline, Values: []string{"b"}, Options: []fluidui.Choice{{Value: "a", Text: "Draft"}, {Value: "b", Text: "Review"}, {Value: "c", Text: "Shipped"}},
		}).Tone(fluidui.ToneInfo),
		fluidui.NewToggle("toggle-custom", "Custom colour", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Flame}}).Color(fluidui.RGB(0xea580c)))
}

func demoToggleGroup() fluidui.Element {
	status := fluidui.NewText("group-status", "Alignment: left", fluidui.TextProps{})
	return fluidui.NewFlex("group-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewToggleGroup("group-align", fluidui.ToggleGroupProps{
			Variant: fluidui.Outline,
			Values:  []string{"left"},
			Options: []fluidui.Choice{
				{Value: "left", Text: "Left", Icons: fluidui.IconSlots{Leading: lucide.TextAlignStart}},
				{Value: "center", Text: "Center", Icons: fluidui.IconSlots{Leading: lucide.TextAlignCenter}},
				{Value: "right", Text: "Right", Icons: fluidui.IconSlots{Leading: lucide.TextAlignEnd}},
			},
			OnChange: func(values []string) {
				if len(values) > 0 {
					status.Widget.Text = "Alignment: " + values[0]
				}
			},
		}),
		status)
}

func demoInput() fluidui.Element {
	greeting := fluidui.NewText("input-greeting", "Hello, stranger!", fluidui.TextProps{})
	return fluidui.NewFlex("input-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(320)},
		fluidui.NewLabel("input-label", "Your name"),
		fluidui.NewInput("input-name", fluidui.InputProps{Placeholder: "Type a name", OnChange: func(name string) {
			if name == "" {
				name = "stranger"
			}
			greeting.Widget.Text = "Hello, " + name + "!"
		}}),
		greeting)
}

func demoTextarea() fluidui.Element {
	count := fluidui.NewText("textarea-count", "0 characters", fluidui.TextProps{})
	return fluidui.NewFlex("textarea-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewLabel("textarea-label", "Message").For("textarea-message"),
		fluidui.NewTextarea("textarea-message", fluidui.TextareaProps{Placeholder: "Write something…", OnChange: func(text string) {
			count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
		}}).WithHeight(fluidui.Px(110)),
		count,
		fluidui.NewLabel("textarea-resizable-label", "Notes (drag the corner to resize)").For("textarea-notes"),
		fluidui.NewTextarea("textarea-notes", fluidui.TextareaProps{Placeholder: "Resizable is opt-in…", Resizable: true}).WithHeight(fluidui.Px(90)))
}

func demoCheckbox() fluidui.Element {
	continueButton := fluidui.NewButton("checkbox-continue", "Continue", fluidui.ButtonProps{Disabled: true})
	return fluidui.NewFlex("checkbox-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		fluidui.NewFlex("checkbox-row", fluidui.FlexStyle{Direction: fluidui.Row, Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox("checkbox-terms", fluidui.CheckboxProps{OnChange: func(on bool) {
				continueButton.Widget.Disabled = !on
			}}),
			fluidui.NewLabel("checkbox-text", "Accept the terms and conditions").For("checkbox-terms")),
		continueButton)
}

func demoSwitch() fluidui.Element {
	status := fluidui.NewText("switch-status", "Airplane mode is off", fluidui.TextProps{})
	tones := fluidui.NewFlex("switch-tones", fluidui.FlexStyle{Direction: fluidui.Row, Gap: 14, AlignItems: fluidui.AlignCenter})
	for _, tone := range fluidui.Tones() {
		tones = tones.WithChildren(fluidui.NewSwitch("switch-"+string(tone), fluidui.SwitchProps{Checked: true}).Tone(tone))
	}
	return fluidui.NewFlex("switch-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		fluidui.NewFlex("switch-row", fluidui.FlexStyle{Direction: fluidui.Row, Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewSwitch("switch-airplane", fluidui.SwitchProps{OnChange: func(on bool) {
				status.Widget.Text = map[bool]string{true: "Airplane mode is on", false: "Airplane mode is off"}[on]
			}}),
			fluidui.NewLabel("switch-label", "Airplane mode").For("switch-airplane")),
		status,
		fluidui.NewLabel("switch-tones-label", "Tones: Tone(...) or your own Color(...)"),
		tones,
		fluidui.NewSwitch("switch-custom", fluidui.SwitchProps{Checked: true}).Color(fluidui.RGB(0xea580c)))
}

func demoRadioGroup() fluidui.Element {
	status := fluidui.NewText("radio-status", "Plan: Starter", fluidui.TextProps{})
	return fluidui.NewFlex("radio-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		fluidui.NewRadioGroup("radio-plan", fluidui.RadioGroupProps{
			Value:   "starter",
			Options: []fluidui.Choice{{Value: "starter", Text: "Starter"}, {Value: "pro", Text: "Pro"}, {Value: "team", Text: "Team"}},
			OnChange: func(plan string) {
				status.Widget.Text = "Plan: " + plan
			},
		}),
		status)
}

func demoDropdownMenu() fluidui.Element {
	status := fluidui.NewText("menu-status", "Open the menu and pick an action", fluidui.TextProps{})
	menu := fluidui.NewDropdownMenu("menu-trigger", "Open menu", fluidui.DropdownMenuProps{
		Variant: fluidui.Outline,
		Options: []fluidui.SelectOption{
			{Value: "profile", Label: "Profile", Icons: fluidui.IconSlots{Leading: lucide.User}},
			{Value: "billing", Label: "Billing", Icons: fluidui.IconSlots{Leading: lucide.CreditCard}},
			{Value: "settings", Label: "Settings", Icons: fluidui.IconSlots{Leading: lucide.Settings}},
			{Value: "team", Label: "Team", Icons: fluidui.IconSlots{Leading: lucide.Users}},
			{Value: "logout", Label: "Log out", Icons: fluidui.IconSlots{Leading: lucide.LogOut}},
		},
		OnAction: func(action string) { status.Widget.Text = "You chose " + action },
	}).WithWidth(fluidui.Px(140))

	// Every entrance the menus support; pick one, then open the menu again.
	var styles []fluidui.Choice
	for _, style := range fluidui.PopupAnimations() {
		styles = append(styles, fluidui.Choice{Value: string(style), Text: string(style)})
	}
	picker := fluidui.NewToggleGroup("menu-style", fluidui.ToggleGroupProps{
		Variant: fluidui.Outline, Options: styles, Values: []string{string(fluidui.PopupSlideFade)},
		OnChange: func(values []string) {
			if len(values) > 0 {
				menu.Widget.PopupAnimation = fluidui.PopupAnimation(values[0])
			}
		},
	})
	return fluidui.NewFlex("menu-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		fluidui.NewLabel("menu-style-label", "Entrance animation"),
		picker,
		menu,
		status)
}

func demoSelect() fluidui.Element {
	status := fluidui.NewText("select-status", "Pick a fruit", fluidui.TextProps{})
	return fluidui.NewFlex("select-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect("select-fruit", fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"}, {Value: "banana", Label: "Banana"}, {Value: "cherry", Label: "Cherry"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}),
		status)
}

func demoSlider() fluidui.Element {
	level := fluidui.NewProgress("slider-level", 0.4) // a fraction from 0 to 1
	value := fluidui.NewText("slider-value", "Volume: 40", fluidui.TextProps{})
	demo := fluidui.NewFlex("slider-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewSlider("slider-volume", fluidui.SliderProps{Value: 40, Max: 100, OnChange: func(v float64) {
			level.Widget.Value = v / 100
			value.Widget.Text = fmt.Sprintf("Volume: %.0f", v)
		}}),
		level,
		value,
		fluidui.NewLabel("slider-tones-label", "Tones: Tone(...) or your own Color(...)"))
	for i, tone := range fluidui.Tones() {
		demo = demo.WithChildren(fluidui.NewSlider("slider-"+string(tone), fluidui.SliderProps{Value: float64(25 + i*12), Max: 100}).Tone(tone))
	}
	return demo.WithChildren(fluidui.NewSlider("slider-custom", fluidui.SliderProps{Value: 70, Max: 100}).Color(fluidui.RGB(0xea580c)))
}

func demoProgress() fluidui.Element {
	progress := fluidui.NewProgress("progress-bar", 0.2) // a fraction from 0 to 1
	value := fluidui.NewText("progress-value", "20%", fluidui.TextProps{})
	step := func(delta float64) {
		progress.Widget.Value = max(0, min(1, progress.Widget.Value+delta))
		value.Widget.Text = fmt.Sprintf("%.0f%%", progress.Widget.Value*100)
	}
	return fluidui.NewFlex("progress-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14, Width: fluidui.Px(360)},
		progress,
		fluidui.NewFlex("progress-row", fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewButton("progress-less", "−10", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { step(-0.1) }}),
			fluidui.NewButton("progress-more", "+10", fluidui.ButtonProps{OnClick: func() { step(0.1) }}),
			value))
}

func demoBadge() fluidui.Element {
	row := func(id string, children ...fluidui.Element) fluidui.Element {
		return fluidui.NewFlex(id, fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter}, children...)
	}
	variants := row("badge-variants",
		fluidui.NewBadge("badge-default", "Default", fluidui.Default),
		fluidui.NewBadge("badge-secondary", "Secondary", fluidui.Secondary),
		fluidui.NewBadge("badge-outline", "Outline", fluidui.Outline),
		fluidui.NewBadge("badge-destructive", "Destructive", fluidui.Destructive))
	var solid, soft, outline []fluidui.Element
	for _, tone := range fluidui.Tones() {
		name := string(tone)
		label := strings.ToUpper(name[:1]) + name[1:]
		solid = append(solid, fluidui.NewBadge("badge-solid-"+name, label, fluidui.Default).Tone(tone))
		soft = append(soft, fluidui.NewBadge("badge-soft-"+name, label, fluidui.Secondary).Tone(tone))
		outline = append(outline, fluidui.NewBadge("badge-outline-"+name, label, fluidui.Outline).Tone(tone))
	}
	withIcon := func(b fluidui.Element, icon lucide.Icon) fluidui.Element {
		b.Widget.Icons = fluidui.IconSlots{Leading: icon}
		return b
	}
	return fluidui.NewFlex("badge-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		variants,
		row("badge-solid", solid...),
		row("badge-soft", soft...),
		row("badge-outline-row", outline...),
		row("badge-icons",
			withIcon(fluidui.NewBadge("badge-verified", "Verified", fluidui.Secondary).Tone(fluidui.ToneSuccess), lucide.CircleCheck),
			withIcon(fluidui.NewBadge("badge-beta", "Beta", fluidui.Outline).Tone(fluidui.TonePurple), lucide.Sparkles),
			withIcon(fluidui.NewBadge("badge-hot", "Hot", fluidui.Default).Color(fluidui.RGB(0xea580c)), lucide.Flame),
			withIcon(fluidui.NewBadge("badge-failed", "Failed", fluidui.Destructive), lucide.X)),
		row("badge-counts",
			fluidui.NewBadge("badge-count-3", "3", fluidui.Default),
			fluidui.NewBadge("badge-count-new", "New", fluidui.Secondary).Tone(fluidui.ToneInfo),
			fluidui.NewBadge("badge-count-99", "99+", fluidui.Destructive)))
}

func demoCard() fluidui.Element {
	status := fluidui.NewText("card-status", "Not subscribed", fluidui.TextProps{})
	return fluidui.NewCard("card-demo", fluidui.CardProps{Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(20), Width: fluidui.Px(340)}},
		fluidui.NewTypography("card-title", "Weekly digest", fluidui.TypographyProps{Style: fluidui.Heading3}),
		fluidui.NewTypography("card-body", "A short summary of what changed, every Monday.", fluidui.TypographyProps{Style: fluidui.MutedText}),
		fluidui.NewFlex("card-actions", fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8},
			fluidui.NewButton("card-subscribe", "Subscribe", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Subscribed — see you Monday" }}),
			fluidui.NewButton("card-cancel", "Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { status.Widget.Text = "Not subscribed" }})),
		status)
}

func demoAlert() fluidui.Element {
	icon := func(a fluidui.Element, i lucide.Icon) fluidui.Element {
		a.Widget.Icons = fluidui.IconSlots{Leading: i}
		return a
	}
	return fluidui.NewFlex("alert-demo", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(460)},
		icon(fluidui.NewAlert("alert-info", "Heads up", fluidui.AlertProps{Description: "You can add components to your app with Go."}), lucide.Info),
		icon(fluidui.NewAlert("alert-success", "Saved", fluidui.AlertProps{Description: "Your changes were stored."}).Tone(fluidui.ToneSuccess), lucide.CircleCheck),
		icon(fluidui.NewAlert("alert-warning", "Storage almost full", fluidui.AlertProps{Description: "You have used 92% of your quota."}).Tone(fluidui.ToneWarning), lucide.TriangleAlert),
		icon(fluidui.NewAlert("alert-error", "Something went wrong", fluidui.AlertProps{Variant: fluidui.Destructive, Description: "Your session has expired. Sign in again."}), lucide.X))
}

func demoTooltip() fluidui.Element {
	hint := fluidui.NewButton("tooltip-button", "Hover me", fluidui.ButtonProps{Variant: fluidui.Outline})
	hint.Widget.Tooltip = "Add to library"
	return fluidui.NewFlex("tooltip-demo", fluidui.FlexStyle{Direction: fluidui.Row, Gap: 12, AlignItems: fluidui.AlignCenter},
		hint,
		fluidui.NewKbd("tooltip-kbd", "⌘ K"))
}

func demoTabs() fluidui.Element {
	return fluidui.NewTabs("tabs-demo", fluidui.TabsProps{Value: "account", Items: []fluidui.TabItem{
		{Value: "account", Text: "Account", Icons: fluidui.IconSlots{Leading: lucide.User}, Children: []fluidui.Element{
			fluidui.NewTypography("tabs-account", "Make changes to your account here.", fluidui.TypographyProps{Style: fluidui.MutedText})}},
		{Value: "password", Text: "Password", Icons: fluidui.IconSlots{Leading: lucide.Lock}, Children: []fluidui.Element{
			fluidui.NewTypography("tabs-password", "Change your password here.", fluidui.TypographyProps{Style: fluidui.MutedText})}},
	}}).WithWidth(fluidui.Px(420))
}

func demoAccordion() fluidui.Element {
	return fluidui.NewAccordion("accordion-demo", fluidui.AccordionProps{Collapsible: true, Values: []string{"one"}, Items: []fluidui.AccordionItem{
		{Value: "one", Title: "Is it accessible?", Icons: fluidui.IconSlots{Leading: lucide.Accessibility}, Children: []fluidui.Element{
			fluidui.NewTypography("accordion-one", "Yes. It follows the Australis interaction model.", fluidui.TypographyProps{Style: fluidui.MutedText})}},
		{Value: "two", Title: "Is it styled?", Icons: fluidui.IconSlots{Leading: lucide.Palette}, Children: []fluidui.Element{
			fluidui.NewTypography("accordion-two", "Yes, with the Australis theme tokens.", fluidui.TypographyProps{Style: fluidui.MutedText})}},
	}}).WithWidth(fluidui.Px(420))
}
