---
title: "Анимация текста, частицы и стекло"
description: "Побуквенная анимация текста, шторки, фильтры, поля частиц на GPU и жидкое стекло во FluidUI"
slug: "experimental/fluidui/motion/text-and-effects"
sourcePath: "experimental/fluidui/motion/text-and-effects.md"
---

Эти эффекты выполняются на GPU. При `wails3 shot` отрисовка выполняется с уменьшенной анимацией, поэтому анимированный текст отображается как обычный, а стекло по-прежнему отрисовывается. Если задано `GlassOptions.ReducedTransparency` или средство визуализации не может отрисовать фон, стекло отображается как непрозрачная поверхность.

## Текст

`TextMotion` поочерёдно перемещает буквы собственного текста виджета либо его слова или строки. GPU перемещает кэшированные глифы, поэтому текст остаётся чётким, составные эмодзи и комбинируемые знаки не разделяются, а затраты не превышают затрат на отображение обычного текста:

<!-- compile: text -->
```go
func text() fluidui.Element {
	return fluidui.Text("Motion, natively.").FontSize(40).Weight(700).WithMotion(&fluidui.MotionSpec{
		Animate: animations.NewProps(),
		Text: &fluidui.TextMotion{
			Split:      animations.SplitGraphemes,
			From:       animations.NewProps().WithOpacity(0).WithY(30).WithRotate(-8),
			To:         animations.NewProps(),
			Transition: animations.TweenTransition(.5, animations.EaseOut),
			Stagger:    .04,
		},
	})
}
```

@image{src="/assets/guides/motion/text.gif" alt="Текст появляется по одной букве" expand}

`animations.SplitWords` и `animations.SplitLines` перемещают более крупные фрагменты, `Reverse` запускает анимацию с конца, а `UI.ReplayMotion` воспроизводит её повторно.

## Шторки и фильтры

`MotionSpec` может открывать элемент с помощью шторки, а также анимировать размытие, яркость, насыщенность, контрастность, оттенки серого и сепию. Эти эффекты применяются к виджету и всем его дочерним элементам:

<!-- compile: wipe -->
```go
func wipe() fluidui.Element {
	reveal := func(progress float64) animations.Props {
		return animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeCircle, OriginX: .5, OriginY: .5, Progress: progress})
	}
	return fluidui.FlexRow(
		tile("wiped", "Wipe").WithMotion(&fluidui.MotionSpec{
			Initial: reveal(0), Animate: reveal(1),
			Transition: animations.TweenTransition(.7, animations.EaseInOut),
		}),
		tile("filtered", "Filter").WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithBlur(10).WithSaturation(0),
			Animate:    animations.NewProps().WithBlur(0).WithSaturation(1),
			Transition: animations.TweenTransition(.9, animations.EaseOut),
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/wipe.gif" alt="Анимация круговой шторки и фильтра" expand}

`WipeRect` перемещает прямую границу вдоль `Angle`, `WipeCircle` расширяется из исходной точки, а `WipeClock` совершает круговое движение.

## Частицы

`Renderer.MotionField` рисует поле частиц: `helix`, `orbit`, `wave` или `wails` — логотип, развевающийся на ветру как флаг. Нарисуйте его в пользовательском элементе и используйте `OnFrame` для управления временем: отсчёт останавливается при включённом сокращении движения и пока элемент скрыт:

<!-- compile: particles -->
```go
func particles() fluidui.Element {
	var now float64
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.MotionField(b, fluidui.MotionField{Shape: "helix", Count: 1800, Time: now, Trails: true, Grid: true})
	}).WithHeight(fluidui.Px(320)).OnFrame(func(seconds float64) bool {
		now = seconds
		return true
	})
}
```

@image{src="/assets/guides/motion/particles.gif" alt="Вращающаяся спираль частиц со следами" expand}

`Time` повторяет цикл каждые 20 секунд. `Spread` и `Twist` задают форму поля, `Rotation` и `Tilt` перемещают камеру, а максимальное значение `Count` — 4,096 или 16,384 для `wails`.

## Жидкое стекло

`WithGlass` превращает любой контейнер в стеклянную панель, преломляющую изображение за ней. Дочерние элементы поверх неё остаются чёткими:

<!-- compile: glass -->
```go
func glass() fluidui.Element {
	var now float64
	return fluidui.FlexRow(
		fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.MotionField(b, fluidui.MotionField{Shape: "wave", Count: 1200, Time: now, Grid: true})
		}).WithFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0), Right: fluidui.Px(0), Bottom: fluidui.Px(0)}).
			OnFrame(func(seconds float64) bool {
				now = seconds
				return true
			}),
		fluidui.FlexColumn(fluidui.Text("Liquid glass").FontSize(20).Weight(700)).
			Width(fluidui.Px(260)).Height(fluidui.Px(120)).Padding(18).WithGlass(fluidui.GlassOptions{Radius: 22}),
	).Height(fluidui.Px(320)).Padding(32)
}
```

@image{src="/assets/guides/motion/glass.webp" alt="Стеклянная панель над движущимся полем" expand}

`fluidui.GlassClear` — более прозрачный вариант, а `Thickness`, `BevelRadius`, `Saturation` и `Tint` изменяют материал. `ReducedTransparency` рисует непрозрачную поверхность; то же делает средство визуализации без поддержки фона.

Далее: [Анимация в представлениях](/experimental/fluidui/motion/views/).
