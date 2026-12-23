---
title: "清單、表單與資料"
description: "以單一 Go 檔案中的筆記應用程式，示範記錄清單、編輯單筆記錄的表單，以及將資料儲存於磁碟或資料庫。"
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

本指南示範大多數應用程式需要的部分：記錄清單、編輯單筆記錄的表單，以及在磁碟或資料庫中保存這些記錄的位置。指南先提供一個完整的應用程式，也就是單一檔案中的筆記應用程式，再逐一說明各部分。請用它取代`main.go`中的所有內容，然後儲存。

本文假設你已閱讀[狀態與繫結](/experimental/fluidui/state/)和
[事件與動作](/experimental/fluidui/events/)。如果你想逐步建置使用 SQLite 儲存資料的類似應用程式，請依照教學[使用 Go 與 FluidUI 建置筆記應用程式](/tutorials/05-notes-fluidui/)操作。
若要在不撰寫 Go 程式碼的情況下建立筆記應用程式，請參閱
[從資料檔案建立筆記應用程式](/experimental/constructor/notes-app/)。

## 完整的應用程式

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

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="包含三則筆記的筆記應用程式：清單中已選取「Groceries」，其標題和筆記已開啟供編輯，並顯示「Save」與「Delete」按鈕" expand}

## 筆記應用程式的運作方式

### 所有用途共用一個型別

`Note`負責四項工作：它是清單中的一列、表單的值、儲存動作的引數，也是寫入磁碟的內容。不需要在不同資料結構之間複製欄位。

### 視窗與狀態

`notes`是視窗，而`window.Content`會接收它，因為視窗只需要一個會傳回`Element`的函式。`rows`保存所有筆記。`current`保存目前正在編輯的筆記，也就是草稿。執行`save`時，對它所做的變更會套用至`rows`。

### 清單

`fluidui.List`會顯示`rows`，每列一個`Element`，而且只建立目前可見的列，因此一萬則筆記所需的資源與一個畫面能顯示的筆記相同。`Key`指定如何識別一列。`Select`會將選取的列複製到`current`，所以按下某列就會填入表單。若某個值的索引鍵不屬於任何一列，就不會選取任何項目；**新增筆記**正是以這種方式開始建立尚未加入清單的筆記，而刪除某列則會清空`current`。

### ID

只有測試會按下、輸入或讀取的項目才有 ID，而且這些 ID 都是常數，因此拼字錯誤會導致編譯失敗。其他項目不需要 ID：視窗會依位置識別其餘項目，並依各列中的位置識別清單列內的項目。

### 欄位與衍生值

`fluidui.FieldOf`會將`current`的一個欄位呈現為控制項可繫結的內容，因此在**標題**中輸入文字會變更`Title`，而不影響`Body`。`fluidui.Computed`會衍生一個值，並使其保持最新；此處衍生的是筆記數量，以及應顯示表單還是提示。

### 表單及其動作

`fluidui.FormOf`是以`current`為基礎的表單。只需要`Required`：在標題空白時按下**儲存**，該欄位便會說明原因並取得焦點。預設變體中的最後一個按鈕會提交表單，在單行欄位中按 Enter 也一樣；接著`save`會使用該時刻的筆記內容執行。動作會依序逐一在 UI 執行緒之外執行，因此`save`和`remove`可以讀取並設定`rows`，不需要鎖定。`DoWith`和`fluidui.With`會以相同方式處理**刪除**。

### 儲存至磁碟

每次變更後，`fluidui.Keep`都會在 UI 執行緒之外呼叫`store`，因此介面絕不會等待磁碟作業。若儲存期間又有變更，只會寫入最新的內容。`store`會寫入新檔案再重新命名，因此寫入失敗不會遺失任何資料。請將要儲存的內容放在`os.UserConfigDir()`中，而不是應用程式旁邊，因為應用程式所在的位置可能無法寫入。

### 錯誤

若動作或`Keep`傳回錯誤，錯誤會顯示在快顯通知中，因此`store`只需說明發生了什麼問題。你可以取代這項預設行為。`UI.OnActionError`會接收每一次失敗。

## 記錄清單

記錄清單由切片的`fluidui.Property`、建立列的函式，以及`Key`組成。請用以下內容取代`main.go`並執行。它包含兩則標題相同的筆記：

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

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="兩筆標題相同的記錄，其中第二筆已選取，下方欄位顯示其內文以及開啟的是哪一則筆記" expand}

### 列為何需要索引鍵

按下第二列後會顯示**Flour and butter**，因為`Key`指定無論一列顯示什麼，其識別依據都是它的`ID`。如此才能安全地儲存或刪除選取的列。索引鍵必須唯一、不得為空，而且在編輯記錄時不得變更，因此請使用 ID，絕不要使用標題。`Select`需要`Key`，缺少它就會拒絕啟動。

### 選取及開啟列

`Select`會在`current`中保存整列的副本，而表單編輯的就是這個副本。`OnRow`會以選取的列在動作佇列上執行，因此可以執行耗時操作；它接收到的是該列在選取當下的內容。

### 清單高度

除非指定高度，否則清單會填滿其父項目。在可捲動的項目內沒有可供填滿的高度，因此清單高度會等於其所有列的總高度，但不超過視窗高度，其餘內容則由清單本身捲動。

## 儲存至資料庫

### 定義資料表

`pkg/data`使用純 Go 將結構儲存在 SQLite 中，因此不會在建置中加入 C 程式庫。結構就是結構描述，而且不需要 SQL，因此表單、資料列與記錄都是同一個值：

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
store, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := store.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### 繫結至介面

`all`的繫結方式與任何`Ref`相同，而`store.Put`和`store.Delete`正是表單與動作所接收的函式，中間不需要任何轉換。`fields`代表表單欄位，與上方完整應用程式中的用法相同：

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, store.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, store.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

如同任何動作，寫入會在 UI 執行緒之外執行，而在動作結束時，清單也已隨之更新。若作業失敗，其錯誤就是該動作的錯誤。建立草稿時就為它指定 ID，這樣儲存兩次時會更新同一筆記錄。

### 相依套件與重新命名

第一次匯入後請執行`go mod tidy`，它會將驅動程式加入`go.mod`。從未匯入`pkg/data`的專案不會包含 SQLite。若要重新命名欄位，請使用保存舊名稱的標籤來保留其 ID，如``Heading string `data:"Title"` ``所示，這樣資料行及其中的值都會保留。其餘內容請參閱`go doc github.com/wailsapp/wails/v3/pkg/data`。

下一篇：[畫面與導覽](/experimental/fluidui/screens/)。
