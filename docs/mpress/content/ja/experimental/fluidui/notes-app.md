---
title: "リスト、フォーム、データ"
description: "レコードのリスト、1件を編集するフォーム、ディスクまたはデータベースへの保存を、1つのGoファイルで作るノートアプリを通して説明します。"
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

このガイドでは、ほとんどのアプリケーションに必要な要素、つまりレコードのリスト、1件を編集するフォーム、そしてそれらをディスクまたはデータベースに保存する場所を説明します。1つのファイルに収めた完全なノートアプリを使用し、その各部分を順に解説します。`main.go`の内容をすべてこれに置き換えて、保存してください。

このガイドは、[状態とバインディング](/experimental/fluidui/state/)および
[イベントとアクション](/experimental/fluidui/events/)の内容を理解していることを前提としています。SQLite ストレージを使用して同様のアプリを
手順に沿って構築したい場合は、チュートリアル「[FluidUI を使用した Go によるノートアプリ](/tutorials/05-notes-fluidui/)」を参照してください。
Go コードを書かずにノートアプリを作成する方法については、
「[データファイルから作成するノートアプリ](/experimental/constructor/notes-app/)」を参照してください。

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

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="3件のノートがあるノートアプリ。リストで「Groceries」が選択され、そのタイトルと本文が編集用に開かれ、「Save」ボタンと「Delete」ボタンが表示されている" expand}

## ノートアプリの仕組み

### すべてに1つの型を使用する

`Note`は4つの役割を担います。リストの行、フォームの値、保存処理の引数、そしてディスクに保存されるデータです。異なるデータ構造の間でフィールドをコピーする必要はありません。

### ウィンドウと状態

`notes`はウィンドウです。ウィンドウに必要なのは`Element`を返す関数だけなので、`window.Content`はこれを受け取ります。`rows`はすべてのノートを保持します。`current`は編集中の1件を下書きとして保持します。`save`が実行されると、その変更が`rows`に反映されます。

### リスト

`fluidui.List`は`rows`を、1行につき1つの`Element`として表示します。画面内にある行だけが存在するため、1万件のノートでも画面1つ分と同程度のコストしかかかりません。`Key`は行を識別する値を指定します。`Select`は選択した行を`current`にコピーするため、行を押すとフォームに値が入ります。どの行にも存在しないキーを持つ値を指定すると、何も選択されません。**新しいノート**では、この仕組みにより、まだリストにないノートの作成を開始します。また、行を削除すると`current`が空になります。

### ID

IDを付けるのは、テストが押すもの、入力するもの、または読み取るものだけです。IDは定数なので、タイプミスがあればコンパイルに失敗します。それ以外には必要ありません。ウィンドウは残りの要素を配置場所で識別し、リストの行内にある要素も行内の配置場所で識別します。

### フィールドと派生値

`fluidui.FieldOf`は、`current`の1つのフィールドをコントロールがバインドできるものとして公開します。そのため、**タイトル**に入力すると`Title`だけが変更され、`Body`は変更されません。`fluidui.Computed`は値を導出し、その値を常に最新の状態に保ちます。ここでは、ノートの件数と、フォームとヒントのどちらを表示するかを導出します。

### フォームとそのアクション

`fluidui.FormOf`は`current`を対象とするフォームです。必要なのは`Required`だけです。タイトルが空の状態で**保存**を押すと、フィールドに理由が表示され、そのフィールドにフォーカスが移ります。デフォルトバリアントの最後のボタンはフォームを送信します。単一行フィールドでEnterを押した場合も同様です。`save`は、その時点のノートを受け取って実行されます。アクションはUIスレッド外で、順番に1つずつ実行されるため、`save`と`remove`はロックなしで`rows`を読み取り、設定できます。`DoWith`と`fluidui.With`は、**削除**にも同じ処理を適用します。

### ディスクへの保存

`fluidui.Keep`は変更のたびにUIスレッド外で`store`を呼び出すため、インターフェースがディスク処理を待つことはありません。保存中に変更が届いた場合、書き込まれるのは最新の変更だけです。`store`は新しいファイルに書き込んでから名前を変更するため、書き込みに失敗しても何も失われません。保存するデータは`os.UserConfigDir()`に置いてください。アプリケーションの隣には置かないでください。アプリケーションが書き込めない場所にある場合があります。

### エラー

アクションまたは`Keep`がエラーを返すと、そのエラーがトーストに表示されるため、`store`は問題の内容を示すだけで済みます。デフォルトの処理は置き換えられます。`UI.OnActionError`はすべての失敗を受け取ります。

## レコードのリスト

レコードのリストは、スライスの`fluidui.Property`、行を作成する関数、および`Key`で構成されます。`main.go`を次の内容に置き換えて実行してください。同じタイトルのノートが2件あります。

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

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="同じタイトルを持つ2件のレコード。2件目が選択され、下のフィールドにその本文と、どのノートが開かれたかが表示されている" expand}

### 行にキーが必要な理由

2行目を押すと**Flour and butter**が表示されます。これは、表示内容にかかわらず、その`ID`が行そのものであると`Key`が指定しているためです。これにより、選択した行を安全に保存または削除できます。キーは一意かつ空でない必要があり、レコードの編集中に変わってはなりません。そのため、タイトルではなく必ずIDを使用してください。`Select`には`Key`が必要であり、これがなければ起動しません。

### 行の選択とオープン

`Select`は行全体のコピーを`current`に保持し、フォームはそのコピーを編集します。`OnRow`は、選択された時点の行を受け取り、アクションキューで実行されるため、時間のかかる処理も行えます。

### リストの高さ

高さを指定しない限り、リストは親要素全体を埋めます。スクロールする要素の内側には埋めるべき高さがないため、リストの高さは行の合計に応じて、ウィンドウの高さまで伸びます。残りの部分はリスト自体がスクロールします。

## データベースへの保存

### テーブルを定義する

`pkg/data`はpure Goで構造体をSQLiteに保存するため、ビルドにCライブラリは追加されません。構造体がスキーマとなり、SQLは不要なので、フォーム、行、レコードは1つの値になります。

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

### インターフェースにバインドする

`all`は他の`Ref`と同じようにバインドされます。`store.Put`と`store.Delete`はフォームとアクションが直接受け取る関数であり、その間に介在するものはありません。上のアプリケーション全体と同様に、`fields`はフォームのフィールドを表します。

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, store.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, store.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

書き込みは他のアクションと同様にUIスレッド外で実行され、アクションが終了するまでにリストにも反映されます。失敗した場合は、そのアクションのエラーになります。下書きを作成するときにIDを割り当ててください。そうすれば、2回保存しても1件のレコードが更新されます。

### 依存関係と名前変更

最初のインポート後に`go mod tidy`を実行すると、ドライバーが`go.mod`に追加されます。`pkg/data`を一度もインポートしないプロジェクトにはSQLiteは含まれません。フィールド名を変更するには、``Heading string `data:"Title"` ``のように、古い名前を保持するタグを指定してIDを維持してください。これにより、列とその値は保持されます。詳しくは`go doc github.com/wailsapp/wails/v3/pkg/data`を参照してください。

次へ：[画面とナビゲーション](/experimental/fluidui/screens/)。
