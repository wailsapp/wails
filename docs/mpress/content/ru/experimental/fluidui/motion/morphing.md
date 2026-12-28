---
title: "Морфинг между состояниями"
description: "Изменяйте размер, цвет и форму компонента FluidUI, перемещайте элементы управления между родительскими контейнерами и преобразуйте одни элементы управления в другие"
slug: "experimental/fluidui/motion/morphing"
sourcePath: "experimental/fluidui/motion/morphing.md"
---

Морфинг изменяет сам компонент. Компоновка, радиус скругления, цвета, границы, тени и непрозрачность изменяются вместе, окружающие элементы следуют за компонентом, а сам он на протяжении всего перехода остаётся активным: поле сохраняет текст и каретку, а кнопка продолжает работать прямо во время движения. После прерывания переход начинается с текущего состояния на экране.

## Состояния морфинга

Присвойте имена вариантам внешнего вида компонента и привяжите выбор отображаемого варианта. Состояние описывает отличия от исходно созданного компонента, поэтому `nil` — это данный вариант внешнего вида:

<!-- compile: states -->
```go
func states() fluidui.Element {
	look := fluidui.NewProperty("small")
	return fluidui.FlexColumn(
		tile("morphing", "Morph me").WithMorphStates(fluidui.MorphStates{
			Initial: "small",
			Timing:  fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut},
			States: map[string]func(*fluidui.ComponentMorph){
				"small": nil,
				"large": func(m *fluidui.ComponentMorph) {
					part := m.Part("morphing")
					part.Flex.Width, part.Flex.Height = fluidui.Px(400), fluidui.Px(150)
					part.Surface.Radius = 48
					part.Surface.Shadows = fluidui.Elevation(3)
				},
			},
		}).BindMorphState(look),
		fluidui.Button("Large").ID("grow").OnClick(func() { look.Set("large") }),
		fluidui.Button("Small").ID("shrink").OnClick(func() { look.Set("small") }),
	).ID("states-page").Gap(12)
}
```

@image{src="/assets/guides/motion/morph.gif" alt="Плитка изменяет размер, радиус скругления и цвет на более крупные значения" expand}

`Part` возвращает запись виджета в снимке — для корневого виджета или любого вложенного в него. Для виджета без стиля flex значение `Flex` равно nil, а для виджета без поверхности — `Surface`, поэтому задайте виджету `WithSurface`, если состояние изменяет его цвет. `UI.MorphToState` выполняет то же самое из кода, а `OnChange` отслеживает каждое изменение.

## Однократный морфинг

Если изменение определяется во время выполнения, сделайте снимок компонента, отредактируйте копию и выполните морфинг к ней. Снимок содержит копии, поэтому ничего не изменится, пока вы явно не запустите переход:

<!-- compile: once -->
```go
func once() fluidui.Element {
	return fluidui.FlexColumn(
		tile("resize", "Wider"),
		fluidui.Button("Widen").ID("wider").OnClick(func() {
			target, err := screen.CaptureComponentMorph("resize")
			if err != nil {
				return
			}
			target.Part("resize").Flex.Width = fluidui.Px(360)
			screen.MorphComponent("resize", target, fluidui.Transition{Duration: .4, Easing: fluidui.EaseInOut})
		}),
	).ID("once-page").Gap(12)
}
```

`UI.ValidateComponentMorph` проверяет сохранённый снимок, не внося изменений, например если он загружен из файла.

## Общие элементы

Задайте для части `Parent`, чтобы переместить элемент управления в другой контейнер. Это остаётся тем же элементом управления — с его значением, фокусом, обратными вызовами и историей; во время перемещения он проходит поверх остальных панелей. Ничего не копируется, поэтому в поле можно вводить текст даже во время его перемещения. Корневой элемент, снимок которого вы делаете, должен содержать оба контейнера:

<!-- compile: shared -->
```go
func shared() fluidui.Element {
	panel := func(id string, children ...fluidui.Element) fluidui.Element {
		return fluidui.FlexColumn(children...).ID(id).Width(fluidui.Px(240)).Height(fluidui.Px(120)).Padding(12).Gap(8)
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			panel("left", fluidui.Input().ID("traveller").Placeholder("Type, then move me")),
			panel("right", fluidui.Text("Inspector").ID("right-title").Muted()),
		).ID("shared-root").Gap(12),
		fluidui.Button("Move across").ID("move").OnClick(func() {
			target, err := screen.CaptureComponentMorph("shared-root")
			if err != nil {
				return
			}
			target.Part("traveller").Parent = "right"
			screen.MorphComponent("shared-root", target, fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut})
		}),
	).ID("shared-page").Gap(12)
}
```

@image{src="/assets/guides/motion/shared.gif" alt="Поле перемещается из одной панели в другую" expand}

## Структурные морфинги

`MorphStructure` изменяет состав элементов управления. Передайте итоговое дерево и укажите, какие элементы управления во что преобразуются. `Transfer` определяет, что происходит с их значениями, поскольку только вы знаете, следует ли усреднить или сложить значения двух ползунков:

<!-- compile: structural -->
```go
func structural() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.FlexColumn(
			fluidui.Slider().ID("channel-left").Position(20).Fluid(),
			fluidui.Slider().ID("channel-right").Position(80).Fluid(),
		).ID("channels").Gap(12).Width(fluidui.Px(360)),
		fluidui.Button("Combine").ID("combine").OnClick(func() {
			link := fluidui.MorphLink{
				From: []string{"channel-left", "channel-right"}, To: []string{"master"},
				Transfer: func(from, to []fluidui.MorphValue) error {
					to[0].Value = (from[0].Value + from[1].Value) / 2
					return nil
				},
			}
			screen.MorphStructure("channels", fluidui.StructuralMorph{
				Tree:  fluidui.FlexColumn(fluidui.Slider().ID("master").Fluid()).ID("channels").Width(fluidui.Px(360)),
				Links: []fluidui.MorphLink{link},
			}, fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut})
		}),
	).ID("structural-page").Gap(12)
}
```

@image{src="/assets/guides/motion/structural.gif" alt="Два ползунка объединяются в один" expand}

Всё изменение проверяется до начала движения, а при ошибке исходное состояние сохраняется. `Retain` сохраняет компонент активным на протяжении изменения. Поместите в новое дерево заполнитель с его идентификатором. `UI.RegisterStructuralStates` и `UI.MorphStructuralState` также присваивают им имена, как `MorphStates` делает это для вариантов внешнего вида.

## Что выбрать?

| Что вы изменяете | Используйте |
| --- | --- |
| Внешний вид компонента при переходе между заранее известными вариантами | `WithMorphStates` |
| Внешний вид, определяемый во время выполнения | `CaptureComponentMorph` и `MorphComponent` |
| Расположение элемента управления | `Part(id).Parent` |
| Состав элементов управления | `MorphStructure` |

При включённом сокращении движения каждый из этих переходов сразу переходит в конечное состояние.

Далее: [Переход между экранами](/experimental/fluidui/motion/scenes/).
