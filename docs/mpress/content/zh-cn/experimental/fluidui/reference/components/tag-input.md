---
title: "标签输入框"
description: "标签输入框用于保存一组简短标签。按 Enter 或输入逗号可添加标签，按 Backspace 或点击移除按钮可删除标签；验证器可拒绝标签并显示消息。"
slug: "experimental/fluidui/reference/components/tag-input"
sourcePath: "experimental/fluidui/reference/components/tag-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tag-input-dark.webp?theme=dark" alt="一个“主题”字段，其标签下方有说明，并包含 go、gpu 和 desktop 三个标签；每个标签都有移除按钮，后面还有一个用于添加其他标签的空输入框" width="588" height="106">
<img src="/assets/fluidui/reference/tag-input-light.webp?theme=light" alt="一个“主题”字段，其标签下方有说明，并包含 go、gpu 和 desktop 三个标签；每个标签都有移除按钮，后面还有一个用于添加其他标签的空输入框" width="588" height="106">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可以将其放在窗口树中任何接受该对象的位置。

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

NewTagInput 用于编辑一组以标签块形式显示的简短值。Options.ID 会被 id 替换。使用 Into 可访问其\*TagInput。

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

TagInputOptions 用于配置分词式文本控件。标签是值，而不是微件的子项，因此其含义由应用程序决定。按 Enter 或输入任何已配置的分隔符都会提交草稿；离开该字段时也会提交。

Separators 为 nil 时，默认使用逗号。非 nil 的空切片表示仅允许按 Enter 提交。Validate 在修剪空白以及完成重复项和 MaxTags 检查后运行。除非设置了 AllowDuplicates，否则比较重复项时忽略大小写。所有方法和回调都必须在 UI 更新 goroutine 上执行。

### TagInput

```go
type TagInput struct {
	// contains filtered or unexported fields
}
```

TagInput 是一个保留式标签字段。其标签块按钮可通过指针或键盘操作移除标签；草稿输入框仍支持常规文本编辑。

#### 方法

```go
func (t *TagInput) AddTag(value string) error
```

AddTag 验证并追加标签。无效值会保留在 Errors 中，并通过 OnChange 报告；它们绝不会替换当前标签。

```go
func (t *TagInput) Error() error
```

Error 返回最近一次验证错误；如果没有错误，则返回 nil。

```go
func (t *TagInput) Errors() []TagInputError
```

Errors 返回当前验证错误的副本。

```go
func (t *TagInput) RemoveTag(value string) bool
```

RemoveTag 移除第一个完全匹配的标签，并报告该标签是否存在。

```go
func (t *TagInput) Root() *Widget
```

Root 返回保留的根微件。

```go
func (t *TagInput) SetTags(tags []string) error
```

SetTags 在验证后替换已接受的标签。仅当切片实际发生变化时，才会触发 OnChange。

```go
func (t *TagInput) Tags() []string
```

Tags 按显示顺序返回已接受标签的副本。

### UI.AddTagInput

```go
func (ui *UI) AddTagInput(options TagInputOptions) (*TagInput, error)
```

AddTagInput 挂载标签输入框并返回其控制器。Parent 和 Flex 用于放置根节点；当标签块换行到更多行时，字段本身会随之增高。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTagInput`，并指定上方任意名称。
