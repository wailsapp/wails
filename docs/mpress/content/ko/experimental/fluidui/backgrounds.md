---
title: "배경"
description: "Go와 JSON 뷰에서 모든 컨테이너에 색상, 그라데이션 또는 이미지를 적용하고, 라이트 모드와 다크 모드를 따르는 테마 색상 사용하기"
slug: "experimental/fluidui/backgrounds"
sourcePath: "experimental/fluidui/backgrounds.md"
---

모든 요소 뒤에는 한 줄로 색상, 그라데이션 또는 이미지를 배치할 수 있습니다.

<!-- compile: note -->
```go
func note() fluidui.Element {
	return fluidui.Card(fluidui.Text("Notes")).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12)
}
```

@image{light="/assets/fluidui/bg-note-light.webp" dark="/assets/fluidui/bg-note-dark.webp" alt="뒤에 차분한 색상이 적용된 카드" expand}

@note{type="caution" title="실험적 기능"}
FluidUI는 명시적으로 활성화해야 하는 실험적 기능입니다. 이 페이지의 내용을 따라 하기 전에 [활성화하세요](/experimental/fluidui/#turn-it-on).
@end

`Background`은 레이아웃이 아니라 그리기 속성이므로 요소의 크기를 변경하지 않습니다. `Fill`은 레이아웃 수정자이며 이 기능과는 아무 관련이 없습니다.

`Card`, `Dialog`, `Sheet`, `Popover` 또는 `HoverCard`에서 `Background`은 채우기만 교체합니다. 스킨의 테두리, 그림자, 모서리는 유지되며 스킨이나 테마 변경을 따릅니다.

## 전체 프로그램

다음은 두 가지 배경, 카드의 테마 색상, 배너의 그라데이션을 사용하는 전체 애플리케이션입니다.

<!-- compile: background -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Card(fluidui.Text("A note").Weight(600)).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12),
			fluidui.FlexColumn().Height(fluidui.Px(120)).Fluid().Radius(16).
				Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))).Shadow(fluidui.Elevation(2)...),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "background",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "background", Width: 420, Height: 320,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/bg-background-light.webp" dark="/assets/fluidui/bg-background-dark.webp" alt="실행 중인 전체 프로그램: 차분한 테마 색상의 카드와 그림자가 있으며 기본 색상에서 보라색으로 이어지는 그라데이션 배너" expand}

### 채우기 함수

`fluidui.Solid`은 단색을, `fluidui.LinearFill`은 CSS 각도의 그라데이션을, `fluidui.RadialFill`은 중심에서 퍼지는 그라데이션을 만듭니다. `fluidui.BitmapFill`은 이미지로 상자를 덮고 `fluidui.TileFill`은 이미지를 반복하며, 둘 다 `Over`을 사용해 색상 위에 배치할 수 있습니다. `Background`, `Radius`, `Border`, `Shadow`은 어떤 순서로든 사용할 수 있으며 어느 것도 레이아웃을 변경하지 않습니다. `fluidui.ColorPrimary`과 다른 테마 색상은 라이트 모드와 다크 모드를 따르며, 그라데이션 중단점으로 사용해도 마찬가지입니다. `Card` 또는 `Dialog`의 `Background`은 해당 채우기를 교체합니다. 테두리, 그림자, 모서리까지 설정하지 않는 한 스킨의 해당 속성은 유지됩니다. `ClipContent`을 호출하지 않으면 자식은 둥근 모서리에 맞춰 잘리지 않습니다.

### 모든 예제 실행하기

이 페이지의 모든 내용을 하나의 창에서 보려면 `v3`에서 다음을 실행하세요.

```sh
go run ./internal/fluidui/examples/backgrounds
```

## 색상

`fluidui.Solid`은 모든 `color.Color` 또는 테마를 따르는 테마 색상을 받습니다.

<!-- compile: solid -->
```go
func solid() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.RGB(0x1e3a8a))),
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.ColorPrimary)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-solid-light.webp" dark="/assets/fluidui/bg-solid-dark.webp" alt="하나는 자체 색상이고 다른 하나는 테마의 기본 색상인 두 상자" expand}

테마 색상은 그릴 때마다 조회되므로 라이트 모드와 다크 모드를 처리하기 위한 코드를 직접 작성할 필요가 없습니다. `ColorBackground`, `ColorForeground`, `ColorCard`, `ColorPopover`, `ColorPrimary`, `ColorSecondary`, `ColorMuted`, `ColorMutedForeground`, `ColorAccent`, `ColorDestructive`, `ColorBorder`, `ColorSidebar`마다 하나씩 제공됩니다. `theme.Primary`처럼 Go에서 테마로부터 가져온 값은 일반 색상이므로 그대로 유지됩니다.

## 그라데이션

`fluidui.LinearFill`은 CSS 도 단위의 각도를 받습니다. 0은 위쪽으로, 90는 오른쪽으로, 180은 아래쪽으로 진행합니다. `fluidui.RadialFill`은 중심에서 시작하는 CSS 기본 타원입니다. 둘 다 균일한 간격으로 배치되는 2~8개의 색상을 받으며, 테마 색상도 중단점으로 사용할 수 있습니다.

<!-- compile: gradients -->
```go
func gradients() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))),
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.RadialFill(fluidui.RGB(0xfde68a), fluidui.RGB(0xf97316))),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-gradients-light.webp" dark="/assets/fluidui/bg-gradients-dark.webp" alt="기본 색상에서 보라색으로 이어지는 선형 그라데이션과 호박색에서 퍼지는 방사형 그라데이션" expand}

### 그라데이션 중단점

`fluidui.Stop`은 0부터 1까지의 위치에 색상을 배치하며, 그 주변 색상은 CSS 방식에 따라 간격이 정해집니다. 같은 위치에 중단점 두 개를 두면 경계가 선명해집니다.

<!-- compile: stops -->
```go
func stops() fluidui.Element {
	return fluidui.FlexColumn().Size(240, 40).Background(fluidui.LinearFill(90,
		fluidui.RGB(0x0ea5e9), fluidui.Stop(.4, fluidui.RGB(0x0ea5e9)), fluidui.Stop(.4, fluidui.ColorAccent), fluidui.ColorAccent))
}
```

@image{light="/assets/fluidui/bg-stops-light.webp" dark="/assets/fluidui/bg-stops-dark.webp" alt="그라데이션 중단점으로 그린 진행률 표시줄" expand}

그 밖의 경우에는 `fluidui.Paint{Gradient: &fluidui.Gradient{...}}`을 직접 설정하세요. `fluidui.Gradient`은 상자 안의 어느 위치에서든 시작하고 끝날 수 있으며, `CircleGradient` 유형은 어떤 형태의 상자에서도 완전한 원입니다.

## 이미지

`fluidui.BitmapFill`은 사진에 적합하도록 이미지의 형태를 유지하면서 잘라 중앙에 배치해 상자를 덮습니다. `fluidui.TileFill`은 패턴에 적합하도록 이미지를 원래 크기로 반복합니다. 비트맵은 한 번만 로드해 공유하세요.

<!-- compile: setup -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

var photo, paper *fluidui.Bitmap

func main() {
	var err error
	if photo, err = fluidui.LoadBitmap("photo.jpg"); err != nil {
		log.Fatal(err)
	}
	if paper, err = fluidui.LoadBitmap("paper.png"); err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Backgrounds",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Backgrounds", Width: 720, Height: 480,
		Content: window.Content(images),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

<!-- compile: images -->
```go
func images() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-images-light.webp" dark="/assets/fluidui/bg-images-dark.webp" alt="둥근 모서리의 상자를 덮는 사진과 다른 상자 전체에 타일식으로 배치된 종이 패턴" expand}

### 맞춤, 반복 및 위치

`Fit`은 이미지와 동일한 `fluidui.ImageFit`을 받고, `Repeat`는 `fluidui.Repeat`, `fluidui.RepeatX`, `fluidui.RepeatY` 또는 `fluidui.NoRepeat`을 받습니다. `Position`은 CSS 백분율처럼 이미지를 배치하며, 왼쪽 위의 0,0부터 오른쪽 아래의 1,1까지 지정할 수 있습니다. 각 함수는 새로운 페인트를 반환하므로 하나의 비트맵을 여러 방식으로 사용할 수 있습니다.

<!-- compile: placed -->
```go
func placed() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.BitmapFill(photo).Position(.5, 0))
}
```

@image{light="/assets/fluidui/bg-placed-light.webp" dark="/assets/fluidui/bg-placed-dark.webp" alt="사진의 위쪽 부분을 보여 주는 배너" expand}

<!-- compile: band -->
```go
func band() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.TileFill(paper).Repeat(fluidui.RepeatX))
}
```

@image{light="/assets/fluidui/bg-band-light.webp" dark="/assets/fluidui/bg-band-dark.webp" alt="띠 영역에만 반복된 종이 패턴" expand}

### 애플리케이션에 내장된 이미지

`fluidui.LoadBitmap`은 애플리케이션 실행 시 파일을 읽으므로 해당 파일을 애플리케이션과 함께 배포해야 합니다. 대신 사진을 애플리케이션에 내장하려면 Go의 `embed` 패키지로 포함하고 모든 리더를 받을 수 있는 `fluidui.DecodeBitmap`로 디코딩하세요. 그러면 사진이 바이너리에 포함되어 바이너리를 어디로 옮겨도 함께 이동합니다.

<!-- compile: embedded -->
```go
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// pictures is the images folder beside this file, built into the application.
//
//go:embed images
var pictures embed.FS

// picture decodes one of them. PNG, JPEG and GIF need nothing more.
func picture(name string) *fluidui.Bitmap {
	file, err := pictures.Open("images/" + name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	bitmap, err := fluidui.DecodeBitmap(file)
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	return bitmap
}

func main() {
	photo, paper := picture("photo.jpg"), picture("paper.png")
	content := func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
		).Gap(8).Padding(24)
	}
	app := application.New(application.Options{
		Name: "Embedded",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Embedded", Width: 560, Height: 240,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

여기에서처럼 각 사진을 한 번만 디코딩하고 비트맵을 공유하세요. 해당 비트맵을 지정하는 `Background`에는 추가 비용이 들지 않습니다. 뷰의 사진은 자동으로 내장됩니다. [뷰에서 사용하기](#--3)를 참조하세요.

### 이미지를 그리는 방식

`fluidui.ImageNone`에서는 이미지 픽셀 하나가 논리 픽셀 하나에 해당하며, `TileFill`도 이 방식을 사용합니다. 작은 상자에 큰 이미지를 넣으면 상자에 필요한 축소본만 한 번 업로드하므로 이미지가 안정적으로 유지되고 비용도 상자 크기에 비례합니다. 비트맵은 상자에 표시되는 크기로 그려집니다. 축소본은 처음 필요할 때 생성되어 보관됩니다.

## 레이어

CSS와 마찬가지로 페인트에는 색상, 그 위의 그라데이션, 그 둘 위의 이미지를 담을 수 있습니다. `Over`은 하나를 다른 것 위에 배치하므로 투명한 이미지나 중단점을 통해 아래의 내용이 보입니다.

<!-- compile: layers -->
```go
func layers() fluidui.Element {
	scrim := fluidui.LinearFill(180, color.NRGBA{}, color.NRGBA{A: 180})
	return fluidui.FlexColumn(fluidui.Text("Welcome")).Size(320, 120).Padding(16).
		Background(fluidui.BitmapFill(paper).Over(scrim.Over(fluidui.Solid(fluidui.ColorCard)))).Radius(16)
}
```

@image{light="/assets/fluidui/bg-layers-light.webp" dark="/assets/fluidui/bg-layers-dark.webp" alt="레이어로 색상 위에 배치된 이미지" expand}

## 테두리, 그림자 및 반경

`Border`과 `Shadow`은 `Background` 및 `Radius`과 어떤 순서로든 함께 사용할 수 있습니다. 테두리는 페인트를 받으므로 그라데이션을 사용할 수 있지만 이미지는 사용할 수 없습니다. 이미지를 사용하면 `AddTree`에서 이를 설명하는 오류가 반환됩니다. `fluidui.Elevation`는 레벨로부터 그림자를 만듭니다. 패널을 그리는 위젯에서는 각 설정이 패널의 해당 부분을 교체하고 나머지는 스킨에 맡깁니다.

<!-- compile: framed -->
```go
func framed() fluidui.Element {
	return fluidui.FlexColumn().Size(200, 120).
		Radius(14).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		Shadow(fluidui.Elevation(2)...)
}
```

@image{light="/assets/fluidui/bg-framed-light.webp" dark="/assets/fluidui/bg-framed-dark.webp" alt="자체 테두리, 그림자, 둥근 모서리가 있는 카드" expand}

`WithSurface`은 전체 `fluidui.SurfaceStyle`을 한 번에 설정하며, 스킨의 패널을 포함해 기존 항목을 교체합니다.

## 자식을 모서리에 맞춰 자르기

명시적으로 요청하지 않으면 아무것도 잘리지 않습니다. `ClipContent`은 요소의 자식을 둥근 상자 안에 유지하므로 사진이나 가장자리까지 채우는 자식이 모서리에서 잘립니다.

<!-- compile: clipped -->
```go
func clipped() fluidui.Element {
	return fluidui.Card(
		fluidui.Image(photo).Fit(fluidui.ImageCover).Fluid().Height(fluidui.Px(120)),
		fluidui.Text("A long way down"),
	).Padding(0).ClipContent()
}
```

@image{light="/assets/fluidui/bg-clipped-light.webp" dark="/assets/fluidui/bg-clipped-dark.webp" alt="설명문 위에서 카드의 둥근 모서리에 맞춰 잘린 사진" expand}

모서리는 요소의 `Radius` 또는 스킨이 그리는 패널의 모서리를 따릅니다. 자식은 테두리 안쪽에서 잘리므로 테두리는 온전히 유지되며, 요소 자체의 그림자는 클리핑 영역 밖에 있습니다. 잘려 나간 부분을 클릭해도 해당 자식에 이벤트가 전달되지 않습니다. 레이아웃은 변경되지 않으며, 오버레이를 여는 자식은 여전히 모든 항목 위에 오버레이를 엽니다.

## 뷰에서 사용하기

JSON 뷰의 `background`은 색상, `linear-gradient(...)`, `radial-gradient(...)`, `url(file)`에 대해 CSS의 해당 속성과 동일한 값을 받습니다.

<!-- view: gradient -->
```json
{ "id": "banner", "type": "column", "style": {
  "height": "120px", "border-radius": "12px",
  "background": "linear-gradient(135deg, var(--w-accent), #7c3aed)"
} }
```

### 뷰의 사진

`url(file)`은 뷰 폴더에 있는 파일을 지정합니다. 그림은 프로젝트의 `views/assets` 폴더에 보관하고 `url(assets/photo.jpg)` 형식으로 지정하세요. 이 폴더는 뷰와 함께 임베드되므로 빌드된 애플리케이션에도 그림이 포함됩니다. 뷰와 같은 위치에 바로 있는 PNG, JPEG, GIF 파일도 번들에 포함됩니다. 그 밖의 위치에 있는 그림은 뷰에서 작업하는 동안 표시될 수 있지만 바이너리에는 포함되지 않습니다.

### 크기, 반복 및 위치

이미지는 CSS에서와 마찬가지로 왼쪽 위부터 원래 크기로 배치되고 반복되므로 사진에는 `background-size`이 적합합니다.

<!-- view: photo -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px",
  "background": "url(assets/photo.jpg)",
  "background-size": "cover",
  "background-repeat": "no-repeat",
  "background-position": "center"
} }
```

| 속성 | 값 |
| --- | --- |
| `background` | 색상, 그라데이션, `url(file)` 또는 이들을 조합한 레이어 |
| `background-color` | `background`이 차지하는 영역 아래의 색상 |
| `background-size` | `auto`, `cover`, `contain` 또는 `100% 100%` |
| `background-repeat` | `repeat`, `no-repeat`, `repeat-x` 또는 `repeat-y` |
| `background-position` | `center`, `top left` 또는 `50% 25%` 같은 키워드나 백분율 |
| `overflow` | `hidden` 또는 `clip`은 `ClipContent`처럼 자식 요소를 둥근 상자 안에 유지합니다. 기본값은 `visible`입니다 |

### 레이어와 그라데이션

레이어는 CSS와 같은 방식으로 해석하며, 마지막 레이어에는 색상을 지정합니다. 이미지는 그라데이션 위에 배치됩니다:

<!-- view: layers -->
```json
{ "id": "layered", "type": "column", "style": {
  "height": "120px",
  "background": "url(assets/leaf.png), var(--w-surface) linear-gradient(90deg, #7c3aed88, #7c3aed00)"
} }
```

그라데이션 각도에는 `deg`, `grad`, `rad`, `turn` 또는 `to right`, `to top left` 등을 사용합니다. 정지점 위치는 0%에서 100%까지의 백분율입니다. 방사형 그라데이션에는 `circle` 또는 `ellipse`을 사용하며, 위치와 함께 `at`을 사용할 수도 있습니다. `conic-gradient`, `repeating-linear-gradient`, 픽셀 단위 정지점 및 `closest-side` 같은 크기는 그리지 않으며, 이를 사용하는 뷰는 그 사실을 알립니다.

### 테마 토큰

테마 토큰은 색상을 사용할 수 있는 모든 곳에서 작동하며 테마 변경을 따릅니다. 그라데이션 정지점에서도 마찬가지이며, 파일뿐 아니라 목록의 행이나 바인딩에서도 사용할 수 있습니다:

| 토큰 | 색상 |
| --- | --- |
| `--w-bg` | 페이지 배경 |
| `--w-surface` | 카드 또는 패널의 배경 |
| `--w-surface-2` | 덜 두드러지는 패널의 배경, 즉 음소거된 배경 |
| `--w-text` | 텍스트 |
| `--w-muted`, `--w-muted-foreground` | 텍스트의 `muted` 속성으로 그리는 것과 같은 덜 두드러지는 텍스트 |
| `--w-accent` | 브랜드 색상 |
| `--w-border` | 테두리와 구분선 |
| `--w-danger` | 오류 및 실행 취소할 수 없는 작업 |

`--w-muted`은 텍스트 색상이므로 이를 배경으로 사용하면 그 위의 텍스트와 구분되지 않습니다. 따라서 `wails3 edit check`의 제안처럼 `--w-surface-2`을 사용하세요.

### 카드와 그림 파일

뷰의 `card`, `dialog` 또는 `sheet`에도 같은 규칙이 적용됩니다. `background`이 채우기를 대체하며, `border`, `box-shadow` 또는 `border-radius`에서 달리 지정하지 않는 한 테두리, 그림자 및 모서리는 스킨의 설정을 따릅니다. 넘치는 콘텐츠를 스크롤하려면 `scroll` 컴포넌트를 사용하세요. `overflow`은 클리핑만 수행합니다.

`url`은 이미지 컴포넌트의 `src`과 같은 방식으로 파일을 찾습니다. 파일은 뷰 옆이나 `assets/`에 둡니다. 같은 방식으로 애플리케이션에 번들되며, 실행 중인 `wails3 dev`에는 파일을 저장하면 변경 사항이 즉시 표시됩니다. 찾을 수 없는 파일은 `background`에 동일한 문구로 보고됩니다. 누락된 이미지 아래에 있는 콘텐츠는 계속 그려집니다.

## 배경이 하지 않는 작업

- **자식 요소는 클리핑되지 않습니다.** 요소에 `ClipContent`이 없으면 둥근 모서리까지 닿는 자식 요소가 그 위에 그려집니다.
- **컨트롤에는 색상을 사용합니다.** 버튼, 입력 필드 등은 자체적으로 채우므로, 뷰는 컨트롤에 그라데이션이나 이미지가 지정되면 이를 보고하고 컨트롤 주위에 컨테이너를 사용하도록 요청합니다. Go에서 컨트롤에 지정한 `Background`은 컨트롤이 그리는 채우기 아래에 놓입니다.
- **한 번의 그리기에는 이미지 하나만 사용합니다.** 두 이미지 사이의 모프는 첫 번째 이미지를 페이드아웃하고, 중간 지점에서 이미지 아래의 색상과 그라데이션을 표시한 다음, 다음 이미지를 페이드인합니다. 저장된 모프 스냅샷은 이미지의 픽셀이 아니라 맞춤 방식과 위치를 유지합니다.
- **FluidUI 창은 이 모든 것을 그립니다.** FluidUI의 CPU 렌더러에서는 그라데이션을 완전히 그리지만, 이미지는 타일링 없이 한 번만 그립니다.

다음: [모션](/experimental/fluidui/motion/).
