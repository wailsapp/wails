---
title: "自訂元件"
description: "撰寫會傳回元素的 Go 函式，以重複使用 FluidUI 介面的各個部分。"
slug: "experimental/fluidui/components-in-go"
sourcePath: "experimental/fluidui/components-in-go.md"
---

自訂元件就是會傳回`fluidui.Element`的 Go 函式。不需要註冊，也不需要產生任何內容。

## 傳回元素的函式

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

參數會隨每次使用而有所不同。`caption`是固定文字。`value`是`fluidui.Ref`，而`fluidui.Property`也是，因此數字會在其變更時隨之更新。`Grow(1).Basis(fluidui.Px(0))`會讓同一列中的圖塊[等寬](/experimental/fluidui/layout/#growing-and-shrinking)。

此函式傳回一般元素，因此呼叫端可以繼續串接呼叫，如`statTile("Visits", visits).Width(fluidui.Px(200))`。參數很多時，請改為接收結構。

每需要一個元件，就呼叫一次函式。`Element`在視窗中只能出現一次，因此不要將它保存在變數中並使用兩次。

## 狀態

屬性的建立位置決定由誰共用它。

- **從外部傳入**，如上面的`value`：它由呼叫端擁有，呼叫端可以讀取及變更它。當元件外部的任何部分需要關注此值時，請採用這種方式。
- **在函式內部建立**：每次呼叫都會取得各自的屬性，其他部分都無法存取。適合用於元件自己的內部狀態。

```go
// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}
```

視窗的內容函式只執行一次，因此計數變更時不會再次呼叫`tally`，計數也不會重設。

## 完整程式

同一個圖塊使用三次，以及兩個計數器：

<!-- compile: components -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}

// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}

func main() {
	visits := fluidui.NewProperty("1,204")
	signups := fluidui.NewProperty("87")
	revenue := fluidui.NewProperty("£3,420")

	dashboard := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				statTile("Visits", visits),
				statTile("Sign-ups", signups),
				statTile("Revenue", revenue),
			).Gap(12),
			fluidui.FlexRow(tally("Coffee"), tally("Tea")).Gap(8),
			fluidui.Button("Refresh").OnClick(func() {
				visits.Set("1,311")
				signups.Set("92")
				revenue.Set("£3,610")
			}),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "Dashboard",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Dashboard", Width: 600, Height: 280,
		Content: window.Content(dashboard),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## 元件中的 ID

元件本身不需要 ID，因此可以任意重複使用。視窗會依各小工具所在的位置來識別它們。

只有在某個項目必須找到小工具時，才為它指定 ID：例如您的程式碼、AI 代理程式或測試，或是另一個透過`Trigger`、`CloseTarget`或`For`存取它的元素。ID 在視窗中必須是唯一的，因此絕不要在會呼叫兩次的函式內寫死 ID。請將 ID 作為參數傳入：

```go
// setting is a switch with a caption. Pressing the caption flips the switch.
func setting(id, label string, on fluidui.Ref[bool]) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Switch().ID(id).BindChecked(on),
		fluidui.NewLabel(label).For(id),
	).Gap(8).Align(fluidui.AlignCenter)
}
```

若要為整個元件命名，請對函式傳回的內容呼叫`ID`。

## 稍後控制小工具

某些保存資料的小工具（例如表格或快顯通知）具有控制器。`Into`會將控制器儲存在變數中，而您可以傳回使用該控制器的內容：

```go
// notices returns a place for toasts, and a function that shows one.
func notices() (fluidui.Element, func()) {
	var toasts *fluidui.Toaster
	element := fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&toasts)
	return element, func() { toasts.Add(fluidui.ToastOptions{Title: "Saved"}) }
}
```

將元素放入樹狀結構，並從`OnClick`之類的處理常式呼叫該函式；此處理常式會在 UI 執行緒上執行。若小工具沒有控制器，`Into`會引發 panic。

## 自行繪製內容

多數元件是由其他小工具組成。當您需要的形狀無法由任何小工具繪製時，`fluidui.NewCustom`可接收一個用來繪製該形狀的函式：

```go
// meter is a bar filled to share, from 0 to 1.
func meter(share float64) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 4, r.Theme.Muted)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
	}).Height(fluidui.Px(8))
}
```

`b`是版面配置分配給元素的空間，因此請以`b.X`和`b.Y`為範圍進行繪製。自訂元素本身沒有尺寸，因此請為它指定尺寸。從`r.Theme`取得色彩，即可跟隨淺色與深色模式。`Renderer`是公開 API，但[尚未穩定](/experimental/fluidui/what-to-expect/)，因此請預期需要修改繪製程式碼。

## 進階擴充點

以下三個是公開 API，適用於上述方式無法涵蓋的情況。其中涉及繪製的項目會使用可能變更的`Renderer`。

**自訂元素。**`fluidui.NewCustomElement`接收您定義的型別；該型別具有`Measure`、`Layout`和`Paint`方法，因此可以要求自己的尺寸。它也可以實作選用介面，以接收指標和鍵盤輸入、隨時間更新，以及在被移除時收到通知。每個元素都應建立一個該型別的值。可取得焦點的元素還應透過`CustomElementOptions`向螢幕閱讀器描述自身。請參閱`go doc github.com/wailsapp/wails/v3/pkg/fluidui CustomElement`。

**嵌入式表面。**`fluidui.NewEmbeddedSurface`會在 FluidUI 版面配置中承載另一個轉譯器。您需為它提供繪製及接收指標、滾輪、鍵盤和文字輸入的回呼，而 FluidUI 會處理其位置、裁切和焦點。這些回呼會在 UI 執行緒上執行。

**系統網頁檢視。**`fluidui.NewSystemWebView`會將作業系統的瀏覽器置於版面配置中，顯示`URL`或某些`HTML`，但不能同時顯示兩者。除非您啟用 JavaScript，否則它預設為關閉；頁面也無法取得您的任何服務或檔案。它與其他小工具分開繪製，因此玻璃和濾鏡效果不適用於它；當它旋轉、半透明或套用濾鏡時，將會隱藏。目前尚無法在手機上顯示。

下一篇：[視窗](/experimental/fluidui/windows/)。
