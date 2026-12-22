---
title: "ダイアログ"
description: "ダイアログはアプリケーション上に表示され、閉じられるまでフォーカスを保持するウィンドウです。ボタンの Trigger にダイアログを指定すると開き、Escape キー、閉じるボタン、または CloseTarget にダイアログを指定したボタンで閉じます。StayOpen が設定されていない限り、ダイアログの外側を押しても閉じます。"
slug: "experimental/fluidui/reference/components/dialog"
sourcePath: "experimental/fluidui/reference/components/dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dialog-dark.webp?theme=dark" alt="暗く表示されたウィンドウの上に開かれた「プロフィールを編集」というタイトルのダイアログ。説明、テキスト入力、完了ボタンがあり、その背後のウィンドウにはこのダイアログを開いた「ダイアログを開く」ボタンがある" width="840" height="319">
<img src="/assets/fluidui/reference/dialog-light.webp?theme=light" alt="暗く表示されたウィンドウの上に開かれた「プロフィールを編集」というタイトルのダイアログ。説明、テキスト入力、完了ボタンがあり、その背後のウィンドウにはこのダイアログを開いた「ダイアログを開く」ボタンがある" width="840" height="319">
</figure>

## 例

上の図を描画したコードを以下に示します。このコードは `Element` を返すため、ウィンドウツリーでそれを受け取る任意の場所に配置できます。

```go
func dialogExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog"}).ID("open"),
		fluidui.NewDialog(fluidui.DialogProps{
			Title:       "Edit profile",
			Description: "Make changes to your profile, then choose Done.",
			Options:     fluidui.DialogOptions{ContentID: "dialog-body"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
				fluidui.NewInput(fluidui.InputProps{Placeholder: "Your name"}).ID("name"),
				fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "dialog"})).ID("dialog-body")).ID("dialog"))
}
```

## API

### NewDialog

```go
func NewDialog(props DialogProps, children ...Element) Element
```

NewDialog はビューポートの中央に配置されます。通常の子要素は、間隔が 16px の縦方向のコンテンツスタックを形成します。ContentID はカスタムコンテンツコンテナを選択します。FooterID は指定したフッターをそのスタックの外側に保持します。FooterID がない場合、最後の子要素がボタンの行であれば、それがフッターになります。ManualPosition は、指定された子要素と Bounds をそのまま使用します。

ダイアログの高さは、タイトル、コンテンツ、フッターを収める高さになり、上限はウィンドウの高さから 16px の余白を差し引いた値です。それを超えると、Options.ContentID となる ID::scroll のスクロール領域内でコンテンツがスクロールし、タイトルとフッターは固定されたままになります。ダイアログに Height を設定した場合は、代わりにその値が高さとして使用されます。

### DialogProps

```go
type DialogProps struct {
	Title, Description string
	Options            DialogOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### DialogOptions

```go
type DialogOptions struct {
	ContentID      string
	FooterID       string
	ManualPosition bool
	// StayOpen ignores presses outside the dialog. Escape still closes it.
	StayOpen bool
}
```

DialogOptions は、shadcn の中央揃えによるビューポート相対配置を使用します。デフォルトの幅は、640px のブレークポイント以上では最大 512px に制限され、それ未満では左右に 16px の余白が確保されます。Height は、ヘッダー、子要素、および任意の FooterID フレックス子要素を内包します。ContentID には、直接のフレックス子要素またはスクロール領域の子要素を任意で指定できます。その子要素は、左右に 24px のパディング、要素間に 16px の間隔を設けて、ヘッダーとフッターの間の領域を埋めます。独自の Height がないスクロール領域は、その内容を収める高さになり、ダイアログもそれに合わせて、ウィンドウの高さから上下の 16px の余白を差し引いた上限まで拡大します。それを超えるとスクロール領域がスクロールし、ヘッダーとフッターは固定されたままになります。ダイアログの Height、MinHeight、MaxHeight、または Bounds の高さを指定した場合は、代わりにその値によって高さが設定されます。ダイアログが開いている間にコンテンツの高さが変わると、中心を基準に新しいサイズへ滑らかに変化します。子要素の座標は、シートやアラートダイアログと同様に、境界線の内側を起点とします。ManualPosition は、指定された Bounds と祖先要素を基準とする座標を維持します。

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay はダイアログまたはポップオーバーを表示し、OpenChange を送出して、最初の有効な子要素にフォーカスを移します。閉じると、直前のフォーカスが復元されます。ダイアログ内ではキーボードフォーカスが循環します。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDialog` を実行します。
