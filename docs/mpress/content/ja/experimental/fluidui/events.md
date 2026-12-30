---
title: "イベントとアクション"
description: "クリック、変更、キー入力に応答し、時間のかかる処理を UI スレッド外で実行して、エラーを報告します。"
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

ユーザーに応答する方法は 2 つあります。`OnClick` などのハンドラーは UI スレッド上ですぐに実行されます。`Do` に渡したアクションは順番を待ち、UI スレッド外で実行されます。

| | 実行場所 | 用途 |
| --- | --- | --- |
| `OnClick`、`OnChange`、`OnCommit` | UI スレッド | すぐ終わる変更：プロパティの設定、何かを開く処理 |
| `Do`、`DoWith` | ウィンドウのアクションキュー | ブロックする可能性がある処理：ファイルの保存、サービスの呼び出し |

UI スレッドはウィンドウを描画し、入力を処理します。ハンドラーがブロックすると、ウィンドウは応答しなくなります。

## ハンドラー

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` は `func()` を受け取ります。
- `OnChange` は値が変わるたびに実行されます。コントロールに合わせて、`func(string)`、`func(bool)`、または `func(float64)` を受け取ります。タブは `func(string)`、アコーディオンは `func([]string)` を受け取ります。それ以外の型の関数を指定すると、ほとんどのコントロールで panic が発生します。
- `OnCommit` は編集が終了したときに実行されます。たとえば、単一行フィールドで Enter を押したときや、スライダーを放したときです。
- 一部の要素には、`OnScroll`、`OnOpenChange`、`OnFileDrop` など、要素固有のハンドラーがあります。リストには `OnRow` があります。`OnFileDrop` と `OnRow` はアクションキューで実行されます。

ハンドラーは、**バインディングが新しい値を書き込む**前に実行されます。`OnChange` では引数を使用してください。同じコントロールにバインドされたプロパティには、まだ古い値が保持されています。アクションは書き込み後に実行されるため、新しい値を読み取ります。

## アクション

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` は、コントロールが操作されたときに関数を実行します。たとえば、ボタンのクリック、単一行フィールドでの Enter、スライダーを放す操作、チェックボックス、スイッチ、セレクトなどの変更です。テキスト行など、実行対象のない要素に指定するとエラーになります。

- 各ウィンドウにはキューが 1 つあります。アクションは発生順に 1 つずつ実行されます。時間のかかるアクションでもウィンドウは応答し続けますが、後続のアクションは待機します。
- アクションが 10 秒後も実行中の場合、「処理中です」というトーストが表示されます。アクションはそのまま続行されます。
- 256 個のアクションが待機している場合、新しいアクションは拒否されます。

アクションは実行時に値を読み取るため、その時点ではユーザーが別の内容を入力している可能性があります。`DoWith` は、ボタンが押された時点の値を受け取ります。

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## UI に戻る

アクションや任意の goroutine から画面上の表示を変更するには、プロパティを設定します。あとはバインディングが処理します。

フォーカスの移動など、プロパティでは表現できない操作には `Post` を使用します。これは UI スレッド上で関数を実行し、どの goroutine からでも呼び出せます。

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

ウィンドウが閉じた後、`Post` は `false` を返します。

### コードからウィンドウにアクセスする

`ui` はウィンドウの `*fluidui.UI` です。`window.WithView` は、ウィンドウが表示される前にそれを渡します。

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

各ウィンドウにはそれぞれ固有のものがあるため、ウィンドウごとに別の変数を用意してください。

## エラー

アクションからエラーを返すと、エラーのテキストとともに「処理に失敗しました」というタイトルのトーストがユーザーに表示されます。後続のアクションは引き続き実行されます。アクションで発生した panic も同じ方法で報告されます。

失敗を独自に処理するには、`OnActionError` を設定します。ユーザーへの通知が完了したことを示すには `true` を返し、トーストを表示したままにするには `false` を返します。ウィンドウが表示される前に設定してください。

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

これはどの goroutine でも実行される可能性があるため、その中ではプロパティの設定または `Post` のみを行ってください。10 秒後の報告も受け取ります。どちらの報告かは `errors.Is(failure, fluidui.ErrActionStalled)` で判別できます。

`OnClick` などのハンドラーは何も返しません。そこで発生した失敗はプロパティを使って表示してください。

独自に起動した goroutine など、アクションではない処理でも、どの goroutine からでも安全に使用できる `ReportError` を使って同じ方法でエラーを報告できます。[コードからウィンドウにアクセスする](#heading-2)で取得した `ui` が、ウィンドウの UI です。

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## キーボードショートカット

独自のコードを実行するショートカットを設定するには、ウィンドウのオプションに `KeyBindings` を追加します。

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "form", Width: 420, Height: 220,
	Content: content,
	KeyBindings: map[string]func(application.Window){
		"CmdOrCtrl+S": func(application.Window) {
			ui.Post(func() {
				ui.Enqueue(fluidui.Action{Name: "save", Run: save})
			})
		},
	},
})
```

キーバインディングは UI スレッドではなく、独自の goroutine で実行されます。`Enqueue` は `Do` と同じキューに処理を追加しますが、UI スレッド上で呼び出す必要があるため、`Post` を使用しています。`app.KeyBinding` とメニューアクセラレーターも使用できます。フィールドに入力中のキーは、そのフィールドに委ねられます。

`UI.OnKey` は、ウィンドウのキーバインディングより先に、UI スレッド上でキーを受け取ります。キーを処理した場合は `true` を返します。`window.WithView` で設定してください。

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

開いているメニューやダイアログが最初にキーを受け取り、そのキーを処理するフォーカス中のウィジェットも先に受け取ります。Enter や Backspace などのキーに対して `true` を返すと、そのキーはフォーカス中のフィールドには渡されません。

## Wails イベント

FluidUI ウィンドウでは、表示内容の変更にイベントは必要ありません。プロパティがその役割を担います。それでも、通常の Wails アプリケーションと同様に、ウィンドウ外で発生する処理には Wails イベントを使用できます。`app.Event.On` はサービス、別のウィンドウ、または Web ページからのカスタムイベントを受け取り、`OnWindowEvent` はフォーカスなど、そのウィンドウ自体のイベントを受け取ります。

```go
status := fluidui.NewProperty("Waiting")

app.Event.On("sync-finished", func(e *application.CustomEvent) {
	status.Set("Synced")
})

w := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title:   "events",
	Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(status) }),
})
w.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) {
	status.Set("Focused")
})
```

コールバックは UI スレッドではなく独自の goroutine で実行されるため、ここで示すように、その中でプロパティを設定するか、`Post` を使用してください。他へ通知するには、アクションまたはハンドラーから `app.Event.Emit("name", data)` を呼び出します。同じアプリケーション内の Web ウィンドウもイベントを受け取ります。[Web ウィンドウと FluidUI ウィンドウを併用する](/experimental/fluidui/windows/#web-and-fluidui-windows-together)を参照してください。

## 長時間の処理、進捗、キャンセル

`fluidui.Job` は、キャンセル可能で進捗を表示する長時間の処理をアクションとして実行します。`job.Run` は `Do` 用のアクションを作成します。処理には、`job.Cancel` によって終了する `context.Context` と、0 から 1 の範囲で `job.Progress` を設定する関数が渡されます。実行中は `job.Running` が true になります。両方をバインドしてください。

キャンセルボタンでは必ず `OnClick` を使用してください。アクションを使用すると、停止対象の処理より後ろでキューの順番を待つことになります。コンテキストのエラーを返すことでキャンセルにより停止した処理は失敗ではないため、トーストは表示されません。

このプログラムはファイルのエクスポートを模擬します。失敗する様子を確認するには、先にチェックボックスをオンにしてください。

<!-- compile: events -->
```go
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const failBox = "fail"

func main() {
	job := fluidui.NewJob()
	fail := fluidui.NewProperty(false)
	status := fluidui.NewProperty("Ready")
	idle := fluidui.Computed(job.Running, func(b bool) bool { return !b })

	export := job.Run(func(ctx context.Context, progress func(float64)) error {
		status.Set("Exporting")
		const steps = 20
		for step := 1; step <= steps; step++ {
			select {
			case <-ctx.Done():
				status.Set("Cancelled")
				return ctx.Err()
			case <-time.After(200 * time.Millisecond): // the slow part
			}
			if step == steps/2 && fail.Get() {
				status.Set("Failed")
				return errors.New("the disk is full")
			}
			progress(float64(step) / steps)
		}
		status.Set("Exported")
		return nil
	})

	exporter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(status).FontSize(24),
			fluidui.NewProgress(0).BindNumber(job.Progress).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Export").BindEnabled(idle).Do(export),
				fluidui.Button("Cancel").Variant(fluidui.Outline).BindEnabled(job.Running).
					OnClick(job.Cancel),
			).Gap(8),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(failBox).BindChecked(fail),
				fluidui.NewLabel("Make it fail").For(failBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "export",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "export", Width: 420, Height: 260,
		Content: window.Content(exporter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- 処理は UI スレッド外で実行されるため、待機中もウィンドウは応答し続けます。
- 実行中は、`job.Running` が **キャンセル** を有効にし、`idle` が **エクスポート** を無効にします。
- 処理は `select` で待機するため、次のステップを待たずにキャンセルを即座に検知します。
- 返されたエラーはトーストとして表示されます。キャンセルは表示されません。

ジョブはアクションであるため、実行中はウィンドウの後続アクションが待機し、10 秒後には「処理中です」というトーストでそのことが通知されます。このため、`idle` は **エクスポート** を無効にします。もう一度押すとキューで待機し、最初の処理が終わった後に再度エクスポートされるためです。ウィンドウを閉じても処理はキャンセルされません。停止させる必要がある場合は、ウィンドウが閉じるときに `job.Cancel` を呼び出してください。

他のアクションを待たせるべきでない処理は、`OnClick` から起動した独自の goroutine で実行できます。エラーは前述のように `ReportError` で報告してください。

次へ：[リスト、フォーム、データ](/experimental/fluidui/notes-app/)
