---
title: "狀態與繫結"
description: "屬性、衍生值與繫結：FluidUI 視窗如何保持最新狀態。"
slug: "experimental/fluidui/state"
sourcePath: "experimental/fluidui/state.md"
---

你提供給`window.Content`的函式會在第一個影格之前，針對每個視窗執行一次。發生變更時，FluidUI 不會再次執行該函式。你應改為將小工具繫結至值；當值變更時，繫結會就地更新小工具。

因此，建構樹狀結構時讀取的值會維持當時的狀態。`fluidui.Text(name.Get())`會顯示視窗開啟時的名稱；`fluidui.Text("").BindText(name)`則會隨名稱更新。

## 屬性

`fluidui.Property`可保存任意型別的一個值：

```go
count := fluidui.NewProperty(0)

count.Set(5)
n := count.Get() // 5
```

- `Set`會儲存值並通知所有監看者。將值設為與目前值相同不會有任何作用。
- 你可以安全地從任何 goroutine 使用它。繫結會替你將變更送到 UI 執行緒。
- 切片會由`NewProperty`、`Set`和`Get`複製。之後變更你的切片不會改變屬性。
- 這是淺層複製。映射、指標，以及切片項目所指向的任何內容，都會與屬性共用。

先執行`Get`再執行`Set`是兩個步驟。如果兩個 goroutine 都以這種方式將計數加一，其中一次加法可能會遺失。`Update`會將讀取與寫入合併為一個步驟，因此可安全地從任何 goroutine 呼叫：

```go
count.Update(func(n int) int { return n + 1 })
```

函式執行期間屬性會保持鎖定，因此請讓函式快速完成，且不要在其中使用同一個屬性。

### 監看屬性

每次變更後，`Watch`都會呼叫你的函式。它會傳回一個可停止監看的函式：

```go
cancel := count.Watch(func(n int) {
	log.Println("count is now", n)
})
defer cancel()
```

- 開始監看時，不會針對屬性當時的值呼叫此函式。
- 它會在呼叫`Set`的 goroutine 上執行。若該值是由控制項寫入，這就是 UI 執行緒。請讓它快速完成，而且不要從中操作小工具。
- 如果有多個 goroutine 設定此屬性，呼叫抵達的順序可能會錯亂。需要最新值時，請呼叫`Get`。

若要在畫面上顯示值，不需要使用`Watch`，只要繫結它即可。

## Ref

`fluidui.Ref[T]`是任何可繫結的項目：

```go
type Ref[T any] interface {
	Get() T
	Set(T)
	Watch(func(T)) (cancel func())
}
```

通常會使用`*fluidui.Property`。`Computed`、`Mapped`、`FieldOf`與`Lens`的傳回值也都是`Ref`，`fluidui.Nav`亦同。你可以自行實作，例如儲存在資料庫中的值。它的`Set`不應針對相等的值通知監看者。

## 衍生值

`fluidui.Computed`會根據另一個值計算出一個值。`Computed2`則以兩個值進行相同的計算：

```go
summary := fluidui.Computed(count, func(n int) string {
	return fmt.Sprintf("%d items", n)
})
greeting := fluidui.Computed2(first, last, func(a, b string) string {
	return "Hello, " + a + " " + b
})
```

- 結果是可讀取但不可寫入的`Ref`。它的`Set`不會有任何作用。
- 只要有項目繫結或監看它，每次來源變更時，它都會重新計算值，而且只有結果不同時才會傳遞。沒有任何監看者時，則會在你呼叫`Get`時計算值。
- 此函式會在設定來源或要求取得值的 goroutine 上執行。它應該只進行計算。請勿在其中設定屬性或操作小工具。

## 以另一種型別顯示值

`fluidui.Mapped`可將`Ref`雙向呈現為另一種型別，且不保留副本。你的自訂型別可透過這種方式傳至控制項：

```go
type Mode string

mode := fluidui.NewProperty(Mode("light"))
choice := fluidui.Mapped(mode,
	func(m Mode) string { return string(m) },
	func(s string) Mode { return Mode(s) })
```

將`choice`繫結至`Select`，選取項目時就會設定`mode`。若值為唯讀，請將`nil`作為最後一個引數傳入。

若要編輯結構的一個欄位，請使用`fluidui.FieldOf`。無法取得欄位位址時，`fluidui.Lens`可達成相同效果：提供一個讀取該部分的函式，以及一個傳回已變更該部分之完整值的函式。

## 繫結至元素

以下每一項都是元素上的方法，會接受所示型別的`Ref`。

| 方法 | 值 | 元素 | 方向 |
| --- | --- | --- | --- |
| `BindText` | `string` | 文字與排版、標籤、徽章、按鈕、切換按鈕、鍵盤按鍵、警示、下拉式按鈕、多行文字輸入區、文字檢視、Markdown 檢視 | 顯示 |
| `BindValue` | `string` | 輸入欄位、多行文字輸入區、提示輸入欄位、選取器、單選群組、切換群組、分頁標籤、下拉組合方塊、命令、一次性密碼輸入欄位、分頁、階層連結、樹狀檢視、側邊欄、日期選擇器、月曆、時間選擇器、手風琴 | 雙向 |
| `BindValue` | `string` | 下拉式選單、快顯選單 | 寫入每次選取的值 |
| `BindChecked` | `bool` | 核取方塊、開關、切換按鈕 | 雙向 |
| `BindNumber` | `float64` | 滑桿、輪播 | 雙向 |
| `BindNumber` | 從0到1的`float64` | 進度列 | 顯示 |
| `BindItems` | `[]string` | 選取器、下拉式選單、快顯選單、下拉組合方塊、命令 | 顯示 |
| `BindItems` | `[]string` | 標籤輸入欄位 | 雙向 |
| `BindOptions` | `[]fluidui.SelectOption` | 選取器、下拉式選單、快顯選單 | 顯示 |
| `BindEnabled` | `bool` | 任何元素 | 顯示 |
| `BindVisible` | `bool` | 任何元素；開啟及關閉對話方塊或其他覆疊層 | 顯示 |
| `BindOpen` | `bool` | 對話方塊、警示對話方塊、面板、抽屜、彈出式內容、懸停卡片、可收合區塊、手風琴 | 雙向 |
| `BindTitle` | `string` | 對話方塊、警示對話方塊、工作表、彈出式視窗、懸停卡片（抽屜的標題取自`DrawerOptions`） | 顯示 |
| `BindDescription` | `string` | 對話方塊、警示對話方塊、工作表、彈出式視窗、懸停卡片 | 顯示 |
| `BindError` | `string` | 表單中的輸入欄位、多行文字輸入區、日期選擇器或時間選擇器；空值會將其清除 | 顯示 |
| `BindImage` | `string`，影像來源 | 影像、頭像 | 顯示 |
| `BindMorphState` | `string` | 具有變形狀態的元素 | 顯示 |
| `BindMotionVariant` | `string` | 具有`WithMotion`的元素；請在`WithMotion`之後呼叫它 | 顯示 |

- 日期是`YYYY-MM-DD`，時間是`HH:MM:SS`。多個日期、切換項目或手風琴區段會合併為一個字串，並以逗號分隔。
- 取得焦點的文字欄位會保留使用者正在輸入的內容。它會在失去焦點或下次編輯時採用新值。
- 如果繫結的內容無法由元素顯示，就會發生錯誤，而且視窗不會開啟。
- 色彩選擇器不是元素。它有自己的`BindValue`方法。

## 在視窗開啟後繫結

`fluidui.Bind`會連接已存在於視窗中的小工具。它需要視窗的`*fluidui.UI`、小工具的 ID、一個`Ref`，以及一個用來指定要變更之項目的`Target`。請在 UI 執行緒上呼叫它：

```go
_, err := fluidui.Bind(ui, "status", status, fluidui.Target[string]{Name: "text"})
```

它會傳回一個用來解除繫結的函式；若 ID 未知或元件無法顯示該目標，則會傳回錯誤。[事件與動作](/experimental/fluidui/events/#reach-the-window-from-your-code)說明如何取得`ui`。

## 表單

若要編輯結構，請將每個控制項繫結至某個屬性的`fluidui.FieldOf`，並將它們放入`fluidui.FormOf`；後者會檢查並提交完整的值。請參閱[清單、表單與資料](/experimental/fluidui/notes-app/)。

## 名稱與機密資料

`Named`會讓屬性的值在`wails3 dev`之下重建後仍然保留，而`MarkSecret`則不會讓它出現在開發錄製內容中。請參閱[在重建後保留狀態](/experimental/fluidui/rebuild-state/)。

## 完整程式

按下按鈕即可計數。取消勾選方塊即可隱藏計數。

<!-- compile: state -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const showBox = "show"

func main() {
	count, show := fluidui.NewProperty(0), fluidui.NewProperty(true)
	label := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("Pressed %d times", n)
	})
	counter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(label).BindVisible(show).FontSize(24),
			fluidui.Button("Add one").OnClick(func() {
				count.Set(count.Get() + 1)
			}),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(showBox).BindChecked(show),
				fluidui.NewLabel("Show the count").For(showBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "counter",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "counter", Width: 420, Height: 220,
		Content: window.Content(counter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `count`和`show`是狀態。`label`衍生自`count`，因此不需要額外機制讓兩者保持同步。
- 按鈕只會變更`count`，文字會隨之更新。
- 按下核取方塊時，它會寫入`show`；`BindVisible`則會隱藏或顯示文字。
- 搭配`For`使用`NewLabel`，會讓這些文字成為核取方塊的一部分：按下文字也會勾選它。

## 常見錯誤

- **建構樹狀結構時讀取值。**`.Disabled(busy.Get())`只會決定一次。請搭配`Ref`使用`BindEnabled`。
- <strong>變更`Get`傳回的內容後就停下。</strong>屬性尚未收到通知。請呼叫`Set`。
- <strong>就地變更 map 或指標所指向的結構，然後以它呼叫`Set`。</strong>該屬性已持有同一個 map 或指標，因此兩者相等，不會通知任何人。指標切片也是如此。請改為建立新值：

  ```go
  next := maps.Clone(scores.Get())
  next["Ada"] = 10
  scores.Set(next)
  ```

- <strong>在`Watch`或`Computed`函式中執行耗時工作。</strong>它們會在呼叫`Set`的 goroutine 上執行，而該 goroutine 可能是 UI 執行緒，導致視窗凍結。

下一篇：[事件與動作](/experimental/fluidui/events/)
