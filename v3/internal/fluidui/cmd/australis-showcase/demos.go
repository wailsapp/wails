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
	status := fluidui.NewText("Press any button", fluidui.TextProps{}).ID("button-status")
	click := func() {
		clicks++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", clicks)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Default", fluidui.ButtonProps{OnClick: click}).ID("button-default"),
			fluidui.NewButton("Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: click}).ID("button-secondary"),
			fluidui.NewButton("Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: click}).ID("button-outline"),
			fluidui.NewButton("Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: click}).ID("button-ghost"),
			fluidui.NewButton("Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: click}).ID("button-destructive"),
			fluidui.NewButton("Disabled", fluidui.ButtonProps{Disabled: true}).ID("button-disabled")).ID("button-row"),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: click}).ID("button-download"),
			fluidui.NewButton("Send email", fluidui.ButtonProps{Variant: fluidui.Secondary, Icons: fluidui.IconSlots{Leading: lucide.Mail}, OnClick: click}).ID("button-mail"),
			fluidui.NewButton("Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: click}).ID("button-next"),
			fluidui.NewButton("", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, OnClick: click}).ID("button-add")).ID("button-icons"),
		status).ID("button-demo")
}

func demoToggle() fluidui.Element {
	status := fluidui.NewText("Bold is off", fluidui.TextProps{}).ID("toggle-status")
	row := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter}).ID("toggle-tones")
	for _, tone := range fluidui.Tones() {
		name := string(tone)
		row = row.WithChildren(fluidui.NewToggle(strings.ToUpper(name[:1])+name[1:], fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true}).ID("toggle-" + name).Tone(tone))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14, AlignItems: fluidui.AlignStart},
		fluidui.NewToggle("Bold", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Bold}, OnChange: func(on bool) {
			status.Widget.Text = map[bool]string{true: "Bold is on", false: "Bold is off"}[on]
		}}).ID("toggle-bold"),
		status,
		fluidui.NewLabel("Tones: Tone(...) or your own Color(...)").ID("toggle-tones-label"),
		row,
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant: fluidui.Outline, Values: []string{"b"}, Options: []fluidui.Choice{{Value: "a", Text: "Draft"}, {Value: "b", Text: "Review"}, {Value: "c", Text: "Shipped"}},
		}).ID("toggle-tone-group").Tone(fluidui.ToneInfo),
		fluidui.NewToggle("Custom colour", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Flame}}).ID("toggle-custom").Color(fluidui.RGB(0xea580c))).ID("toggle-demo")
}

func demoToggleGroup() fluidui.Element {
	status := fluidui.NewText("Alignment: left", fluidui.TextProps{}).ID("group-status")
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant: fluidui.Outline,
			Values:  []string{"left"},
			Options: []fluidui.Choice{
				{Value: "left", Text: "Left", Icons: fluidui.IconSlots{Leading: lucide.TextAlignStart}},
				{Value: "center", Text: "Centre", Icons: fluidui.IconSlots{Leading: lucide.TextAlignCenter}},
				{Value: "right", Text: "Right", Icons: fluidui.IconSlots{Leading: lucide.TextAlignEnd}},
			},
			OnChange: func(values []string) {
				if len(values) > 0 {
					status.Widget.Text = "Alignment: " + values[0]
				}
			},
		}).ID("group-align"),
		status).ID("group-demo")
}

func demoInput() fluidui.Element {
	greeting := fluidui.NewText("Hello, stranger!", fluidui.TextProps{}).ID("input-greeting")
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(320)},
		fluidui.NewLabel("Your name").ID("input-label"),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "Type a name", OnChange: func(name string) {
			if name == "" {
				name = "stranger"
			}
			greeting.Widget.Text = "Hello, " + name + "!"
		}}).ID("input-name"),
		greeting).ID("input-demo")
}

func demoTextarea() fluidui.Element {
	count := fluidui.NewText("0 characters", fluidui.TextProps{}).ID("textarea-count")
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewLabel("Message").ID("textarea-label").For("textarea-message"),
		fluidui.NewTextarea(fluidui.TextareaProps{Placeholder: "Write something…", OnChange: func(text string) {
			count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
		}}).ID("textarea-message").WithHeight(fluidui.Px(110)),
		count,
		fluidui.NewLabel("Notes (drag the corner to resize)").ID("textarea-resizable-label").For("textarea-notes"),
		fluidui.NewTextarea(fluidui.TextareaProps{Placeholder: "Resizable is opt-in…", Resizable: true}).ID("textarea-notes").WithHeight(fluidui.Px(90))).ID("textarea-demo")
}

func demoCheckbox() fluidui.Element {
	continueButton := fluidui.NewButton("Continue", fluidui.ButtonProps{Disabled: true}).ID("checkbox-continue")
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{OnChange: func(on bool) {
				continueButton.Widget.Disabled = !on
			}}).ID("checkbox-terms"),
			fluidui.NewLabel("Accept the terms and conditions").ID("checkbox-text").For("checkbox-terms")).ID("checkbox-row"),
		continueButton).ID("checkbox-demo")
}

func demoSwitch() fluidui.Element {
	status := fluidui.NewText("Airplane mode is off", fluidui.TextProps{}).ID("switch-status")
	tones := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 14, AlignItems: fluidui.AlignCenter}).ID("switch-tones")
	for _, tone := range fluidui.Tones() {
		tones = tones.WithChildren(fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("switch-" + string(tone)).Tone(tone))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewSwitch(fluidui.SwitchProps{OnChange: func(on bool) {
				status.Widget.Text = map[bool]string{true: "Airplane mode is on", false: "Airplane mode is off"}[on]
			}}).ID("switch-airplane"),
			fluidui.NewLabel("Airplane mode").ID("switch-label").For("switch-airplane")).ID("switch-row"),
		status,
		fluidui.NewLabel("Tones: Tone(...) or your own Color(...)").ID("switch-tones-label"),
		tones,
		fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("switch-custom").Color(fluidui.RGB(0xea580c))).ID("switch-demo")
}

func demoRadioGroup() fluidui.Element {
	status := fluidui.NewText("Plan: Starter", fluidui.TextProps{}).ID("radio-status")
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		fluidui.NewRadioGroup(fluidui.RadioGroupProps{
			Value:   "starter",
			Options: []fluidui.Choice{{Value: "starter", Text: "Starter"}, {Value: "pro", Text: "Pro"}, {Value: "team", Text: "Team"}},
			OnChange: func(plan string) {
				status.Widget.Text = "Plan: " + plan
			},
		}).ID("radio-plan"),
		status).ID("radio-demo")
}

func demoDropdownMenu() fluidui.Element {
	status := fluidui.NewText("Open the menu and pick an action", fluidui.TextProps{}).ID("menu-status")
	menu := fluidui.NewDropdownMenu("Open menu", fluidui.DropdownMenuProps{
		Variant: fluidui.Outline,
		Options: []fluidui.SelectOption{
			{Value: "profile", Label: "Profile", Icons: fluidui.IconSlots{Leading: lucide.User}},
			{Value: "billing", Label: "Billing", Icons: fluidui.IconSlots{Leading: lucide.CreditCard}},
			{Value: "settings", Label: "Settings", Icons: fluidui.IconSlots{Leading: lucide.Settings}},
			{Value: "team", Label: "Team", Icons: fluidui.IconSlots{Leading: lucide.Users}},
			{Value: "logout", Label: "Log out", Icons: fluidui.IconSlots{Leading: lucide.LogOut}},
		},
		OnAction: func(action string) { status.Widget.Text = "You chose " + action },
	}).ID("menu-trigger").WithWidth(fluidui.Px(140))

	// Every entrance the menus support; pick one, then open the menu again.
	var styles []fluidui.Choice
	for _, style := range fluidui.PopupAnimations() {
		styles = append(styles, fluidui.Choice{Value: string(style), Text: string(style)})
	}
	picker := fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
		Variant: fluidui.Outline, Options: styles, Values: []string{string(fluidui.PopupSlideFade)},
		OnChange: func(values []string) {
			if len(values) > 0 {
				menu.Widget.PopupAnimation = fluidui.PopupAnimation(values[0])
			}
		},
	}).ID("menu-style")
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		fluidui.NewLabel("Entrance animation").ID("menu-style-label"),
		picker,
		menu,
		status).ID("menu-demo")
}

func demoSelect() fluidui.Element {
	status := fluidui.NewText("Pick a fruit", fluidui.TextProps{}).ID("select-status")
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect(fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"}, {Value: "banana", Label: "Banana"}, {Value: "cherry", Label: "Cherry"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}).ID("select-fruit"),
		status).ID("select-demo")
}

func demoSlider() fluidui.Element {
	level := fluidui.NewProgress(0.4).ID("slider-level") // a fraction from 0 to 1
	value := fluidui.NewText("Volume: 40", fluidui.TextProps{}).ID("slider-value")
	demo := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewSlider(fluidui.SliderProps{Value: 40, Max: 100, OnChange: func(v float64) {
			level.Widget.Value = v / 100
			value.Widget.Text = fmt.Sprintf("Volume: %.0f", v)
		}}).ID("slider-volume"),
		level,
		value,
		fluidui.NewLabel("Tones: Tone(...) or your own Color(...)").ID("slider-tones-label")).ID("slider-demo")
	for i, tone := range fluidui.Tones() {
		demo = demo.WithChildren(fluidui.NewSlider(fluidui.SliderProps{Value: float64(25 + i*12), Max: 100}).ID("slider-" + string(tone)).Tone(tone))
	}
	return demo.WithChildren(fluidui.NewSlider(fluidui.SliderProps{Value: 70, Max: 100}).ID("slider-custom").Color(fluidui.RGB(0xea580c)))
}

func demoProgress() fluidui.Element {
	progress := fluidui.NewProgress(0.2).ID("progress-bar") // a fraction from 0 to 1
	value := fluidui.NewText("20%", fluidui.TextProps{}).ID("progress-value")
	step := func(delta float64) {
		progress.Widget.Value = max(0, min(1, progress.Widget.Value+delta))
		value.Widget.Text = fmt.Sprintf("%.0f%%", progress.Widget.Value*100)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14, Width: fluidui.Px(360)},
		progress,
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewButton("−10", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { step(-0.1) }}).ID("progress-less"),
			fluidui.NewButton("+10", fluidui.ButtonProps{OnClick: func() { step(0.1) }}).ID("progress-more"),
			value).ID("progress-row")).ID("progress-demo")
}

func demoBadge() fluidui.Element {
	row := func(id string, children ...fluidui.Element) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter}, children...).ID(id)
	}
	variants := row("badge-variants",
		fluidui.NewBadge("Default", fluidui.Default).ID("badge-default"),
		fluidui.NewBadge("Secondary", fluidui.Secondary).ID("badge-secondary"),
		fluidui.NewBadge("Outline", fluidui.Outline).ID("badge-outline"),
		fluidui.NewBadge("Destructive", fluidui.Destructive).ID("badge-destructive"))
	var solid, soft, outline []fluidui.Element
	for _, tone := range fluidui.Tones() {
		name := string(tone)
		label := strings.ToUpper(name[:1]) + name[1:]
		solid = append(solid, fluidui.NewBadge(label, fluidui.Default).ID("badge-solid-"+name).Tone(tone))
		soft = append(soft, fluidui.NewBadge(label, fluidui.Secondary).ID("badge-soft-"+name).Tone(tone))
		outline = append(outline, fluidui.NewBadge(label, fluidui.Outline).ID("badge-outline-"+name).Tone(tone))
	}
	withIcon := func(b fluidui.Element, icon lucide.Icon) fluidui.Element {
		b.Widget.Icons = fluidui.IconSlots{Leading: icon}
		return b
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		variants,
		row("badge-solid", solid...),
		row("badge-soft", soft...),
		row("badge-outline-row", outline...),
		row("badge-icons",
			withIcon(fluidui.NewBadge("Verified", fluidui.Secondary).ID("badge-verified").Tone(fluidui.ToneSuccess), lucide.CircleCheck),
			withIcon(fluidui.NewBadge("Beta", fluidui.Outline).ID("badge-beta").Tone(fluidui.TonePurple), lucide.Sparkles),
			withIcon(fluidui.NewBadge("Hot", fluidui.Default).ID("badge-hot").Color(fluidui.RGB(0xea580c)), lucide.Flame),
			withIcon(fluidui.NewBadge("Failed", fluidui.Destructive).ID("badge-failed"), lucide.X)),
		row("badge-counts",
			fluidui.NewBadge("3", fluidui.Default).ID("badge-count-3"),
			fluidui.NewBadge("New", fluidui.Secondary).ID("badge-count-new").Tone(fluidui.ToneInfo),
			fluidui.NewBadge("99+", fluidui.Destructive).ID("badge-count-99"))).ID("badge-demo")
}

func demoCard() fluidui.Element {
	status := fluidui.NewText("Not subscribed", fluidui.TextProps{}).ID("card-status")
	return fluidui.NewCard(fluidui.CardProps{Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(20), Width: fluidui.Px(340)}},
		fluidui.NewTypography("Weekly digest", fluidui.TypographyProps{Style: fluidui.Heading3}).ID("card-title"),
		fluidui.NewTypography("A short summary of what changed, every Monday.", fluidui.TypographyProps{Style: fluidui.MutedText}).ID("card-body"),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8},
			fluidui.NewButton("Subscribe", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Subscribed — see you Monday" }}).ID("card-subscribe"),
			fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { status.Widget.Text = "Not subscribed" }}).ID("card-cancel")).ID("card-actions"),
		status).ID("card-demo")
}

func demoAlert() fluidui.Element {
	icon := func(a fluidui.Element, i lucide.Icon) fluidui.Element {
		a.Widget.Icons = fluidui.IconSlots{Leading: i}
		return a
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(460)},
		icon(fluidui.NewAlert("Heads up", fluidui.AlertProps{Description: "You can add components to your app with Go."}).ID("alert-info"), lucide.Info),
		icon(fluidui.NewAlert("Saved", fluidui.AlertProps{Description: "Your changes were stored."}).ID("alert-success").Tone(fluidui.ToneSuccess), lucide.CircleCheck),
		icon(fluidui.NewAlert("Storage almost full", fluidui.AlertProps{Description: "You have used 92% of your quota."}).ID("alert-warning").Tone(fluidui.ToneWarning), lucide.TriangleAlert),
		icon(fluidui.NewAlert("Something went wrong", fluidui.AlertProps{Variant: fluidui.Destructive, Description: "Your session has expired. Sign in again."}).ID("alert-error"), lucide.X)).ID("alert-demo")
}

func demoTooltip() fluidui.Element {
	hint := fluidui.NewButton("Hover me", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("tooltip-button")
	hint.Widget.Tooltip = "Add to library"
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 12, AlignItems: fluidui.AlignCenter},
		hint,
		fluidui.NewKbd("⌘ K").ID("tooltip-kbd")).ID("tooltip-demo")
}

func demoTabs() fluidui.Element {
	return fluidui.NewTabs(fluidui.TabsProps{Value: "account", Items: []fluidui.TabItem{
		{Value: "account", Text: "Account", Icons: fluidui.IconSlots{Leading: lucide.User}, Children: []fluidui.Element{
			fluidui.NewTypography("Make changes to your account here.", fluidui.TypographyProps{Style: fluidui.MutedText}).ID("tabs-account")}},
		{Value: "password", Text: "Password", Icons: fluidui.IconSlots{Leading: lucide.Lock}, Children: []fluidui.Element{
			fluidui.NewTypography("Change your password here.", fluidui.TypographyProps{Style: fluidui.MutedText}).ID("tabs-password")}},
	}}).ID("tabs-demo").WithWidth(fluidui.Px(420))
}

func demoAccordion() fluidui.Element {
	return fluidui.NewAccordion(fluidui.AccordionProps{Collapsible: true, Values: []string{"one"}, Items: []fluidui.AccordionItem{
		{Value: "one", Title: "Is it accessible?", Icons: fluidui.IconSlots{Leading: lucide.Accessibility}, Children: []fluidui.Element{
			fluidui.NewTypography("Yes. It follows the Australis interaction model.", fluidui.TypographyProps{Style: fluidui.MutedText}).ID("accordion-one")}},
		{Value: "two", Title: "Is it styled?", Icons: fluidui.IconSlots{Leading: lucide.Palette}, Children: []fluidui.Element{
			fluidui.NewTypography("Yes, with the Australis theme tokens.", fluidui.TypographyProps{Style: fluidui.MutedText}).ID("accordion-two")}},
	}}).ID("accordion-demo").WithWidth(fluidui.Px(420))
}
