---
title: "通知"
description: "通知は、タイトル、説明、閉じるためのコントロールを備えたメッセージカードです。重大度ごとに固有の色とシンボルが割り当てられるため、色だけに依存しません。"
slug: "experimental/fluidui/reference/components/notification"
sourcePath: "experimental/fluidui/reference/components/notification.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/notification-dark.webp?theme=dark" alt="縦に並んだ3枚の通知カード。それぞれにシンボルと閉じるボタンがあり、情報として「更新の準備ができました」、成功として「アップロードが完了しました」、警告として「ストレージが残りわずかです」と表示されています" width="644" height="390">
<img src="/assets/fluidui/reference/notification-light.webp?theme=light" alt="縦に並んだ3枚の通知カード。それぞれにシンボルと閉じるボタンがあり、情報として「更新の準備ができました」、成功として「アップロードが完了しました」、警告として「ストレージが残りわずかです」と表示されています" width="644" height="390">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは`Element`を返します。これは、ウィンドウツリーでこの型を受け取る任意の場所に配置できます。

```go
func notificationExample() fluidui.Element {
	status := fluidui.NewText("Nothing dismissed yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Update ready", Description: "Restart to finish installing version 3.2.",
			Severity:  fluidui.ToneInfo,
			OnDismiss: func() { status.Widget.Text = "Dismissed" }}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Upload finished", Description: "12 photos were added to Holiday.", Severity: fluidui.ToneSuccess}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Storage almost full", Description: "You have used 95% of your space.", Severity: fluidui.ToneWarning}),
		status)
}
```

## API

### NewNotification

```go
func NewNotification(props NotificationProps) Element
```

NewNotificationは、処理結果をインラインで示す通知です。重大度を表すシンボルと、通知を閉じるボタンを備えています。表示されたままになるAlertとは異なり、閉じることができます。Dismissはレイアウトとヒットテストから通知を非表示にし、通常のボタン操作によってOnDismissを1回呼び出します。

### NotificationProps

```go
type NotificationProps struct {
	Title, Description string
	Severity           Tone
	OnDismiss          func()
}
```

NotificationPropsは、通知に表示する内容を定義します。Severityには、ToneInfo（ゼロ値も情報として解釈されます）、ToneSuccess、ToneWarning、またはエラーを表すToneDestructiveを指定します。重大度は固有の色とシンボルで表示されるため、色だけに依存しません。

### Tone

```go
type Tone string
```

Toneは、コンポーネントのVariantとは独立した名前付きの色です。たとえば、Successバッジ、Warningアラート、Purpleトグル、Mutedテキストに使用します。各トーンには明るい値と暗い値があり、アクティブなテーマから選択されます。独自の色を使用するにはElement.Colorを使用します。

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructiveは、各スキンのライトモードとダークモードでDestructiveボタンに使用される、テーマの破壊的操作用の色です。失敗したタスクのStatusDotなど、エラー状態に使用します。Variant Destructiveを指定すればコントロールがすでにこの外観になるため、Tonesには含まれていません。

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMutedは、各スキンのライトモードとダークモードで使用される、テーマの控えめなテキスト色です。テキストとタイポグラフィ向けであり、コントロールに適用するアクセント色はありません。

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

このAPIをターミナルで読むには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNotification`を実行します。
