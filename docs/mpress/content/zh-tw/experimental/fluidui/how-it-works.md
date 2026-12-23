---
title: "FluidUI 的運作方式"
description: "心智模型：元素、內容函式、狀態與繫結、ID、執行緒，以及重建時會保留的內容。"
slug: "experimental/fluidui/how-it-works"
sourcePath: "experimental/fluidui/how-it-works.md"
---

本頁說明 FluidUI 應用程式背後的概念，而非一組操作步驟。讀完[快速入門](/experimental/fluidui/first-app/)後，若想瞭解程式碼為何採用這種寫法，請閱讀本頁。

## 視窗是一棵元素樹

您以樹狀結構描述視窗。每個節點都是`fluidui.Element`，並透過呼叫函式建立：

```go
fluidui.FlexColumn(
	fluidui.Text("Settings").FontSize(24),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Save"),
	).Gap(8),
).Padding(24).Gap(12)
```

元素上的方法（例如`Padding`或`Variant`）會設定該元素的某項內容並傳回元素本身，因此可以鏈式呼叫。版面配置採用 flexbox；請參閱[版面配置](/experimental/fluidui/layout/)。

自訂元件是傳回元素的函式。請參閱[自訂元件](/experimental/fluidui/components-in-go/)。

## 建立元素的兩種方式

許多小工具都有簡短名稱和`New`名稱。

```go
fluidui.Button("Save").Variant(fluidui.Outline).OnClick(save)
fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: save})
```

- **簡短名稱**會接收小工具要顯示的內容，其餘設定則透過鏈式方法加入。指南採用這種寫法。
- **`New`名稱**會接收 props 或 options 結構。[元件頁面](/experimental/fluidui/reference/components/)採用這種寫法，而某些較大型的小工具（例如`NewDataTable`）只有這種形式。

兩者都會傳回`Element`、接受相同的方法，而且可以混用於同一棵樹中。

## 內容函式只執行一次

`window.Content`接收一個傳回樹的函式。視窗開啟時，FluidUI 會為**每個視窗呼叫它一次**。它不是算繪函式：變更值不會再次呼叫它，也不會比較新舊兩棵樹。

函式傳回的內容會成為實際的小工具，並持續存在。每個小工具都會保留自身狀態，例如欄位中的文字或清單捲動的位置。若要變更視窗顯示的內容，請變更小工具所繫結的值。元素上的方法是用來建構元素的，因此應在視窗取得該元素之前呼叫。

清單是程式碼會再次執行的情況之一。每當某列進入可見範圍或發生變更時，`fluidui.List`都會呼叫您的列函式。請參閱[清單、表單與資料](/experimental/fluidui/notes-app/)。

## 狀態存放在屬性中

`fluidui.Property`保存一個值。**繫結**會將屬性連接至小工具的某個面向：屬性變更時，該小工具會就地更新。

```go
name := fluidui.NewProperty("")

fluidui.Input().BindValue(name) // both ways: typing sets name, and setting name fills the field
fluidui.Text("").BindText(name) // one way: the text follows name
```

請在內容函式之外建立屬性；若只有該視窗使用這些屬性，也可以在函式內建立。兩個視窗繫結的同一個屬性代表同一個值，因此兩者都會隨之更新。

若新值等於舊值，`Set`不會執行任何動作。因此，請勿修改指標或 map 所指向的內容後，再次對其呼叫`Set`：系統不會收到任何通知。請建立一份含有變更的副本，再對該副本呼叫`Set`。`Get`所傳回的 slice 是該 slice 的副本，因此您可以附加項目，再對結果呼叫`Set`。

[狀態與繫結](/experimental/fluidui/state/)涵蓋其他繫結，以及由其他值推導出的值。

## ID

大多數元素不需要 ID。FluidUI 會依照每個小工具在樹中的位置為其命名。當程式碼、另一個元素（例如開啟對話方塊的按鈕）、測試或 AI 代理程式需要再次找到某個元素時，請使用`.ID(...)`為該元素指定 ID。

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name")
```

ID 在單一視窗內必須是唯一的。

## 動作與執行緒

視窗有一條負責繪製和處理輸入的**UI 執行緒**。回應小工具有兩種方式，且各自在不同位置執行。

| 您撰寫的內容 | 執行位置 | 適用情況 |
| --- | --- | --- |
| `OnClick`, `OnChange` | 在 UI 執行緒上 | 快速作業，例如設定屬性或移動焦點 |
| `Do`, `DoWith` | 在 UI 執行緒之外；每個視窗一次執行一個動作，並依序處理 | 任何可能耗時或失敗的作業：檔案、網路、資料庫 |

緩慢的`OnClick`會使視窗凍結。緩慢的動作不會，但排在它後面的動作必須等待。動作傳回的錯誤會顯示給使用者。

```go
fluidui.Button("Clear").OnClick(func() { name.Set("") })
fluidui.Button("Save").DoWith(fluidui.With(name, save))
```

`DoWith`會將按下按鈕當下的值傳給您的函式。此處的`save`是`func(string) error`。

從任何 goroutine 設定屬性都很安全，因此動作或您自己的 goroutine 可以直接呼叫`Set`。視窗本身的呼叫（例如`Focus`）應在 UI 執行緒上進行。若從其他位置呼叫，請將它們傳給`Post`，如下節所示。請參閱[事件與動作](/experimental/fluidui/events/)。

## Element、Widget 與 UI

API 中會出現三個名稱。多數情況下，您只需要第一個。

- <strong>`Element`</strong>描述要建立的內容。您使用這些項目建構樹。
- <strong>`Widget`</strong>是元素背後運作中的控制項。它是公開 API，但並不穩定，因此應優先使用繫結。
- <strong>`UI`</strong>是單一視窗中一組運作中的小工具。您可以用它依 ID 操作小工具，或將工作送至 UI 執行緒。

視窗開啟時，`window.WithView`會將該視窗的`UI`提供給您：

```go
var ui *fluidui.UI

content := window.Content(build, window.WithView(func(v *window.View) { ui = v.UI }))
```

稍後從動作中執行：

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

## 重建時

在`wails3 dev`下，儲存 Go 檔案會建置新程式並重新啟動。內容函式會在新程式中再次執行。舊程式停止前，會移交其狀態：具名屬性，以及已輸入、選取和捲動的內容。繫結屬性會為其命名。哪些內容會恢復、哪些不會，請參閱[在重建時保留狀態](/experimental/fluidui/rebuild-state/)。

## 如果您熟悉 React、Flutter 或 SwiftUI

這些程式碼看起來很熟悉，都是由函式建構的樹，但行為並不相同。

| 您可能預期 | 在 FluidUI 中 |
| --- | --- |
| 狀態變更時，render、`build`或`body`函式會再次執行 | 內容函式只會為每個視窗執行一次 |
| 框架會比較樹並更新差異部分 | 繫結會直接更新其小工具 |
| 在元件內宣告狀態 | `Property`是一般的 Go 值：可存放在任何您偏好的位置，再將它傳入 |
| 在算繪期間重新計算衍生值 | `fluidui.Computed`會跟隨它所讀取的值 |
| 使用樹中的`if`顯示內容 | 建構它，並使用`BindVisible`顯示或隱藏 |

內容函式中的`if`或迴圈仍然有效。它會決定視窗的初始內容，且不會再次執行。

下一篇：[版面配置](/experimental/fluidui/layout/)。
