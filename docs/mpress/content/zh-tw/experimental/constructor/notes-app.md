---
title: "從資料檔案建立筆記應用程式"
description: "使用檢視與資料檔案建立筆記應用程式，不必自行撰寫 Go 程式碼。"
slug: "experimental/constructor/notes-app"
sourcePath: "experimental/constructor/notes-app.md"
---

到目前為止，一切都從 Go 開始。這次則不是。只要四個命令，就能建立一個會儲存您所寫內容的筆記應用程式：

@image{light="/assets/constructor/notes-design-light.webp" dark="/assets/constructor/notes-design-dark.webp" alt="Constructor 中的 Notes 範例：畫布上的清單、編輯器與狀態列，各自連接至其屬性或動作" expand}

```sh
wails3 init -n notes -t views-blank
cd notes
wails3 edit data new note --fields 'title!,body:text,done:bool'
wails3 edit data scaffold note --view home --replace
wails3 dev
```

## 您會得到什麼

您會得到表單旁的一份筆記清單，以及「新增」、「儲存」和「刪除」功能。筆記會存入應用程式資料夾中`os.UserConfigDir()`底下的`data.db`，並在下次啟動時保留。
第一個物件會執行`go mod tidy`，因為這會將資料庫納入專案。沒有資料檔案的專案不會包含 SQLite。

## 建立資料物件

`wails3 edit data new`寫入了`views/data/note.data.json`，這是筆記的唯一真實來源。
它是純 JSON：一個檔案中有一個物件，且順序始終相同：

```json
{
  "version": 1,
  "name": "Note",
  "table": "note",
  "fields": [
    { "id": "id", "name": "ID", "type": "string", "key": true },
    { "id": "title", "name": "Title", "type": "string", "required": true },
    { "id": "body", "name": "Body", "type": "text" },
    { "id": "done", "name": "Done", "type": "bool" }
  ]
}
```

## 產生 Go 結構

`wails3 edit sync`會據此寫入`views/note_gen.go`。這個結構就像您自行撰寫的一樣，而且實際發布的就是此結構：

```go
type Note struct {
	ID    string `data:"id,key"`
	Title string `data:"title"`
	Body  string `data:"body"`
	Done  bool   `data:"done"`
}
```

## 建立檢視骨架

`wails3 edit data scaffold`寫入的是一般檢視，因此您可以像修改其他檢視一樣修改它。負責連接的是`data-source`節點，類似 Delphi 的`TDataSource`。它本身不會繪製任何內容：

```json
{ "id": "data", "type": "data-source", "props": { "object": "note", "name": "notes" } }
```

### 資料來源提供的名稱

清單和表單會繫結資料來源提供的內容，所用名稱與您自行建立的模型相同：

| 名稱 | 用途 |
| --- | --- |
| `notes.rows` | 清單的`rows` |
| `notes.current` | 清單的`selected`，也是表單所編輯的筆記 |
| `notes.current.title` | 其中一個欄位 |
| `notes.new` | 開始建立新筆記 |
| `notes.save` | 儲存`notes.current`。將它指定給表單的`submit`或按鈕的`click` |
| `notes.delete` | 刪除`notes.current` |
| `notes.remove` | 刪除使用它的資料列 |

加入`"order": "-title"`即可排序，多個欄位之間以逗號分隔；加入`"limit": 50`則可取得前五十筆。具有相同節點的兩個檢視會共用資料列。

## 在執行期間變更物件

在應用程式執行期間變更物件：

```sh
wails3 edit data add-field note mood
wails3 edit data scaffold note --view home --replace
```

不到一秒，該欄位就會出現在執行中的視窗內，不必編譯任何內容，而`wails3 dev`會在背後重新建置。在完成之前，視窗會使用依檔案建立的型別執行，記錄也會加以說明。每個命令都會以`rebuild`和`why`列印執行中的應用程式能否顯示變更以及原因。第一個物件會指出需要建置，因為應用程式當時尚未包含資料庫。

### 重新命名欄位

若要重新命名欄位：

```sh
wails3 edit data rename-field note title heading
```

ID 會保留，因此資料行及其值也會保留，而資料檔案會記住舊名稱。使用該欄位的檢視會隨之變更，但只會修改提及欄位名稱的位置；控制項的標籤（例如輸入欄位上方的**Title**）是可依需求修改的文字。如果某個檢視除了筆記清單外也包含其他項目的清單，則必須由您自行處理，因為`{row.title}`沒有指出所指的是哪個清單，命令也會加以說明。

`wails3 edit sync`會讀取您的 Go 程式碼，檢查`data.Where`、`data.OrderBy`、`data.Condition`和`data.Query`中的欄位名稱；若使用舊名稱，建置就會停止，並指出該欄位目前的名稱。它只能確定能夠與某個存放區建立關聯的查詢；如果查詢是在其他位置建立，則只有在沒有任何結構使用該名稱時才會回報。

### 移除欄位

如果檢視正在使用某個欄位，或記錄中仍存有該欄位的值，`wails3 edit data remove-field`就會拒絕移除。使用`--force`後，該欄位會從結構中移除，但其資料行和值仍會保留在資料庫中。使用名稱和型別相同的`add-field`可將它連同所有值一併還原。

## 新增掛鉤

對於無程式碼方式無法做到的事，可以新增掛鉤。它是產生之結構上的方法，放在其旁邊由您自行建立的檔案中：

```sh
wails3 edit data hook note BeforeSave
```

```go
func (n *Note) BeforeSave() error {
	n.Mood = "checked by a hook"
	return nil
}
```

掛鉤是 Go 程式碼，因此這個確實需要建置。`BeforeSave`可以變更筆記，或傳回錯誤以停止儲存；`BeforeDelete`則是用於刪除的對應方法。依檔案建立的型別沒有方法，因此當檔案內容領先建置結果時，掛鉤不會執行，記錄和命令都會加以說明。

## 完全離開無程式碼模式

若要完全離開無程式碼模式，請使用相同名稱撰寫模型。在`note_gen.go`旁建立型別`Notes`，其中包含`Rows`和`Current`屬性，以及`New`、`Save`、`Delete`和`Remove`，即可接管資料來源，而檢視不必變更。在 Go 中實作一個動作，只會取代該動作。`pkg/fluidui/view/datasource`中的`datasource.New`和`datasource.Bind`會以純 Go 提供`data-source`，而`fluidui.List`和`fluidui.FormOf`會直接接收其各個部分。

## 建置結果與檔案不一致時

如果`production`建置中沒有資料檔案對應的`note_gen.go`，就無法編譯，因為沒有任何內容定義檢視所使用的項目。如果其中的`note_gen.go`比資料檔案舊，應用程式會拒絕啟動並說明原因。`wails3 build`會先產生這些內容，因此只有在直接執行未進行此步驟的`go build`時，才會看到這種情況。
同步會拒絕下列情況：兩個物件使用同一名稱、兩個欄位使用同一 ID、存在您另外手動撰寫的結構，以及欄位未透過`remove-field`就從資料檔案中移除。

以 Go 編寫的同一個應用程式可參閱[編寫筆記應用程式](/experimental/fluidui/notes-app/)（單一檔案），以及[使用 FluidUI 以 Go 編寫 Notes](/tutorials/05-notes-fluidui/)（逐步教學）。

下一篇：[元件與佈景主題](/experimental/constructor/components-themes/)。
