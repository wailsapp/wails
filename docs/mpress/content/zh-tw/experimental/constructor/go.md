---
title: "將檢視連接至 Go"
description: "將檢視繫結至 Go 屬性與動作，使用表單、清單及啟動時載入的資料，混用 Go 與檢視，並擺脫 JSON。"
slug: "experimental/constructor/go"
sourcePath: "experimental/constructor/go.md"
---

檢視絕不包含邏輯。檢視會指名 Go 狀態與動作，再由 Wails 將它們連接起來。

@image{light="/assets/constructor/events-light.webp" dark="/assets/constructor/events-dark.webp" alt="Save 按鈕的 Properties：其標籤、變體與繫結，以及呼叫 preferences.save 的 Click 事件" expand}

## 新增屬性與動作

將計數器新增至`views/preferences.go`。結構中會新增兩個欄位，並在其下方新增一個方法：

```go
type Preferences struct {
	Name       fluidui.Property[string]
	Updates    fluidui.Property[bool]
	Appearance fluidui.Property[string]
	Status     fluidui.Property[string]
	Count      fluidui.Property[string]
	taps       int
}

// Tap counts presses of the Tap button.
func (p *Preferences) Tap() error {
	p.taps++
	p.Count.Set(fmt.Sprintf("Tapped %d times", p.taps))
	return nil
}
```

檢視可繫結匯出的欄位，未匯出的欄位則由你自行使用。屬性的`Get()`會讀取屬性，`Set()`會變更屬性，而檢視會隨之更新。儲存後，執行程序會重新產生繫結、重建並重新啟動。

### 在檢視中使用新名稱

現在可以使用這些新名稱，Constructor 也會提供它們。在檢視中，將以下兩個節點新增至頁面的`children`清單，放在 Save 按鈕之後：

```json
{
  "id": "tap",
  "type": "button",
  "props": { "label": "Tap" },
  "events": { "click": "preferences.tap" }
},
{
  "id": "count",
  "type": "text",
  "props": { "text": "" },
  "bindings": { "text": { "source": "preferences.count", "mode": "oneWay" } }
}
```

`preferences.tap`表示`Preferences`型別的`Tap`方法，而`preferences.count`表示其`Count`欄位。需要編譯的是 Go 的變更，之後的檢視變更則不需要。

## 表單、清單與資料

### 表單

表單需要一個動作。將欄位與按鈕放入`form`，並連接其`submit`事件：

```json
{
  "id": "note",
  "type": "form",
  "props": { "reset": true },
  "events": { "submit": "notes.save" },
  "children": [
    {
      "id": "title",
      "type": "input",
      "props": { "label": "Title", "required": true },
      "bindings": {
        "value": { "source": "notes.title", "mode": "twoWay" },
        "error": { "source": "notes.titleError", "mode": "oneWay" }
      }
    },
    { "id": "save", "type": "button", "props": { "label": "Save" } }
  ]
}
```

在單行欄位中按 Enter，或使用表單最後一個主要按鈕時，會觸發`submit`。離開欄位及提交時，會執行`required`、`pattern`、`minlength`及`inputType`等規則：未通過驗證的欄位會顯示原因，且不會執行動作。若要在欄位上顯示自訂訊息，請從動作設定繫結至`error`的屬性。提交成功後，`reset`會清除表單。每個專案的`AGENTS.md`都包含完整清單。

### 清單

記錄清單是以檢視撰寫的`fluidui.List`[記錄清單](/experimental/fluidui/notes-app/#lists-of-records)。請在 Constructor 中，使用**空白**範本或任何其他範本建立的專案內建置一個清單：

1. 從 Library 新增**清單**，按一下滑鼠右鍵，然後選擇**繫結資料列（記錄）…**。
2. 輸入`notes`之類的名稱，然後按 Enter。`views/home.go`會取得資料列屬性；如果尚無相應結構，也會建立一個：

   ```go
   type Home struct {
   	Message fluidui.Property[string]
   	Notes   fluidui.Property[[]Note]
   }

   // Note is one record. ID identifies it, so keep it unique and unchanging: a list
   // follows its rows, and finds the chosen one, by this and never by what they say.
   type Note struct {
   	ID    string
   	Title string
   }
   ```

   結構名稱源自屬性名稱。如果專案已有結構，彈出視窗也會為每個結構提供**新增資料列，型別為**。同一步驟也會連接清單：`id`會成為其資料列索引鍵，而含有顯示`{row.title}`之 Text 的 Row，則會成為重複顯示的資料列。除非你屆時已變更結構，否則執行一次 Undo 就會移除所有這些內容，包括 Go 程式碼。畫布與 Preview 會顯示三筆範例資料列，第一筆就是要編輯的資料列。
3. 在清單上按一下滑鼠右鍵，選擇**繫結選取項目（所選記錄）…**，然後按 Enter。這會新增`Selected fluidui.Property[Note]`，並將所選資料列的值保存在其中。
4. 將欄位新增至`Note`後，凡是可使用該欄位的位置都會提供它。在資料列中的控制項上按一下滑鼠右鍵，選擇<strong>顯示資料列欄位…</strong>，即可使用`{row.title}`而不必輸入；也可使用 Inspector 中的<strong>資料列欄位</strong>。在其他位置的 Input 上按一下滑鼠右鍵，<strong>繫結值…</strong>會提供`home.selected.title`，用來編輯所選記錄的該欄位。
5. 清單上的<strong>按一下時…</strong>會建立一個接收該資料列的動作：`func (h *Home)
   Opened(row Note) error`。資料列中的按鈕亦然，這就是為資料列加入 Delete 的方式。

#### 選擇資料列索引鍵

Inspector 中的**資料列索引鍵**可從結構欄位中選擇。Constructor 會依序選擇`id`、`uuid`或`guid`、結構本身的欄位（例如`noteID`）、名稱以`ID`結尾的欄位，最後是`key`或`slug`。如果這些欄位都不存在，它不會選擇任何欄位，並會加以說明；它不會使用標題，否則兩則標題相同的筆記就會變成同一筆資料列。

#### 檢視檔案中的清單

檢視檔案中的同一份清單如下：

```json
{
  "id": "notes",
  "type": "list",
  "props": { "rowKey": "id" },
  "bindings": {
    "rows": { "source": "home.notes", "mode": "oneWay" },
    "selected": { "source": "home.selected", "mode": "twoWay" }
  },
  "events": { "click": "home.opened" },
  "children": [
    {
      "id": "row",
      "type": "row",
      "children": [{ "id": "title", "type": "text", "props": { "text": "{row.title}" } }]
    }
  ]
}
```

- 唯一的子節點就是資料列。若要在其中放置多個控制項，請使用`row`或`card`。
- 其任何文字中的`{row.title}`都是資料列的`Title`，而`ID`則是`{row.id}`。資料列是根據其值建置，因此只有這些項目，而沒有`bindings`。應用程式載入檢視時，會指出結構中不存在的欄位。`wails3 edit check`看不到該結構，因此只有在所有範例資料列都沒有該欄位時才會發出警告。
- 資料列也以相同方式選擇其外觀：可在徽章上使用`"variant": "{row.tone}"`，或在其`style`中使用`"background": "{row.colour}"`。元件無法接受的值會顯示其預設值，並回報一次。在資料列外，請改將`variant`或`style.background`繫結至字串屬性。
- `rows`是單向的，而`selected`需要`rowKey`。`selected`中型別為`string`、`bool`、`float64`或`[]string`的欄位，可依名稱繫結，例如`home.selected.title`。
- 接收結構的動作會從清單的`click`或資料列中的控制項取得該資料列。在其他位置，請使用`"with": { "click": "home.selected" }`指明其值的來源。

#### 純文字清單

僅含文字的清單仍可為`fluidui.Property[[]string]`：以`items`表示資料列，以`value`表示保存所選項目的`fluidui.Property[string]`，並開啟**可選取**。繫結`value`時，Constructor 會開啟 Selectable。`props`中的`items`是畫布使用的範例資料列，而應用程式會改為顯示該屬性：

```json
{
  "id": "tags",
  "type": "list",
  "props": { "selectable": true, "items": ["Home", "Work"] },
  "bindings": {
    "items": { "source": "home.tags", "mode": "oneWay" },
    "value": { "source": "home.tag", "mode": "twoWay" }
  }
}
```

文字資料列只能以其文字內容識別，沒有其他識別依據。兩筆文字相同的資料列會是同一個選項：`value`保存文字，因此無法判斷按下的是哪一筆，而且兩筆都會標示為已選取。凡是使用者可以儲存或刪除的項目，都不要使用這種形式。如果兩筆資料列相同，`wails3 edit check`會針對範例資料列發出警告；如果資料列來自 Go，開發模式執行時也會在終端機和 Console 中印出警告。

從 Go 設定`value`會移動標記，如同設定`selected`一樣；清除它則不會選取任何項目。

### 在應用程式啟動時載入資料

在頁面上按一下滑鼠右鍵，然後選擇**載入時…**。這會在檢視的型別中新增一個空白方法：

```go
// Load is an action home.view.json can call.
func (h *Home) Load() error {
	return nil
}
```

填入要載入的內容，例如
`h.Notes.Set([]Note{{ID: "1", Title: "First note"}})`。

檢視第一次開啟時，它會在 UI 執行緒之外執行一次。儲存而重新載入檢視時不會再次執行，關閉後重新開啟視窗也不會。你也可以在`LoadView`之前於`main.go`中執行，Settings 正是以此方式呼叫`preferences.Open()`。

請將儲存的內容放在`os.UserConfigDir()`中，不要放在應用程式旁邊，因為應用程式所在位置可能無法寫入。Settings 中的`views/preferences.go`就是如此處理。

## 混用 Go 與檢視

### 在檢視中放入 Go

檢視可以包含 Go。請將一個會傳回`fluidui.Element`的方法新增至檢視的型別：

```go
// Stamp is Go inside the view.
func (h *Home) Stamp() fluidui.Element {
	return fluidui.Button("Drawn by Go").Do(func() error {
		h.Message.Set("Pressed in Go")
		return nil
	})
}
```

從 Library 新增**Go 元素**，並在 Inspector 的**插槽**中選擇`home.stamp`。Constructor 不會執行你的 Go，因此畫布與 Preview 會顯示內容為`Go element · home.stamp`的預留位置，而執行中的應用程式則會顯示按鈕。在檢視檔案中，它是一個節點：

```json
{ "id": "stamp", "type": "go-element", "props": { "slot": "home.stamp" } }
```

`views.Register`會替你連接該方法。若函式不在檢視的型別上，請在`LoadView`之前呼叫`bindings.Slot("home.stamp", build)`。

### 在 Go 中放入檢視

Go 也可以包含檢視。`Element`會將載入的檢視放入你建置的樹狀結構中；它會採用周圍環境的外觀，其繫結與動作也會像在視窗中一樣運作：

```go
home := &views.Home{}
bindings := view.NewBindings()
views.Register(bindings, home)
page, err := view.LoadView(views.Files, "home.view.json", bindings)
if err != nil {
	log.Fatal(err)
}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 760, Height: 640,
	Content: window.Content(func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.Button("From Go").Do(func() error {
				home.Message.Set("Set by the Go around it")
				return nil
			}),
			page.Element("home"),
		).Gap(12).Padding(12)
	}),
})
```

## 將檢視轉換為 Go（退出）

當畫面複雜到不適合再以檢視呈現時，只需執行一次，即可將它改寫成 Go：

```sh
wails3 edit eject --view home.view.json
```

這會寫出包含 `func HomeView(home *Home) fluidui.Element` 的 `views/home_view.go`，其中是你原本會手動輸入的建構函式。資料列清單會輸出為 `fluidui.List`，並包含其 `Key`、`Select` 和 `OnRow`。這個檔案完全由你掌控：它沒有產生檔標頭，也不會被讀回，因此轉換是單向的，而且 eject 會拒絕覆寫它。請從 `main.go` 顯示它：

```go
home := &views.Home{}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 560, Height: 620,
	Content: window.Content(func() fluidui.Element { return views.HomeView(home) }),
})
```

### 不會一併轉換的內容

Eject 會列印未一併轉換的內容，而每一項都會在程式碼中成為 `TODO`。繫結文字是最常見的情況：在屬性有值之前，檢視會顯示自己的文字；Go 則會顯示該屬性，因此請從 Go 設定它。Constructor 沒有執行此操作的按鈕，所以請在終端機中執行。

下一篇：[從資料檔案建立筆記應用程式](/experimental/constructor/notes-app/)。
