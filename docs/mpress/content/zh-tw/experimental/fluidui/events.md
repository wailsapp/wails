---
title: "事件與動作"
description: "回應點擊、變更和按鍵，在 UI 執行緒之外執行耗時工作，並回報錯誤。"
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

回應使用者有兩種方式。像`OnClick`這樣的處理常式會立即在 UI 執行緒上執行。提供給`Do`的動作則會排隊等候，並在 UI 執行緒之外執行。

| | 執行位置 | 適用情境 |
| --- | --- | --- |
| `OnClick`、`OnChange`、`OnCommit` | UI 執行緒 | 快速變更：設定屬性、開啟項目 |
| `Do`、`DoWith` | 視窗的動作佇列 | 可能造成阻塞的工作：儲存檔案、呼叫服務 |

UI 執行緒負責繪製視窗及處理輸入。處理常式若造成阻塞，視窗就會凍結。

## 處理常式

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick`接受一個`func()`。
- 每當值變更時，`OnChange`就會執行。它會依控制項接受`func(string)`、`func(bool)`或`func(float64)`。分頁接受`func(string)`，手風琴元件則接受`func([]string)`。在大多數控制項上，任何其他型別的函式都會引發 panic。
- 編輯結束時會執行`OnCommit`：例如在單行欄位中按 Enter，或放開滑桿時。
- 有些元素有自己的處理常式，例如`OnScroll`、`OnOpenChange`和`OnFileDrop`。清單具有`OnRow`。`OnFileDrop`和`OnRow`會在動作佇列上執行。

處理常式會在**繫結寫入新值**執行。在`OnChange`中，請使用引數。繫結至同一控制項的屬性仍保有舊值。動作會在寫入後執行，因此讀取到的是新值。

## 動作

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

使用控制項時，`Do`會執行其函式：例如按一下按鈕、在單行欄位中按 Enter、放開滑桿，或變更核取方塊、開關、選取元件等。若元素沒有可執行動作的操作（例如一行文字），便會發生錯誤。

- 每個視窗都有一個佇列。動作會依發生順序逐一執行。耗時動作不會凍結視窗，但排在後面的動作必須等待。
- 動作執行超過10秒後，會顯示「仍在處理」的快顯通知。動作仍會繼續執行。
- 有256個動作正在等待時，新的動作會遭到拒絕。

動作會在執行時讀取值，此時使用者可能已輸入其他內容。`DoWith`會取得按下按鈕當下的值：

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## 回到 UI

若要從動作或任何 goroutine 變更畫面上的內容，請設定屬性。其餘工作會由繫結完成。

若要執行屬性無法表達的操作（例如移動焦點），請使用`Post`。它會在 UI 執行緒上執行函式，而且可從任何 goroutine 呼叫：

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

視窗關閉後，`Post`會傳回`false`。

### 從程式碼存取視窗

`ui`是視窗的`*fluidui.UI`。`window.WithView`會在視窗顯示前將它交給您：

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

每個視窗都有自己的執行個體，因此請為每個視窗使用各自的變數。

## 錯誤

從動作傳回錯誤時，使用者會看到標題為「操作失敗」且包含錯誤文字的快顯通知。後續動作仍會執行。動作引發 panic 時也會以相同方式回報。

若要自行處理失敗，請設定`OnActionError`；已通知使用者時傳回`true`，若要保留快顯通知則傳回`false`。請在視窗顯示前設定：

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

它可能在任何 goroutine 上執行，因此其中只能設定屬性或使用`Post`。它也會收到10秒後的回報；`errors.Is(failure, fluidui.ErrActionStalled)`會指出是哪一種回報。

像`OnClick`這樣的處理常式不會傳回任何內容。請透過屬性顯示其失敗。

不是動作的工作（例如您自行建立的 goroutine）也能以相同方式使用`ReportError`回報錯誤；從任何 goroutine 呼叫它都很安全。`ui`是視窗的 UI，取得方式請參閱[從程式碼存取視窗](#heading-2)：

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## 鍵盤快速鍵

若要讓快速鍵執行您自己的程式碼，請將`KeyBindings`加入視窗選項：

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

按鍵繫結會在自己的 goroutine 上執行，而非 UI 執行緒。`Enqueue`會將工作放入與`Do`相同的佇列，且必須從 UI 執行緒呼叫，因此需要使用`Post`。`app.KeyBinding`和選單快速鍵也可使用。若正在欄位中輸入按鍵，則會交由該欄位處理。

`UI.OnKey`會在 UI 執行緒上先於視窗的按鍵繫結收到按鍵。處理完按鍵後，請傳回`true`。請在`window.WithView`中設定：

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

已開啟的選單或對話方塊會先收到按鍵，能處理該按鍵且具有焦點的小工具也是如此。對 Enter 或 Backspace 等按鍵傳回`true`，會使具有焦點的欄位無法收到該按鍵。

## Wails 事件

FluidUI 視窗不需要透過事件變更顯示內容，使用屬性即可。Wails 事件仍可用於處理視窗之外發生的事情，就像任何 Wails 應用程式一樣。`app.Event.On`會接收來自服務、其他視窗或網頁的自訂事件，而`OnWindowEvent`會接收視窗本身的事件，例如取得焦點：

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

回呼會在自己的 goroutine 上執行，而非 UI 執行緒，因此請像這裡一樣在其中設定屬性，或使用`Post`。若要通知其他接收者，請從動作或處理常式呼叫`app.Event.Emit("name", data)`。同一應用程式中的 Web 視窗也會收到事件：請參閱[並用 Web 與 FluidUI 視窗](/experimental/fluidui/windows/#web-and-fluidui-windows-together)。

## 耗時工作、進度與取消

`fluidui.Job`會將耗時工作當作可取消的動作執行，並顯示完成進度。`job.Run`會建立供`Do`使用的動作。您的工作會取得一個由`job.Cancel`結束的`context.Context`，以及一個用來設定`job.Progress`的函式，其值範圍為0到1。執行期間`job.Running`為 true。請繫結這兩者。

取消按鈕必須使用`OnClick`。若使用動作，它會排在原本要停止的工作後方等待。工作若因取消而停止並傳回 context 的錯誤，不算失敗，因此不會顯示快顯通知。

這個程式會模擬匯出檔案。請先勾選方塊以查看失敗情形。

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

- 工作會在 UI 執行緒之外執行，因此可以等待，而視窗仍會保持回應。
- 執行期間，`job.Running`會啟用**取消**，而`idle`會停用**匯出**。
- 工作會使用`select`等待，因此能立即察覺取消，而不必等到下一個步驟之後。
- 傳回的錯誤會成為快顯通知。取消則不會。

作業是一個動作，因此執行期間，視窗的後續動作必須等待；十秒後還會顯示「仍在處理」的快顯通知。這就是`idle`會停用**匯出**的原因：若再次按下，第二個動作會在佇列中等待，並於第一個完成後再次匯出。關閉視窗不會取消工作；若工作應該停止，請在視窗關閉時呼叫`job.Cancel`。

不應阻擋其他動作的工作，可以放入您自己的 goroutine，並從`OnClick`啟動。如上所述，請使用`ReportError`回報其錯誤。

下一篇：[清單、表單與資料](/experimental/fluidui/notes-app/)
