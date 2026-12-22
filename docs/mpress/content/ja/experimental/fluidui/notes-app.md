---
title: "ノートアプリを作成する"
description: "1つのGoファイルで作るノートアプリ：プロパティ、アクション、リスト、そしてデータベース内のレコード。"
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

これは、ノートのリスト、1件を編集するフォーム、ディスク上のJSONを1つのファイルにまとめた完全なアプリケーションです。`main.go`の内容をすべてこれに置き換えて保存します。

よりゆっくりと進むステップ形式のバージョンでは、要素を一つずつ組み立て、データベースに保存します。
この手順に沿って進めるには、[FluidUI を使った Go のノートアプリ](/tutorials/05-notes-fluidui/)をお読みください。Go を書かずに
ノートアプリを作成するには、[データファイルから作るノートアプリ](/experimental/constructor/notes-app/)を参照してください。

## アプリケーション全体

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

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="3件のノートがあるノートアプリ。リストでは「買い物」が選択され、そのタイトルと本文が編集用に開かれ、「保存」ボタンと「削除」ボタンが表示されている" expand}

## ノートアプリの仕組み

### すべてに1つの型を使用する

`Note`には4つの役割があります。リストの行、フォームの値、保存処理の引数、そしてディスクに書き込まれるデータです。異なる構造の間でフィールドをコピーする必要はありません。

### ウィンドウと状態

`notes`がウィンドウです。ウィンドウに必要なのは`Element`を返す関数だけなので、`window.Content`はこれを受け取ります。`rows`にはすべてのノートが保持されます。`current`には編集中の1件が下書きとして保持されます。`save`が実行されると、その変更が`rows`に反映されます。

### リスト

`fluidui.List`は`rows`を、1行につき1つの`Element`として表示します。存在するのは表示範囲内の行だけなので、1万件のノートでも、必要なコストは画面に表示される件数分だけです。`Key`は行を識別する値を指定します。`Select`は選択された行を`current`へコピーするため、行を押すとフォームに値が入力されます。どの行にもないキーを持つ値を指定すると、何も選択されません。この仕組みにより、**新しいノート**では、まだリストにないノートを作成できます。また、行を削除すると`current`が空になります。

### ID

IDを持つのは、テストで押す、入力する、または読み取る対象だけです。IDは定数なので、タイプミスがあるとコンパイルに失敗します。それ以外にIDは不要です。ウィンドウは残りの要素をその位置で、リストの行は行内の位置で特定します。

### フィールドと導出値

`fluidui.FieldOf`は、`current`の1つのフィールドをコントロールがバインドできる形で提供します。そのため、**タイトル**に入力すると`Title`だけが変更され、`Body`は変更されません。`fluidui.Computed`は値を導出し、その値を常に最新に保ちます。ここでは、ノートの件数と、フォームとヒントのどちらを表示するかを導出します。

### フォームとそのアクション

`fluidui.FormOf`は`current`を対象とするフォームです。必要なのは`Required`だけです。タイトルが空の状態で**保存**を押すと、フィールドに理由が表示され、フォーカスが移ります。デフォルトバリアントの最後のボタンはフォームを送信します。単一行フィールドでEnterを押した場合も同様です。その時点のノートを引数として`save`が実行されます。アクションはUIスレッド外で1つずつ順番に実行されるため、`save`と`remove`はロックなしで`rows`を読み取り、設定できます。`DoWith`と`fluidui.With`により、**削除**にも同じ処理が適用されます。

### ディスクへの保存

`fluidui.Keep`は変更のたびに、UIスレッド外で`store`を呼び出すため、インターフェイスがディスク処理を待つことはありません。保存中に変更が届いた場合は、最新のものだけが書き込まれます。`store`は新しいファイルを書き込んでから名前を変更するため、書き込みに失敗しても何も失われません。保存するデータは`os.UserConfigDir()`に置いてください。アプリケーションの隣は書き込みできない場所である可能性があるため、そこには置かないでください。

### エラー

アクションまたは`Keep`がエラーを返すと、その内容がトーストに表示されるため、`store`は何が問題だったかを示すだけで済みます。デフォルトの処理は置き換えられます。`UI.OnActionError`はすべての失敗を受け取ります。

## レコードのリスト

レコードのリストは、スライスの`fluidui.Property`、行を作成する関数、`Key`で構成されます。`main.go`を次の内容に置き換えて実行してください。同じタイトルを持つノートが2件あります。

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

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="同じタイトルを持つ2件のレコード。2件目が選択され、その下のフィールドに本文と、どのノートが開かれたかが表示されている" expand}

### 行にキーが必要な理由

2行目を押すと**小麦粉とバター**が表示されます。これは、表示内容にかかわらず、行を識別するのはその`ID`であると`Key`が指定しているためです。これにより、選択した行を安全に保存または削除できます。キーは一意かつ空でない必要があり、レコードの編集中に変わってはなりません。そのため、タイトルではなく必ずIDを使用してください。`Select`には`Key`が必要であり、指定されていない場合は起動を拒否します。

### 行の選択とオープン

`Select`は行全体のコピーを`current`に保持し、フォームはそのコピーを編集します。`OnRow`は、選択された行を受け取ってアクションキュー上で実行されるため、時間のかかる処理も実行できます。渡されるのは、その時点での行の状態です。

### リストの高さ

高さを指定しない限り、リストは親要素全体を埋めます。スクロールする要素の内側には埋めるべき高さがないため、リストの高さは行の高さの合計となります。ただしウィンドウの高さが上限で、残りはリスト自体がスクロールします。

## 先頭までスクロールして戻る

スクロール領域は内容が変わってもオフセットを維持するため、別の項目を表示するページは、前の項目で最後に表示していた位置から始まります。ユーザーが移動したときに`UI.ScrollTo`を呼び出し、先頭を表す`0, 0`を渡します。`ui`は、ウィンドウの`*fluidui.UI`、つまりその`window.View`の`UI`フィールドです。

```go
const pageArea = "page" // the ID given to the page's fluidui.ScrollArea

nav := fluidui.NewNav("notes") // the name of the page to start on, not an ID
nav.Watch(func(string) {
	ui.Post(func() { _ = ui.ScrollTo(pageArea, 0, 0) })
})
```

`ScrollToSmooth`は同じ引数を取り、代わりに滑らかにその位置まで移動します。どちらもオフセットをコンテンツの範囲内に収め、スクロール領域ではないIDに対してはエラーを返します。

## データベースに保存する

### テーブルを定義する

`pkg/data`はpure Goで構造体をSQLiteに保存するため、ビルドにCライブラリは追加されません。構造体自体がスキーマとなり、SQLは使用しないため、フォーム、行、レコードは1つの値になります。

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

### インターフェイスにバインドする

`all`は他の`Ref`と同じようにバインドされます。`notes.Put`と`notes.Delete`はフォームとアクションが受け取る関数であり、その間に別の処理はありません。

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, notes.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, notes.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

書き込みは他のアクションと同様にUIスレッド外で実行され、アクションが終了するまでにリストにも反映されます。失敗した場合はアクションのエラーになります。下書きを作成するときにIDを割り当てると、2回保存しても同じ1件のレコードが更新されます。

### 依存関係と名前の変更

最初のインポート後に`go mod tidy`を実行すると、ドライバーが`go.mod`に追加されます。`pkg/data`を一度もインポートしないプロジェクトにはSQLiteが含まれません。フィールドの名前を変更するには、``Heading string `data:"Title"` ``のように、古い名前を保持するタグを付けてIDを維持します。これにより、列とその値が保持されます。残りについては`go doc github.com/wailsapp/wails/v3/pkg/data`を参照してください。

次へ：[ウィンドウ](/experimental/fluidui/windows/)。
