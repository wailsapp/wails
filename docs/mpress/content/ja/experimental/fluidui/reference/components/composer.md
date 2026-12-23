---
title: "コンポーザー"
description: "コンポーザーは、ユーザーがメッセージを入力するボックスです。Enter で送信し、Shift+Enter で改行します。また、ヒント、処理中状態、無効状態を表示できます。履歴は保持せず、トランスポートも開始しません。"
slug: "experimental/fluidui/reference/components/composer"
sourcePath: "experimental/fluidui/reference/components/composer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/composer-dark.webp?theme=dark" alt="「返信を書く」というプレースホルダー、Enter と Shift+Enter に関するヒント、送信ボタンを備え、その下にステータス行があるメッセージボックス" width="828" height="236">
<img src="/assets/fluidui/reference/composer-light.webp?theme=light" alt="「返信を書く」というプレースホルダー、Enter と Shift+Enter に関するヒント、送信ボタンを備え、その下にステータス行があるメッセージボックス" width="828" height="236">
</figure>

## 例

これは、上の図を描画したコードです。`Element` を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

```go
func composerExample() fluidui.Element {
	status := fluidui.NewText("Nothing sent yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewComposer(fluidui.ComposerProps{
			Placeholder: "Write a reply",
			Hint:        "Enter to send, Shift+Enter for a new line",
			SubmitLabel: "Send",
			OnSubmit:    func(text string) { status.Widget.Text = fmt.Sprintf("Sent %d characters", len(text)) },
		}),
		status)
}
```

## API

### NewComposer

```go
func NewComposer(props ComposerProps) Element
```

NewComposer はコンポーザーを構築します。生成される ID は「\<id>::input」、「\<id>::submit」、「\<id>::hint」です。Into を使用すると、その \*Composer にアクセスできます。

### ComposerProps

```go
type ComposerProps struct {
	Value, Placeholder string
	Disabled, Busy     bool
	Label, Hint        string
	SubmitLabel        string
	BusyLabel          string
	OnChange, OnSubmit func(string)
	OnKey              func(Key, Modifiers) bool
}
```

ComposerProps は、複数行のメッセージコンポーザーを構成します。Value は下書きの初期値です。Disabled は編集と送信を無効にします。Busy は下書きを編集可能なままにしますが、送信を無効にし、送信アクションを処理中として示します。

Enter で送信し、Shift+Enter で改行を挿入します。OnKey は、これらのデフォルト動作より先にほかのキーを処理済みにできます。OnSubmit は前後の空白を除去した下書きを受け取ります。コンポーザーが空または利用できない場合は呼び出されません。このコンポーネントは下書きを消去せず、トランスポートも開始しません。

この API をターミナルで確認するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewComposer` を実行します。
