---
title: "테마와 스킨"
description: "스킨, 직접 만든 테마, 라이트 및 다크 모드, 모션으로 애플리케이션의 모양을 변경합니다."
slug: "experimental/fluidui/themes"
sourcePath: "experimental/fluidui/themes.md"
---

위젯 집합은 하나뿐입니다. 스킨은 위젯의 기능은 절대 바꾸지 않고 모양과 움직임만 바꾸며, 각 스킨에는 라이트 테마와 다크 테마가 있습니다. 창은 열려 있는 동안 시스템 모양이 바뀌는 경우를 포함하여 시스템 모양을 따르며, macOS에서는 제목 표시줄도 이에 맞춰집니다. Linux에서는 모양을 알려 주는 데스크톱 포털이 필요하며, 데스크톱 환경에서 이를 제공합니다. 뷰의 `theme`에서 `"mode": "light"` 또는 `"dark"`을 사용해 한 모양으로 고정할 수 있습니다. 새 뷰에서는 `"system"`을 사용합니다.

## 기본 제공 스킨

기본값인 `borealis`과 `australis`, 두 가지 모양이 기본 제공됩니다. `window.Content`에 옵션을 추가하고 `github.com/wailsapp/wails/v3/pkg/fluidui/skins`을 가져와 다른 모양을 사용해 보세요.

```go
Content: window.Content(notes, window.Skin(skins.Australis)),
```

## 나만의 테마 만들기

나만의 테마를 만들려면 변경할 내용을 기술하고 `window.Theme`을 사용하세요. 메모 앱의 `main`을 다음 내용으로 바꾸세요.

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" },
		"metrics": { "buttonHeight": 40 }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/themed-light.webp" dark="/assets/fluidui/themed-dark.webp" alt="자체 테마를 적용한 메모 앱: 보라색 버튼, 더 둥근 모서리, 더 높은 컨트롤" expand}

### 테마 적용 방식

모양은 창이 아니라 콘텐츠에 속하므로 `window.Content`의 옵션이며, 두 창에 서로 다른 모양을 적용할 수 있습니다. 테마는 위젯을 교체하지 않고 같은 위젯을 변경하므로 모든 컨트롤에 적용됩니다. 토큰의 철자가 틀리면 사용할 수 있는 이름과 함께 오류가 보고됩니다. 이 형식은 [JSON 뷰](/experimental/constructor/components-themes/#make-your-own-theme)의 테마 파일과 동일하므로 임베드하는 파일에 둘 수도 있습니다.

## 텍스트 굵기

텍스트는 모든 플랫폼에서 동일하게 그려집니다. macOS에서는 브라우저가 VS Code와 많은 웹 앱에서 사용하는 설정인 `-webkit-font-smoothing: antialiased`을 적용해 텍스트를 그리는 방식과 같습니다. 네이티브 Mac 앱, Safari, Chrome의 기본값인 macOS 자체 글꼴 스무딩처럼 획을 더 굵게 하려면 `window.FontSmoothing`을 추가하세요.

```go
Content: window.Content(notes, window.FontSmoothing(fluidui.FontSmoothingMacOS)),
```

macOS와 마찬가지로 어두운 배경의 가는 텍스트가 가장 굵어지며, 큰 텍스트는 작은 텍스트보다 조금 더 굵어집니다. 획 굵기만 바뀝니다. 글꼴과 크기, 각 글리프의 위치는 그대로이므로 레이아웃은 움직이지 않습니다. 번들로 제공되는 Inter 글꼴을 macOS가 그리는 방식에 맞춰 조정되어 있습니다. 창이 열릴 때 이 설정을 한 번 읽습니다.

## 움직임 추가하기

애니메이션은 모든 스킨의 모든 요소에 포함되어 있으며 별도의 설정이 필요하지 않습니다. 모든 기능을 가장 빠르게 확인하려면 읽고 복사해 활용할 수 있는 둘러보기를 이용하세요. 하나의 `main.go`으로 구성되어 있습니다. 여기서는 97 프리셋, 등장과 퇴장, 컴포넌트 전환과 셰이더, 모핑, 텍스트, 파티클, 글래스를 다룹니다:

```sh
wails3 init -n tour -t fluid-motion
```

### 전체 예제

다음은 완전한 프로그램입니다. 타일은 페이드 효과와 함께 위로 떠오르며 나타나고, 마우스 포인터를 올리면 위로 들립니다. 버튼을 누르면 퇴장 효과로 타일을 숨기거나 다른 크기로 모핑합니다:

<!-- compile: motion -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func content() fluidui.Element {
	shown, look := fluidui.NewProperty(true), fluidui.NewProperty("small")
	spec := &fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithScale(.8),
		WhileHover: animations.NewProps().WithScale(1.04),
		Transition: animations.TweenTransition(.3, animations.EaseOut),
	}
	fill := fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}
	return fluidui.FlexColumn(
		fluidui.Card(fluidui.Text("Hello").Weight(600)).ID("tile").
			WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fill}).Width(fluidui.Px(200)).
			WithMotion(spec).BindVisible(shown).
			WithMorphStates(fluidui.MorphStates{
				Initial: "small",
				States: map[string]func(*fluidui.ComponentMorph){
					"small": nil,
					"large": func(m *fluidui.ComponentMorph) {
						m.Part("tile").Flex.Width = fluidui.Px(360)
						m.Part("tile").Surface.Radius = 40
					},
				},
			}).BindMorphState(look),
		fluidui.Button("Show or hide").OnClick(func() { shown.Set(!shown.Get()) }),
		fluidui.Button("Morph").Variant(fluidui.Outline).OnClick(func() {
			look.Set(map[string]string{"small": "large", "large": "small"}[look.Get()])
		}),
	).Padding(24).Gap(12)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 480, Height: 340,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/motion-light.webp" dark="/assets/fluidui/motion-dark.webp" alt="모션 예제: 표시 또는 숨기기와 모핑 기능이 있는 타일" expand}

### 모션이 변경하는 것

모션은 그려지는 모습만 변경하므로 퇴장이 끝날 때까지 레이아웃과 클릭 영역은 그대로 유지됩니다. 모핑은 컴포넌트 자체를 변경하며, 이동 중에도 컨트롤은 계속 작동합니다. 창은 시스템의 **모션 줄이기** 설정을 따르며, 이 설정이 켜져 있으면 모든 요소가 즉시 최종 상태로 전환됩니다.

`wails3 shot`에서는 모션이 끝나는 위치를 보여 줍니다. JSON 뷰에서는 [`motion` 키](/experimental/constructor/more/#make-it-move-in-a-view)에 같은 모션을 지정합니다. 전체 내용은 [모션 가이드](/experimental/fluidui/motion/)에 있으며, 각 프로젝트의 `AGENTS.md`은 에이전트에게 사용 방법을 알려 줍니다.

다음: [배경](/experimental/fluidui/backgrounds/).
