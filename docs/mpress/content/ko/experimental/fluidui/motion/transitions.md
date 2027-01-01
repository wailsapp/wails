---
title: "트랜지션과 셰이더"
description: "모든 FluidUI 컴포넌트에서 사용하는 페이드, 와이프, 아이리스, 디졸브, 리플 및 사용자 정의 GPU 셰이더"
slug: "experimental/fluidui/motion/transitions"
sourcePath: "experimental/fluidui/motion/transitions.md"
---

컴포넌트 트랜지션은 전체 하위 트리의 픽셀에 적용됩니다. `MotionSpec`과 달리 숨겨진 동안에도 레이아웃에서 자리를 유지하므로 주변 요소가 움직이지 않으며, 위젯과 위젯에 입력한 내용 및 실행 취소 기록도 모두 유지됩니다. 숨겨질 때는 비활성 상태가 되어 입력을 받지 않고 접근성 트리에서도 제외됩니다.

## 트랜지션 추가하기

요소에 트랜지션을 지정하고, 요소 표시 여부를 제어하는 값을 바인딩하세요.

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

@image{src="/assets/guides/motion/iris.gif" alt="타일 위로 닫히는 아이리스" expand}

## 효과

| 효과 | 동작 | 매개변수 |
| --- | --- | --- |
| `TransitionFade` | 페이드됩니다 | |
| `TransitionSlide` | 페이드되면서 슬라이드됩니다 | 픽셀 단위의 `Distance`, 도 단위의 `Angle` |
| `TransitionScale` | 페이드되면서 크기가 조절됩니다 | 시작 크기인 `Scale` |
| `TransitionBlur` | 페이드되면서 흐려집니다 | 최대 64픽셀인 `Blur` |
| `TransitionWipe` | 직선 경계가 가로질러 이동합니다 | `Angle`, `Softness` |
| `TransitionIris` | 원이 중앙을 향해 닫힙니다 | `Softness` |
| `TransitionDissolve` | 픽셀로 흩어집니다 | `Distance`(강도, 0이면 20), `Softness` |
| `TransitionPixelate` | 블록이 커집니다 | `Distance`(강도, 0이면 20), `Softness` |
| `TransitionRipple` | 물결이 바깥쪽으로 퍼집니다 | `Distance`(강도, 0이면 20), `Softness` |
| `TransitionNone` | 즉시 적용됩니다 | |
| `TransitionCustom` | 사용자 정의 셰이더 | 아래를 참조하세요 |

@image{src="/assets/guides/motion/effects.gif" alt="디졸브, 픽셀화 및 리플" expand}

매개변수가 0이면 적절한 기본값을 사용합니다. `Timing`에는 트윈이나 `Spring`을 사용할 수 있으며, 도중에 중단되면 현재 진행 지점부터 반대 방향으로 재생됩니다.

`UI.ConfigureComponentTransition`은 실행 중인 컴포넌트의 효과를 변경합니다. `UI.SetComponentVisible`은 `BindVisible`이 호출하는 메서드이고, `UI.ReplayComponentTransition`은 효과를 다시 나타나는 방향으로 재생하며, `UI.ClearComponentTransition`은 효과를 제거합니다.

## 직접 셰이더 작성하기

사용자 정의 효과는 Ebitengine의 셰이딩 언어인 Kage로 작성한 함수이며, 플랫폼에 맞게 Metal, HLSL 또는 GLSL로 컴파일됩니다. 각 픽셀에 대해 GPU에서 실행됩니다.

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

@image{src="/assets/guides/motion/shader.gif" alt="사용자 정의 셰이더로 타일을 와이프하는 모습" expand}

`uv`은 컴포넌트 전체에서 0부터 1까지 변하고, `progress`은 숨겨진 상태의 0부터 표시된 상태의 1까지 변합니다. `color`은 해당 지점에서 컴포넌트의 미리 곱해진 색상이며, 반환하는 값도 미리 곱해져 있어야 합니다. `params`에는 네 개의 `Parameters`이 들어 있으며, 아무것도 컴파일하지 않고도 변경할 수 있습니다.

셰이더는 처음 사용할 때 컴파일되며, 이 작업에는 잠시 시간이 걸릴 수 있으므로 긴 셰이더를 처음 재생할 때 몇 프레임을 건너뛸 수 있습니다. 창이 그려지기 시작한 뒤에는 `ConfigureComponentTransition`가 셰이더를 즉시 컴파일하고, 컴파일 오류가 발생하면 현재 적용 중인 효과를 변경하지 않은 채 오류를 반환합니다. 따라서 오류를 미리 확인하려면 버튼에서 호출하세요. 창이 아직 열리는 중에 설정된 셰이더는 첫 프레임에서 검사되며, 셰이더에 오류가 발생한 위젯은 페이드 효과로 대체됩니다. 소스 크기는 64 KiB로 제한되며, 컴파일된 셰이더는 한 번에 최대 32개까지 유지됩니다.

셰이더는 픽셀만 이동하며 그 밖의 것은 변경하지 않습니다. 클릭은 레이아웃에 지정된 위치에 전달됩니다. `wails3 shot`는 모션을 줄여 그리므로 구성 요소를 전환이 끝난 상태로 표시합니다.

셰이더는 Go에서만 사용할 수 있습니다. 뷰 파일에서는 기본 제공 효과를 지정할 수 있지만 셰이더를 지정하는 형식은 없습니다. [뷰의 모션](/experimental/fluidui/motion/views/)을 참조하세요.

다음: [상태 간 모핑](/experimental/fluidui/motion/morphing/).
