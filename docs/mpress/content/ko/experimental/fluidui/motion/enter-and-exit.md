---
title: "프리셋, 등장 및 퇴장"
description: "FluidUI의 명명된 애니메이션, 등장, 퇴장, 호버 및 누르기"
slug: "experimental/fluidui/motion/enter-and-exit"
sourcePath: "experimental/fluidui/motion/enter-and-exit.md"
---

이 기능들은 모두 요소 하나가 움직이는 방식을 지정하는 `MotionSpec`을 사용합니다. 이 기능은 그려지는 모습만 변경하며, 레이아웃, 히트 테스트 및 접근성 위치는 레이아웃이 위젯을 배치한 곳에 그대로 유지됩니다. 여기의 각 예제는 요소를 반환하는 함수이며, [설정](/experimental/fluidui/motion/#the-windows-ui)의 `content`에 넣을 수 있습니다.

## 프리셋

명명된 애니메이션은 97개이며, Animate.css의 전체 4.1.1 세트에 해당합니다. 요소에 하나를 지정하면 요소가 등장할 때 재생됩니다.

<!-- compile: preset -->
```go
func preset() fluidui.Element {
	return tile("welcome", "Welcome").WithAnimationPreset("fadeInUp")
}
```

타이밍을 변경하려면 옵션을 전달하세요.

<!-- compile: presettiming -->
```go
func presettiming() fluidui.Element {
	return tile("slow", "Slow").WithAnimationPreset("bounceIn", fluidui.AnimationPresetOptions{Duration: 1.5, Delay: .2})
}
```

이미 화면에 있는 요소에서 애니메이션을 재생하려면 `UI.Animate`을 사용하세요.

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

@image{src="/assets/guides/motion/preset.gif" alt="화면의 위젯에서 재생되는 프리셋" expand}

선택 도구에서는 모든 프리셋을 나열하는 `fluidui.AnimationPresetNames()`을 사용할 수 있으며, 프리셋이 아닌 이름을 지정하면 `AddTree`에서 오류가 발생합니다. 요소를 페이드아웃하는 프리셋은 예상대로 해당 요소가 페이드아웃된 상태를 유지합니다.

## 등장

직접 등장 효과를 만들려면 요소가 시작할 상태를 지정하세요. 요소는 레이아웃이 배치한 위치까지 애니메이션되며, 생략한 속성은 정지 상태로 유지됩니다.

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

`animations.SpringTransition(animations.SpringGentle())`은 트윈 대신 스프링을 적용합니다. `UI.ReplayMotion`은 등장 효과를 다시 재생합니다.

각 행에 조금씩 더 긴 지연 시간을 지정하면 목록이 한 번에 한 행씩 등장합니다.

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

## 퇴장

요소가 퇴장 효과를 통해 사라지려면 무언가가 퇴장이 끝날 때까지 기다려야 합니다. 두 가지 방법이 있습니다.

`UI.RemoveAnimated`은 퇴장 효과를 재생한 다음 요소를 제거합니다. 요소는 즉시 입력 수신을 중단합니다. 부모에 `WithLayoutGroup`을 지정하면 남은 요소들이 빈 공간으로 미끄러지듯 이동합니다.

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

@image{src="/assets/guides/motion/exit.gif" alt="칩 하나가 사라지고 나머지 칩들이 빈 공간을 메우는 모습" expand}

`BindVisible`은 속성을 통해 같은 작업을 수행하며, 요소가 등장 효과로 다시 나타날 수 있도록 요소를 유지합니다. 도중에 상태를 바꾸면 요소는 현재 위치에서 방향을 전환합니다. 액션이 어디서든 속성을 설정할 수 있으므로 일반적으로 이 방식을 사용하는 것이 좋습니다.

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

@image{src="/assets/guides/motion/visible.gif" alt="프리셋으로 사라졌다가 스프링으로 다시 나타나는 타일" expand}

`Exit`은 애니메이션으로 도달할 속성 세트이고, `ExitPreset`은 퇴장에 사용할 프리셋의 이름을 지정합니다. `ExitTransition`을 설정하지 않으면 퇴장 효과는 `Transition`을 사용하되 지연이나 반복은 적용하지 않습니다. 모션이 없는 요소는 즉시 숨겨집니다.

요소가 사라지면 더 이상 공간을 차지하지 않으므로 퇴장 효과가 끝날 때 레이아웃이 변경됩니다. 이때 위치가 갑자기 바뀌는 모습이 보인다면 부모에 `WithLayoutGroup`을 지정하거나, 요소의 자리를 유지하는 [컴포넌트 전환](/experimental/fluidui/motion/transitions/)을 사용하세요.

## 호버 및 누르기

`WhileHover`, `WhileTap`, `WhileFocus` 및 `WhileDrag`은 적용되는 동안 `Animate` 위에 겹쳐 적용되며, 중단되면 화면에 표시된 상태에서 새 애니메이션이 시작됩니다. 일반 컨테이너를 비롯한 모든 요소에 사용할 수 있으며, 카드 안의 컨트롤에 포인터를 올리는 것도 카드에 포인터를 올린 것으로 간주됩니다.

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

`WhileInView`은 위젯이 스크롤되어 뷰에 들어와 있는 동안 적용되며, `InViewThreshold`은 위젯이 얼마나 보여야 뷰에 들어온 것으로 간주할지 지정합니다.

## 명명된 변형

변형은 이름이 지정된 속성 세트입니다. 변형 하나를 속성에 바인딩하면 요소가 현재 위치에서 해당 변형의 상태로 애니메이션됩니다.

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

`UI.StaggerMotionVariants`은 여러 항목을 한 번에 하나씩 차례로 변경합니다.

## 드래그

`Drag`은 포인터를 따라가고, `SnapBack`은 포인터를 놓으면 원래 위치로 돌아갑니다. 오프셋은 `Constraints`의 범위 안에 유지되며, `Elastic`을 사용하면 그 범위를 넘어 늘어날 수 있습니다.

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

## 타임라인

여러 동작을 직접 연출하려면 `animations.Timeline`을 사용하세요. 시간과 레이블에 트윈을 배치하고 재생, 일시 정지, 탐색 및 역재생을 제어할 수 있습니다. 값에 대해 작동하고 콜백을 호출하므로 무엇이든 구동할 수 있습니다. `OnFrame`에서 진행시키세요.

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

## 컨트롤 및 레이아웃

컨트롤에는 이미 모션이 적용되어 있습니다. 창에서 활성화하는 스킨의 `MotionTheme`은 호버와 누르기, 탭과 스위치의 선택 항목, 팝업 및 레이아웃을 처리합니다. `UI.Motion`은 이를 대체하고, `fluidui.DefaultMotion()`은 시작점으로 사용할 수 있습니다. `WithLayoutGroup`은 하위 트리 전체의 레이아웃 변경을 애니메이션으로 처리하고, `WithPresence`은 오버레이가 열리고 닫히는 타이밍을 제어합니다.

스킨은 이러한 요소의 모양과 실행 속도를 변경할 뿐, 사용 방법은 변경하지 않습니다.

다음: [전환 및 셰이더](/experimental/fluidui/motion/transitions/).
