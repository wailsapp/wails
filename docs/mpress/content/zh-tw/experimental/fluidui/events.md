---
title: "事件與動作"
description: "回應點擊、變更與按鍵，在 UI 執行緒之外執行耗時工作，並回報錯誤。"
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

回應使用者有兩種方式。像`OnClick`這樣的處理常式會立即在 UI 執行緒上執行。傳給`Do`的動作則會排隊等候，並在 UI 執行緒之外執行。

| | 執行位置 | 適用情境 |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | UI 執行緒 | 快速變更：設定屬性、開啟項目 |
| `Do`, `DoWith` | 視窗的動作佇列 | 可能阻塞的工作：儲存檔案、呼叫服務 |

UI 執行緒負責繪製視窗並處理輸入。阻塞的處理常式會使視窗凍結。

## 處理常式

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick`接受`func()`。
- 每當值變更時，`OnChange`就會執行。它會依控制項接受`func(string)`、`func(bool)`或`func(float64)`。分頁接受`func(string)`，手風琴元件則接受`func([]string)`。對大多數控制項而言，傳入任何其他型別的函式都會引發 panic。
- 編輯結束時會執行`OnCommit`：例如在單行欄位中按 Enter，或放開滑桿。
- 有些元素有自己的處理常式，例如`OnScroll`、`OnOpenChange`和`OnFileDrop`。清單具有`OnRow`。`OnFileDrop`和`OnRow`會在動作佇列上執行。

處理常式會在**繫結寫入新值**執行。在`OnChange`中，請使用引數。繫結至同一控制項的屬性仍保有舊值。動作會在寫入後執行，因此讀到的是新值。

## 動作

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

使用控制項時，`Do`會執行其函式：例如點擊按鈕、在單行欄位中按 Enter、放開滑桿，或變更核取方塊、開關、選取控制項等。若元素沒有可觸發動作的操作（例如一行文字），便會產生錯誤。

- 每個視窗都有一個佇列。動作會依發生順序逐一執行。耗時動作不會使視窗凍結，但排在它後面的動作必須等候。
- 動作執行超過10秒後，會顯示「仍在處理」快顯通知。動作仍會繼續執行。
- 有256個動作正在等候時，新的動作會遭到拒絕。

動作會在實際執行時讀取值，此時使用者可能已輸入其他內容。`DoWith`會取得按下按鈕當下的值：

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## 返回 UI

若要從動作或任何 goroutine 變更畫面內容，請設定屬性。其餘工作會由繫結完成。

若要進行屬性無法表達的操作（例如移動焦點），請使用`Post`。它會在 UI 執行緒上執行函式，而且可從任何 goroutine 呼叫：

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

視窗關閉後，`Post`會傳回`false`。

### 從程式碼存取視窗

`ui`是視窗的`*fluidui.UI`。`window.WithView`會在視窗顯示前將它交給你：

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

每個視窗都有自己的實例，因此請為每個視窗使用各自的變數。

## 錯誤

從動作傳回錯誤時，使用者會看到標題為「操作失敗」的快顯通知，其中包含錯誤文字。後續動作仍會執行。動作發生 panic 時，也會以相同方式回報。

若要自行處理失敗，請設定`OnActionError`；若已通知使用者，請傳回`true`。若要保留快顯通知，請傳回`false`。請在視窗顯示前完成設定：

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

它可能在任何 goroutine 上執行，因此只能在其中設定屬性或使用`Post`。它也會接收10秒的回報；`errors.Is(failure, fluidui.ErrActionStalled)`會指出回報的類型。

像`OnClick`這樣的處理常式不會傳回任何值。請透過屬性顯示其失敗。

## 鍵盤快速鍵

若要讓快速鍵執行自己的程式碼，請將`KeyBindings`加入視窗選項：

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

按鍵繫結會在自己的 goroutine 上執行，而非 UI 執行緒。`Enqueue`會將工作放入與`Do`相同的佇列，且必須從 UI 執行緒呼叫，因此需要`Post`。`app.KeyBinding`和選單快速鍵也同樣有效。若正在欄位中輸入按鍵，則會交由該欄位處理。

`UI.OnKey`會在 UI 執行緒上、視窗的按鍵繫結之前接收按鍵。處理完按鍵後，請傳回`true`。請在`window.WithView`中設定它：

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

開啟的選單或對話方塊會優先接收按鍵，能處理該按鍵且具有焦點的小工具也是如此。若針對 Enter 或 Backspace 等按鍵傳回`true`，就會讓具有焦點的欄位無法接收該按鍵。

## 長時間工作、進度與取消

動作執行期間，請隨進度設定屬性並繫結這些屬性。系統沒有內建取消功能：請從自己的程式碼檢查旗標，或取消`context.Context`。取消按鈕必須使用`OnClick`。若使用動作，它會排在要停止的工作之後等待。

這個程式會模擬匯出檔案。請先勾選方塊以查看失敗情形。

<!-- compile: events -->
```go
package main

import (
	"errors"
	"log"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const failBox = "fail"

func main() {
	busy, fail := fluidui.NewProperty(false), fluidui.NewProperty(false)
	done := fluidui.NewProperty(0.0)
	status := fluidui.NewProperty("Ready")
	idle := fluidui.Computed(busy, func(b bool) bool { return !b })
	var stop atomic.Bool

	export := func() error {
		stop.Store(false)
		busy.Set(true)
		defer busy.Set(false)
		done.Set(0)
		status.Set("Exporting")

		const steps = 20
		for step := 1; step <= steps; step++ {
			if stop.Load() {
				status.Set("Cancelled")
				return nil
			}
			time.Sleep(200 * time.Millisecond) // the slow part
			if step == steps/2 && fail.Get() {
				status.Set("Failed")
				return errors.New("the disk is full")
			}
			done.Set(float64(step) / steps)
		}
		status.Set("Exported")
		return nil
	}

	exporter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(status).FontSize(24),
			fluidui.NewProgress(0).BindNumber(done).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Export").BindEnabled(idle).Do(export),
				fluidui.Button("Cancel").Variant(fluidui.Outline).BindEnabled(busy).
					OnClick(func() { stop.Store(true) }),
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

- `export`在 UI 執行緒之外執行，因此可以休眠，而視窗仍能保持回應。
- `busy`會在執行期間停用**匯出**，並啟用**取消**。
- 由於有兩個 goroutine 使用`stop`，所以它是`atomic.Bool`。
- 傳回的錯誤會成為快顯通知。

不應阻礙其他動作的工作，可放入從`OnClick`啟動的自有 goroutine。此時其錯誤必須由你自行顯示：FluidUI 只會回報動作產生的錯誤。

下一篇：[清單、表單與資料](/experimental/fluidui/notes-app/)
