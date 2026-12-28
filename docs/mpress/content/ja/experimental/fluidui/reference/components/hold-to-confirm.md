---
title: "長押しで確認"
description: "長押しで確認ボタンは、破壊的な操作を保護します。ユーザーは、ポインターまたはEnterキーかSpaceキーで、進行状況の塗りつぶしが完了するまでボタンを押し続ける必要があります。途中で離すとキャンセルされます。"
slug: "experimental/fluidui/reference/components/hold-to-confirm"
sourcePath: "experimental/fluidui/reference/components/hold-to-confirm.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark" alt="赤いDelete projectボタンと、その下のPress and hold to deleteと書かれた一行" width="263" height="137">
<img src="/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light" alt="赤いDelete projectボタンと、その下のPress and hold to deleteと書かれた一行" width="263" height="137">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは`Element`を返します。これは、ウィンドウのツリーで受け付けられる任意の場所に配置できます。

```go
func holdToConfirmExample() fluidui.Element {
	status := fluidui.NewText("Press and hold to delete", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewHoldToConfirm("Delete project", fluidui.HoldToConfirmProps{
			Variant:   fluidui.Destructive,
			Duration:  1500 * time.Millisecond,
			OnConfirm: func() { status.Widget.Text = "Project deleted" },
			OnCancel:  func() { status.Widget.Text = "Released too soon, nothing deleted" },
		}),
		status)
}
```

## API

### NewHoldToConfirm

```go
func NewHoldToConfirm(text string, props HoldToConfirmProps) Element
```

NewHoldToConfirmは、長押しで確認する動作を持つコンパクトなボタンを作成します。ボタンは表示テキストをアクセシブル名として保持し、ポインター、キーボード、支援技術による操作の手順を追加します。

生成される状態は内部のものです。Elementは一度だけマウントし、コントローラーのメソッドはUIゴルーチンで呼び出してください。\*HoldToConfirmにアクセスするには、Intoを使います。

### HoldToConfirmProps

```go
type HoldToConfirmProps struct {
	Variant     Variant
	Disabled    bool
	Duration    time.Duration
	Description string
	OnConfirm   func()
	OnCancel    func()
}
```

HoldToConfirmPropsは、押し続けた後にのみ完了する、破壊的な操作や重大な結果をもたらす操作を設定します。

Durationの既定値は1.5sです。ゼロまたは負の値を指定すると既定値が選択され、正の値はそのまま使われます。OnConfirmは、指定した時間が経過した後に、長押しごとに一度だけ実行されます。OnCancelは、完了前にポインターが離れるかコントロールの外に出た場合、対応するキーが離された場合、フォーカスが移動した場合、またはコントロールが無効、非表示、読み込み中になった場合に、一度だけ実行されます。

Descriptionは、アクセシブルな説明を上書きします。生成される説明では、長押しの時間とキャンセル時の動作の両方が説明されます。

### HoldToConfirm

```go
type HoldToConfirm struct {
	// contains filtered or unexported fields
}
```

HoldToConfirmは、保持されるアクションです。Elementがこれをマウントします。ProgressとHoldingは、アプリケーションやテスト向けに現在の状態を公開します。ポインターによる押下とキーボードによる押下は同じUI.AnimationTimeクロックを共有するため、どちらも設定した時間ちょうどで完了します。

ポインター: コントロールの内側で押し続けます。範囲の外に出るか、途中で離すとキャンセルされます。キーボード: フォーカスを合わせてEnterキーまたはSpaceキーを押し続けます。対応するキーを離すとキャンセルされます。フォーカスの喪失、無効化、祖先要素の非表示でもキャンセルされます。

視覚的なフィードバックとして、押している間はボタンが左から右へ塗りつぶされ、経過した割合が表示されます。UI.ReducedMotionが有効な場合、塗りつぶしは連続的に動く代わりに八分割の段階で切り替わりますが、長押しの時間と完了のしきい値は変わりません。キャンセルされた長押しのたびに、短い"Cancelled"状態が続きます。支援技術による操作は、同じ長押しタイマーを迂回せずに開始します。

#### メソッド

```go
func (h *HoldToConfirm) Holding() bool
```

Holdingは、ポインターまたはキーボードによる長押しが現在有効かどうかを返します。

```go
func (h *HoldToConfirm) Progress() float64
```

Progressは、現在の長押しの割合を\[0, 1]の範囲で返します。操作が確定すると一に達し、離した後やキャンセルの後にゼロに戻ります。

```go
func (h *HoldToConfirm) Root() *Widget
```

Rootは、保持されているボタンウィジェットを返します。

このAPIをターミナルで読むには、`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoldToConfirm`を実行します。名前には、上記のいずれかを指定できます。
