---
title: "ホバーカード"
description: "ホバーカードは、ポインターをリンクや名前の上に置くと、そのリンク先や参照先をプレビューし、ポインターが離れると閉じます。読み飛ばしても支障のない補足情報に使用します。"
slug: "experimental/fluidui/reference/components/hover-card"
sourcePath: "experimental/fluidui/reference/components/hover-card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hover-card-dark.webp?theme=dark" alt="「リリース元」という行とリンク「@wails」があり、そのリンクの下に「Wails チーム」というタイトルと短い説明を含むカードが開いている" width="399" height="230">
<img src="/assets/fluidui/reference/hover-card-light.webp?theme=light" alt="「リリース元」という行とリンク「@wails」があり、そのリンクの下に「Wails チーム」というタイトルと短い説明を含むカードが開いている" width="399" height="230">
</figure>

## 例

これは、上の図を描画したコードです。`Element` を返すため、ウィンドウのツリーでそれを受け取れる場所ならどこにでも配置できます。

```go
func hoverCardExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("Released by", fluidui.TextProps{}),
		fluidui.NewButton("@wails", fluidui.ButtonProps{Variant: fluidui.Link}).ID("author"),
		// The card opens when the pointer rests on the anchor, and closes when it leaves.
		fluidui.NewHoverCard(fluidui.HoverCardProps{
			Title:       "The Wails team",
			Description: "Build desktop apps in Go with a native look. Joined March 2019.",
			Options:     fluidui.HoverCardOptions{AnchorID: "author"},
		}).ID("author-card"))
}
```

## API

### NewHoverCard

```go
func NewHoverCard(props HoverCardProps, children ...Element) Element
```

### HoverCardProps

```go
type HoverCardProps struct {
	Title, Description string
	Options            HoverCardOptions
	OnOpenChange       func(bool)
}
```

### HoverCardOptions

```go
type HoverCardOptions struct {
	AnchorID              string
	Side                  HoverCardSide
	Align                 HoverCardAlign
	SideOffset            *float64
	AlignOffset           float64
	OpenDelay, CloseDelay *time.Duration
	CollisionPadding      float64
	Manual                bool
	// contains filtered or unexported fields
}
```

HoverCardOptions は、既存のウィジェットに非モーダルプレビューを関連付けます。遅延が nil の場合、Radix のデフォルト値である、開くまで 700ms、閉じるまで 300ms が使用されます。ゼロへのポインターを指定すると即時に処理されます。SideOffset が nil の場合は 4px です。Side と Align のデフォルトは bottom/center です。Bounds.W のデフォルトは 256px で、Bounds.H はコンテンツから算出されます。Parent のデフォルトはアンカーの親です。これによりモーダルの所有関係を維持しつつ、カード自体は祖先要素によるクリッピングを受けません。Text/Content は、選択可能なタイトルと本文を構成します。任意の子ウィジェットに対応していますが、Radix HoverCard と同様に、Tab キーによる順次ナビゲーションからは除外されます。

Manual は、ユーザーの要求に応じて表示するカード向けです。アンカー上のポインターやフォーカスでは何も起こらず、OpenHoverCard と CloseHoverCard を使用して開閉します。カードは非モーダルのままなので、カードの外側を押すか Escape キーを押すと閉じます。また、外側を押した操作は、その位置にある対象へ引き続き伝達されます。AlignOffset は、アンカーの辺に沿ってカードを移動します。

### UI.OpenHoverCard

```go
func (ui *UI) OpenHoverCard(id string) error
```

OpenHoverCard は、フォーカスを移動したりポインタージェスチャーを中断したりせず、即座に開きます。設定された遅延を適用するには、ポインター／フォーカスイベントと StepHoverCards を使用してください。

### UI.CloseHoverCard

```go
func (ui *UI) CloseHoverCard(id string) error
```

CloseHoverCard は即座に閉じます。ポインターまたはフォーカスが静止したままでは、閉じたプレビューは再度開きません。アンカーから離れてから再び入ると、新しい遅延が開始されます。

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoverCard` を実行してください。
