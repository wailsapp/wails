---
title: "搜尋欄位"
description: "搜尋欄位是一種文字輸入欄位，包含放大鏡和清除按鈕，用於在文件中尋找內容。它會回報查詢，並提供上一個和下一個動作，以逐一瀏覽相符項目。"
slug: "experimental/fluidui/reference/components/search-field"
sourcePath: "experimental/fluidui/reference/components/search-field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/search-field-dark.webp?theme=dark" alt="搜尋欄位包含放大鏡圖示、預留位置文字「尋找檔案」，右側有上一個和下一個箭頭；其下方的狀態列顯示「5 個檔案」" width="511" height="137">
<img src="/assets/fluidui/reference/search-field-light.webp?theme=light" alt="搜尋欄位包含放大鏡圖示、預留位置文字「尋找檔案」，右側有上一個和下一個箭頭；其下方的狀態列顯示「5 個檔案」" width="511" height="137">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，你可以將其放在視窗樹狀結構中任何接受此元素的位置。

```go
func searchFieldExample() fluidui.Element {
	files := []string{"README.md", "main.go", "main_test.go", "go.mod", "ui.go"}
	status := fluidui.NewText("5 files", fluidui.TextProps{})
	var matches []string
	step := 0
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(340)},
		fluidui.NewSearchField(fluidui.SearchFieldProps{
			Placeholder: "Find a file",
			OnChange: func(query string) {
				matches, step = nil, 0
				for _, f := range files {
					if query != "" && strings.Contains(f, strings.ToLower(query)) {
						matches = append(matches, f)
					}
				}
				status.Widget.Text = fmt.Sprintf("%d matches", len(matches))
			},
			OnNext: func() {
				if len(matches) > 0 {
					step = (step + 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
			OnPrevious: func() {
				if len(matches) > 0 {
					step = (step + len(matches) - 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
		}),
		status)
}
```

## API

### NewSearchField

```go
func NewSearchField(p SearchFieldProps) Element
```

NewSearchField 會以元素形式傳回 SearchField。使用 Into 存取其\*SearchField。

### SearchFieldProps

```go
type SearchFieldProps struct {
	Placeholder        string
	OnChange           func(query string)
	OnNext, OnPrevious func()
}
```

SearchFieldProps 用於設定搜尋欄位：包含查詢輸入、狀態標題，以及上一個／下一個動作。按 Enter 會移至下一個相符項目，按 Shift+Enter 會移至上一個，按 Escape 則會清除查詢。

### SearchField

```go
type SearchField struct {
	// contains filtered or unexported fields
}
```

SearchField 是一個組合元素；使用 Element 掛載它，之後再透過方法讀取及更新它。

#### 方法

```go
func (s *SearchField) InputID() string
```

```go
func (s *SearchField) Query() string
```

```go
func (s *SearchField) SetQuery(q string)
```

```go
func (s *SearchField) SetStatus(text string)
```

SetStatus 會顯示相符項目計數，例如「3／12」。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSearchField`。
