---
title: "使用 FluidUI 以 Go 建立筆記應用程式"
description: "在單一 Go 檔案中手動編寫筆記應用程式，由 GPU 繪製並儲存於 SQLite，不使用網頁前端"
slug: "tutorials/05-notes-fluidui"
sourcePath: "tutorials/05-notes-fluidui.md"
---

在本教學中，你將在單一 Go 檔案中編寫筆記應用程式。它不使用 HTML、JavaScript 或 Web View：每個小工具都由 GPU 繪製，而你的 Go 程式碼就是完整的介面。

![完成後的筆記應用程式](/assets/tutorials/notes-fluidui/finished.png)

@note{type="caution" title="實驗性功能"}
FluidUI 是一項可選用的實驗性功能。請先[啟用它](/experimental/fluidui/#turn-it-on)，再依照本教學操作。

@end

@note{type="tip"}
如需一步完成、將資料儲存到 JSON 檔案的類似應用程式，請參閱[清單、表單與資料](/experimental/fluidui/notes-app/)。如需在不撰寫 Go 程式碼的情況下建立應用程式，請參閱[從資料檔案建立筆記應用程式](/experimental/constructor/notes-app/)。

@end

## 你將建構的內容

- 左側是筆記清單，右側是用來編輯筆記的表單
- 新增、儲存及刪除
- 使用 SQLite 儲存，無須編寫 SQL
- 可交付給他人的封裝應用程式
- iOS 與 Android 上的同一個應用程式

## 你將學到的內容

- 為何只需一個 struct，就能同時表示資料列、表單及已儲存的記錄
- 屬性如何連接狀態與小工具
- 動作如何讓耗時工作遠離介面
- Wails 應用程式如何組成：`application.New`、來自`app.Window`的視窗，以及`app.Run`
- 同一個版面配置如何同時適應視窗和手機
- 如何像代理程式一樣，從終端機查看你的應用程式

## 安裝 FluidUI

你需要[Go 1.26](https://go.dev/dl/)或更新版本、Git，以及系統所需的項目。請安裝`wails3`。下一步使用 FluidUI 範本建立專案時，便會為該專案啟用 FluidUI，如[啟用它](/experimental/fluidui/#turn-it-on)所述：

@tabs{sync-key="platform"}
[macOS]
你還需要從`xcode-select --install`取得 Xcode Command Line Tools。

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Windows]
在 PowerShell 中：

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Linux]
你還需要 C 編譯器，以及 GTK 4和 WebKitGTK 6.0開發套件。在 Ubuntu 或 Debian 上：`sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`。

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

@end

如果`wails3`輸出任何非預期內容，可能是較舊的`wails3`在`PATH`中的位置排在新版本之前；`which -a wails3`（PowerShell 中為`where.exe wails3`）會依嘗試順序顯示每一份副本。

@note{type="tip" title="在沒有 GPU 的虛擬機器中"}
在 Windows 或 Linux 上，請在使用的每個終端機中執行`export WAILS_FLUIDUI_SOFTWARE=1`，否則應用程式會停止並說明原因。在 PowerShell 中，請執行`$env:WAILS_FLUIDUI_SOFTWARE = "1"`。

@end

## 建構應用程式

@steps
### 建立專案

依名稱指定 Go 範本。若未提供`-t`，`wails3 init`會建立網頁前端。

```bash
wails3 init -n notes -t fluid-starter
cd notes
wails3 dev
```

第一次執行時，這會準備轉譯器並編譯工具組，因此需要一到兩分鐘。接著會開啟視窗並詢問你的姓名。輸入姓名，然後按下**問候**。

![初始應用程式](/assets/tutorials/notes-fluidui/hello.png)

讓`wails3 dev`持續執行。每次儲存`.go`檔案時，它都會重新建構並重新啟動應用程式。如果程式碼無法編譯，錯誤會出現在終端機中，而應用程式會保持開啟，直到你修正錯誤。

開啟`main.go`。這一個檔案就是整個應用程式。

### 顯示筆記清單

將`main.go`中的所有內容替換成以下內容，然後儲存：

<!-- compile: list -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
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

![清單中的三則筆記](/assets/tutorials/notes-fluidui/list.png)

請從`main`開始，因為每個 Wails 應用程式都採用相同的方式。`application.New`會建立應用程式；應用程式擁有視窗內容以外的一切，包括名稱、選單、對話方塊、服務與事件。視窗由`app.Window`建立，而`NewFluidUIWindow`會要求建立一個具有標題與尺寸的視窗。`app.Run`會啟動應用程式，並持續執行直到應用程式結束；在 macOS 上，它不會傳回。在 macOS 上，除非應用程式另有要求，否則關閉最後一個視窗後仍會繼續執行，而`Mac`這一行就是提出該要求。Windows 與 Linux 則會自行結束。

`window.Content`就是視窗顯示的內容。它接受你的函式；該函式會在第一個畫格之前執行，並傳回視窗中的所有內容。

`fluidui.Property`代表狀態，而且可安全地從任何 goroutine 使用。每個小工具都是`Element`：先使用建構函式，再串接修飾方法。版面配置採用 flexbox，因此`FlexRow`會將子項目並排，而`Grow(1)`會將剩餘高度分配給清單。

`fluidui.List`會為每則筆記繪製一個`Element`，而且只有檢視範圍內的資料列會存在，因此一萬則筆記的成本與一個畫面所能容納的筆記相同。`Key`指定用來識別資料列的項目。因此，兩則筆記即使都以「Shopping」為標題，仍會保持為兩則不同的筆記。

### 在表單中編輯筆記

再次替換`main.go`。這會加入正在編輯的筆記`current`，以及用於該筆記的表單：

<!-- compile: form -->
```go
package main

import (
	"log"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(fluidui.Button("Save")),
		).Grow(1).Padding(24),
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

按下第二個「Shopping」資料列。表單會顯示「Bread」。修改內容並按下**儲存**，資料列便會隨之更新。清除標題並按下**儲存**，欄位便會說明無法儲存的原因。

![在表單中開啟的筆記](/assets/tutorials/notes-fluidui/form.png)

`Select`會將所選資料列複製到`current`。`current`是一份草稿：你輸入的內容會改變它，而在`save`執行前，清單不會受到影響。

`fluidui.FieldOf`會將 struct 的一個欄位呈現為控制項可繫結的內容，因此在**標題**中輸入文字會變更`Title`，而不影響`Body`。`BindValue`會建立控制項的雙向連接。

`fluidui.FormOf`是在`current`上的表單。驗證只需要`Required`。表單最後一個預設按鈕會提交表單，就像在單行欄位中按 Enter 一樣，而`save`會收到提交當下的筆記內容。

### 新增與刪除

再將`main.go`替換一次：

<!-- compile: actions -->
```go
package main

import (
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(slices.Clone(rows.Get()), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

按下**新增筆記**，填寫內容並儲存。接著選取該筆記，再按下**刪除**。

![未選取任何項目時的應用程式](/assets/tutorials/notes-fluidui/actions.png)

`fluidui.Computed`會衍生一個值並使其保持最新。在這裡，它會決定顯示表單還是提示。新筆記會立即取得 ID，但尚未加入清單，因為當某個值的鍵與任何資料列都不相符時，就不會選取任何項目。刪除所選資料列會清空`current`，使提示重新出現。

動作會依序逐一執行，而且不在 UI 執行緒上執行。因此，`save`和`remove`可以讀取並設定`rows`而無須加鎖，執行時間也不受限制。`DoWith`和`fluidui.With`會將你按下按鈕當下的筆記內容提供給**刪除**。

如果動作傳回錯誤，應用程式會以浮動通知顯示該錯誤。

### 將筆記儲存至資料庫

關閉應用程式後，你的筆記便會消失。請將`main.go`替換成以下內容來修正此問題：

<!-- compile: data -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

`pkg/data`是新的匯入項目，因此`go.mod`需要其驅動程式。在第二個終端機中切換至相同資料夾，然後執行一次以下指令：

```bash
go mod tidy
```

`wails3 dev`會偵測到`go.mod`變更並重新建構。在使用較舊`wails3`建立的專案中，它只會監看 Go 檔案，因此請再次儲存`main.go`。應用程式啟動時會顯示空白清單。新增一則筆記、關閉視窗並再次執行應用程式，該筆記仍會保留。

請與上一步比較。`save`和`remove`都不見了，範例資料也一樣。結構就是結構描述：`data.Open`會建立資料表或加入新增的內容，完全不需要 SQL。`store.Rows`是即時清單，能像任何屬性一樣繫結，因此每次寫入後，清單都會隨之更新。`store.Put`和`store.Delete`的形態符合`FormOf`和`With`所接受的形態，因此可以直接接上。

`data.OpenApp("notes")`會將`data.db`保存在使用者設定資料夾中，而不是放在應用程式旁邊，因為應用程式所在的位置可能無法寫入。它是純 Go 實作的 SQLite，因此不會在建置中加入 C 程式庫；從未匯入`pkg/data`的專案也不會包含它。

### 變更外觀

所有介面元件共用同一套小工具。面板會改變它們的外觀和動態，但絕不改變其功能。外觀屬於內容，而非視窗，因此它是`window.Content`的選項。將`"github.com/wailsapp/wails/v3/pkg/fluidui/skins"`加入匯入項目，並將`main`替換成以下內容：

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

每個控制項都會套用，因為佈景主題會變更相同的小工具，而不是將它們替換掉。若權杖拼錯，系統會回報可用的名稱。視窗會跟隨系統的淺色或深色外觀。

### 開啟第二個視窗

第二個視窗就是第二次呼叫。這個視窗會顯示筆記數量；資料來自同一份即時清單，因此每次儲存後都會隨之更新。資料庫移至`main`，讓兩個視窗能共用它，而`OnShutdown`會將它關閉。在 macOS 上，應用程式結束時`app.Run`不會返回，因此`main`中的`defer`可能永遠不會執行。當`OnShutdown`執行時，進行中的儲存作業都已完成。將`main.go`替換成以下內容：

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func stats(rows fluidui.Ref[[]Note]) fluidui.Element {
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	return fluidui.Text("").BindText(count).FontSize(24).Weight(600).Padding(24)
}

func main() {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:       "Notes",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() { db.Close() },
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(func() fluidui.Element { return notes(store, rows) }),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Name: "stats", Title: "Stats", Width: 260, Height: 120,
		Content: window.Content(func() fluidui.Element { return stats(rows) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

兩個視窗都會在螢幕中央開啟，最後建立的視窗會顯示在最上層，因此請將 Stats 移到旁邊。在其中一個視窗儲存筆記，另一個視窗中的數量便會改變。每個視窗都有自己的小工具，而在兩個視窗中繫結的值仍是同一個值。

`NewFluidUIWindow`隨時都能使用，因此按鈕的`Do`也可以開啟視窗。像這樣的小視窗可以設定`SizeToContent: true`，不必使用`Width`和`Height`；它會依顯示內容的大小開啟。您指定的`Width`會保持固定，並自動計算高度，因此來自`fluidui.Text`或`fluidui.NewTypography`的文字會在該寬度換行，除非`.Truncate()`將其限制為單行。它傳回的是 Wails 視窗，因此可以使用`SetTitle`、`Close`及視窗 API 的其餘部分，`app.Window.GetByName("stats")`也能找到它。其選項名稱與網頁視窗相同，例如`MinWidth`、`X`、`Frameless`和`Mac`；透過`app.Window.NewWithOptions`，網頁視窗也能與這些視窗並存於同一個應用程式中。

這是一般的 Wails 應用程式，因此 Wails 的其餘功能也都可用。選單放在`app.Menu.Set`中；若要讓視窗在 Windows 和 Linux 上顯示選單，請在該視窗上使用`UseApplicationMenu: true`。服務放在`application.Options`中，事件則透過`app.Event`傳遞，做法與這些教學的其他部分相同。

### 從終端機查看

按 Ctrl+C 停止`wails3 dev`。代理程式會用這種方式檢查自己的工作，您也可以這麼做：

```bash
wails3 shot --out notes.png
wails3 shot --dark --width 800 --height 600 --out dark.png
```

`wails3 shot`會建置並執行專案，在螢幕之外的視窗中繪製第一個視窗，然後停止。若建置發生錯誤，會以文字傳回。`go doc`是參考資料，涵蓋每一種小工具：

```bash
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/data Store
```

專案的`AGENTS.md`會將同樣的內容教給代理程式，因此您可以要求它進行變更，例如「在筆記下方加入字數統計」。若也要讓它操作執行中的應用程式，請使用位址啟動：

@tabs{sync-key="platform"}
[macOS]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
在 PowerShell 中：

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

這會在`http://127.0.0.1:8765/mcp`提供[MCP](https://modelcontextprotocol.io)服務，並提供列出所有小工具、點擊、輸入、擷取螢幕畫面及讀取所發生事件的工具。除非設定位址，否則此功能會關閉；建置完成的應用程式完全無法提供此服務。

### 在手機上執行

同一個檔案可在 iOS 與 Android 上執行。手機上有兩點不同：螢幕較窄，而且手機只會顯示應用程式的第一個視窗，因此不會顯示 Stats。

清單的寬度是280像素，表單則占用其餘空間；在手機上，這會讓表單幾乎沒有空間。改為允許這一列換行。`Basis`是元件期望的寬度，`Grow`是它在剩餘空間中所占的比例，而`Wrap`會將放不下的元件移到單獨一行。在寬視窗中，清單和表單會像之前一樣並排顯示；在手機上，清單則會移到表單上方。將`notes`函式替換為以下內容：

<!-- compile: phone -->
```go
func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Basis(fluidui.Px(280)).Grow(1).Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Basis(fluidui.Px(320)).Grow(2).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Basis(fluidui.Px(320)).Grow(2).Padding(24),
	).Wrap()
}
```

這裡變更了四處：清單上的`.Width(fluidui.Px(280)).NoShrink()`現在改為`.Basis(fluidui.Px(280)).Grow(1)`，文字和表單以`.Basis(fluidui.Px(320)).Grow(2)`取代`.Grow(1)`，而這一列的結尾則加上`.Wrap()`。執行`wails3 dev`並縮窄視窗，表單便會移到清單下方。

若要將它安裝到手機上，請安裝[手機和平板電腦](/experimental/fluidui/mobile/#what-you-need)中列出的項目：若要用於 iPhone，請在 Mac 上安裝 Xcode；若要用於 Android，請安裝 Android SDK 及其 NDK。接著，在專案目錄中執行：

```bash
# The iOS Simulator
wails3 run --target ios/arm64
# The Android Emulator on a Mac with Apple silicon, or an Android phone (not yet tried)
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

每個命令都會建置、安裝並啟動應用程式。筆記會儲存在手機上，位於應用程式自己的儲存空間中。

PC 上的 Android Emulator 執行 x86_64 Android；如果應用程式呼叫了 x86_64 從較新版系統呼叫出現前保留下來的某些系統呼叫，系統便會阻止該應用程式執行，而 `data` 所使用的 SQLite 正會呼叫這些系統呼叫。在上游修正此問題之前，請先將專案指向修補過的副本，再執行 `android/amd64`：

```bash
go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1
go mod tidy
```

手機以及搭載 Apple 晶片的 Mac 上的模擬器都執行 arm64 Android，不需要進行上述任何處理。

@video{src="/assets/videos/notes-phones-av1.mp4, /assets/videos/notes-phones-h264.mp4" poster="/assets/videos/notes-phones-poster.webp" title="iOS Simulator 和 Android Emulator 上的筆記應用程式：新增並開啟兩則筆記，然後刪除其中一則" width="1248" height="1320"}

@image{light="/assets/tutorials/notes-fluidui/phones-light.webp" dark="/assets/tutorials/notes-fluidui/phones-dark.webp" alt="iOS 模擬器與 Android 模擬器中的筆記應用程式，表單上方的清單中有兩則筆記，表單顯示其中第一則筆記"}

在 iPhone 上，點一下螢幕的空白處即可收起鍵盤；Android 鍵盤則有用來收起鍵盤的按鍵。`wails3 shot`和 MCP 位址僅適用於桌面版：手機版建置不包含這兩者。

### 建置並交付

```bash
wails3 build
wails3 package
```

`wails3 build`會將應用程式放入`bin/`，且不需要任何其他檔案。`wails3 package`則會加入交付給他人的內容：在 macOS 上是`.dmg`；在 Windows 上是不需要安裝任何其他項目的安裝程式；在 Linux 上則是`.deb`、`.rpm`、Arch 和 AppImage 套件，全部都位於`bin/`。它會產生`wails.yaml`在`formats`下列出的項目；若這台電腦無法產生其中任何項目，則會略過並說明原因。

從檔案管理員開啟封裝後的應用程式，新增一則筆記，關閉後再重新開啟。

@end

## 如果發生問題

| 您看到的情況 | 代表的意義 |
| --- | --- |
| 來自`wails3 init`的`invalid remote git URL` | 您的`wails3`不認得`fluid-starter`，因此是較舊的版本。請檢查`wails3 version` |
| `wails3`印出說明後沒有執行任何動作 | 同樣是較舊的版本，不認得這個命令 |
| `pkg/data`的`no required module provides package`或`missing go.sum entry` | 請在專案中執行`go mod tidy`。Go 建議的`go get`那一行不是這裡所需的做法 |
| 應用程式在 Android 模擬器上開啟後立即關閉，且其記錄顯示 `hardware GPU required` | 模擬器正使用軟體繪圖。請改用電腦的 GPU 啟動：`emulator -avd <name> -gpu host` |
| 來自`wails3 run`的`requires an Android NDK` | 依照[手機和平板電腦](/experimental/fluidui/mobile/#android-tools)所示安裝 NDK，並設定`ANDROID_HOME` |
| 應用程式拒絕啟動，並提到算繪 | 這台電腦沒有工具組可使用的 GPU。在 Windows 或 Linux 上，設定`WAILS_FLUIDUI_SOFTWARE=1`即可執行一次；macOS 則需要 GPU |

## 後續步驟

- [FluidUI 的運作方式](/experimental/fluidui/how-it-works/)說明了本教學使用的概念，後續指南則會深入探討每個概念
- 執行`wails3 docs`，在瀏覽器中開啟文件網站
- [Windows 指南](/experimental/fluidui/windows/)涵蓋選單、對話方塊和系統匣，其用法與任何 Wails 應用程式相同
- 視覺化編輯器 Constructor 能以拖放方式建置相同的小工具：請執行`wails3 constructor`
- [請告訴我們您的發現](https://github.com/wailsapp/wails/discussions/categories/experiments)，包括本教學中任何讓您必須猜測的地方
