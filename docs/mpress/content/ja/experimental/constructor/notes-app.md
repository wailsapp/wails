---
title: "データファイルから作るノートアプリ"
description: "独自の Go コードを書かずに、ビューとデータファイルからノートアプリケーションを構築します。"
slug: "experimental/constructor/notes-app"
sourcePath: "experimental/constructor/notes-app.md"
---

ここまでの例はすべて Go から始まりましたが、この例は違います。4 つのコマンドで、入力した内容を保存するノートアプリを作成できます。

@image{light="/assets/constructor/notes-design-light.webp" dark="/assets/constructor/notes-design-dark.webp" alt="Constructor の Notes サンプル。キャンバス上のリスト、エディター、ステータスバーが、それぞれ対応するプロパティまたはアクションに接続されている" expand}

```sh
wails3 init -n notes -t views-blank
cd notes
wails3 edit data new note --fields 'title!,body:text,done:bool'
wails3 edit data scaffold note --view home --replace
wails3 dev
```

## 作成されるもの

New、Save、Delete を備えたフォームと、その横にノートのリストが表示されます。ノートは、アプリケーションのフォルダー内にある `os.UserConfigDir()` 配下の `data.db` に保存され、次回の起動時にも残っています。
最初のオブジェクトは `go mod tidy` を実行します。これによってデータベースがプロジェクトに追加されるためです。データファイルがないプロジェクトには SQLite は含まれません。

## データオブジェクトを作成する

`wails3 edit data new` によって、ノートの信頼できる唯一の情報源となる `views/data/note.data.json` が書き込まれました。これはプレーンな JSON であり、1 つのファイルに 1 つのオブジェクトが常に同じ順序で格納されています。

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

## Go 構造体を生成する

これを基に、`wails3 edit sync` は、自分で書くものと同様の構造体 `views/note_gen.go` を書き込みます。実際に配布されるのはこの構造体です。

```go
type Note struct {
	ID    string `data:"id,key"`
	Title string `data:"title"`
	Body  string `data:"body"`
	Done  bool   `data:"done"`
}
```

## ビューのひな形を生成する

`wails3 edit data scaffold` が書き込んだのは通常のビューなので、ほかのビューと同じように変更できます。これを接続するのが、Delphi の `TDataSource` に相当する `data-source` ノードです。このノード自体は何も描画しません。

```json
{ "id": "data", "type": "data-source", "props": { "object": "note", "name": "notes" } }
```

### データソースが提供する名前

リストとフォームは、独自のモデルにもあるような次の名前を使って、データソースが提供するものにバインドします。

| 名前 | 内容 |
| --- | --- |
| `notes.rows` | リストの `rows` |
| `notes.current` | リストの `selected`。フォームが編集するノートでもある |
| `notes.current.title` | そのフィールドの 1 つ |
| `notes.new` | 新しいノートの作成を開始する |
| `notes.save` | `notes.current` を保存する。フォームの `submit` またはボタンの `click` に指定する |
| `notes.delete` | `notes.current` を削除する |
| `notes.remove` | これが使用されている行を削除する |

並べ替えるには `"order": "-title"` を追加し、フィールドをカンマで区切ります。先頭の 50 件を取得するには `"limit": 50` を追加します。同じノードを持つ 2 つのビューは行を共有します。

## 実行中にオブジェクトを変更する

アプリケーションの実行中にオブジェクトを変更します。

```sh
wails3 edit data add-field note mood
wails3 edit data scaffold note --view home --replace
```

何もコンパイルしなくても、1 秒以内に実行中のウィンドウへフィールドが表示され、その背後で `wails3 dev` が再ビルドします。完了するまでは、ファイルから作成された型を使ってウィンドウが動作し、その旨がログに記録されます。各コマンドは、実行中のアプリケーションで変更を表示できるかどうかと、その理由を `rebuild` および `why` として出力します。最初のオブジェクトは、アプリケーションにまだデータベースがなかったため、ビルドが必要だと通知します。

### フィールド名を変更する

フィールド名を変更するには、次のようにします。

```sh
wails3 edit data rename-field note title heading
```

ID は変わらないため、列とその値は保持され、データファイルには以前の名前が記憶されます。そのフィールドを使用するビューも新しい名前に合わせて変更されますが、変更されるのはフィールド名を指定している箇所だけです。たとえば入力欄の上にある **Title** のようなコントロールのラベルはテキストなので、必要に応じて変更できます。ノート以外のリストも含むビューはそのまま残され、手動での対応が必要です。`{row.title}` だけではどのリストを指すか分からないためであり、コマンドにもその旨が表示されます。

`wails3 edit sync` は Go コードを読み取り、`data.Where`、`data.OrderBy`、`data.Condition`、`data.Query` 内のフィールド名を確認します。古い名前が残っていると、現在の名前を示してビルドを停止します。確実に判断できるのは、ストアとの関連付けが可能なクエリだけです。別の場所で作成されたクエリは、その名前を持つ構造体が 1 つもない場合に限って報告されます。

### フィールドを削除する

`wails3 edit data remove-field` は、ビューで使用されているフィールドや、レコードに値が保存されているフィールドの削除を拒否します。`--force` を指定すると、フィールドは構造体から削除されますが、その列と値はデータベースに残ります。同じ名前と型で `add-field` を実行すると、すべての値とともに復元されます。

## フックを追加する

ノーコードでは実現できない処理には、フックを追加します。フックは生成された構造体のメソッドであり、その隣にある独自のファイルに記述します。

```sh
wails3 edit data hook note BeforeSave
```

```go
func (n *Note) BeforeSave() error {
	n.Mood = "checked by a hook"
	return nil
}
```

フックは Go コードなので、この場合はビルドが必要です。`BeforeSave` はノートを変更できます。また、エラーを返して保存を中止することもできます。削除に対応するフックは `BeforeDelete` です。ファイルから作成された型にはメソッドがないため、ファイルがビルドより新しい間はフックが実行されず、ログとコマンドの両方にその旨が表示されます。

## ノーコードから移行する

ノーコードを完全にやめるには、同じ名前を持つモデルを記述します。`note_gen.go` の隣に、`Rows` および `Current` プロパティと、`New`、`Save`、`Delete`、`Remove` を備えた型 `Notes` を置くと、その型がデータソースを引き継ぎ、ビューを変更する必要はありません。Go で 1 つのアクションを実装すると、そのアクションだけが置き換わります。`pkg/fluidui/view/datasource` の `datasource.New` と `datasource.Bind` を使うと、プレーンな Go で `data-source` を取得でき、`fluidui.List` と `fluidui.FormOf` はその構成要素をそのまま受け取ります。

## ビルドとファイルが一致しない場合

データファイルに対応する `note_gen.go` がない `production` ビルドは、ビューが使用するものを何も定義していないため、コンパイルできません。`note_gen.go` がデータファイルより古い場合は、理由を示して起動を拒否します。`wails3 build` は最初にそれらを生成するため、この問題が発生するのは、それを行わなかった単独の `go build` を実行した場合だけです。
Sync は、同じ名前を持つ 2 つのオブジェクト、同じ ID を持つ 2 つのフィールド、手動でも記述した構造体、および `remove-field` を使わずにデータファイルから削除されたフィールドを拒否します。

同じアプリを Go で実装する方法については、1 ファイルにまとめた[メモアプリを作成する](/experimental/fluidui/notes-app/)と、手順を追って解説する[FluidUI を使用した Go のメモアプリ](/tutorials/05-notes-fluidui/)を参照してください。

次へ：[コンポーネントとテーマ](/experimental/constructor/components-themes/)。
