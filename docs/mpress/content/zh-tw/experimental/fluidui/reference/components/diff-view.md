---
title: "差異檢視"
description: "差異檢視會逐行顯示兩段文字之間的變更，包括新舊行號、加減標記及帶底色的列。新增與移除的行會保留其語法色彩。"
slug: "experimental/fluidui/reference/components/diff-view"
sourcePath: "experimental/fluidui/reference/components/diff-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/diff-view-dark.webp?theme=dark" alt="Go 函式的統一差異，其中一行以紅色顯示為已移除，兩行以綠色顯示為已新增，左側顯示行號" width="828" height="319">
<img src="/assets/fluidui/reference/diff-view-light.webp?theme=light" alt="Go 函式的統一差異，其中一行以紅色顯示為已移除，兩行以綠色顯示為已新增，左側顯示行號" width="828" height="319">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，你可以將其放在視窗樹中任何可接受該值的位置。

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

NewDiffView 是帶有行號及 +/- 標記的統一差異。Options.ID 會由 id 取代。使用 Into 存取其\*DiffView。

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

CompareText 會計算逐行差異，而不會正規化行尾字元。它可以在工作 goroutine 上執行。內容取消可限制比對階段；對於大量未比對的輸入，會使用完整取代，避免進行二次方複雜度的運算。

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

DiffView 會顯示統一的逐行比較，包括變更前後的行號、+/- 標記，以及配合佈景主題的列底色。其文件使用 TextView 的捲動與檢視區繪製功能。請使用 CompareText 在執行緒外計算差異。

#### 方法

```go
func (d *DiffView) ChangeCount() int
```

ChangeCount 會計算連續變更區塊的數量。ScrollToChange 採用從零開始的索引。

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

SetDiff 會複製其資料並重設捲動位置。格式錯誤的列種類會使先前的文件保持不變。差異列文字最多只能包含一個來源行。

```go
func (d *DiffView) SetLanguage(language syntax.Language) error
```


若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDiffView`，並使用上述任一名稱。
