---
title: "撰寫筆記應用程式"
description: "以單一 Go 檔案建立筆記應用程式：先使用屬性、動作和清單，再將記錄儲存至資料庫。"
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

這是單一檔案中的完整應用程式：包含筆記清單、用來編輯筆記的表單，以及磁碟上的 JSON。請以此取代 `main.go` 中的所有內容，然後儲存。

較慢、按部就班的版本會一次建置一個部分，並將資料儲存在資料庫中。
若要依照此版本操作，請閱讀[使用 Go 與 FluidUI 建立筆記](/tutorials/05-notes-fluidui/)。若要在不撰寫 Go 程式碼的情況下建立
筆記應用程式，請參閱[從資料檔案建立筆記應用程式](/experimental/constructor/notes-app/)。

## 完整應用程式

<!-- compile: notes -->
```go
// Command notes is a notes application in one file: a list of structs, a form on a
// struct, and JSON kept under the user's config directory.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func noteID(n Note) string { return n.ID }

// The IDs of what a test presses, types into and reads. Nothing else needs one: a
// window names the rest by their place.
const (
	newButton    = "new"
	noteList     = "notes"
	noteCount    = "count"
	hint         = "nothing"
	noteForm     = "note"
	titleField   = "title"
	titleInput   = "title-input"
	bodyInput    = "body-input"
	saveButton   = "save"
	deleteButton = "delete"
)

func load(file string) ([]Note, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []Note
	return notes, json.Unmarshal(data, &notes)
}

// store replaces the file in one step, so a failed write loses nothing.
func store(file string, notes []Note) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

// notes is the window. It reads the notes first, so a file it cannot read stops here.
func notes() fluidui.Element {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	file := filepath.Join(dir, "wails-notes", "notes.json")
	stored, err := load(file)
	if err != nil {
		log.Fatal(err)
	}
	rows := fluidui.NewProperty(stored)
	current := fluidui.NewProperty(Note{})
	fluidui.Keep(rows, func(all []Note) error { return store(file, all) })

	save := func(n Note) error {
		all := rows.Get()
		if i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID }); i >= 0 {
			all[i] = n
		} else {
			all = append(all, n)
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(rows.Get(), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}
	row := func(n Note) fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text(n.Title).Weight(600), fluidui.Text(n.Body).FontSize(12)).Gap(2)
	}
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").ID(newButton).OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, row).ID(noteList).Key(noteID).Select(current).Grow(1),
			fluidui.Text("").ID(noteCount).BindText(count).FontSize(12),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").ID(hint).BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().ID(titleInput).BindValue(title)).ID(titleField).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().ID(bodyInput).BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save").ID(saveButton),
				fluidui.Button("Delete").ID(deleteButton).Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).ID(noteForm).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="包含三則筆記的筆記應用程式：清單中選取了「Groceries」，其標題與筆記內容已開啟供編輯，並有「Save」和「Delete」按鈕" expand}

## 筆記應用程式的運作方式

### 以一種型別處理所有用途

`Note` 承擔四項工作：它是清單中的一列、表單的值、儲存動作的引數，也是寫入磁碟的內容。不需要在不同資料結構之間複製欄位。

### 視窗與狀態

`notes` 是視窗，而 `window.Content` 接受它，因為視窗只需要一個會傳回 `Element` 的函式。`rows` 保存所有筆記。`current` 保存目前正在編輯的筆記，也就是草稿。當 `save` 執行時，對草稿所做的變更會寫入 `rows`。

### 清單

`fluidui.List` 顯示 `rows`，每列各有一個 `Element`，而且只有可見範圍內的列會實際存在，因此一萬則筆記的成本與一個畫面所能容納的筆記相同。`Key` 指定如何識別一列。`Select` 會將所選列複製到 `current`，因此按下某列便會填入表單。若某個值的鍵不屬於任何一列，就不會選取任何項目；**新增筆記**正是透過這種方式，開始建立尚未出現在清單中的筆記，而刪除一列則會清空 `current`。

### ID

只有測試會按下、輸入或讀取的項目才有 ID，而且這些 ID 都是常數，因此拼字錯誤會導致編譯失敗。其他項目不需要 ID：視窗可依位置指明其餘項目，並依列中各項目的位置指明清單列中的項目。

### 欄位與衍生值

`fluidui.FieldOf` 將 `current` 的一個欄位呈現為控制項可繫結的值，因此在**標題**中輸入內容會變更 `Title`，但不會影響 `Body`。`fluidui.Computed` 會衍生一個值，並讓它保持最新；此處衍生的是筆記數量，以及應顯示表單還是提示。

### 表單及其動作

`fluidui.FormOf` 是以 `current` 為基礎的表單。只需 `Required`：在標題為空時按下**儲存**，欄位便會說明原因並取得焦點。表單中最後一個採用預設變體的按鈕會提交表單，如同在單行欄位中按 Enter；接著 `save` 會接收該時刻的筆記內容並執行。動作會依序逐一在 UI 執行緒之外執行，因此 `save` 和 `remove` 可以讀取及設定 `rows`，不需要鎖定。`DoWith` 和 `fluidui.With` 會以相同方式處理**刪除**。

### 儲存至磁碟

每次變更後，`fluidui.Keep` 都會在 UI 執行緒之外呼叫 `store`，因此介面不必等待磁碟作業。若儲存期間又有變更，則只會寫入最新的內容。`store` 會寫入新檔案再將其重新命名，因此即使寫入失敗也不會遺失任何內容。請將要儲存的內容放在 `os.UserConfigDir()`，不要放在應用程式旁邊，因為應用程式所在位置可能不允許寫入。

### 錯誤

若動作或 `Keep` 傳回錯誤，該錯誤會顯示在快顯通知中，因此 `store` 只需要說明發生了什麼問題。預設處理方式可以取代。`UI.OnActionError` 會接收每次失敗。

## 記錄清單

記錄清單由切片的 `fluidui.Property`、建立列的函式和 `Key` 組成。請以此取代 `main.go` 並執行。它包含兩則標題相同的筆記：

<!-- compile: rows -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type Note struct {
	ID, Title, Body string
}

func main() {
	notes := fluidui.NewProperty([]Note{
		{"1", "Shopping list", "Milk and eggs"},
		{"2", "Shopping list", "Flour and butter"},
	})
	current, opened := fluidui.NewProperty(Note{}), fluidui.NewProperty("Nothing opened yet")
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	records := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.List(notes, func(n Note) fluidui.Element { return fluidui.Text(n.Title) }).
				Key(func(n Note) string { return n.ID }).
				Select(current).
				OnRow(func(n Note) error {
					opened.Set("Opened note " + n.ID)
					return nil
				}).Height(fluidui.Px(120)),
			fluidui.Input().BindValue(body).Fluid(),
			fluidui.Text("").BindText(opened).Muted(),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "Records",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Records", Width: 420, Height: 300,
		Content: window.Content(records),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="兩筆標題相同的記錄，其中選取了第二筆，下方欄位顯示其內文以及開啟的是哪一則筆記" expand}

### 為何列需要鍵

按下第二列後會顯示**麵粉和奶油**，因為 `Key` 指定一列是由其 `ID` 識別，而不是由它顯示的內容識別。這樣才能安全地儲存或刪除所選列。鍵必須唯一、不得為空，而且在編輯記錄時不得變更，因此請使用 ID，絕不要使用標題。`Select` 需要 `Key`，若未提供便會拒絕啟動。

### 選取並開啟列

`Select` 會在 `current` 中保存整列的副本，而表單編輯的就是這份副本。`OnRow` 會在動作佇列上執行，並接收所選列在當下的內容，因此它可以執行耗時作業。

### 清單高度

除非指定高度，否則清單會填滿其父項目。在可捲動的項目內沒有可供填滿的高度，因此清單高度會等於其所有列的總高度，但不超過視窗高度，其餘內容則由清單自行捲動。

## 捲動回頂端

內容變更時，捲動區域會保留其位移，因此顯示另一個項目的頁面會從上一個項目停留的位置開始。當使用者導覽時，請呼叫 `UI.ScrollTo`，並以 `0, 0` 表示頂端。`ui` 是視窗的 `*fluidui.UI`，也就是其 `window.View` 的 `UI` 欄位：

```go
const pageArea = "page" // the ID given to the page's fluidui.ScrollArea

nav := fluidui.NewNav("notes") // the name of the page to start on, not an ID
nav.Watch(func(string) {
	ui.Post(func() { _ = ui.ScrollTo(pageArea, 0, 0) })
})
```

`ScrollToSmooth` 接受相同的引數，但會以緩動方式移至該處。兩者都會將位移限制在內容範圍內；若 ID 指向的不是捲動區域，兩者也都會傳回錯誤。

## 儲存至資料庫

### 定義資料表

`pkg/data` 以純 Go 將結構儲存在 SQLite 中，因此不會在組建中加入 C 程式庫。結構本身就是結構描述，且完全不需要 SQL，所以表單、列與記錄都是同一個值：

```go
type Note struct {
	ID    string
	Title string
	Body  string
}

db, err := data.OpenApp("notes") // data.db in the user's config folder
if err != nil {
	log.Fatal(err)
}
notes, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := notes.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### 繫結至介面

`all` 的繫結方式與任何 `Ref` 相同，而 `notes.Put` 和 `notes.Delete` 正是表單與動作所接受的函式，中間不需要任何轉接層：

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, notes.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, notes.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

如同任何動作，寫入會在 UI 執行緒之外執行，而且動作結束時清單已同步更新。失敗會成為該動作的錯誤。建立草稿時就為其指定 ID，這樣儲存兩次會更新同一筆記錄。

### 相依套件與重新命名

第一次匯入後請執行 `go mod tidy`，這會將驅動程式加入 `go.mod`。從未匯入 `pkg/data` 的專案不會包含 SQLite。若要重新命名欄位，請使用保存舊名稱的標記來保留其 ID，如 ``Heading string `data:"Title"` `` 所示；資料行及其值都會保留。其餘內容請參閱 `go doc github.com/wailsapp/wails/v3/pkg/data`。

下一篇：[視窗](/experimental/fluidui/windows/)。
