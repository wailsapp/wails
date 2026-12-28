---
title: "Карточка при наведении"
description: "Карточка при наведении показывает, куда ведёт ссылка или на что указывает имя, когда на них задерживается указатель, и закрывается, когда указатель уходит. Она предназначена для дополнительных сведений, которые пользователь может пропустить."
slug: "experimental/fluidui/reference/components/hover-card"
sourcePath: "experimental/fluidui/reference/components/hover-card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hover-card-dark.webp?theme=dark" alt="Строка «Выпущено» и ссылка @wails, под которой открыта карточка с заголовком «Команда Wails» и кратким описанием" width="399" height="230">
<img src="/assets/fluidui/reference/hover-card-light.webp?theme=light" alt="Строка «Выпущено» и ссылка @wails, под которой открыта карточка с заголовком «Команда Wails» и кратким описанием" width="399" height="230">
</figure>

## Пример

Этот код сформировал изображение выше. Он возвращает `Element`, который можно разместить в любом месте дерева окна, где принимается такой объект.

```go
func hoverCardExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("Released by", fluidui.TextProps{}),
		fluidui.NewButton("@wails", fluidui.ButtonProps{Variant: fluidui.Link}).ID("author"),
		// The card opens when the pointer rests on the anchor, and closes when it leaves.
		fluidui.NewHoverCard(fluidui.HoverCardProps{
			Title:       "The Wails team",
			Description: "Build desktop apps in Go with a native look. Joined March 2019.",
			Options:     fluidui.HoverCardOptions{AnchorID: "author"},
		}).ID("author-card"))
}
```

## API

### NewHoverCard

```go
func NewHoverCard(props HoverCardProps, children ...Element) Element
```

### HoverCardProps

```go
type HoverCardProps struct {
	Title, Description string
	Options            HoverCardOptions
	OnOpenChange       func(bool)
}
```

### HoverCardOptions

```go
type HoverCardOptions struct {
	AnchorID              string
	Side                  HoverCardSide
	Align                 HoverCardAlign
	SideOffset            *float64
	AlignOffset           float64
	OpenDelay, CloseDelay *time.Duration
	CollisionPadding      float64
	Manual                bool
	// contains filtered or unexported fields
}
```

HoverCardOptions прикрепляет немодальное окно предварительного просмотра к существующему виджету. Если задержки равны nil, используются заданные в Radix значения по умолчанию: 700 мс для открытия и 300 мс для закрытия; указатель на нулевое значение означает немедленное выполнение. Если SideOffset равен nil, используется значение 4 пикс. Значения Side и Align по умолчанию — bottom и center. Значение Bounds.W по умолчанию — 256 пикс., а Bounds.H определяется содержимым. Значением Parent по умолчанию служит родитель якоря: это сохраняет принадлежность модальному окну, при этом сама карточка не обрезается границами предков. Text и Content образуют доступные для выделения заголовок и основной текст. Поддерживаются произвольные дочерние виджеты, но, как и в Radix HoverCard, они исключены из последовательной навигации клавишей Tab.

Режим Manual предназначен для карточки, которую пользователь открывает по запросу: наведение указателя и фокус на якоре ничего не делают, а карточка открывается и закрывается с помощью OpenHoverCard и CloseHoverCard. Она остаётся немодальной, поэтому нажатие за её пределами и клавиша Escape по-прежнему закрывают её, причём нажатие также передаётся элементу, на который оно пришлось. AlignOffset смещает карточку вдоль края якоря.

### UI.OpenHoverCard

```go
func (ui *UI) OpenHoverCard(id string) error
```

OpenHoverCard открывает карточку немедленно, не перемещая фокус и не прерывая жест указателя. Чтобы использовать настроенные задержки, применяйте события указателя и фокуса вместе со StepHoverCards.

### UI.CloseHoverCard

```go
func (ui *UI) CloseHoverCard(id string) error
```

CloseHoverCard немедленно закрывает карточку. Неподвижный указатель или сохраняющийся фокус не открывает закрытое окно предварительного просмотра повторно; выход из якоря и повторный вход запускают новую задержку.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoverCard`, указав любое из приведённых выше имён.
