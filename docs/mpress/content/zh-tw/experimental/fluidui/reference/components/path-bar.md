---
title: "路徑列"
description: "路徑列是檔案路徑或其他深層位置的導覽軌跡，類似檔案管理員中的路徑列。當路徑長度超出可用空間時，它會讓路徑末端保持可見，且每個層級都可供選取。"
slug: "experimental/fluidui/reference/components/path-bar"
sourcePath: "experimental/fluidui/reference/components/path-bar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/path-bar-dark.webp?theme=dark" alt="由五個層級 Home、Projects、website、assets 和 images 組成的導覽軌跡，各層級以 V 形箭頭分隔，最後一個層級反白顯示；下方有一行文字提示按一下資料夾" width="505" height="122">
<img src="/assets/fluidui/reference/path-bar-light.webp?theme=light" alt="由五個層級 Home、Projects、website、assets 和 images 組成的導覽軌跡，各層級以 V 形箭頭分隔，最後一個層級反白顯示；下方有一行文字提示按一下資料夾" width="505" height="122">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受此類型的位置。

```go
func pathBarExample() fluidui.Element {
	status := fluidui.NewText("Click a folder", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPathBar(&fluidui.PathBar{
			Items: []fluidui.PathStep{
				{ID: "home", Text: "Home"},
				{ID: "projects", Text: "Projects"},
				{ID: "website", Text: "website"},
				{ID: "assets", Text: "assets"},
				{ID: "images", Text: "images"},
			},
			Active:   "images",
			OnSelect: func(id string) { status.Widget.Text = "Open " + id },
		}),
		status)
}
```

## API

### NewPathBar

```go
func NewPathBar(b *PathBar) Element
```

NewPathBar 提供一個 Tab 鍵停駐點。向左鍵／向右鍵和 Home／End 鍵可移動鍵盤游標；Enter／空白鍵則透過 OnSelect 啟用游標所在項目。每個層級也會公開原生的無障礙焦點與啟用動作。

### PathBar

```go
type PathBar struct {
	Items    []PathStep
	Active   string
	OnSelect func(id string)
	// contains filtered or unexported fields
}
```

PathBar 是導覽軌跡的狀態：應用程式會就地變更 Items 和 Active，然後使主體失效。當軌跡長度超過其寬度時，會讓末端保持可見。鍵盤焦點會顯示目前聚焦的層級。

### PathStep

```go
type PathStep struct{ ID, Text string }
```

PathStep 是階層連結導覽軌跡中的一個層級。ID 用於識別邏輯層級，且在同一軌跡中應保持唯一。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPathBar`。
