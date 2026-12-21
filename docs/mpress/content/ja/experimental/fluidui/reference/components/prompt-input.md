---
title: "プロンプト入力"
description: "プロンプト入力は、エージェントとのチャットでメッセージを作成するためのコンポーザーです。ユーザーの入力に応じて拡大し、ヒントやモデル選択用のフッターを配置できます。また、エージェントの動作中は Send ボタンが Stop に変わります。"
slug: "experimental/fluidui/reference/components/prompt-input"
sourcePath: "experimental/fluidui/reference/components/prompt-input.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/prompt-input-dark.webp?theme=dark" alt="「Ask the assistant to change something」というプレースホルダー、下部のヒント、Send ボタンを備え、その下にステータス行がある複数行のプロンプト入力欄" width="828" height="237">
<img src="/assets/fluidui/reference/prompt-input-light.webp?theme=light" alt="「Ask the assistant to change something」というプレースホルダー、下部のヒント、Send ボタンを備え、その下にステータス行がある複数行のプロンプト入力欄" width="828" height="237">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func promptInputExample() fluidui.Element {
	status := fluidui.NewText("Ask for a change", fluidui.TextProps{})
	var prompt *fluidui.PromptInput
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPromptInput(fluidui.PromptInputProps{
			Placeholder: "Ask the assistant to change something",
			Footer:      []fluidui.Element{fluidui.NewText("Enter to send, Shift+Enter for a new line", fluidui.TextProps{Size: 12, Truncate: true}).Muted()},
			OnSubmit: func(text string) {
				status.Widget.Text = "Working on: " + text
				// While busy the Send button becomes Stop.
				prompt.SetBusy(true)
			},
			OnStop: func() {
				status.Widget.Text = "Stopped"
				prompt.SetBusy(false)
			},
		}).Into(&prompt),
		status)
}
```

## API

### NewPromptInput

```go
func NewPromptInput(props PromptInputProps) Element
```

NewPromptInput はチャット用のコンポーザーです。入力したテキストに応じて拡大する枠付きフィールドの下に、Footer 要素の行と Send ボタンを配置します。Busy の間は Send の代わりに Stop が表示されます。BindValue は Textarea と同様にフィールドのテキストをバインドし、BindEnabled はコンポーザー全体の有効状態をバインドします。Into を使用すると、その \*PromptInput にアクセスできます。

	var prompt *fluidui.PromptInput
	fluidui.NewPromptInput(fluidui.PromptInputProps{
		Placeholder: "Ask Claude to change something…",
		OnSubmit:    func(text string) { prompt.SetBusy(true); go run(text) },
		OnStop:      cancel,
	}).Into(&prompt)

### PromptInputProps

```go
type PromptInputProps struct {
	Placeholder      string
	Value            string
	SubmitLabel      string
	StopLabel        string
	Busy             bool
	Disabled         bool
	MinRows, MaxRows int
	OnSubmit         func(text string)
	OnStop           func()
	OnChange         func(string)
	Footer           []Element
}
```

PromptInputProps は、エージェントとのチャット用コンポーザーである PromptInput を構成します。Value は最初の下書きで、フィールドが空の間は Placeholder が表示されます。SubmitLabel と StopLabel はボタンの表示名を指定し、デフォルトはそれぞれ「Send」と「Stop」です。MinRows と MaxRows はフィールドの高さを制限し、デフォルトは 2 行と 10 行です。フィールドは入力内容に応じて拡大し、上限に達するとスクロールします。

Enter で送信し、Shift+Enter で改行します。送信するには、空白文字以外のテキストがあり、コンポーザーが Busy でも無効でもなく、かつインプットメソッドによる文字変換中でないことが必要です。そのため、文字変換を確定する Enter は変換の確定だけを行います。送信時にはフィールドがクリアされ、前後の空白文字を除いたテキストが OnSubmit に渡されます。Busy の間は Send の代わりに Stop が表示され、Stop を押すと OnStop が呼び出されます。この間も下書きを編集できます。OnChange は、送信時のクリアを含め、テキストが変更されるたびに呼び出されます。Footer はボタンの左側に配置される要素の行で、ヒントやモデル選択に使用できます。

### UI.AddPromptInput

```go
func (ui *UI) AddPromptInput(id string, props PromptInputProps) (*PromptInput, error)
```

AddPromptInput は、NewPromptInput に続けて AddTree を実行したものです。

### PromptInput

```go
type PromptInput struct {
	// contains filtered or unexported fields
}
```

PromptInput は、Send ボタンと Stop ボタンを備えた複数行のコンポーザーです。編集にはツールキットの textarea を使用するため、選択、クリップボード、元に戻す操作、インプットメソッドは通常のテキストフィールドと同様に動作します。

#### メソッド

```go
func (p *PromptInput) Busy() bool
```

Busy はエージェントが動作中かどうかを返します。動作中は Send の代わりに Stop が表示されます。

```go
func (p *PromptInput) Focus() error
```

Focus はフィールドにキーボードフォーカスを移し、フィールドがすでにキーボードフォーカスを持っている場合を除き、下書きの末尾にキャレットを配置します。

```go
func (p *PromptInput) Root() *Widget
```

Root はコンポーザーのフレームを返します。

```go
func (p *PromptInput) SetBusy(busy bool)
```

SetBusy は、エージェントの動作中に Send の代わりに Stop を表示し、動作が終わると元に戻します。切り替わるボタンにキーボードフォーカスがある場合、フォーカスは Stop に移り、元に戻すときはフィールドに移ります。

```go
func (p *PromptInput) SetValue(value string)
```

SetValue は下書きを置き換え、末尾にキャレットを配置します。OnChange が呼び出され、バインドされた Ref が更新されます。

```go
func (p *PromptInput) Submit() bool
```

Submit は Enter と同じ処理を行います。コンポーザーが Busy、無効、または空でない限り、フィールドをクリアし、前後の空白文字を除いたテキストを渡して OnSubmit を呼び出します。処理を実行したかどうかを返します。

```go
func (p *PromptInput) Value() string
```

Value は、前後の空白文字を含め、入力されたままの下書きを返します。

この API をターミナルで参照するには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPromptInput` を実行します。
