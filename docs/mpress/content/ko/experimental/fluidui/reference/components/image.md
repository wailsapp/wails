---
title: "이미지"
description: "이미지는 메모리에 있는 비트맵 또는 SVG를 표시하거나, 경로 또는 data:image URL에서 백그라운드로 불러와 표시합니다. 기본적으로 작업 디렉터리 아래의 파일만 불러올 수 있으며 아무것도 다운로드하지 않습니다. UI.SetImageLoader를 사용하면 이 동작을 변경할 수 있습니다. SVG는 크기에 관계없이 벡터로 그려지고, 표시되면 CSS 애니메이션을 재생하며 반복하도록 설정된 애니메이션은 반복 재생합니다. Fit은 이미지가 상자를 채우는 방식을 선택하고, Radius는 모서리를 둥글게 만듭니다."
slug: "experimental/fluidui/reference/components/image"
sourcePath: "experimental/fluidui/reference/components/image.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-dark.webp?theme=dark" alt="파란색, 보라색, 청록색 그라데이션 그림을 둥근 모서리로 두 번 그린 모습. 한 번은 가로로 긴 16:9 직사각형으로, 한 번은 정사각형으로 그렸으며 둘 다 영역을 채우도록 잘렸습니다. 그 옆에는 흰색 체크 표시가 들어간 보라색 원의 SVG가 있습니다." width="722" height="244">
<img src="/assets/fluidui/reference/image-light.webp?theme=light" alt="파란색, 보라색, 청록색 그라데이션 그림을 둥근 모서리로 두 번 그린 모습. 한 번은 가로로 긴 16:9 직사각형으로, 한 번은 정사각형으로 그렸으며 둘 다 영역을 채우도록 잘렸습니다. 그 옆에는 흰색 체크 표시가 들어간 보라색 원의 SVG가 있습니다." width="722" height="244">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 곳이라면 어디든 배치할 수 있습니다.

```go
func imageExample() fluidui.Element {
	// Any image.Image becomes a Bitmap. fluidui.LoadBitmap reads one from a file, and
	// ImageProps.Source loads one in the background by path or data:image URL.
	canvas := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := range 180 {
		for x := range 320 {
			canvas.Set(x, y, color.NRGBA{R: uint8(40 + x/3), G: uint8(90 + y/2), B: 200, A: 255})
		}
	}
	photo, _ := fluidui.NewBitmap(canvas)
	// An SVG draws as a vector, so it stays sharp at any size.
	tick, _ := fluidui.DecodeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48">
		<circle cx="24" cy="24" r="22" fill="#6d4aff"/>
		<path d="M14 25l7 7 13-15" fill="none" stroke="#fff" stroke-width="4"/>
	</svg>`))
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(240)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(135)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: tick, Fit: fluidui.ImageContain}).
			WithWidth(fluidui.Px(72)).WithHeight(fluidui.Px(72)))
}
```

## API

### NewImage

```go
func NewImage(props ImageProps) Element
```

NewImage는 비트맵 또는 SVG 그림을 표시합니다. SVG는 벡터로 그려지고 CSS 애니메이션을 재생합니다. Image를 지정하거나 Source를 지정하여 백그라운드로 불러오고, flex 스타일로 크기를 설정하세요. Fit은 그림이 해당 상자를 채우는 방식을 선택합니다.

### ImageProps

```go
type ImageProps struct {
	Image *Bitmap
	// Source names a picture to load, off the UI thread, as Widget.ImageSource does.
	// Image shows until it has loaded, and a placeholder if there is none.
	Source string
	Fit    ImageFit
	Radius float64
}
```

ImageProps는 이미지가 표시할 내용을 정의합니다. SVG(DecodeSVG 또는 .svg로 끝나는 Source나 data:image/svg+xml URL 참조)는 크기에 관계없이 벡터로 그려지며, 처음 표시된 시점부터 각 애니메이션에 지정된 횟수만큼 CSS 애니메이션을 재생합니다. 모션 감소가 설정된 경우에는 애니메이션이 끝난 상태를 표시합니다. SVG의 currentColor에는 테마의 전경색이 사용됩니다.

### ImageFit

```go
type ImageFit string
```

ImageFit은 object-position을 가운데로 설정한 CSS object-fit을 따릅니다.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### NewBitmap

```go
func NewBitmap(source image.Image) (*Bitmap, error)
```

### LoadBitmap

```go
func LoadBitmap(path string) (*Bitmap, error)
```

### DecodeBitmap

```go
func DecodeBitmap(reader io.Reader) (*Bitmap, error)
```

DecodeBitmap은 PNG, JPEG, GIF(첫 번째 프레임), SVG(DecodeSVG 참조)를 지원하며, 애플리케이션이 image.RegisterFormat으로 등록한 형식도 지원합니다.

### DecodeSVG

```go
func DecodeSVG(data []byte) (*Bitmap, error)
```

DecodeSVG는 SVG를 크기에 관계없이 벡터로 그려지는 비트맵으로 읽어 들이며, 이미지가 이 비트맵을 표시할 때 CSS 애니메이션을 재생합니다. Size는 SVG의 너비와 높이이며, 해당 값이 없으면 viewBox의 너비와 높이입니다. Pixels는 그 크기로 완성된 그림입니다.

### Bitmap

```go
type Bitmap struct {
	// contains filtered or unexported fields
}
```

Bitmap은 디코딩된 픽셀의 불변 복사본입니다. 위젯과 렌더러 간에 공유하세요. 네이티브 리소스를 소유하지 않으므로 Close를 호출할 필요가 없습니다.

#### 메서드

```go
func (b *Bitmap) Pixels() *image.RGBA
```

Pixels는 그리기 백엔드에서 사용할 비트맵의 디코딩된 이미지입니다. 공유되므로 변경해서는 안 됩니다.

```go
func (b *Bitmap) Size() (width, height int)
```


터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImage`을 실행하세요.
