---
title: "ソースリスト"
description: "ソースリストは、macOS スタイルのサイドバーです。色付きのパネルに小さなセクション見出しとアイコン付きの行が並び、選択項目は角丸で表示されます。Finder と同様に、完全に折りたためます。"
slug: "experimental/fluidui/reference/components/source-list"
sourcePath: "experimental/fluidui/reference/components/source-list.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/source-list-dark.webp?theme=dark" alt="色付きのサイドバーに、「最近使った項目」「書類」「ダウンロード」を含む「よく使う項目」セクションと、「Macintosh HD」「クラウド」を含む「場所」セクションがあり、「最近使った項目」が選択され、その横に選択項目の名前が表示されている" width="457" height="420">
<img src="/assets/fluidui/reference/source-list-light.webp?theme=light" alt="色付きのサイドバーに、「最近使った項目」「書類」「ダウンロード」を含む「よく使う項目」セクションと、「Macintosh HD」「クラウド」を含む「場所」セクションがあり、「最近使った項目」が選択され、その横に選択項目の名前が表示されている" width="457" height="420">
</figure>

## 例

上の画像は、次のコードで描画されています。このコードは `Element` を返すため、ウィンドウツリーがそれを受け取る任意の場所に配置できます。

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

NewSourceList はサイドバーを構築します。ID は一意かつ空でない必要があります。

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

SourceListProps は NewSourceList を構成します。

### SourceListSection

```go
type SourceListSection struct {
	Title string
	Items []SourceListItem
}
```

SourceListSection は、Finder の「よく使う項目」「iCloud」「場所」のように、小さく控えめな見出しの下に項目をグループ化します。

### SourceListItem

```go
type SourceListItem struct {
	ID, Title string
	Icon      lucide.Icon
}
```

SourceListItem は、サイドバーのセクション内にある1つの移動先です。

### SourceList

```go
type SourceList struct {
	// Element is the sidebar to place in a Row. When collapsed it takes no space.
	Element Element

}
```

SourceList は macOS スタイルのソースリストです。色付きのサイドバー面、控えめなセクション見出し、青いアイコンと角丸の選択表示を備えた行で構成されます。Finder と同様に完全に折りたたむことができ、SourceListToggle で切り替えます。

ターミナルでこの API を読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSourceList` を実行します。
