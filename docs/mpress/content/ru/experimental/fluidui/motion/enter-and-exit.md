---
title: "Готовые эффекты, появления и исчезновения"
description: "Именованные анимации, появления, исчезновения, наведение и нажатие во FluidUI"
slug: "experimental/fluidui/motion/enter-and-exit"
sourcePath: "experimental/fluidui/motion/enter-and-exit.md"
---

Во всех этих случаях используется `MotionSpec`, который определяет, как перемещается отдельный элемент. Он изменяет отрисовку: компоновка, проверка попадания и специальные возможности остаются там, где система компоновки разместила виджет. Каждый приведённый здесь пример — это функция, возвращающая элемент, который можно поместить в `content` из раздела [о настройке](/experimental/fluidui/motion/#the-windows-ui).

## Готовые эффекты

Доступны именованные анимации 97 — полный набор Animate.css 4.1.1. Назначьте одну из них элементу, чтобы воспроизвести её при его появлении:

<!-- compile: preset -->
```go
func preset() fluidui.Element {
	return tile("welcome", "Welcome").WithAnimationPreset("fadeInUp")
}
```

Чтобы изменить временные параметры, передайте настройки:

<!-- compile: presettiming -->
```go
func presettiming() fluidui.Element {
	return tile("slow", "Slow").WithAnimationPreset("bounceIn", fluidui.AnimationPresetOptions{Duration: 1.5, Delay: .2})
}
```

Чтобы воспроизвести анимацию для уже отображаемого элемента, используйте `UI.Animate`:

<!-- compile: animate -->
```go
func animate() fluidui.Element {
	return fluidui.FlexColumn(
		tile("target", "Press the button"),
		fluidui.Button("Shake").OnClick(func() {
			if spec, ok := fluidui.AnimationPreset("rubberBand"); ok {
				screen.Animate("target", spec)
			}
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/preset.gif" alt="Готовая анимация воспроизводится для виджета на экране" expand}

`fluidui.AnimationPresetNames()` перечисляет все готовые эффекты для выбора, а имя, не соответствующее готовому эффекту, приводит к ошибке в `AddTree`. Готовый эффект с исчезновением оставляет элемент невидимым, как и ожидается.

## Появление

Чтобы создать собственную анимацию появления, укажите начальное состояние элемента. Он анимируется до положения, заданного системой компоновки, а неуказанные свойства остаются в состоянии покоя:

<!-- compile: enter -->
```go
func enter() fluidui.Element {
	return tile("card", "Hello").WithMotion(&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.TweenTransition(.35, animations.EaseOut),
	})
}
```

`animations.SpringTransition(animations.SpringGentle())` использует пружинную анимацию вместо интерполяции. `UI.ReplayMotion` повторно воспроизводит анимацию появления.

Элементы списка появляются по одному, если каждому следующему элементу задавать немного большую задержку:

<!-- compile: stagger -->
```go
func stagger() fluidui.Element {
	rows := fluidui.FlexColumn().Gap(8)
	for i, name := range []string{"One", "Two", "Three"} {
		rows = rows.WithChildren(fluidui.Text(name).ID("row-"+name).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithX(-16),
			Animate:    animations.NewProps().WithOpacity(1),
			Transition: animations.TweenTransition(.3, animations.EaseOut),
			Delay:      float64(i) * .06,
		}))
	}
	return rows
}
```

## Исчезновение

Элемент может исчезнуть с помощью своей анимации исчезновения, только если что-то ожидает её завершения. Это можно сделать двумя способами.

`UI.RemoveAnimated` воспроизводит анимацию исчезновения, а затем удаляет элемент. Он сразу перестаёт принимать ввод. Если на родительском элементе задано `WithLayoutGroup`, оставшиеся элементы сдвигаются, заполняя освободившееся место:

<!-- compile: remove -->
```go
func remove() fluidui.Element {
	chip := func(id string) fluidui.Element {
		return tile(id, id).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithY(24),
			Animate:    animations.NewProps().WithOpacity(1),
			Exit:       animations.NewProps().WithOpacity(0).WithScale(.6),
			Transition: animations.TweenTransition(.35, animations.EaseOut),
		})
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(chip("a"), chip("b")).ID("chips").Gap(8).
			WithLayoutGroup(fluidui.Transition{Duration: .25, Easing: fluidui.EaseInOut}),
		fluidui.Button("Remove").OnClick(func() { screen.RemoveAnimated("b") }),
		fluidui.Button("Add").OnClick(func() { screen.AddChildTree("chips", chip("c")) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/exit.gif" alt="Чип исчезает, а остальные сдвигаются, заполняя место" expand}

`BindVisible` делает то же самое на основе свойства и сохраняет элемент, чтобы тот мог вернуться с помощью своей анимации появления. Если изменить значение в процессе, анимация развернётся из текущего состояния. Обычно это именно то, что нужно, поскольку действие может задать свойство из любого места:

<!-- compile: visible -->
```go
func visible() fluidui.Element {
	shown := fluidui.NewProperty(true)
	spec := (&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithX(-60),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.SpringTransition(animations.SpringGentle()),
	}).ExitPreset("fadeOutDown", fluidui.AnimationPresetOptions{Duration: .4})
	return fluidui.FlexColumn(
		tile("panel", "Now you see me").WithMotion(spec).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/visible.gif" alt="Плитка исчезает с помощью готового эффекта и возвращается с помощью пружинной анимации" expand}

`Exit` — это набор свойств конечного состояния анимации, а `ExitPreset` задаёт имя готового эффекта исчезновения. Для исчезновения используется `Transition` без заданных в нём задержки и повторения, если только вы не зададите `ExitTransition`. Элемент без анимации скрывается сразу.

После исчезновения элемент не занимает места, поэтому компоновка меняется в момент завершения анимации. Если этот скачок будет заметен, задайте `WithLayoutGroup` для родительского элемента или используйте [переход компонента](/experimental/fluidui/motion/transitions/), который сохраняет занимаемое им место.

## Наведение и нажатие

Пока действуют `WhileHover`, `WhileTap`, `WhileFocus` и `WhileDrag`, они накладываются поверх `Animate`, а после прерывания новая анимация начинается с состояния, отображаемого на экране. Они работают с любыми элементами, включая обычный контейнер, а наведение на элемент управления внутри карточки также считается наведением на карточку:

<!-- compile: hover -->
```go
func hover() fluidui.Element {
	return tile("press", "Hover or press").WithMotion(&fluidui.MotionSpec{
		Animate:    animations.NewProps().WithScale(1),
		WhileHover: animations.NewProps().WithScale(1.08),
		WhileTap:   animations.NewProps().WithScale(.94),
		Transition: animations.TweenTransition(.14, animations.EaseOut),
	})
}
```

`WhileInView` применяется, пока виджет прокручен в видимую область, а `InViewThreshold` определяет, какая его доля должна быть видна.

## Именованные варианты

Варианты — это именованные наборы свойств. Свяжите вариант со свойством, и элемент анимируется к нему из своего текущего состояния:

<!-- compile: variants -->
```go
func variants() fluidui.Element {
	mood := fluidui.NewProperty("")
	return fluidui.FlexColumn(
		tile("mood", "Mood").WithMotion(&fluidui.MotionSpec{
			Animate: animations.NewProps(),
			Variants: animations.Variants{
				"lifted": animations.NewProps().WithY(-8).WithScale(1.04),
				"faded":  animations.NewProps().WithOpacity(.4),
			},
			Transition: animations.TweenTransition(.25, animations.EaseOut),
		}).BindMotionVariant(mood),
		fluidui.Button("Lift").OnClick(func() { mood.Set("lifted") }),
		fluidui.Button("Fade").OnClick(func() { mood.Set("faded") }),
		fluidui.Button("Reset").OnClick(func() { mood.Set("") }),
	).Gap(8)
}
```

`UI.StaggerMotionVariants` последовательно изменяет сразу несколько вариантов.

## Перетаскивание

`Drag` следует за указателем, а `SnapBack` возвращает элемент после отпускания. Смещение остаётся в пределах `Constraints`, а `Elastic` позволяет растянуть его за эти пределы:

<!-- compile: drag -->
```go
func drag() fluidui.Element {
	return tile("handle", "Drag me").WithMotion(&fluidui.MotionSpec{
		Animate:   animations.NewProps(),
		WhileDrag: animations.NewProps().WithScale(1.04),
		Drag: &fluidui.DragMotion{
			SnapBack: true, Elastic: .3,
			Constraints: &fluidui.DragConstraints{Left: -80, Right: 80, Top: -30, Bottom: 30},
			Transition:  animations.SpringTransition(animations.SpringGentle()),
		},
	})
}
```

## Временные шкалы

Чтобы самостоятельно согласовать несколько анимаций, используйте `animations.Timeline`: он размещает интерполяции по временным отметкам и меткам и поддерживает воспроизведение, паузу, переход к позиции и обратное воспроизведение. Он работает со значениями и вызывает ваши функции обратного вызова, поэтому может управлять чем угодно. Продвигайте его из `OnFrame`:

<!-- compile: timeline -->
```go
func timeline() fluidui.Element {
	var x float64
	line := animations.NewTimeline()
	line.FromTo(0, func(p animations.Props) { x = p.Resolved().X },
		animations.NewProps().WithX(0), animations.NewProps().WithX(200),
		animations.TweenVars{Duration: 1.5, Ease: animations.CubicOut})
	line.Play()
	last := 0.0
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X + x, Y: b.Y, W: 40, H: 40}, 8, r.Theme.Primary)
	}).WithHeight(fluidui.Px(40)).OnFrame(func(seconds float64) bool {
		step := min(seconds-last, .05) // (it does not run while hidden, so this can be a long time)
		last = seconds
		return line.Advance(step)
	})
}
```

## Элементы управления и компоновка

Элементы управления уже анимированы. Задаваемое темой `MotionTheme`, которое включает окно, охватывает наведение и нажатие, выбор во вкладках и переключателях, всплывающие элементы и компоновку. `UI.Motion` заменяет его, а `fluidui.DefaultMotion()` служит отправной точкой. `WithLayoutGroup` анимирует изменения компоновки во всём поддереве, а `WithPresence` задаёт временные параметры открытия и закрытия отдельного наложения.

Тема изменяет внешний вид этих анимаций и скорость их выполнения, но не способ их использования.

Далее: [Переходы и шейдеры](/experimental/fluidui/motion/transitions/).
