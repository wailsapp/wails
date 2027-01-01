---
title: "アバターグループ"
description: "アバターグループは、複数の人物を重ねてスタック表示するか、横に並べて一度に表示します。メンバー数が Max を超える場合は Max 個の円を表示し、最後の円には残りの人数を +N で示します。"
slug: "experimental/fluidui/reference/components/avatar-group"
sourcePath: "experimental/fluidui/reference/components/avatar-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-group-dark.webp?theme=dark" alt="重なり合う四つの円。三つはイニシャルを表示し、四つ目は+3と表示されています。その下に、より大きな三つの独立したアバターが一列に並んでいます" width="237" height="190">
<img src="/assets/fluidui/reference/avatar-group-light.webp?theme=light" alt="重なり合う四つの円。三つはイニシャルを表示し、四つ目は+3と表示されています。その下に、より大きな三つの独立したアバターが一列に並んでいます" width="237" height="190">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは`Element`を返します。これは、ウィンドウのツリーで受け付けられる任意の場所に配置できます。

```go
func avatarGroupExample() fluidui.Element {
	people := []fluidui.AvatarMember{
		{Name: "Maya Kim", Fallback: "MK"}, {Name: "Alex Lee", Fallback: "AL"},
		{Name: "Jon Reyes", Fallback: "JR"}, {Name: "Sam Ortiz", Fallback: "SO"},
		{Name: "Priya Nair", Fallback: "PN"}, {Name: "Tom Berg", Fallback: "TB"},
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// Max counts the overflow circle, so six people with Max 4 show three and "+3".
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Design team", Max: 4, Size: 40}, people...),
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Reviewers", Layout: fluidui.AvatarGroupRow, Size: 40}, people[:3]...))
}
```

## API

### NewAvatarGroup

```go
func NewAvatarGroup(props AvatarGroupProps, members ...AvatarMember) Element
```

NewAvatarGroupは、保持されたNewAvatarウィジェットをフレックスの行に配置し、メンバー数がMaxを超えるとフォーカス可能なオーバーフローボタンを追加します。グループはラベル付きのグループノードを公開し、描画された各アバターはメンバー名を公開します。オーバーフローボタンはキーボードで操作できるボタンで、そのアクセシブルラベルとツールチップには、非表示のメンバーとその人数が一覧表示されます。

生成される子IDは、"\<id>::avatar:\<index>"と"\<id>::overflow"です。

### AvatarGroupProps

```go
type AvatarGroupProps struct {
	Label      string
	Size       float64
	Max        int
	Layout     AvatarGroupLayout
	Overlap    float64
	Gap        float64
	Align      FlexAlign
	Ring       *color.NRGBA
	OnOverflow func()
}
```

AvatarGroupPropsは、アバターの水平グループを設定します。Sizeの既定値は32論理ピクセルで、\[16, 96]の範囲に制限されます。Alignの既定値はAlignCenterです。

AvatarGroupStackモードでは、Overlapは次のメンバーに隠れるメンバーの直径の割合です。ゼロの場合は0.25が使われ（既定のサイズでは八ピクセル）、結果は\[0, 0.9]の範囲に制限されます。AvatarGroupRowでは代わりにGapが使われ、既定値は四ピクセルです。

Maxは、オーバーフロー表示を含めて描画される円の最大数です。ゼロの場合はすべてのメンバーを描画します。たとえば、八人のメンバーでMaxが4の場合は、三つのアバターと"+5"の表示が描画されます。

Labelはグループのアクセシブル名の先頭に付きます。メンバー数は自動的に付け加えられます。Ringは、重なり合うメンバーの背後にある区切り色を指定します。nilの場合は、有効なテーマの背景に従います。

### AvatarMember

```go
type AvatarMember struct {
	Name     string
	Fallback string
	Image    *Bitmap
	Fit      ImageFit
}
```

AvatarMemberは、AvatarGroupに含まれる一人を表します。Nameはアクセシビリティのセマンティクスとオーバーフロー表示のツールチップに使われ、空の場合はFallbackが使われます。ImageとFitはNewAvatarに渡されます。

### AvatarGroupLayout

```go
type AvatarGroupLayout uint8
```

AvatarGroupLayoutは、メンバーの配置方法を選択します。

```go
const (
	// AvatarGroupStack overlaps members from left to right. This is the default.
	AvatarGroupStack AvatarGroupLayout = iota
	// AvatarGroupRow places members side by side with AvatarGroupProps.Gap.
	AvatarGroupRow
)
```

このAPIをターミナルで読むには、`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatarGroup`を実行します。名前には、上記のいずれかを指定できます。
