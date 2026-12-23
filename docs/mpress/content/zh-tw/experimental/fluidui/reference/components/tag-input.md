---
title: "標籤輸入欄位"
description: "標籤輸入欄位可容納一組簡短標籤。按 Enter 或輸入逗號會新增標籤；按 Backspace 或移除按鈕會刪除標籤；驗證器則可拒絕標籤並顯示訊息。"
slug: "experimental/fluidui/reference/components/tag-input"
sourcePath: "experimental/fluidui/reference/components/tag-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tag-input-dark.webp?theme=dark" alt="一個 Topics 欄位，標籤下方有說明，並包含 go、gpu 和 desktop 三個標籤；每個標籤都有移除按鈕，後方還有一個可新增其他標籤的空白方框" width="588" height="106">
<img src="/assets/fluidui/reference/tag-input-light.webp?theme=light" alt="一個 Topics 欄位，標籤下方有說明，並包含 go、gpu 和 desktop 三個標籤；每個標籤都有移除按鈕，後方還有一個可新增其他標籤的空白方框" width="588" height="106">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，可放在視窗樹中任何接受此項目的位置。

```go
func tagInputExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewTagInput(fluidui.TagInputOptions{
			Label:       "Topics",
			Description: "Press Enter or comma to add a tag.",
			Placeholder: "Add a topic",
			Tags:        []string{"go", "gpu", "desktop"},
			MaxTags:     6,
			Validate: func(tag string) error {
				if len(tag) < 2 {
					return fmt.Errorf("tags need at least two characters")
				}
				return nil
			},
		}))
}
```

## API

### NewTagInput

```go
func NewTagInput(options TagInputOptions) Element
```

NewTagInput 可編輯一組以標籤方塊顯示的簡短值。Options.ID 會由 id 取代。使用 Into 可存取其\*TagInput。

### TagInputOptions

```go
type TagInputOptions struct {
	ID, Parent      string
	Tags            []string
	Separators      []rune
	Placeholder     string
	Label           string
	Description     string
	MaxTags         int
	AllowDuplicates bool
	Disabled        bool
	Invalid         bool
	Validate        func(string) error
	OnChange        func(TagInputState)
	Flex            *FlexStyle
}
```

TagInputOptions 用於設定符記化文字控制項。標籤是值，而不是小工具的子項，因此其語意由應用程式掌管。按 Enter 或輸入任何已設定的分隔符號會提交草稿；離開欄位時也會提交。

Separators 為 nil 時，預設使用逗號。非 nil 的空切片表示只能按 Enter 提交。Validate 會在修剪空白、重複項目及 MaxTags 檢查之後執行。除非設定 AllowDuplicates，否則比較重複項目時不區分大小寫。所有方法和回呼都必須在 UI 更新 goroutine 上執行。

### TagInput

```go
type TagInput struct {
	// contains filtered or unexported fields
}
```

TagInput 是保留式標籤欄位。其標籤方塊按鈕可透過指標或鍵盤操作移除標籤；草稿輸入欄位則保留一般文字編輯功能。

#### 方法

```go
func (t *TagInput) AddTag(value string) error
```

AddTag 會驗證並附加標籤。無效值會保留在 Errors 中，並透過 OnChange 回報；它們絕不會取代目前的標籤。

```go
func (t *TagInput) Error() error
```

Error 會傳回最近一次的驗證錯誤；若無錯誤，則傳回 nil。

```go
func (t *TagInput) Errors() []TagInputError
```

Errors 會傳回目前驗證錯誤的副本。

```go
func (t *TagInput) RemoveTag(value string) bool
```

RemoveTag 會移除第一個完全相符的標籤，並回報該標籤是否存在。

```go
func (t *TagInput) Root() *Widget
```

Root 會傳回保留的根小工具。

```go
func (t *TagInput) SetTags(tags []string) error
```

SetTags 會在驗證後取代已接受的標籤。只有在切片確實發生變更時，才會觸發 OnChange。

```go
func (t *TagInput) Tags() []string
```

Tags 會依顯示順序傳回已接受標籤的副本。

### UI.AddTagInput

```go
func (ui *UI) AddTagInput(options TagInputOptions) (*TagInput, error)
```

AddTagInput 會掛載標籤輸入欄位並傳回其控制器。Parent 和 Flex 用於放置根項目；當標籤方塊換行至其他列時，欄位本身會隨之增高。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTagInput`。
