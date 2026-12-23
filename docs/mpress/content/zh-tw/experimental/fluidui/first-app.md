---
title: "快速入門"
description: "逐步建置 fluid-starter 應用程式：Wails 應用程式、FluidUI 視窗、版面配置、狀態和動作。"
slug: "experimental/fluidui/first-app"
sourcePath: "experimental/fluidui/first-app.md"
---

如果你寫過 Wails 應用程式，其中大部分內容你已經知道了。FluidUI 改變的是視窗中的內容，而不是外圍的應用程式。本頁將逐步建置 `fluid-starter` 應用程式，並說明每一行的作用。

`wails3 init -n hello -t fluid-starter` 提供完成的 `main.go`。若要跟著操作，請清空 `main`，並在閱讀時逐一加入各個部分。

## 應用程式

```go
app := application.New(application.Options{
	Name: "hello",
	Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
})
if err := app.Run(); err != nil {
	log.Fatal(err)
}
```

- `application.New` 和 `app.Run` 與任何 Wails 應用程式中的相同。選單、對話方塊、服務和事件都會照常運作。
- 未設定 `Assets`。FluidUI 視窗會自行繪製其小工具，因此沒有要提供的 Web 前端。
- `Mac` 這一行會要求 macOS 在最後一個視窗關閉時結束應用程式。Windows 和 Linux 本來就會這麼做。

## 視窗

在 `app.Run` 之前，先要求建立一個視窗：

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "hello", Width: 420, Height: 220,
	Content: window.Content(func() fluidui.Element {
		return fluidui.Text("Who are you?")
	}),
})
```

- `NewFluidUIWindow` 取代了 `NewWithOptions`。它的選項就是你熟悉的 `WebviewWindowOptions` 選項，但不包含只適用於網頁的選項。
- `Content` 取代了 `URL`。它是一個函式，會傳回視窗要顯示的內容。`window.Content` 會在第一個影格之前，針對每個視窗執行一次此函式。
- `fluidui.Text` 是一個元素：單一小工具，此處是一行文字。

執行 `wails3 dev`，視窗就會開啟並顯示問題。

## 版面配置

將 `Text` 替換為包含三個小工具的欄：

```go
return fluidui.FlexColumn(
	fluidui.Text("Who are you?").FontSize(24).Weight(600),
	fluidui.Input().Placeholder("Your name").Fluid(),
	fluidui.Button("Greet"),
).Padding(24).Gap(12)
```

- 每個建構函式都會接收小工具要顯示的內容，並傳回一個 `Element`。
- 元素的方法會設定其外觀和行為，然後傳回該元素，因此可以串接呼叫。`FontSize` 和 `Weight` 設定文字樣式，`Placeholder` 是空白欄位的提示文字，而 `Fluid` 會讓欄位與所在欄同寬。
- 版面配置採用 flexbox。`FlexColumn` 會將其子元素垂直堆疊，`Padding` 讓它們與邊緣保持距離，而 `Gap` 則在它們之間留出間距。

儲存後，`wails3 dev` 會重新建置包含欄位和按鈕的應用程式。

## 狀態

這個欄位目前還沒有任何作用。在 `main` 頂端建立兩個屬性：

```go
name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
```

接著將標題和欄位繫結至這些屬性：

```go
fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
```

- `fluidui.Property` 會保存一個值，繫結至它的任何項目都會隨之變更。從任何 goroutine 使用它都很安全。你的狀態會保留在 Go 中：不需要產生繫結，也不需要讓 JavaScript 與其保持同步。
- `BindText` 是單向繫結：當 `greeting` 變更時，標題也會變更。標題本身的文字現在是空的，因為屬性會提供文字給它。
- `BindValue` 是雙向繫結：輸入文字會變更 `name`，而設定 `name` 也會變更欄位。

## 動作

讓按鈕執行某個動作：

```go
fluidui.Button("Greet").Do(func() error {
	greeting.Set("Hello, " + name.Get())
	return nil
}),
```

- 按下按鈕時，`Do` 會執行其函式。此函式不在 UI 執行緒上執行，並依動作發生的順序一次執行一個，因此即使執行緩慢，也不會凍結視窗。
- 無論是從動作或其他任何地方設定屬性，都會更新繫結至該屬性的內容。
- 你傳回的錯誤會顯示給使用者。

輸入名稱，然後按下 **Greet**。

## 完整檔案

這就是 `wails3 init` 建立的 `main.go`。建置內容的函式名為 `hello`，並會傳給 `window.Content`：

<!-- compile: hello -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/greeted-light.webp" dark="/assets/fluidui/greeted-dark.webp" alt="輸入 Ada Lovelace 並按下 Greet 後的入門應用程式：標題顯示 Hello, Ada Lovelace" expand}

## 修改並重新建置

輸入你的名稱，然後將 `"Greet"` 改為 `"Say hello"` 並儲存。`wails3 dev` 會重新建置並重新啟動應用程式，而你的名稱仍會保留在欄位中：原先執行中的建置會將其狀態交給取代它的新建置。如果程式無法編譯，錯誤會顯示在終端機中，而應用程式會保持開啟，直到你修正錯誤。

你的名稱會恢復，是因為繫結欄位時為其屬性指定了名稱，而具名屬性會被保留。若要為未繫結任何項目的屬性命名，請使用 `Named`，如 `fluidui.NewProperty(0).Named("count")` 所示，這類屬性也會恢復。在程式碼中變更屬性的初始值（例如 `fluidui.NewProperty("")` 中的 `""`），就會改為顯示新值。若要在不保留任何內容的狀態下啟動，請在 `wails3 dev` 終端機中輸入 `n` 並按 Enter。其餘內容請參閱 [跨重新建置保留狀態](/experimental/fluidui/rebuild-state/)。

## 為元素指定 ID

此應用程式中的任何項目都沒有 ID，也不需要 ID。視窗會依每個小工具所在的位置為其命名，例如第一個欄中的第一個欄位是 `@flex1/input1`。當某個項目之後需要再次找到元素時，請使用 `ID` 為該元素指定 ID：

- 你的程式碼可透過 `Focus`、`Lookup`、`ScrollTo` 和其他 `UI` 方法找到它；
- 另一個元素可透過 `Trigger`、`CloseTarget` 和 `For` 指定其開啟、關閉或標示的項目；
- AI 代理程式或測試會依 ID 操作小工具；
- 重新建置時，若你移動了元素，也能再次找到它。如果在某個欄位上方加入另一個欄位，原欄位的位置就會變更；只有在它具有 ID 時，其文字才會恢復。

將 ID 宣告為常數，這樣輸入錯字時會編譯失敗，而不是找不到任何項目：

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name").BindValue(name).Fluid()
```

ID 在其視窗中必須是唯一的，而且不得為空，也不得以 `@` 開頭。

## 查看還有哪些內容

詢問 Go：

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window
```

接下來：[教學：筆記應用程式](/tutorials/05-notes-fluidui/)；或者，若要先了解其概念，請參閱[FluidUI 的運作方式](/experimental/fluidui/how-it-works/)。
