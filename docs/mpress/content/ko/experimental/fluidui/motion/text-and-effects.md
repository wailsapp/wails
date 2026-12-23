---
title: "텍스트 모션, 파티클 및 유리"
description: "FluidUI의 글자별 텍스트 모션, 와이프, 필터, GPU 파티클 필드 및 리퀴드 글라스"
slug: "experimental/fluidui/motion/text-and-effects"
sourcePath: "experimental/fluidui/motion/text-and-effects.md"
---

이 효과들은 GPU에서 실행됩니다. `wails3 shot`은 모션을 줄여 그리므로 애니메이션 텍스트가 일반 텍스트로 표시되며, 글라스 효과는 그대로 그려집니다. `GlassOptions.ReducedTransparency`이 설정되어 있거나 렌더러가 배경을 그릴 수 없는 경우, 글라스는 불투명한 표면으로 표시됩니다.

## 텍스트

`TextMotion`은 위젯 자체 텍스트의 글자를 하나씩 움직이거나, 단어 또는 줄 단위로 움직입니다. GPU가 캐시된 글리프를 움직이므로 선명함이 유지되고, 결합된 이모지와 결합 문자가 분리되지 않으며, 일반 텍스트보다 더 많은 비용이 들지 않습니다.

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

@image{src="/assets/guides/motion/text.gif" alt="글자 단위로 나타나는 텍스트" expand}

`animations.SplitWords`과 `animations.SplitLines`은 더 큰 단위를 움직이고, `Reverse`는 끝에서부터 시작하며, `UI.ReplayMotion`은 다시 재생합니다.

## 와이프 및 필터

`MotionSpec`을 사용하면 와이프를 통해 요소가 나타나게 하고, 흐림, 밝기, 채도, 대비, 회색조 및 세피아 효과를 애니메이션으로 표현할 수 있습니다. 이러한 효과는 위젯과 모든 자식 요소에 적용됩니다.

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

@image{src="/assets/guides/motion/wipe.gif" alt="애니메이션으로 표현되는 원형 와이프와 필터" expand}

`WipeRect`은 직선 경계를 `Angle`을 따라 움직이고, `WipeCircle`는 원점에서부터 커지며, `WipeClock`은 원을 그리며 회전합니다.

## 파티클

`Renderer.MotionField`은 파티클 필드를 그립니다. `helix`, `orbit`, `wave` 또는 바람에 펄럭이는 깃발 모양의 로고인 `wails`을 사용할 수 있습니다. 사용자 정의 요소에 이를 그린 다음, `OnFrame`을 사용해 클록을 유지하세요. 이 클록은 모션 감소 설정이 활성화되거나 요소가 숨겨지면 멈춥니다.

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

@image{src="/assets/guides/motion/particles.gif" alt="잔상을 남기며 회전하는 나선형 파티클" expand}

`Time`은 20초마다 반복됩니다. `Spread`와 `Twist`은 필드의 형태를 만들고, `Rotation`와 `Tilt`는 카메라를 움직이며, `Count`은 최대 4,096까지입니다. 또는 `wails`에는 16,384을 사용합니다.

## 리퀴드 글라스

`WithGlass`은 모든 컨테이너를 뒤에 그려진 내용을 굴절시키는 유리판으로 바꿉니다. 자식 요소는 그 위에서 선명하게 유지됩니다.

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

@image{src="/assets/guides/motion/glass.webp" alt="움직이는 필드 위의 유리판" expand}

`fluidui.GlassClear`은 더 투명한 변형이며, `Thickness`, `BevelRadius`, `Saturation` 및 `Tint`는 재질을 변경합니다. `ReducedTransparency`은 불투명한 표면을 그리며, 배경 지원이 없는 렌더러도 마찬가지입니다.

다음: [뷰의 모션](/experimental/fluidui/motion/views/).
