---
title: "推論"
description: "推論行には、モデルが回答する前に考えた内容が表示されます。この行は折りたたむことができ、モデルがまだ思考中の場合は「思考中」と表示され、シマー効果が適用されます。"
slug: "experimental/fluidui/reference/components/reasoning"
sourcePath: "experimental/fluidui/reference/components/reasoning.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/reasoning-dark.webp?theme=dark" alt="2つの推論行：2段落の Markdown を表示する展開された「思考」行と、まだ実行中の「思考中」行" width="796" height="249">
<img src="/assets/fluidui/reference/reasoning-light.webp?theme=light" alt="2つの推論行：2段落の Markdown を表示する展開された「思考」行と、まだ実行中の「思考中」行" width="796" height="249">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーでこれを受け取れる任意の場所に配置できます。

```go
func reasoningExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewReasoning(fluidui.ReasoningProps{
			Open: true,
			Text: "The user wants the **defaults** applied before the file is read.\n\nThe loader zeroes the struct, so the defaults are lost. I'll apply them first, then decode.",
		}),
		// An active row says "Thinking" and shimmers until you set it inactive.
		fluidui.NewReasoning(fluidui.ReasoningProps{Active: true, Text: "Let me check the tests"}))
}
```

## API

### NewReasoning

```go
func NewReasoning(props ReasoningProps) Element
```

NewReasoning は、エージェントのタイムラインにモデルの推論を表示する行です。閉じているときは1行で表示されます。内容は、脳のアイコン、Active の間はシマー効果付きの「思考中」（完了後は「思考」）、プレーンな淡色テキストで表示される推論の冒頭部分（収まる長さに省略）、およびシェブロンです。ポインター、Enter、または Space で開くと、ラベルの下に推論が Markdown として淡色で表示されます。長い推論は上限のある高さを超えるとスクロールできます。Active かつ開いている間は、読者が内容を読むために上へスクロールしていない限り、最新のテキストが表示範囲内に維持されます。BindOpen で開閉できます。\*Reasoning にアクセスするには Into を使用します：

	var thought *fluidui.Reasoning
	fluidui.NewReasoning(fluidui.ReasoningProps{Active: true}).Into(&thought)
	// as deltas stream in
	thought.AppendText(delta)
	// when the model stops thinking
	thought.SetActive(false)

### ReasoningProps

```go
type ReasoningProps struct {
	Text         string
	Active, Open bool
	OnOpenChange func(bool)
}
```

ReasoningProps は Reasoning 行を構成します。Text は Markdown 形式のモデルの推論です。Active は、モデルがまだ思考中であることを示します。この場合、行には「思考中」と表示され、シマー効果が適用されます。Active でなくなると「思考」と表示されます。Open は、行を開いた状態で開始します。OnOpenChange は、ユーザーが行を開閉したときに呼び出されます。

### Reasoning

```go
type Reasoning struct {
	// contains filtered or unexported fields
}
```

Reasoning は、エージェントのタイムラインにモデルの思考内容を表示するものです。通常は控えめな1行で表示され、開くと内容全体を確認できます。

#### メソッド

```go
func (c *Reasoning) Active() bool
```

Active は、モデルがまだ思考中かどうかを返します。

```go
func (c *Reasoning) AppendText(delta string)
```

AppendText は、モデルが推論をストリーミングする際に、その差分を推論の末尾へ追加します。

```go
func (c *Reasoning) Open() bool
```

Open は、行に推論全体が表示されているかどうかを返します。

```go
func (c *Reasoning) Root() *Widget
```

Root は、行の折りたたみ可能なウィジェットを返します。

```go
func (c *Reasoning) SetActive(active bool)
```

SetActive は、モデルがまだ思考中かどうかを設定します。思考中の場合はシマー効果付きの「思考中」、そうでない場合は「思考」と表示されます。非アクティブな行はフレームを要求しません。

```go
func (c *Reasoning) SetOpen(open bool)
```

SetOpen は、ユーザーが操作した場合と同じように行を開閉するため、OnOpenChange が呼び出されます。

```go
func (c *Reasoning) SetText(text string)
```

SetText は推論を置き換えます。

```go
func (c *Reasoning) Text() string
```

Text は Markdown 形式の推論を返します。

ターミナルでこの API を読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewReasoning` を実行します。
