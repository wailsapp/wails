---
title: "소스 목록"
description: "소스 목록은 macOS 스타일의 사이드바입니다. 색조가 적용된 패널에 작은 섹션 제목이 있고, 각 행에는 아이콘과 모서리가 둥근 선택 표시가 있습니다. Finder처럼 완전히 접혀 사라집니다."
slug: "experimental/fluidui/reference/components/source-list"
sourcePath: "experimental/fluidui/reference/components/source-list.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/source-list-dark.webp?theme=dark" alt="즐겨찾기 섹션에 최근 항목, 문서 및 다운로드가 있고 위치 섹션에 Macintosh HD와 Cloud가 있는 색조 적용 사이드바에서 최근 항목이 선택되어 있으며, 그 옆에 선택한 항목의 이름이 표시된 모습" width="457" height="420">
<img src="/assets/fluidui/reference/source-list-light.webp?theme=light" alt="즐겨찾기 섹션에 최근 항목, 문서 및 다운로드가 있고 위치 섹션에 Macintosh HD와 Cloud가 있는 색조 적용 사이드바에서 최근 항목이 선택되어 있으며, 그 옆에 선택한 항목의 이름이 표시된 모습" width="457" height="420">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 배치할 수 있습니다.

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

NewSourceList는 사이드바를 생성합니다. ID는 비어 있지 않아야 하며 각각 고유해야 합니다.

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

SourceListProps는 NewSourceList를 구성합니다.

### SourceListSection

```go
type SourceListSection struct {
	Title string
	Items []SourceListItem
}
```

SourceListSection은 Finder의 즐겨찾기 / iCloud / 위치처럼 작고 옅은 제목 아래에 항목을 그룹화합니다.

### SourceListItem

```go
type SourceListItem struct {
	ID, Title string
	Icon      lucide.Icon
}
```

SourceListItem은 사이드바 섹션의 대상 항목 하나를 나타냅니다.

### SourceList

```go
type SourceList struct {
	// Element is the sidebar to place in a Row. When collapsed it takes no space.
	Element Element

}
```

SourceList는 macOS 스타일의 소스 목록으로, 색조가 적용된 사이드바 표면, 옅은 섹션 제목, 파란색 아이콘과 모서리가 둥근 선택 표시가 있는 행으로 구성됩니다. Finder처럼 완전히 접히며 SourceListToggle로 전환합니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 지정하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSourceList`을 실행하세요.
