---
title: "Выдвижная панель"
description: "Выдвижная панель — это область, которая поднимается от нижнего края и фиксируется в нескольких размерах. Пользователь может увеличить или уменьшить её высоту, перетаскивая маркер либо используя на нём клавиши со стрелками."
slug: "experimental/fluidui/reference/components/drawer"
sourcePath: "experimental/fluidui/reference/components/drawer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/drawer-dark.webp?theme=dark" alt="Открытая выдвижная панель в нижней части окна с маркером перетаскивания, заголовком «Дневная цель движения», описанием, ползунком и кнопкой «Готово» поверх затемнённого окна; над маркером показана небольшая всплывающая подсказка" width="840" height="380">
<img src="/assets/fluidui/reference/drawer-light.webp?theme=light" alt="Открытая выдвижная панель в нижней части окна с маркером перетаскивания, заголовком «Дневная цель движения», описанием, ползунком и кнопкой «Готово» поверх затемнённого окна; над маркером показана небольшая всплывающая подсказка" width="840" height="380">
</figure>

## Пример

Этот код создал приведённое выше изображение. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

```go
func drawerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Set daily goal", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "goal"}).ID("open"),
		// A drawer rises from the bottom and snaps to the sizes in SnapPoints; drag its handle or use the arrow keys.
		fluidui.NewDrawer(fluidui.DrawerOptions{
			Title:       "Daily move goal",
			Description: "Set how many calories you want to burn each day.",
			SnapPoints:  []float64{.6, .9},
			Content: []fluidui.Element{
				fluidui.NewSlider(fluidui.SliderProps{Value: 350, Min: 100, Max: 800}),
			},
			Footer: []fluidui.Element{fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "goal"})},
		}).ID("goal"))
}
```

## API

### NewDrawer

```go
func NewDrawer(options DrawerOptions) Element
```

NewDrawer — это панель, которая фиксируется в нескольких размерах и которую можно перетаскивать за маркер. Значение Options.ID заменяется на id. Чтобы получить доступ к её \*Drawer, используйте Into.

### DrawerOptions

```go
type DrawerOptions struct {
	ID, Parent, Title, Description string
	Side                           SheetSide
	SnapPoints                     []float64
	InitialSnap                    int
	Open                           bool
	Content, Footer                []Element
	AnimationDuration              time.Duration
	OnEvent                        func(Event)
	OnOpenChange                   func(bool)
	OnSnapChange                   func(DrawerSnap)
}
```

DrawerOptions объединяет модальный Sheet с доступным с клавиатуры маркером перетаскивания, независимо прокручиваемым Content и закреплённым Footer. По умолчанию Side имеет значение bottom. SnapPoints — это возрастающие доли соответствующей оси области просмотра в диапазоне (0,1]; если точки не указаны, по умолчанию используются 50% и 85%. InitialSnap — индекс с нуля. AnimationDuration позволяет настроить плавный переход между точками фиксации с использованием часов UI.Update; нулевое значение применяет изменения немедленно. Для открытия и закрытия используется существующий жизненный цикл модального элемента.

### Drawer

```go
type Drawer struct {
	HandleID, ContentID, BodyID, FooterID string
	// contains filtered or unexported fields
}
```

Drawer — это сохраняемый контроллер Sheet. Root можно использовать как Trigger или CloseTarget обычной кнопки. Перетаскивание ограничено элементом HandleID, поэтому прокрутка и редактирование содержимого никогда не запускают жест управления выдвижной панелью.

### UI.AddDrawer

```go
func (ui *UI) AddDrawer(options DrawerOptions) (*Drawer, error)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay показывает диалоговое окно или всплывающий элемент, генерирует OpenChange и переводит фокус на первый включённый дочерний элемент. При закрытии восстанавливается предыдущий фокус. Диалоговые окна удерживают клавиатурный фокус внутри себя.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDrawer`, указав любое из приведённых выше имён.
