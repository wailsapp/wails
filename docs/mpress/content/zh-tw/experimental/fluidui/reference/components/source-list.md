---
title: "來源列表"
description: "來源列表是 macOS 風格的側邊欄：帶有色調的面板包含小型區段標題和多個資料列，每列都有圖示，選取項目則以圓角樣式呈現。它可以像 Finder 一樣完全收合隱藏。"
slug: "experimental/fluidui/reference/components/source-list"
sourcePath: "experimental/fluidui/reference/components/source-list.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/source-list-dark.webp?theme=dark" alt="帶有色調的側邊欄，其中「喜好項目」區段包含「最近使用」、「文件」和「下載項目」，「位置」區段包含「Macintosh HD」和「雲端」；「最近使用」已被選取，側邊顯示選取項目的名稱" width="457" height="420">
<img src="/assets/fluidui/reference/source-list-light.webp?theme=light" alt="帶有色調的側邊欄，其中「喜好項目」區段包含「最近使用」、「文件」和「下載項目」，「位置」區段包含「Macintosh HD」和「雲端」；「最近使用」已被選取，側邊顯示選取項目的名稱" width="457" height="420">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹狀結構中任何接受此型別的位置。

```go
func sourceListExample() fluidui.Element {
	status := fluidui.NewText("Recents", fluidui.TextProps{})
	list, err := fluidui.NewSourceList("places", fluidui.SourceListProps{
		Sections: []fluidui.SourceListSection{
			{Title: "Favourites", Items: []fluidui.SourceListItem{
				{ID: "recents", Title: "Recents", Icon: lucide.Clock},
				{ID: "documents", Title: "Documents", Icon: lucide.FileText},
				{ID: "downloads", Title: "Downloads", Icon: lucide.Download},
			}},
			{Title: "Locations", Items: []fluidui.SourceListItem{
				{ID: "disk", Title: "Macintosh HD", Icon: lucide.HardDrive},
				{ID: "cloud", Title: "Cloud", Icon: lucide.Cloud},
			}},
		},
		Selected: "recents",
		OnSelect: func(id string) { status.Widget.Text = id },
	})
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(260)},
		list.Element,
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, Padding: fluidui.AllEdges(16)}, status))
}
```

## API

### NewSourceList

```go
func NewSourceList(id string, p SourceListProps) (*SourceList, error)
```

NewSourceList 會建立側邊欄。ID 必須唯一且不得為空。

### SourceListProps

```go
type SourceListProps struct {
	Sections []SourceListSection
	Selected string  // ID of the initially selected item; default is the first item
	Width    float64 // default 232
	// OnSelect runs on the UI goroutine after the selection changes.
	OnSelect func(id string)
}
```

SourceListProps 用於設定 NewSourceList。

### SourceListSection

```go
type SourceListSection struct {
	Title string
	Items []SourceListItem
}
```

SourceListSection 會將項目分組到小型淡色標題之下，類似 Finder 的「喜好項目」／「iCloud」／「位置」。

### SourceListItem

```go
type SourceListItem struct {
	ID, Title string
	Icon      lucide.Icon
}
```

SourceListItem 代表側邊欄區段中的一個目的地。

### SourceList

```go
type SourceList struct {
	// Element is the sidebar to place in a Row. When collapsed it takes no space.
	Element Element

}
```

SourceList 是 macOS 風格的來源列表：帶有色調的側邊欄表面、淡色區段標題，以及包含藍色圖示並以圓角樣式顯示選取狀態的資料列。它可以像 Finder 一樣完全收合，並由 SourceListToggle 切換。

若要在終端機中閱讀此 API，請使用上方任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSourceList`。
