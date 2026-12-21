---
title: "픽셀 그리드"
description: "픽셀 그리드는 색상이 지정된 셀로 구성된 확대/축소 가능한 그리드로, 픽셀 아트, 스프라이트 편집기 및 작은 값 표에 사용할 수 있습니다. 모든 확대/축소 수준에서 셀이 선명하게 유지되며, 앱에서 편집을 허용하거나 거부할 수 있습니다."
slug: "experimental/fluidui/reference/components/pixel-grid"
sourcePath: "experimental/fluidui/reference/components/pixel-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark" alt="빨간색 셀이 하트 모양을 이루고, 아래 줄에는 포인터가 가리키는 행과 열이 표시된 셀 그리드" width="828" height="415">
<img src="/assets/fluidui/reference/pixel-grid-light.webp?theme=light" alt="빨간색 셀이 하트 모양을 이루고, 아래 줄에는 포인터가 가리키는 행과 열이 표시된 셀 그리드" width="828" height="415">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디든 배치할 수 있습니다.

```go
func pixelGridExample() fluidui.Element {
	status := fluidui.NewText("Hover or choose a cell", fluidui.TextProps{})
	// A heart, one character a cell.
	art := []string{
		"..##..##..",
		".########.",
		".########.",
		".########.",
		"..######..",
		"...####...",
		"....##....",
	}
	cells := make([]fluidui.PixelGridCell, 0, len(art)*len(art[0]))
	for _, row := range art {
		for _, c := range row {
			cell := fluidui.PixelGridCell{}
			if c == '#' {
				cell.Color = fluidui.RGB(0xe11d48)
			}
			cells = append(cells, cell)
		}
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPixelGrid(fluidui.PixelGridOptions{
			Rows: len(art), Cols: len(art[0]),
			CellSize: 28,
			Cells:    cells,
			Label:    "Heart sprite",
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(230)},
			OnInspect: func(p fluidui.PixelGridPoint, _ fluidui.PixelGridCell, ok bool) {
				if ok {
					status.Widget.Text = fmt.Sprintf("Row %d, column %d", p.Row+1, p.Col+1)
				}
			},
		}),
		status)
}
```

## API

### NewPixelGrid

```go
func NewPixelGrid(o PixelGridOptions) Element
```

NewPixelGrid는 색칠할 수 있는 셀로 구성된 그리드입니다. Rows와 Cols는 양수여야 합니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*PixelGrid에 접근하세요.

### PixelGridOptions

```go
type PixelGridOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle

	Rows, Cols int
	// CellSize (16) is the cell pitch in logical pixels at zoom 1.
	CellSize float64
	// Gap is the boundary width in logical pixels (1). Set HideGrid to omit
	// boundaries entirely. Gaps wider than one third of a cell are clamped.
	Gap      float64
	HideGrid bool

	// Zoom defaults to 1 and is constrained to MinZoom (0.5) and MaxZoom (8).
	Zoom               float64
	MinZoom, MaxZoom   float64
	Cells              []PixelGridCell
	Cursor             *PixelGridPoint
	Selection          *PixelGridRegion
	Ink                color.NRGBA
	Label, Description string

	// OnSelect reports a user-driven cursor or selection change. OnActivate
	// reports Enter or a double-click on a cell. OnInspect reports the cell
	// under the pointer; ok is false when the pointer leaves the grid.
	OnSelect   func(PixelGridSelection)
	OnActivate func(PixelGridSelection)
	OnInspect  func(PixelGridPoint, PixelGridCell, bool)
	// OnEdit is called before a text, delete or paint edit is applied. Return
	// the cell to store and true to accept, or false to reject the edit. A nil
	// callback makes the grid read-only.
	OnEdit func(PixelGridEdit) (PixelGridCell, bool)
	// OnZoom reports an accepted zoom change (keyboard, SetZoom or ZoomBy).
	OnZoom func(float64)
}
```

PixelGridOptions는 확대/축소 가능한 2차원 셀 그리드를 구성합니다.

그리드 콘텐츠가 위젯보다 크면 왼쪽 위부터 그려지고, 위젯 안에 들어가면 가운데에 배치됩니다. 셀 위치와 크기는 렌더러의 장치 픽셀 그리드에 맞춰지므로 소수점 단위의 틈이 누적되지 않으며, 모든 확대/축소 수준과 디스플레이 밀도에서 경계가 선명하게 유지됩니다. Cells는 행 우선 순서이며 Rows\*Cols보다 짧을 수 있습니다. 나머지 셀은 비어 있습니다.

### PixelGridCell

```go
type PixelGridCell struct {
	Color color.NRGBA
	Text  string
}
```

PixelGridCell은 PixelGrid에서 주소로 지정할 수 있는 단일 셀입니다. Color는 셀의 채우기 색상이며, 알파 값이 0이면 그리드 배경이 보입니다. Text는 가운데에 그려지고 검사 시에도 보고되므로, 같은 그리드에 픽셀 아트와 작은 데이터 값을 모두 표시할 수 있습니다.

### PixelGridPoint

```go
type PixelGridPoint struct{ Row, Col int }
```

PixelGridPoint는 0부터 시작하는 행 및 열 인덱스로 셀을 지정합니다.

### PixelGridSelection

```go
type PixelGridSelection struct {
	Cursor PixelGridPoint
	Region PixelGridRegion
}
```

PixelGridSelection은 콜백에 보고되는 커서와 선택 영역입니다. 커서는 항상 영역 안에 있습니다.

### UI.AddPixelGrid

```go
func (ui *UI) AddPixelGrid(o PixelGridOptions) (*PixelGrid, error)
```

AddPixelGrid는 UI에 픽셀 셀 그리드를 추가합니다. PixelGridOptions.Rows와 Cols는 양수여야 하며, 옵션이 유효하지 않으면 UI가 변경되지 않습니다.

### PixelGrid

```go
type PixelGrid struct {
	// contains filtered or unexported fields
}
```

PixelGrid는 애플리케이션이 제어하는 유지형 셀 그리드입니다. 셀 버퍼와 선택 영역을 소유하고 테마를 사용해 그리며, 애플리케이션에서 적용할 변경 사항을 결정할 수 있도록 편집을 OnEdit를 통해 전달합니다. 모든 메서드는 애플리케이션의 업데이트 goroutine에서 호출해야 합니다.

키보드: 화살표 키는 커서를 이동하고, Shift+화살표 키는 선택 영역을 확장하며, Home/End는 행의 가장자리로 이동합니다(Ctrl/Cmd+Home/End는 그리드 모서리로 이동). Page Up/Down은 뷰포트 단위로 이동하고, Escape는 선택 영역을 커서 위치로 축소합니다. Enter는 활성화하고, Space는 현재 잉크로 선택 영역을 칠하며, Delete/Backspace는 선택 영역을 지우고, Ctrl/Cmd+A는 모두 선택합니다. 숫자 키패드의 +/−는 확대/축소하고, 숫자 키패드의 0은 확대/축소를 1로 재설정합니다. 텍스트를 입력하면 PixelGridText 편집으로 전달됩니다.

#### 메서드

```go
func (g *PixelGrid) Cell(row, col int) (PixelGridCell, bool)
```

Cell은 셀 하나의 복사본을 반환합니다.

```go
func (g *PixelGrid) CellAt(x, y float64) (PixelGridPoint, PixelGridCell, bool)
```

CellAt은 창의 한 지점에 해당하는 셀과 셀 값을 확인합니다.

```go
func (g *PixelGrid) CellBounds(p PixelGridPoint) Rect
```

CellBounds는 셀의 창 좌표 사각형을 반환합니다. 그리드 밖의 지점에는 영 사각형을 반환합니다.

```go
func (g *PixelGrid) Cells() []PixelGridCell
```

Cells는 행 우선 셀 버퍼의 복사본을 반환합니다.

```go
func (g *PixelGrid) Cols() int
```

```go
func (g *PixelGrid) Cursor() PixelGridPoint
```

Cursor는 현재 커서 셀을 반환합니다.

```go
func (g *PixelGrid) Ink() color.NRGBA
```

Ink는 구성된 그리기 색상을 반환합니다. 알파 값이 0이면 테마의 기본 색상을 의미합니다.

```go
func (g *PixelGrid) PointAt(x, y float64) (PixelGridPoint, bool)
```

PointAt은 창의 한 지점에 해당하는 셀을 확인합니다. 가운데에 배치된 그리드 주변의 여백 또는 위젯 밖에 있는 지점은 셀을 식별하지 않습니다.

```go
func (g *PixelGrid) Root() *Widget
```

Root는 그리드의 유지형 위젯을 반환합니다.

```go
func (g *PixelGrid) Rows() int
```

Rows와 Cols는 그리드의 크기를 반환합니다.

```go
func (g *PixelGrid) SelectAll()
```

SelectAll은 모든 셀을 선택합니다. OnSelect를 호출하지 않습니다.

```go
func (g *PixelGrid) Selection() PixelGridRegion
```

Selection은 현재의 양 끝을 포함하는 선택 영역을 반환합니다.

```go
func (g *PixelGrid) SetCell(row, col int, cell PixelGridCell) error
```

SetCell은 셀 하나를 교체합니다. OnEdit를 호출하지 않습니다.

```go
func (g *PixelGrid) SetCells(cells []PixelGridCell) error
```

SetCells는 행 우선 버퍼를 교체합니다. 슬라이스가 더 짧으면 나머지 셀을 지우며, 셀 수가 Rows\*Cols보다 많으면 오류가 발생합니다. OnEdit를 호출하지 않습니다.

```go
func (g *PixelGrid) SetCursor(p PixelGridPoint) error
```

SetCursor는 커서를 이동하고 선택 영역을 커서 위치로 축소합니다. OnSelect를 호출하지 않습니다.

```go
func (g *PixelGrid) SetInk(c color.NRGBA)
```

SetInk는 Space 및 애플리케이션의 그리기 편집에 사용하는 색상을 변경합니다. 알파 값이 0이면 테마의 기본 색상을 선택합니다.

```go
func (g *PixelGrid) SetSelection(region PixelGridRegion) error
```

SetSelection은 양 끝을 포함하는 영역을 적용하고 커서를 오른쪽 아래 셀에 놓습니다. OnSelect를 호출하지 않습니다.

```go
func (g *PixelGrid) SetZoom(zoom float64) error
```

SetZoom은 확대/축소 배율을 변경합니다. MinZoom/MaxZoom 범위를 벗어나면 오류를 반환하고, 적용된 변경 사항을 OnZoom을 통해 보고합니다.

```go
func (g *PixelGrid) Zoom() float64
```

Zoom은 요청된 확대/축소 배율을 반환합니다. 피치는 렌더러의 장치 픽셀 그리드에 맞춰지므로 실제로 그려지는 셀 크기는 1픽셀 미만의 차이가 날 수 있습니다.

```go
func (g *PixelGrid) ZoomBy(factor float64) error
```

ZoomBy는 현재 확대/축소 배율에 factor를 곱하고 구성된 범위로 제한한 다음, 적용된 값을 OnZoom을 통해 보고합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPixelGrid`을 실행하세요.
