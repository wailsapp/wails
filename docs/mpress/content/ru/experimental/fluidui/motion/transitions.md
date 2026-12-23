---
title: "Переходы и шейдеры"
description: "Затухание, вытеснение, диафрагма, растворение, рябь и пользовательские GPU-шейдеры для любого компонента FluidUI"
slug: "experimental/fluidui/motion/transitions"
sourcePath: "experimental/fluidui/motion/transitions.md"
---

Переход компонента применяется к пикселям всего поддерева. В отличие от `MotionSpec`, скрытый компонент сохраняет своё место в макете, поэтому окружающие элементы не перемещаются, а виджеты, введённый в них текст и история отмены сохраняются. При скрытии компонент становится неактивным: он не принимает ввод и удаляется из дерева доступности.

## Добавление перехода

Назначьте элементу переход и привяжите значение, управляющее его отображением:

<!-- compile: transition -->
```go
func transition() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("details", "Details").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionIris,
			Timing: fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/iris.gif" alt="Диафрагма закрывается на плитке" expand}

## Эффекты

| Эффект | Действие | Параметры |
| --- | --- | --- |
| `TransitionFade` | Плавно появляется и исчезает | |
| `TransitionSlide` | Плавно появляется или исчезает со сдвигом | `Distance` в пикселях, `Angle` в градусах |
| `TransitionScale` | Плавно появляется или исчезает с масштабированием | `Scale` — начальный размер |
| `TransitionBlur` | Плавно появляется или исчезает с размытием | `Blur`, до 64 пикселей |
| `TransitionWipe` | По компоненту проходит прямая граница | `Angle`, `Softness` |
| `TransitionIris` | Круг сжимается к центру | `Softness` |
| `TransitionDissolve` | Рассыпается на пиксели | `Distance` (интенсивность; при нулевом значении — 20), `Softness` |
| `TransitionPixelate` | Блоки увеличиваются | `Distance` (интенсивность; при нулевом значении — 20), `Softness` |
| `TransitionRipple` | Рябь расходится наружу | `Distance` (интенсивность; при нулевом значении — 20), `Softness` |
| `TransitionNone` | Мгновенный переход | |
| `TransitionCustom` | Ваш шейдер | См. ниже |

@image{src="/assets/guides/motion/effects.gif" alt="Растворение, пикселизация и рябь" expand}

Для нулевых значений используются подходящие значения по умолчанию. `Timing` может быть анимацией с промежуточными кадрами или `Spring`, а при прерывании переход запускается в обратном направлении с текущей точки.

`UI.ConfigureComponentTransition` изменяет эффект активного компонента. `UI.SetComponentVisible` вызывается методом `BindVisible`, `UI.ReplayComponentTransition` повторно запускает анимацию появления, а `UI.ClearComponentTransition` удаляет эффект.

## Создание собственного шейдера

Пользовательский эффект — это функция на Kage, языке шейдеров Ebitengine, которая компилируется для платформы в Metal, HLSL или GLSL. Она выполняется на GPU для каждого пикселя:

<!-- compile: shader -->
```go
const wave = `func Transition(uv vec2, progress float, params vec4, color vec4) vec4 {
	edge := uv.x + sin(uv.y*12.0)*params.x
	return color * (1.0 - smoothstep(progress-0.08, progress+0.08, edge))
}`

func shader() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("waved", "Wave").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionCustom,
			Timing: fluidui.Transition{Duration: .7, Easing: fluidui.EaseInOut},
			Shader: &fluidui.TransitionShader{Name: "Wave", Source: wave, Parameters: [4]float32{.06}},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/shader.gif" alt="Пользовательский шейдер вытесняет плитку" expand}

По всему компоненту значение `uv` изменяется от 0 до 1, а `progress` — от 0 в скрытом состоянии до 1 в отображаемом. `color` — предварительно умноженный цвет компонента в этой точке; возвращаемый цвет также должен быть предварительно умноженным. `params` содержит четыре значения `Parameters`, которые можно изменять без повторной компиляции.

Шейдер компилируется при первом использовании, что может занять некоторое время, поэтому при первом воспроизведении длительного шейдера могут быть пропущены несколько кадров. После того как окно начнёт отрисовываться, `ConfigureComponentTransition` сразу же компилирует шейдер и возвращает ошибку компиляции, не изменяя активный эффект, поэтому вызывайте эту функцию по нажатию кнопки, если хотите выявить ошибку заранее. Шейдер, заданный во время открытия окна, проверяется при отрисовке первого кадра; если компиляция шейдера виджета завершается с ошибкой, вместо него используется плавное появление или исчезновение. Размер исходного кода ограничен 64 КиБ, а одновременно хранится до 32 скомпилированных шейдеров.

Шейдер перемещает только пиксели и больше ничего. Область обработки щелчков остаётся там, где её определяет компоновка. `wails3 shot` выполняет отрисовку с уменьшенным движением, поэтому компонент отображается в конечном состоянии перехода.

Шейдеры доступны только из Go. В файле представления можно указать встроенный эффект, но задать шейдер в нём нельзя. См. раздел [Анимация в представлениях](/experimental/fluidui/motion/views/).

Далее: [Плавное преобразование между состояниями](/experimental/fluidui/motion/morphing/).
