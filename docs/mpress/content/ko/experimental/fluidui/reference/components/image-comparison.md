---
title: "이미지 비교"
description: "이미지 비교는 크기가 같은 두 이미지를 겹쳐 놓고 사용자가 구분선을 드래그하여 한쪽 이미지를 표시하도록 합니다. 전후 사진을 비교하는 데 적합하며, 화살표 키로도 구분선을 조작할 수 있습니다."
slug: "experimental/fluidui/reference/components/image-comparison"
sourcePath: "experimental/fluidui/reference/components/image-comparison.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-comparison-dark.webp?theme=dark" alt="세로 구분선 왼쪽에는 차가운 색조로, 오른쪽에는 따뜻한 색조로 두 번 그린 풍경. 모서리에는 Original 및 Graded 레이블이 있고 구분선에는 둥근 핸들이 있음" width="828" height="364">
<img src="/assets/fluidui/reference/image-comparison-light.webp?theme=light" alt="세로 구분선 왼쪽에는 차가운 색조로, 오른쪽에는 따뜻한 색조로 두 번 그린 풍경. 모서리에는 Original 및 Graded 레이블이 있고 구분선에는 둥근 핸들이 있음" width="828" height="364">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 허용하는 창 트리의 어느 위치에나 배치할 수 있습니다.

```go
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// sampleScene draws a sky, a sun and a hill, in cool or warm colours.
func sampleScene(warm bool) *fluidui.Bitmap {
	sky, sun, hill := color.NRGBA{R: 0x7f, G: 0x9c, B: 0xb8, A: 255}, color.NRGBA{R: 0xf6, G: 0xd8, B: 0xa8, A: 255}, color.NRGBA{R: 0x32, G: 0x4b, B: 0x64, A: 255}
	if warm {
		sky, sun, hill = color.NRGBA{R: 0xe1, G: 0x9a, B: 0x68, A: 255}, color.NRGBA{R: 0xff, G: 0xe4, B: 0xaa, A: 255}, color.NRGBA{R: 0x7c, G: 0x45, B: 0x40, A: 255}
	}
	img := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	draw.Draw(img, img.Bounds(), image.NewUniform(sky), image.Point{}, draw.Src)
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			dx, dy := x-238, y-48
			switch {
			case dx*dx+dy*dy < 23*23:
				img.SetNRGBA(x, y, sun)
			case y > 120+abs(x-96)/3:
				img.SetNRGBA(x, y, hill)
			}
		}
	}
	bitmap, err := fluidui.NewBitmap(img)
	if err != nil {
		panic(fmt.Sprint("sample scene: ", err))
	}
	return bitmap
}

func imageComparisonExample() fluidui.Element {
	// In an app, load photos with fluidui.LoadBitmap; here two drawings stand in for them.
	original, graded := sampleScene(false), sampleScene(true)
	return fluidui.NewImageComparison(fluidui.ImageComparisonProps{
		Label:    "Colour grade",
		Before:   fluidui.ImageComparisonImage{Bitmap: original, Label: "Original"},
		After:    fluidui.ImageComparisonImage{Bitmap: graded, Label: "Graded"},
		Position: 45,
		Height:   220,
	})
}
```

## API

### NewImageComparison

```go
func NewImageComparison(props ImageComparisonProps) Element
```

NewImageComparison은 하나의 슬라이더 기반 구분선 뒤에 정렬된 두 비트맵 뷰를 구성합니다. 두 이미지는 동일한 대상 사각형에 맞춰 잘리므로, 컴포넌트 또는 이미지의 종횡비가 서로 달라도 정렬 상태가 유지됩니다. 한쪽 이미지가 없거나 로딩 중이거나 로딩에 실패하면 사용 가능한 이미지 전체를 표시하고 구분선을 비활성화합니다. Into를 사용하여 해당 \*ImageComparison에 접근합니다.

### ImageComparisonProps

```go
type ImageComparisonProps struct {
	Label    string
	Before   ImageComparisonImage
	After    ImageComparisonImage
	Position float64
	Step     float64
	Fit      ImageFit
	Height   float64
	OnChange func(float64)
}
```

ImageComparisonProps는 유지형 전후 이미지 비교를 구성합니다. Before와 After는 동일한 지오메트리와 선택한 ImageFit을 사용하여 그려집니다.

Position은 비교 영역에서 Before가 표시되는 비율(%)이며, \[0, 100] 범위로 제한됩니다. 영 값은 0에서 시작하며 After 이미지만 표시됩니다. 동일한 비율로 나누려면 50를 사용합니다. 포인터, 화살표 키, Home, End, 반환된 컨트롤러 또는 접근성 증가/감소 기능으로 값을 변경할 수 있습니다. Step의 기본값은 1퍼센트 포인트입니다.

Fit의 기본값은 ImageCover입니다. Height의 기본값은 논리 픽셀 220입니다. Label은 그룹의 접근성 이름이며 구분선 이름의 접두사로 사용됩니다. 구분선은 실제 슬라이더이므로 해당 접근성 노드는 0..100 범위와 "Before 40% / After 60%" 같은 형식의 값을 노출합니다.

Position이 변경될 때마다 OnChange가 UI 고루틴에서 실행됩니다.

### ImageComparisonImage

```go
type ImageComparisonImage struct {
	Bitmap  *Bitmap
	Label   string
	Loading bool
	Error   string
}
```

ImageComparisonImage는 이미지 비교의 한쪽을 나타냅니다. Bitmap은 애플리케이션이 소유하는 불변 애셋입니다. Label은 해당 쪽의 이름을 지정하며, 위치에 따라 기본값은 "이전" 또는 "이후"입니다.

Loading과 Error는 애플리케이션이 관리하는 로딩 상태를 나타냅니다. Loading은 Bitmap보다 우선하며, 비어 있지 않은 Error는 둘 모두보다 우선합니다. 한쪽이 준비되지 않은 경우 이미지를 자리표시자와 비교하지 않고, 사용 가능한 이미지를 전체 크기로 표시하며 구분선을 비활성화합니다.

### ImageFit

```go
type ImageFit string
```

ImageFit은 중앙 정렬된 object-position과 함께 CSS object-fit 동작을 따릅니다.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### ImageComparison

```go
type ImageComparison struct {
	// contains filtered or unexported fields
}
```

ImageComparison은 상태가 유지되고 포커스를 받을 수 있는 이미지 비교입니다. Element가 이를 마운트합니다. UI 고루틴에서 해당 메서드를 사용해 변경하세요.

포인터: 이미지의 아무 곳이나 누르거나 드래그하여 구분선을 이동합니다. 포인터가 컴포넌트를 벗어나도 캡처가 유지되며, 놓기, 취소, 포커스 상실 또는 제거 시 종료됩니다. 키보드: 구분선에 포커스를 맞춘 다음 Left/Down, Right/Up, Home 또는 End를 사용합니다. 보조 기술에는 네이티브 슬라이더와 동일한 범위 및 증가/감소 동작이 제공됩니다.

모든 페인트 및 입력 이벤트에서 현재 경계를 기준으로 기하 정보를 계산하므로, 캐시된 좌표 없이도 크기 조정에 맞춰 분할 지점이 이동합니다. 생성되는 슬라이더 ID는 "\<id>::divider"이며, 각 쪽의 레이블은 별도의 위젯이 아니라 직접 그려집니다.

#### 메서드

```go
func (c *ImageComparison) Position() float64
```

Position은 현재 Before 백분율을 \[0, 100] 범위로 반환합니다.

```go
func (c *ImageComparison) Root() *Widget
```

Root는 상태가 유지되는 비교 그룹을 반환합니다.

```go
func (c *ImageComparison) SetImages(before, after ImageComparisonImage)
```

SetImages는 두 소스와 각 소스의 로딩 또는 실패 상태를 모두 교체합니다. 두 소스가 준비되면 구분선이 다시 활성화됩니다. 비트맵이 nil이거나 Loading 또는 Error가 설정된 소스를 전달하면 비교는 사용할 수 없음 표시 상태로 유지됩니다.

```go
func (c *ImageComparison) SetPosition(position float64) bool
```

SetPosition은 구분선을 이동하면서 Step에 맞추고 \[0, 100] 범위로 제한합니다. 위치 변경 여부를 반환하고 UI 고루틴에서 OnChange를 호출합니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImageComparison`을 실행하세요.
