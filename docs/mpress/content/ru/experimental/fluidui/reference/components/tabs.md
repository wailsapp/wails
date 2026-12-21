---
title: "Вкладки"
description: "Вкладки отображают по одной панели связанного содержимого, выбранной в строке меток. Клавиши со стрелками перемещают фокус между вкладками; вкладку можно отключить или снабдить значком."
slug: "experimental/fluidui/reference/components/tabs"
sourcePath: "experimental/fluidui/reference/components/tabs.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tabs-dark.webp?theme=dark" alt="Строка из трёх вкладок: «Учётная запись», «Пароль» и затенённая «Оплата»; выбрана вкладка «Учётная запись», а под ней расположена её карточка с полем отображаемого имени" width="828" height="308">
<img src="/assets/fluidui/reference/tabs-light.webp?theme=light" alt="Строка из трёх вкладок: «Учётная запись», «Пароль» и затенённая «Оплата»; выбрана вкладка «Учётная запись», а под ней расположена её карточка с полем отображаемого имени" width="828" height="308">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно разместить в любом месте дерева окна, где принимается такое значение.

```go
func tabsExample() fluidui.Element {
	return fluidui.NewTabs(fluidui.TabsProps{
		Value: "account",
		Items: []fluidui.TabItem{
			{Value: "account", Text: "Account", Children: []fluidui.Element{
				fluidui.NewCard(fluidui.CardProps{Title: "Account", Description: "Change how you appear to others."},
					fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}))}},
			{Value: "password", Text: "Password", Children: []fluidui.Element{
				fluidui.NewText("Change your password here.", fluidui.TextProps{})}},
			{Value: "billing", Text: "Billing", Disabled: true},
		},
	})
}
```

## API

### NewTabs

```go
func NewTabs(props TabsProps) Element
```

NewTabs сохраняет все панели, поэтому изменения не теряются при переключении вкладок. Пустое значение Value выбирает первую включённую вкладку. Скрытые панели исключаются из компоновки и проверки попадания.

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

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTabs`, указав любое из приведённых выше имён.
