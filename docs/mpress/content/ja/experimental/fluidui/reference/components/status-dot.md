---
title: "ステータスドット"
description: "ステータスドットは、対象が実行中、正常、失敗、オフラインのいずれであるかを示す、小さな色付きの点です。色だけでは十分でないため、Labelでスクリーンリーダー向けに状態を示し、ツールチップとしても表示します。"
slug: "experimental/fluidui/reference/components/status-dot"
sourcePath: "experimental/fluidui/reference/components/status-dot.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/status-dot-dark.webp?theme=dark" alt="色付きの点とラベルからなる4行：Build runningは琥珀色、Tests passedは緑色、Deploy failedは赤色、Agent offlineは灰色の点" width="191" height="191">
<img src="/assets/fluidui/reference/status-dot-light.webp?theme=light" alt="色付きの点とラベルからなる4行：Build runningは琥珀色、Tests passedは緑色、Deploy failedは赤色、Agent offlineは灰色の点" width="191" height="191">
</figure>

## 例

これは、上の画像を描画したコードです。`Element`を返すため、ウィンドウのツリーでそれを受け取れる任意の場所に配置できます。

```go
func statusDotExample() fluidui.Element {
	dot := func(id string, props fluidui.StatusDotProps, label string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewStatusDot(props).ID(id), fluidui.NewText(label, fluidui.TextProps{}).ID(id+"-label")).ID(id + "-row")
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10},
		dot("running", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}, "Build running"),
		dot("passed", fluidui.StatusDotProps{Tone: fluidui.ToneSuccess, Label: "Passed"}, "Tests passed"),
		dot("failed", fluidui.StatusDotProps{Tone: fluidui.ToneDestructive, Label: "Failed"}, "Deploy failed"),
		dot("offline", fluidui.StatusDotProps{Tone: fluidui.ToneMuted, Label: "Offline"}, "Agent offline"))
}
```

## API

### NewStatusDot

```go
func NewStatusDot(props StatusDotProps) Element
```

NewStatusDotは、props.Toneで色付けされる直径8pxの円形インジケーターです。対象となるテキストの横で、行の交差軸方向の中央に自動配置されます。Intoを使用すると、その\*StatusDotにアクセスできます。

	var agent *fluidui.StatusDot
	fluidui.FlexRow(
		fluidui.NewStatusDot(fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}).Into(&agent),
		fluidui.Text("Claude Code"),
	).Gap(8)
	// when it finishes
	agent.SetPulse(false)
	agent.SetTone(fluidui.ToneSuccess)

### StatusDotProps

```go
type StatusDotProps struct {
	Tone Tone
	// Pulse fades the dot in and out, for something in progress. With
	// reduced motion the dot stays solid.
	Pulse bool
	Label string
}
```

StatusDotPropsはStatusDotを設定します。Toneはその色です。実行中のエージェントにはPulseを指定したToneWarning、アイドル状態にはToneSuccess、エラーにはToneDestructive、オフラインにはToneMutedを使用します。ToneNoneも落ち着いた色になります。Labelは点が意味する内容であり、点自体には表示されません。アクセシブル名およびツールチップとして使用されます。Labelのない点は装飾です。

### Tone

```go
type Tone string
```

Toneは、Variantとは独立した、コンポーネント用の名前付きの色です。たとえば、Successバッジ、Warningアラート、Purpleトグル、Mutedテキストに使用します。各Toneには明るい値と暗い値があり、アクティブなテーマから選択されます。独自の色にはElement.Colorを使用してください。

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructiveは、各スキンのライトテーマとダークテーマにおける破壊的操作用の色で、Destructiveボタンに使用される色です。失敗したタスクのStatusDotなど、エラー状態に使用します。Variant Destructiveを指定すればコントロールがすでにその外観になるため、Tonesには含まれていません。

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMutedは、各スキンのライトテーマとダークテーマにおける、テーマの控えめなテキスト色です。テキストとタイポグラフィ用であり、コントロールに適用するアクセントはありません。

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

ターミナルでこのAPIを読むには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewStatusDot`を実行してください。
