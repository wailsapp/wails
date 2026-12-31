---
title: "차이 보기"
description: "차이 보기는 두 텍스트 사이에서 변경된 내용을 줄 단위로 표시하며, 이전 및 새 줄 번호, 더하기 및 빼기 표식, 음영 처리된 행을 함께 보여 줍니다. 추가되거나 제거된 줄의 구문 색상은 그대로 유지됩니다."
slug: "experimental/fluidui/reference/components/diff-view"
sourcePath: "experimental/fluidui/reference/components/diff-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/diff-view-dark.webp?theme=dark" alt="Go 함수의 통합 차이로, 한 줄은 빨간색으로 제거되고 두 줄은 녹색으로 추가되며 왼쪽에 줄 번호가 표시됨" width="828" height="319">
<img src="/assets/fluidui/reference/diff-view-light.webp?theme=light" alt="Go 함수의 통합 차이로, 한 줄은 빨간색으로 제거되고 두 줄은 녹색으로 추가되며 왼쪽에 줄 번호가 표시됨" width="828" height="319">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 배치할 수 있습니다.

```go
func diffViewExample() fluidui.Element {
	before := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg, err := load(path)\n\treturn cfg, err\n}\n"
	after := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg := defaults()\n\terr := load(path, &cfg)\n\treturn cfg, err\n}\n"
	// CompareText can take a while on large files; call it off the UI goroutine there.
	changes, err := fluidui.CompareText(context.Background(), before, after)
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewDiffView(fluidui.DiffViewOptions{
		Diff:     changes,
		Language: syntax.Go,
		Flex:     &fluidui.FlexStyle{Height: fluidui.Px(215)},
	}).ID("config")
}
```

## API

### NewDiffView

```go
func NewDiffView(options DiffViewOptions) Element
```

NewDiffView는 줄 번호와 +/- 표식이 있는 통합 차이입니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*DiffView에 접근하세요.

### DiffViewOptions

```go
type DiffViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Diff       TextDiff
	Language   syntax.Language
}
```

### CompareText

```go
func CompareText(ctx context.Context, before, after string) (TextDiff, error)
```

CompareText는 줄 끝 문자를 정규화하지 않고 줄 단위 차이를 계산합니다. 작업자 goroutine에서 실행할 수 있습니다. 컨텍스트 취소는 일치 항목을 찾는 단계의 실행 시간을 제한합니다. 일치하지 않는 입력이 크면 이차 시간 복잡도의 작업 대신 전체 교체를 사용합니다.

### TextDiff

```go
type TextDiff struct {
	Lines                 []DiffLine
	Insertions, Deletions int
	// Coarse reports a large unmatched block shown as deletions then insertions.
	// All text remains represented; matching is bounded to four million cells.
	Coarse bool
}
```

### UI.AddDiffView

```go
func (ui *UI) AddDiffView(options DiffViewOptions) (*DiffView, error)
```

### DiffView

```go
type DiffView struct {
	// contains filtered or unexported fields
}
```

DiffView는 변경 전후의 줄 번호, +/- 표식, 테마를 반영한 행 음영과 함께 통합 줄 비교를 표시합니다. 해당 문서는 TextView의 스크롤 및 뷰포트 그리기 기능을 사용합니다. CompareText를 사용하여 별도 스레드에서 차이를 계산하세요.

#### 메서드

```go
func (d *DiffView) ChangeCount() int
```

ChangeCount는 연속된 변경 블록의 수를 계산합니다. ScrollToChange는 0부터 시작합니다.

```go
func (d *DiffView) ChangeRows() []int
```

```go
func (d *DiffView) Root() *Widget
```

```go
func (d *DiffView) ScrollToChange(index int) error
```

```go
func (d *DiffView) SetDiff(diff TextDiff) error
```

SetDiff는 데이터를 복사하고 스크롤을 초기화합니다. 행 종류가 잘못된 경우 기존 문서는 그대로 유지됩니다. 차이 행의 텍스트에는 소스 줄이 최대 하나만 포함되어야 합니다.

```go
func (d *DiffView) SetLanguage(language syntax.Language) error
```


터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDiffView`을 실행하세요.
