---
title: "Стопка карточек"
description: "Стопка карточек показывает одну карточку на переднем плане, а следующие частично видны за ней. Перемещаться между ними можно с помощью кнопок, клавиатуры или жеста смахивания. Компонент подходит для коротких последовательностей, например этапов настройки."
slug: "experimental/fluidui/reference/components/card-stack"
sourcePath: "experimental/fluidui/reference/components/card-stack.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/card-stack-dark.webp?theme=dark" alt="Карточка с заголовком «Создание учётной записи», надписью «Шаг 1 из 3», краями ещё двух карточек, видимыми позади неё, и счётчиком 1 / 3 со стрелками перехода назад и вперёд в правом нижнем углу" width="833" height="345">
<img src="/assets/fluidui/reference/card-stack-light.webp?theme=light" alt="Карточка с заголовком «Создание учётной записи», надписью «Шаг 1 из 3», краями ещё двух карточек, видимыми позади неё, и счётчиком 1 / 3 со стрелками перехода назад и вперёд в правом нижнем углу" width="833" height="345">
</figure>

## Пример

Этот код сформировал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой объект.

```go
func cardStackExample() fluidui.Element {
	return fluidui.NewCardStack(fluidui.CardStackProps{Label: "Setup steps", Height: 200},
		fluidui.CardStackCard{Title: "Create an account", Description: "Step 1 of 3",
			Content: []fluidui.Element{fluidui.NewText("Choose a name and a password.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Verify your email", Description: "Step 2 of 3",
			Content: []fluidui.Element{fluidui.NewText("Follow the link we sent you.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Invite your team", Description: "Step 3 of 3",
			Content: []fluidui.Element{fluidui.NewText("Add colleagues by email address.", fluidui.TextProps{})}})
}
```

## API

### NewCardStack

```go
func NewCardStack(props CardStackProps, cards ...CardStackCard) Element
```

NewCardStack объединяет сохраняемые flex-карточки с корневым элементом стопки, который может получать фокус. Корневой элемент представляет активную позицию и метку как группу. Каждая видимая карточка представляет собой группу с меткой; текст её заголовка и описания исключён из дерева доступности, чтобы метки не повторялись.

Клавиатура: клавиши «Влево»/«Вверх» и «Вправо»/«Вниз» перемещают между карточками, а Home/End переходят к соответствующему краю. Указатель: горизонтальное перетаскивание активной карточки переключает карточки, а нажатие карточки позади активной выводит её на передний план. Созданные элементы управления переходом назад и вперёд поддерживают обычную активацию кнопок, включая действия специальных возможностей. Созданные идентификаторы: «\<id>::card:\<index>», «\<id>::previous», «\<id>::next», «\<id>::position», «\<id>::controls» и «\<id>::focus-ring». Используйте Into, чтобы получить соответствующий \*CardStack.

### CardStackProps

```go
type CardStackProps struct {
	Label         string
	Active        int
	Depth         int
	Height        float64
	Loop          bool
	HideControls  bool
	ReducedMotion bool
	Motion        *Transition
	OnChange      func(CardStackState)
}
```

CardStackProps настраивает стопку упорядоченных карточек. Только активная карточка интерактивна; соседние карточки остаются видимыми позади неё для контекста.

Depth задаёт количество карточек, видимых за активной. Нулевое значение использует значение по умолчанию 3; при отрицательном значении отображается только активная карточка. Количество карточек ограничивается их доступным числом. По умолчанию высота составляет 240 логических пикселей.

При включённом Loop навигация зацикливается. Без него Next и Previous останавливаются на краях. По умолчанию переход выполняется за 220 мс с помощью transform с замедлением в конце; при включённом ReducedMotion позиция меняется мгновенно. Элементы управления можно скрыть, при этом навигация с клавиатуры и смахиванием останется доступной.

### CardStackCard

```go
type CardStackCard struct {
	ID, Title, Description string
	Content                []Element
}
```

CardStackCard — одна сохраняемая карточка. ID необязателен; пустой ID преобразуется в «\<stack-id>::card:\<index>». Title и Description отображаются над Content, а также образуют доступные имя и описание карточки.

### CardStackState

```go
type CardStackState struct {
	Index, Count         int
	ActiveID, Title      string
	CanPrevious, CanNext bool
}
```

CardStackState описывает активную позицию и доступность навигации.

### CardStack

```go
type CardStack struct {
	// contains filtered or unexported fields
}
```

#### Методы

```go
func (s *CardStack) Active() int
```

Active возвращает отсчитываемый от нуля индекс активной карточки.

```go
func (s *CardStack) Next() bool
```

Next выбирает следующую карточку и сообщает, изменилась ли позиция.

```go
func (s *CardStack) Previous() bool
```

Previous выбирает предыдущую карточку и сообщает, изменилась ли позиция.

```go
func (s *CardStack) SetActive(index int) bool
```

SetActive выбирает карточку и сообщает, изменилась ли активная позиция. Если Loop не включён, индекс ограничивается доступным диапазоном.

```go
func (s *CardStack) State() CardStackState
```

State возвращает текущую позицию и доступность навигации.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCardStack`, указав любое из приведённых выше имён.
