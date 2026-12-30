---
title: "상태 간 모핑"
description: "FluidUI 컴포넌트의 크기, 색상, 모양을 변경하고, 컨트롤을 부모 간에 이동하며, 컨트롤을 다른 컨트롤로 변환합니다"
slug: "experimental/fluidui/motion/morphing"
sourcePath: "experimental/fluidui/motion/morphing.md"
---

모프는 컴포넌트 자체를 변경합니다. 레이아웃, 반경, 색상, 테두리, 그림자, 불투명도가 모두 함께 바뀌고 주변 요소도 그에 따라 움직입니다. 또한 컴포넌트는 변환 내내 활성 상태를 유지합니다. 필드는 텍스트와 캐럿을 그대로 유지하고, 버튼은 이동 중에도 계속 작동합니다. 중단되면 화면에 표시된 현재 상태에서 다시 시작합니다.

## 모프 상태

컴포넌트가 가질 모양에 이름을 지정하고, 표시할 모양을 바인딩합니다. 상태는 처음 구성한 컴포넌트와 다른 점을 정의하므로, `nil`이 해당 모양입니다.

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

@image{src="/assets/guides/motion/morph.gif" alt="더 큰 크기와 반경, 다른 색상으로 모핑되는 타일" expand}

`Part`은 루트 또는 그 안에 있는 위젯의 캡처 항목을 반환합니다. flex 스타일이 없는 위젯에서는 `Flex`이 nil이고, surface가 없는 위젯에서는 `Surface`가 nil이므로, 상태가 위젯의 색상을 변경한다면 위젯에 `WithSurface`을 지정하세요. `UI.MorphToState`는 코드에서 같은 작업을 수행하고, `OnChange`는 각 변경을 수신합니다.

## 한 번만 모핑하기

그때그때 결정되는 변경을 적용하려면 컴포넌트를 캡처하고, 복사본을 편집한 다음 그 상태로 모핑하세요. 캡처에는 복사본이 저장되므로, 요청하기 전까지는 아무것도 움직이지 않습니다.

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

`UI.ValidateComponentMorph`은 파일에서 불러온 저장된 캡처를 아무것도 변경하지 않고 검사합니다.

## 공유 요소

컨트롤을 다른 컨테이너로 이동하려면 해당 요소의 `Parent`을 설정하세요. 값, 포커스, 콜백, 기록을 그대로 유지한 동일한 컨트롤이 이동 과정에서 다른 패널 위를 지나갑니다. 아무것도 복사되지 않으므로 필드가 이동하는 동안에도 입력할 수 있습니다. 캡처하는 루트에는 두 컨테이너가 모두 포함되어야 합니다.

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

@image{src="/assets/guides/motion/shared.gif" alt="한 패널에서 다른 패널로 이동하는 필드" expand}

## 구조적 모프

`MorphStructure`은 존재하는 컨트롤의 구성을 변경합니다. 최종 트리를 지정하고 어떤 컨트롤이 어떤 컨트롤로 변환되는지 명시하세요. 두 슬라이더의 값을 평균할지 더할지는 사용자만 알 수 있으므로, `Transfer`을 사용해 해당 값의 처리 방식을 지정합니다.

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

@image{src="/assets/guides/motion/structural.gif" alt="하나로 합쳐지는 두 슬라이더" expand}

이동이 시작되기 전에 전체 변경을 검사하며, 실패하면 원래 상태를 유지합니다. `Retain`은 변경 중에도 컴포넌트를 활성 상태로 유지합니다. 새 트리에 해당 ID가 지정된 자리표시자를 넣으세요. 모양의 이름을 지정하는 `MorphStates`처럼, `UI.RegisterStructuralStates`과 `UI.MorphStructuralState`도 이 항목들의 이름을 지정합니다.

## 어떤 방식을 사용해야 하나요?

| 변경 대상 | 사용할 항목 |
| --- | --- |
| 미리 정해 둔 모양 사이에서 컴포넌트의 모양 변경 | `WithMorphStates` |
| 그때그때 결정되는 모양 변경 | `CaptureComponentMorph` 및 `MorphComponent` |
| 컨트롤의 위치 | `Part(id).Parent` |
| 존재하는 컨트롤의 구성 | `MorphStructure` |

동작 줄이기 설정이 활성화되어 있으면 각 변경은 최종 상태로 즉시 전환됩니다.

다음: [화면 간 이동](/experimental/fluidui/motion/scenes/).
