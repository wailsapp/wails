---
title: "イベントとアクション"
description: "クリック、変更、キー入力に応答し、時間のかかる処理を UI スレッド外で実行して、エラーを報告します。"
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

ユーザーに応答する方法は 2 つあります。`OnClick` などのハンドラーは、UI スレッド上ですぐに実行されます。`Do` に渡したアクションは、順番を待って UI スレッド外で実行されます。

| | 実行場所 | 用途 |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | UI スレッド | 短時間で終わる変更：プロパティの設定、何かを開く処理 |
| `Do`, `DoWith` | ウィンドウのアクションキュー | ブロックする可能性がある処理：ファイルの保存、サービスの呼び出し |

UI スレッドはウィンドウを描画し、入力を処理します。ハンドラーがブロックすると、ウィンドウは応答しなくなります。

## ハンドラー

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` は `func()` を受け取ります。
- `OnChange` は値が変わるたびに実行されます。コントロールに応じて、`func(string)`、`func(bool)`、または `func(float64)` を受け取ります。タブは `func(string)`、アコーディオンは `func([]string)` を受け取ります。それ以外の型の関数を渡すと、ほとんどのコントロールでパニックが発生します。
- `OnCommit` は編集の終了時に実行されます。たとえば、単一行フィールドで Enter を押したときや、スライダーを放したときです。
- 一部の要素には、`OnScroll`、`OnOpenChange`、`OnFileDrop` など、固有のハンドラーがあります。リストには `OnRow` があります。`OnFileDrop` と `OnRow` はアクションキューで実行されます。

ハンドラーは、バインディングが新しい値を書き込む**前に**実行されます。`OnChange` では引数を使用してください。同じコントロールにバインドされたプロパティには、まだ古い値が保持されています。アクションは書き込み後に実行されるため、新しい値を読み取ります。

## アクション

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` は、コントロールが操作されたときに関数を実行します。たとえば、ボタンのクリック、単一行フィールドでの Enter、スライダーを放す操作、チェックボックス、スイッチ、選択コントロールなどの変更です。テキスト行のように、実行できる操作がない要素に指定するとエラーになります。

- 各ウィンドウにはキューが 1 つあります。アクションは発生順に 1 つずつ実行されます。時間のかかるアクションでもウィンドウは応答し続けますが、後続のアクションは待機します。
- アクションが 10 秒を超えて実行中の場合、「処理中」のトーストが表示されます。アクションはそのまま続行されます。
- 256 個のアクションが待機している場合、新しいアクションは拒否されます。

アクションは実行時に値を読み取ります。その時点では、ユーザーがすでに別の内容を入力している可能性があります。`DoWith` は、ボタンが押された時点の値を受け取ります。

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## UI に戻る

アクションや任意の goroutine から画面上の内容を変更するには、プロパティを設定します。残りはバインディングが処理します。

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

ウィンドウごとに固有のものなので、各ウィンドウに個別の変数を用意してください。

## エラー

アクションからエラーを返すと、エラーのテキストとともに「処理に失敗しました」というタイトルのトーストがユーザーに表示されます。後続のアクションは引き続き実行されます。アクションで発生したパニックも同じ方法で報告されます。

失敗を自分で処理するには `OnActionError` を設定し、ユーザーへの通知が完了したことを示す `true` を返します。トーストを表示するには `false` を返します。ウィンドウが表示される前に設定してください。

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

これは任意の goroutine で実行される可能性があるため、その中ではプロパティの設定または `Post` のみを行ってください。10 秒後の報告も受け取ります。どちらの報告かは `errors.Is(failure, fluidui.ErrActionStalled)` で判別できます。

`OnClick` などのハンドラーは何も返しません。ハンドラーの失敗はプロパティを使って表示してください。

独自に開始した goroutine など、アクションではない処理でも、どの goroutine からでも安全に呼び出せる `ReportError` を使って、同じ方法でエラーを報告できます。`ui` はウィンドウの UI です。詳細は [コードからウィンドウにアクセスする](#heading-2) を参照してください。

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## キーボードショートカット

独自のコードを実行するショートカットを作成するには、ウィンドウのオプションに `KeyBindings` を追加します。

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

キーバインディングは UI スレッド上ではなく、専用の goroutine で実行されます。`Enqueue` は `Do` と同じキューに処理を追加しますが、UI スレッド上で呼び出す必要があるため、`Post` を使用しています。`app.KeyBinding` とメニューアクセラレーターも使用できます。フィールドへの入力中に押されたキーは、そのフィールドに委ねられます。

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

開いているメニューやダイアログが最初にキーを受け取ります。フォーカスされているウィジェットがそのキーを処理する場合も同様です。Enter や Backspace などのキーに対して `true` を返すと、フォーカスされているフィールドにはそのキーが渡りません。

## 長時間の処理、進行状況、キャンセル

`fluidui.Job` は、長時間かかる処理をキャンセル可能なアクションとして実行し、その進捗を表示します。`job.Run` は `Do` 用のアクションを作成します。処理には、`job.Cancel` が終了させる `context.Context` と、0 から 1 までの `job.Progress` を設定する関数が渡されます。実行中は `job.Running` が true になります。両方をバインドしてください。

キャンセルボタンでは、必ず `OnClick` を使用してください。アクションを使用すると、停止対象の処理より後ろでキュー内の順番を待つことになります。キャンセルされたためにコンテキストのエラーを返して停止した処理は失敗とは見なされないため、トーストは表示されません。

このプログラムはファイルのエクスポートを模擬します。先にチェックボックスをオンにすると、失敗する様子を確認できます。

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

- 処理は UI スレッド外で実行されるため、待機している間もウィンドウは応答を維持します。
- `job.Running` は、処理の実行中に **キャンセル** を有効にし、`idle` は **エクスポート** を無効にします。
- 処理は `select` を使って待機するため、次のステップまで待たず、キャンセルを即座に検知します。
- 返されたエラーはトーストとして表示されます。キャンセルの場合は表示されません。

ジョブはアクションであるため、実行中はそのウィンドウの後続アクションが待機し、10 秒が経過すると「処理中」というトーストでそのことが通知されます。そのため、`idle` は **エクスポート** を無効にします。もう一度押すと、その操作はキューで待機し、最初のエクスポートが完了した後に再度エクスポートされるためです。ウィンドウを閉じても処理はキャンセルされません。処理を停止する必要がある場合は、ウィンドウを閉じるときに `job.Cancel` を呼び出してください。

ほかのアクションを滞らせるべきではない処理は、`OnClick` から開始する独自の goroutine で実行できます。そのエラーは、前述のように `ReportError` で報告してください。

次へ：[リスト、フォーム、データ](/experimental/fluidui/notes-app/)
