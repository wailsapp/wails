---
title: "모션"
description: "네이티브 Go 인터페이스에 애니메이션 적용하기: 프리셋, 진입과 퇴장, 전환과 셰이더, 모핑, 텍스트, 파티클, 글래스"
slug: "experimental/fluidui/motion"
sourcePath: "experimental/fluidui/motion/index.md"
---

FluidUI는 모든 위젯을 GPU에서 그리므로 화면의 모든 요소를 움직일 수 있습니다. 카드가 이름이 지정된 프리셋으로 나타나게 하고, 컨트롤이 계속 작동하는 상태로 패널을 더 큰 패널로 모핑하며, 컴포넌트가 리플이나 직접 만든 셰이더 효과로 사라지게 할 수 있습니다. 모든 스킨에서 같은 위젯에 Go만 사용합니다. 뷰를 위한 별도의 애니메이션 시스템을 배울 필요가 없으며 CSS도 없습니다.

@image{src="/assets/guides/motion/glass.webp" alt="3D로 회전하며 금색에서 청록색으로 변하는 파티클 물결 위의 반투명 글래스 창. 물결이 뒤로 지나갈 때 창이 물결을 흐리게 표시합니다." expand}

@note{type="caution" title="실험적 기능"}
FluidUI는 명시적으로 활성화해야 하는 실험적 기능입니다. 이 페이지를 따라 하기 전에 [활성화](/experimental/fluidui/#turn-it-on)하세요.

@end

## 먼저 확인하기

이 모든 기능을 가장 빠르게 확인하려면 둘러보기를 이용하세요. 읽고 복사할 수 있는 하나의 `main.go`로 구성되어 있습니다.

```sh
wails3 init -n tour -t fluid-motion
cd tour
wails3 dev
```

@image{src="/assets/guides/motion/tour.png" alt="모션 둘러보기" expand}

## 필요한 기능 선택하기

| 원하는 작업 | 사용할 기능 | 레이아웃 |
| --- | --- | --- |
| 이름이 지정된 애니메이션 | [프리셋](/experimental/fluidui/motion/enter-and-exit/#presets) | 움직이지 않음 |
| 진입하거나 퇴장하거나, 마우스 오버와 누르기에 반응하기 | [`MotionSpec`](/experimental/fluidui/motion/enter-and-exit/) | 끝날 때까지 움직이지 않음 |
| 와이프, 아이리스, 디졸브, 리플 또는 직접 만든 셰이더 | [컴포넌트 전환](/experimental/fluidui/motion/transitions/) | 제자리를 유지함 |
| 크기, 색상, 반경을 함께 변경하기 | [모핑 상태](/experimental/fluidui/motion/morphing/) | 함께 움직임 |
| 컨트롤을 다른 부모로 이동하기 | [공유 요소](/experimental/fluidui/motion/morphing/#shared-elements) | 함께 움직임 |
| 두 컨트롤을 하나로 합치기 | [구조적 모핑](/experimental/fluidui/motion/morphing/#structural-morphs) | 함께 움직임 |
| 화면 사이를 이동하면서 서로 일치하는 요소가 가로질러 날아가게 하기 | [장면 전환](/experimental/fluidui/motion/scenes/) | 새 페이지가 그 자리를 차지함 |
| 텍스트를 한 글자씩 움직이기 | [텍스트 모션](/experimental/fluidui/motion/text-and-effects/#text) | 움직이지 않음 |
| 파티클, 글래스, 와이프, 필터 | [효과](/experimental/fluidui/motion/text-and-effects/) | 움직이지 않음 |
| Go를 작성하지 않고 원하는 모션 사용하기 | [뷰의 모션](/experimental/fluidui/motion/views/) | |

마지막 열의 차이는 중요합니다. 대부분의 모션은 요소의 위치가 아니라 그려지는 모습을 변경합니다. 진입 애니메이션이 적용되는 위젯은 이미 레이아웃상의 제자리에 있으며 그 위치에서 클릭을 받습니다. 모핑은 레이아웃 자체를 변경하며 주변 위젯도 그에 따라 움직입니다.

## 창의 UI

선언적 모션에는 요소만 있으면 됩니다. ID로 위젯에 작용하는 작업은 창의 `fluidui.UI`를 거치며, 창이 열릴 때 `window.WithView`에서 이를 제공합니다.

<!-- compile: setup -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// screen is the window's UI. Use it from OnClick, which runs on the UI thread.
var screen *fluidui.UI

// tile is a coloured box, which the examples in this guide animate.
func tile(id, label string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(180), Height: fluidui.Px(96), Padding: fluidui.AllEdges(14), NoShrink: true},
		fluidui.Text(label).ID(id+"-label").Weight(600),
	).ID(id).WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}})
}

func content() fluidui.Element {
	return fluidui.FlexColumn(tile("first", "Hello").WithAnimationPreset("fadeInUp")).Padding(24)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 640, Height: 400,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`Do`의 작업은 UI 스레드 밖에서 실행되므로 `screen.Post(func() { ... })`를 통해 이러한 호출에 접근합니다. `fluidui.Property` 설정은 어디서든 안전하므로 작업에서 무언가를 시작할 때는 일반적으로 `BindVisible`와 `BindMorphState`를 사용하는 편이 더 간단합니다.

## 동작 줄이기

시스템 설정에서 **동작 줄이기**를 켠 사용자가 각 애플리케이션에 다시 요청할 필요는 없어야 합니다. 창은 열릴 때 이 설정을 읽어 `UI.ReducedMotion`에 반영하고, 설정이 바뀌면 변경 사항을 따릅니다. 자체 설정에서도 이 옵션을 제공하려면 해당 필드를 직접 설정하세요. 이후 시스템 설정이 변경되면 직접 설정한 값이 대체됩니다.

동작 줄이기가 켜지면 아무것도 움직이지 않지만, 모든 요소는 원래 도달할 최종 상태에 그대로 도달합니다.

| 기능 | 동작 줄이기가 켜진 경우 |
| --- | --- |
| 프리셋과 `MotionSpec` 진입 | 즉시 최종 상태가 됨. 반복 애니메이션은 정지 상태를 유지함 |
| `RemoveAnimated` | 즉시 제거함 |
| 퇴장이 있는 `BindVisible` | 즉시 숨김 |
| 컴포넌트 전환 | 즉시 표시하거나 숨김 |
| `MorphComponent`, 모핑 상태, 공유 요소, 구조적 모핑 | 즉시 대상 상태가 됨 |
| 장면 전환 | 즉시 새 페이지가 됨 |
| 텍스트 모션 | 일반 텍스트 |
| 컨트롤 전환, 탭 표시기, 팝업 | 즉시 |
| `OnFrame` | 호출이 중단되므로 시계가 멈추고 창이 절전 상태로 전환됨 |
| `MotionSpec.Drag`를 사용한 드래그 | 사용자가 직접 움직이므로 계속 작동함 |

시계를 읽는 그리기 함수는 동작 줄이기 여부를 직접 확인해야 합니다. `OnFrame`는 이를 자동으로 처리합니다. `Widget.OnStep`를 사용한다면 `UI.ReducedMotion`를 확인하세요. 사용자 지정 요소에서는 `CustomElementContext.ReducedMotion`를 사용해 확인할 수 있습니다.

## 작업 확인하기

`wails3 shot`는 동작 줄이기가 켜진 상태로 그리므로 움직이는 과정이 아니라 모션이 끝나는 지점을 보여 줍니다. 모션을 확인하려면 주소를 지정해 애플리케이션을 실행하고 녹화하세요.

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

`start_video`와 `stop_video` 도구는 프레임이 그려지는 대로 녹화하고, `input`는 버튼을 누릅니다. 먼저 `show_input`를 켜면 녹화에 수행된 작업이 표시됩니다. `move` 이벤트에 따라 움직이는 포인터(`duration_ms`를 사용하면 부드럽게 이동함), 포인터 아래에 나타나는 앱 자체의 마우스 오버 및 눌림 상태, 클릭할 때마다 표시되는 링, 입력한 키가 모두 표시됩니다. 이 가이드의 이미지는 실제 GPU에서 `v3/internal/fluidui/scripts/motion-gifs.py`를 사용해 이러한 방식으로 만들었습니다.

## 다음 단계

- [프리셋, 진입, 퇴장](/experimental/fluidui/motion/enter-and-exit/)
- [전환과 셰이더](/experimental/fluidui/motion/transitions/)
- [상태 간 모핑](/experimental/fluidui/motion/morphing/)
- [화면 간 이동](/experimental/fluidui/motion/scenes/)
- [텍스트 모션, 파티클, 글래스](/experimental/fluidui/motion/text-and-effects/)
- [뷰의 모션](/experimental/fluidui/motion/views/)
