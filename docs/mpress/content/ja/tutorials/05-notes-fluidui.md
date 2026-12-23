---
title: "FluidUI で作る Go 製ノートアプリ"
description: "Web フロントエンドを使わず、GPU で描画し、SQLite に保存するノートアプリケーションを、1 つの Go ファイルに手作業で記述します"
slug: "tutorials/05-notes-fluidui"
sourcePath: "tutorials/05-notes-fluidui.md"
---

このチュートリアルでは、1 つの Go ファイルにノートアプリケーションを記述します。HTML も JavaScript も Web ビューも使用しません。すべてのウィジェットを GPU が描画し、Go コードがインターフェース全体を構成します。

![完成したノートアプリケーション](/assets/tutorials/notes-fluidui/finished.png)

@note{type="caution" title="試験的機能"}
FluidUI は、明示的な有効化が必要な試験的機能です。このチュートリアルを始める前に、[有効にしてください](/experimental/fluidui/#turn-it-on)。

@end

@note{type="tip"}
JSON ファイルに保存する同様のアプリを一度に作成する方法については、[リスト、フォーム、データ](/experimental/fluidui/notes-app/)を参照してください。Go を書かずに作成する方法については、[データファイルから作るノートアプリ](/experimental/constructor/notes-app/)を参照してください。

@end

## 作成するもの

- 左側にノートの一覧、右側に選択したノートを編集するフォーム
- 新規作成、保存、削除
- SQL を使わない SQLite ストレージ
- ほかの人に渡せるパッケージ済みアプリケーション
- iOS と Android で動作する同じアプリケーション

## 学ぶこと

- 行、フォーム、保存レコードのすべてを 1 つの構造体で表せる理由
- プロパティで状態とウィジェットを接続する方法
- 時間のかかる処理をアクションによってインターフェースから切り離す方法
- Wails アプリケーションの構成：`application.New`、`app.Window`から作成するウィンドウ、`app.Run`
- 1つのレイアウトをウィンドウとスマートフォンの両方に適合させる方法
- エージェントと同じように、ターミナルからアプリケーションを確認する方法

## FluidUI をインストールする

[Go 1.26](https://go.dev/dl/) 以降と Git に加え、システム固有の要件を満たす必要があります。`wails3`をインストールしてください。次の手順で FluidUI テンプレートからプロジェクトを作成すると、そのプロジェクトで FluidUI が有効になります。詳しくは[有効にする](/experimental/fluidui/#turn-it-on)を参照してください。

@tabs{sync-key="platform"}
[macOS]
`xcode-select --install`から Xcode Command Line Tools もインストールする必要があります。

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Windows]
PowerShell で次を実行します。

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Linux]
C コンパイラーと、GTK 4および WebKitGTK 6.0の開発パッケージも必要です。Ubuntu または Debian では、`sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`を実行します。

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

@end

`wails3`から想定外の内容が出力された場合は、`PATH`上で古い`wails3`が新しいものより先に配置されている可能性があります。`which -a wails3`（PowerShell では`where.exe wails3`）を実行すると、すべてのコピーが試行順に表示されます。

@note{type="tip" title="GPU のない仮想マシンの場合"}
Windows または Linux では、使用するすべてのターミナルで `export WAILS_FLUIDUI_SOFTWARE=1` を実行してください。実行しない場合、アプリケーションは停止し、その理由を表示します。PowerShell では `$env:WAILS_FLUIDUI_SOFTWARE = "1"` を実行します。

@end

## アプリを作成する

@steps
### プロジェクトを作成する

Go テンプレートを名前で指定します。`-t`を指定しない場合、`wails3 init`は Web フロントエンドを作成します。

```bash
wails3 init -n notes -t fluid-starter
cd notes
wails3 dev
```

初回はレンダラーの準備とツールキットのコンパイルが行われるため、1～2 分かかります。その後ウィンドウが開き、名前の入力を求められます。名前を入力し、**Greet**を押してください。

![スターターアプリケーション](/assets/tutorials/notes-fluidui/hello.png)

`wails3 dev`は実行したままにしてください。`.go`ファイルを保存するたびに、アプリケーションが再ビルドされて再起動します。コードをコンパイルできない場合はターミナルにエラーが表示され、修正するまでアプリケーションは開いたままになります。

`main.go`を開きます。この 1 ファイルがアプリケーション全体です。

### ノートの一覧を表示する

`main.go`の内容をすべて次のコードに置き換え、保存します。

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

![一覧に表示された 3 件のノート](/assets/tutorials/notes-fluidui/list.png)

`main`から始めてください。これは、すべての Wails アプリケーションで共通です。`application.New`はアプリケーションを作成します。アプリケーションは、ウィンドウのコンテンツ以外のすべて、つまり名前、メニュー、ダイアログ、サービス、イベントを管理します。ウィンドウは`app.Window`から作成し、`NewFluidUIWindow`でタイトルとサイズを指定してウィンドウを1つ要求します。`app.Run`はアプリケーションを起動し、終了するまで実行します。macOS では、この処理から戻りません。macOS では、アプリケーションが停止するように指定しない限り、最後のウィンドウを閉じても実行が継続します。その指定を行うのが`Mac`の行です。Windows と Linux では自動的に終了します。

ウィンドウに表示される内容が`window.Content`です。最初のフレームより前に実行され、ウィンドウ内のすべての要素を返す関数を受け取ります。

`fluidui.Property`は状態を表し、どの goroutine からでも安全に使用できます。すべてのウィジェットは`Element`であり、コンストラクターに修飾子をチェーンして構成します。レイアウトには flexbox を使用するため、`FlexRow`は子要素を横に並べ、`Grow(1)`は余った高さを一覧に割り当てます。

`fluidui.List`はノートごとに 1 つの`Element`を描画します。存在するのは表示範囲内の行だけなので、1 万件のノートでも、画面に収まる件数と同程度のコストで済みます。`Key`は行を識別するものを指定します。そのため、2 件のノートが同じ「Shopping」というタイトルでも、それぞれ別のノートとして維持されます。

### フォームでノートを編集する

`main.go`をもう一度置き換えます。これにより、編集中のノートを表す`current`と、そのノートを編集するフォームが追加されます。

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

2 番目の「Shopping」の行を押します。フォームに「Bread」と表示されます。内容を変更して**Save**を押すと、行にも変更が反映されます。タイトルを空にして**Save**を押すと、保存できない理由がフィールドに表示されます。

![フォームで開いたノート](/assets/tutorials/notes-fluidui/form.png)

`Select`は選択した行を`current`にコピーします。`current`は下書きです。入力内容によって下書きは変わりますが、`save`が実行されるまで一覧は変更されません。

`fluidui.FieldOf`は、構造体の 1 つのフィールドをコントロールがバインドできる形で公開します。そのため、**Title**に入力すると`Title`が変わり、`Body`は変更されません。`BindValue`はコントロールを双方向に接続します。

`fluidui.FormOf`は`current`に対するフォームです。検証に必要なのは`Required`だけです。フォームの末尾にあるデフォルトボタンで送信できます。単一行フィールドでは Enter キーでも送信でき、`save`はその時点のノートを受け取ります。

### 新規作成と削除を追加する

`main.go`をもう一度置き換えます。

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

**New note**を押し、内容を入力して保存します。次に、そのノートを選択して**Delete**を押します。

![何も選択されていないアプリケーション](/assets/tutorials/notes-fluidui/actions.png)

`fluidui.Computed`は値を導出し、最新の状態に保ちます。ここでは、フォームとヒントのどちらを表示するかを決めます。新しいノートにはすぐに ID が割り当てられますが、まだ一覧にはありません。どの行にも存在しないキーを持つ値では、何も選択されないためです。選択中の行を削除すると`current`が空になり、ヒントが再び表示されます。

アクションは UI スレッドの外で、順番に 1 つずつ実行されます。そのため、`save`と`remove`はロックなしで`rows`を読み書きでき、処理にどれだけ時間がかかっても構いません。`DoWith`と`fluidui.With`は、ボタンを押した時点のノートを**Delete**に渡します。

アクションがエラーを返すと、アプリケーションはそのエラーをトーストで表示します。

### ノートをデータベースに保存する

アプリケーションを閉じると、ノートは失われます。これを解決するため、`main.go`を次のコードに置き換えます。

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

`pkg/data`は新しいインポートなので、`go.mod`にはそのドライバーが必要です。別のターミナルを開き、同じフォルダーで次のコマンドを一度実行します。

```bash
go mod tidy
```

`wails3 dev`は`go.mod`の変更を検出して再ビルドします。古い`wails3`で作成したプロジェクトでは Go ファイルだけが監視されるため、`main.go`をもう一度保存してください。アプリケーションは空の一覧で起動します。ノートを追加してウィンドウを閉じ、もう一度実行すると、そのノートが残っています。

前の手順と比べてみてください。`save` と `remove`、そしてサンプルデータがなくなっています。構造体がスキーマです。`data.Open` がテーブルを作成するか、新しい要素を追加するため、SQL はありません。`store.Rows` は通常のプロパティと同様にバインドされるライブリストなので、書き込みのたびにリストへ反映されます。`store.Put` と `store.Delete` は `FormOf` と `With` が受け取る形式になっているため、そのまま接続できます。

`data.OpenApp("notes")` は `data.db` をアプリケーションの隣ではなく、ユーザー設定フォルダーに保存します。アプリケーションの配置場所によっては、書き込みができない場合があるためです。これは Pure Go の SQLite なので、ビルドに C ライブラリは追加されません。また、`pkg/data` を一度もインポートしないプロジェクトには含まれません。

### 外観を変更する

ウィジェットのセットは 1 つだけです。スキンが変更するのは外観と動きであり、動作は一切変えません。外観はウィンドウではなくコンテンツに属するため、`window.Content` のオプションです。インポートに `"github.com/wailsapp/wails/v3/pkg/fluidui/skins"` を追加し、`main` を次の内容に置き換えてください。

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

テーマはウィジェットを置き換えるのではなく、同じウィジェットを変更するため、すべてのコントロールに適用されます。トークンのスペルを間違えると、使用可能な名前とともにエラーが報告されます。ウィンドウは、システムのライトまたはダークの外観設定に従います。

### 2 つ目のウィンドウを開く

2 つ目のウィンドウは、もう一度呼び出すだけで作成できます。このウィンドウには、同じライブリストから取得したノート数が表示されるため、保存のたびに更新されます。両方のウィンドウで共有できるように、データベースを `main` に移し、`OnShutdown` で閉じます。macOS では、アプリケーションを終了しても `app.Run` から戻らないため、`main` 内の `defer` が実行されない可能性があります。`OnShutdown` が実行される時点で、処理中の保存は完了しています。`main.go` を次の内容に置き換えてください。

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

どちらのウィンドウも画面中央に開き、後から作成したウィンドウが手前に表示されるため、Stats を脇へ移動してください。一方のウィンドウでノートを保存すると、もう一方のカウントが変わります。各ウィンドウには固有のウィジェットがありますが、両方にバインドされた値は同じ 1 つの値です。

`NewFluidUIWindow` はいつでも機能するため、ボタンの `Do` からウィンドウを開くこともできます。この例のような小さなウィンドウでは、`Width` と `Height` の代わりに `SizeToContent: true` を設定すると、表示内容に合ったサイズで開きます。指定した `Width` は固定され、高さは自動計算されます。そのため、`fluidui.Text` または `fluidui.NewTypography` のテキストはその幅で折り返されますが、`.Truncate()` を指定すると 1 行に保たれます。返されるのは Wails ウィンドウなので、`SetTitle`、`Close` をはじめとするウィンドウ API を利用でき、`app.Window.GetByName("stats")` で検索できます。オプション名は Web ウィンドウと同じで、たとえば `MinWidth`、`X`、`Frameless`、`Mac` があります。また、`app.Window.NewWithOptions` を使えば、これらのウィンドウと同じアプリケーション内に Web ウィンドウを並存させることもできます。

これは通常の Wails アプリケーションなので、Wails のほかの機能もすべて利用できます。メニューは `app.Menu.Set` に配置し、Windows と Linux で表示するウィンドウには `UseApplicationMenu: true` を指定します。サービスは `application.Options` に配置し、イベントは `app.Event` を介して処理します。このチュートリアルシリーズのほかの内容と同じです。

### ターミナルから確認する

Ctrl+C で `wails3 dev` を停止してください。エージェントは次の方法で作業結果を確認します。あなたも同じように確認できます。

```bash
wails3 shot --out notes.png
wails3 shot --dark --width 800 --height 600 --out dark.png
```

`wails3 shot` はプロジェクトをビルドして実行し、画面外のウィンドウに最初のウィンドウを描画してから停止します。ビルドエラーはテキストとして返されます。`go doc` がリファレンスであり、すべてのウィジェットを網羅しています。

```bash
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/data Store
```

プロジェクトの `AGENTS.md` は同じ内容をエージェントに伝えるため、「ノートの下に単語数を追加して」のように変更を依頼できます。実行中のアプリケーションも操作できるようにするには、アドレスを指定して起動します。

@tabs{sync-key="platform"}
[macOS]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
PowerShell では、次を実行します。

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

これにより、すべてのウィジェットの一覧表示、クリック、入力、スクリーンショットの撮影、発生した内容の読み取りを行うツールを備えた [MCP](https://modelcontextprotocol.io) が `http://127.0.0.1:8765/mcp` で提供されます。アドレスを設定しない限り無効であり、ビルド済みアプリケーションでは提供自体ができません。

### スマートフォンで実行する

同じファイルが iOS と Android で動作します。スマートフォンでは、画面が狭いことと、アプリケーションの最初のウィンドウしか表示されないことの 2 点が異なるため、Stats は表示されません。

リストの幅は280ピクセルで、フォームが残りの領域を占めるため、スマートフォンではフォームの領域がほとんど残りません。代わりに、行を折り返せるようにします。`Basis`は各部分が希望する幅、`Grow`は残りの領域に対する各部分の配分、`Wrap`は収まらない部分を独立した行に移動します。幅の広いウィンドウでは、これまでどおりリストとフォームが横に並び、スマートフォンではリストがフォームの上に配置されます。`notes`関数を次の内容に置き換えてください。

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

4点を変更しました。リストの`.Width(fluidui.Px(280)).NoShrink()`を`.Basis(fluidui.Px(280)).Grow(1)`に変更し、テキストとフォームでは`.Grow(1)`を`.Basis(fluidui.Px(320)).Grow(2)`に置き換え、行の末尾に`.Wrap()`を指定しました。`wails3 dev`を実行してウィンドウの幅を狭くすると、フォームがリストの下に移動します。

スマートフォンに配置するには、[スマートフォンとタブレット](/experimental/fluidui/mobile/#what-you-need)に記載されているものをインストールします。iPhoneの場合はMacにXcodeを、Androidの場合はNDKを含むAndroid SDKをインストールしてください。その後、プロジェクトで次を実行します。

```bash
# The iOS Simulator
wails3 run --target ios/arm64
# The Android Emulator on a Mac with Apple silicon, or an Android phone (not yet tried)
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

各コマンドはアプリケーションをビルドし、インストールして起動します。ノートはスマートフォン上のアプリケーション専用ストレージに保存されます。

PC 上の Android Emulator は x86_64 Android を実行します。この環境では、新しいシステムコールが導入される前から x86_64 に残されている一部のシステムコールを使用するアプリケーションは停止され、`data` が使用する SQLite はそれらのシステムコールを使用します。アップストリームで修正されるまでは、`android/amd64` を実行する前に、プロジェクトの参照先をパッチ適用済みのコピーに変更してください。

```bash
go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1
go mod tidy
```

実機のスマートフォンと Apple シリコン搭載 Mac 上のエミュレーターは arm64 Android を実行するため、この対応は一切不要です。

@video{src="/assets/videos/notes-phones-av1.mp4, /assets/videos/notes-phones-h264.mp4" poster="/assets/videos/notes-phones-poster.webp" title="iOS SimulatorとAndroid Emulator上のノートアプリケーション：2件のノートを追加して開き、そのうち1件を削除する様子" width="1248" height="1320"}

@image{light="/assets/tutorials/notes-fluidui/phones-light.webp" dark="/assets/tutorials/notes-fluidui/phones-dark.webp" alt="iOS Simulator と Android Emulator 上のノートアプリケーション。フォームの上のリストに 2 件のノートがあり、フォームにはそのうち最初のノートが表示されている"}

iPhoneでは、画面の空いている部分をタップしてキーボードを閉じます。Androidのキーボードには、そのためのキーがあります。`wails3 shot`とMCPアドレスはデスクトップ用であり、スマートフォン向けビルドにはどちらもありません。

### ビルドして引き渡す

```bash
wails3 build
wails3 package
```

`wails3 build` はアプリケーションを `bin/` に配置します。ほかのファイルは必要ありません。`wails3 package` は、ほかの人に渡すためのものも追加します。macOS では `.dmg`、Windows ではほかに何もインストールする必要がないインストーラー、Linux では `.deb`、`.rpm`、Arch、AppImage の各パッケージが、すべて `bin/` に作成されます。`wails.yaml` の `formats` に記載されているものを作成し、このコンピューターで作成できないものは理由を示してスキップします。

ファイルマネージャーからパッケージ化されたアプリケーションを開き、ノートを追加して閉じ、もう一度開いてください。

@end

## 問題が発生した場合

| 表示される内容 | 意味 |
| --- | --- |
| `wails3 init` からの `invalid remote git URL` | 使用している `wails3` は `fluid-starter` を認識しないため、古いコピーです。`wails3 version` を確認してください |
| `wails3` がヘルプを表示するだけで、何も実行しない | 同じく、そのコマンドを認識しない古いコピーです |
| `pkg/data` に対する `no required module provides package` または `missing go.sum entry` | プロジェクト内で `go mod tidy` を実行してください。Go が提案する `go get` の行は、ここで必要なものではありません |
| Android Emulator でアプリケーションが開いてすぐに閉じ、ログに `hardware GPU required` と表示される | エミュレーターがソフトウェアレンダリングを使用しています。コンピューターの GPU を使用して起動してください: `emulator -avd <name> -gpu host` |
| `wails3 run`からの`requires an Android NDK` | [スマートフォンとタブレット](/experimental/fluidui/mobile/#android-tools)の説明に従ってNDKをインストールし、`ANDROID_HOME`を設定する |
| アプリケーションが起動を拒否し、レンダリングについてのメッセージが表示される | このコンピューターには、ツールキットで使用できる GPU がありません。Windows または Linux では、一度実行するために `WAILS_FLUIDUI_SOFTWARE=1` を設定してください。macOS では GPU が必要です |

## 次のステップ

- [FluidUI の仕組み](/experimental/fluidui/how-it-works/)では、このチュートリアルで使用した考え方を説明しています。後続のガイドでは、それぞれについてさらに詳しく解説します
- `wails3 docs` を実行して、ブラウザーでドキュメントサイトを開きます
- [Windows ガイド](/experimental/fluidui/windows/)では、メニュー、ダイアログ、トレイについて説明しています。これらはどの Wails アプリケーションでも同じです
- ビジュアルエディターの Constructor では、ドラッグ＆ドロップで同じウィジェットを構築できます。`wails3 constructor` を実行してください
- このチュートリアルで推測が必要だった箇所も含め、[気付いたことをお知らせください](https://github.com/wailsapp/wails/discussions/categories/experiments)
