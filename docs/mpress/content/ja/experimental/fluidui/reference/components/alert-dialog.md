---
title: "アラートダイアログ"
description: "アラートダイアログは、取り消せない操作についてユーザーに確認を求めます。このダイアログはモーダルで、外側のクリックを無視します。また、CancelID でキャンセルボタンを指定すると、そのボタンにフォーカスが置かれるため、Enter キーで誤って確定されることはありません。"
slug: "experimental/fluidui/reference/components/alert-dialog"
sourcePath: "experimental/fluidui/reference/components/alert-dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark" alt="「このプロジェクトを削除しますか？」と確認し、元に戻せないことを警告するとともに［キャンセル］ボタンと［削除］ボタンを表示するアラートダイアログ。その背後には、［プロジェクトを削除］ボタンがある暗く表示されたウィンドウがあります" width="840" height="324">
<img src="/assets/fluidui/reference/alert-dialog-light.webp?theme=light" alt="「このプロジェクトを削除しますか？」と確認し、元に戻せないことを警告するとともに［キャンセル］ボタンと［削除］ボタンを表示するアラートダイアログ。その背後には、［プロジェクトを削除］ボタンがある暗く表示されたウィンドウがあります" width="840" height="324">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウツリーがこれを受け取る任意の場所に配置できます。

```go
func alertDialogExample() fluidui.Element {
	status := fluidui.NewText("Project kept", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Delete project", fluidui.ButtonProps{Variant: fluidui.Destructive, Trigger: "confirm"}),
		status,
		// Cancel gets the focus first, so Enter never confirms by accident.
		fluidui.NewAlertDialog(fluidui.AlertDialogProps{
			Title:       "Delete this project?",
			Description: "This removes all 14 files and cannot be undone.",
			Options:     fluidui.AlertDialogOptions{CancelID: "cancel", FooterID: "confirm-footer"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "confirm"}).ID("cancel"),
				fluidui.NewButton("Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, CloseTarget: "confirm",
					OnClick: func() { status.Widget.Text = "Project deleted" }})).ID("confirm-footer")).ID("confirm"))
}
```

## API

### NewAlertDialog

```go
func NewAlertDialog(props AlertDialogProps, children ...Element) Element
```

NewAlertDialog は、タイトル、説明、ボタンで構成される確認ダイアログです。FooterID がない場合、行が1つだけならその行がフッターになります。最後の行がボタンの行である場合も同様です。また、行が指定されていないボタンには行が割り当てられます。AlertDialog を参照してください。

### AlertDialogProps

```go
type AlertDialogProps struct {
	Title, Description string
	Options            AlertDialogOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### AlertDialogOptions

```go
type AlertDialogOptions struct {
	Small    bool
	CancelID string
	FooterID string
}
```

AlertDialogOptions は確認モーダルを設定します。CancelID は、挿入順序にかかわらず、初期フォーカスを受け取る有効な子孫を指定します。利用可能なキャンセルコントロールがない場合は、モーダル自体がフォーカスを受け取ります。ボタンは CloseTarget を使用してモーダルを閉じることができます。外側でポインターを押しても、モーダルが閉じることはありません。FooterID には、直接の FlexKind 子要素を任意で指定できます。そのレスポンシブな配置は AlertDialogFooter と同じです。Small は、shadcn のコンパクトで中央揃えの 320px バリアントを使用します。

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay はダイアログまたはポップオーバーを表示し、OpenChange を発行して、最初の有効な子要素にフォーカスを移します。閉じると、フォーカスは以前の位置に戻ります。ダイアログ内ではキーボードフォーカスが循環します。

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay は、その下にあるコントロールをアクティブにすることなく、オーバーレイと、その内部にネストされたオーバーレイおよびセレクトを閉じます。

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlertDialog` を実行します。
