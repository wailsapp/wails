---
title: "Tabs"
description: "Tabs show one panel of related content at a time, chosen from a row of labels. The arrow keys move between tabs, and a tab can be disabled or carry an icon."
slug: "experimental/fluidui/reference/components/tabs"
sourcePath: "experimental/fluidui/reference/components/tabs.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tabs-dark.webp?theme=dark" alt="A row of three tabs, Account, Password and a dimmed Billing, with the Account tab selected and its card, holding a display name field, below" width="828" height="308">
<img src="/assets/fluidui/reference/tabs-light.webp?theme=light" alt="A row of three tabs, Account, Password and a dimmed Billing, with the Account tab selected and its card, holding a display name field, below" width="828" height="308">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func tabsExample() fluidui.Element {
	return fluidui.NewTabs("settings-tabs", fluidui.TabsProps{
		Value: "account",
		Items: []fluidui.TabItem{
			{Value: "account", Text: "Account", Children: []fluidui.Element{
				fluidui.NewCard("account-card", fluidui.CardProps{Title: "Account", Description: "Change how you appear to others."},
					fluidui.NewInput("display-name", fluidui.InputProps{Placeholder: "Display name"}))}},
			{Value: "password", Text: "Password", Children: []fluidui.Element{
				fluidui.NewText("password-text", "Change your password here.", fluidui.TextProps{})}},
			{Value: "billing", Text: "Billing", Disabled: true},
		},
	})
}
```

## API

### NewTabs

```go
func NewTabs(id string, props TabsProps) Element
```

NewTabs retains every panel, so edits survive switching tabs. Empty Value selects the first enabled tab. Hidden panels leave layout and hit testing.

### TabsProps

```go
type TabsProps struct {
	Items          []TabItem
	Value          string
	Variant        Variant
	OnChange       func(string)
	Orientation    TabsOrientation
	ActivationMode TabsActivationMode
	// Toolbar sits in the tab strip after the tabs, as an IDE's tool windows have
	// theirs: buttons for what the tabs show.
	Toolbar []Element
}
```

### TabItem

```go
type TabItem struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the tab label.
	Icons    IconSlots
	Children []Element
}
```

### TabsOrientation

```go
type TabsOrientation string
```

```go
const (
	TabsHorizontal TabsOrientation = "horizontal"
	TabsVertical   TabsOrientation = "vertical"
)
```

### TabsActivationMode

```go
type TabsActivationMode string
```

```go
const (
	TabsAutomatic TabsActivationMode = "automatic"
	TabsManual    TabsActivationMode = "manual"
)
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTabs`, with any name above.
