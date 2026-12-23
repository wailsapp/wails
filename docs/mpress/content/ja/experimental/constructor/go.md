---
title: "ビューを Go に接続する"
description: "ビューを Go のプロパティやアクションにバインドし、フォーム、リスト、起動時に読み込むデータを扱い、Go とビューを組み合わせ、最終的に JSON を使わない構成へ移行します。"
slug: "experimental/constructor/go"
sourcePath: "experimental/constructor/go.md"
---

ビューにロジックを含めることはありません。ビューでは Go の状態とアクションに名前を付け、Wails がそれらを接続します。

@image{light="/assets/constructor/events-light.webp" dark="/assets/constructor/events-dark.webp" alt="Save ボタンの Properties：ラベル、バリアント、バインディング、および preferences.save を呼び出す Click イベント" expand}

## プロパティとアクションを追加する

`views/preferences.go` にカウンターを追加します。構造体に新しいフィールドを 2 つ、その下に新しいメソッドを 1 つ追加します。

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

ビューからバインドできるのはエクスポートされたフィールドであり、エクスポートされていないフィールドは自由に使用できます。プロパティの `Get()` は値を読み取り、`Set()` は値を変更します。ビューはその変更に追従します。保存すると、実行プロセスによってバインディングが再生成され、再ビルド後に再起動されます。

### ビューで新しい名前を使用する

新しい名前が使用可能になり、Constructor にも表示されます。ビュー内のページの `children` リストで、Save ボタンの後に次の 2 つのノードを追加します。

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

`preferences.tap` は型 `Preferences` の `Tap` メソッドを表し、`preferences.count` はその `Count` フィールドを表します。コンパイルが必要だったのは Go の変更です。その後のビューの変更には必要ありませんでした。

## フォーム、リスト、データ

### フォーム

フォームには 1 つのアクションが必要です。フィールドとボタンを `form` に配置し、その `submit` イベントを接続します。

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

`submit` は、単一行フィールドで Enter キーを押したときと、フォームの最後のプライマリボタンから発生します。`required`、`pattern`、`minlength`、`inputType` などのルールは、フィールドからフォーカスが外れたときと送信時に実行されます。検証に失敗したフィールドには理由が表示され、アクションは実行されません。フィールドに独自のメッセージを表示するには、アクションから `error` にバインドされたプロパティを設定します。`reset` は、送信に成功した後でフォームをクリアします。完全な一覧は各プロジェクトの `AGENTS.md` にあります。

### リスト

レコードのリストは、ビューとして記述された `fluidui.List` の「[レコードのリスト](/experimental/fluidui/notes-app/#lists-of-records)」です。Constructor で、**Blank** テンプレートまたはその他のテンプレートから作成したプロジェクトに構築します。

1. Library から **List** を追加し、右クリックして **Bind rows (records)…** を選択します。
2. `notes` などの名前を入力し、Enter キーを押します。`views/home.go` に行のプロパティが追加され、対応する構造体がなければ、それも追加されます。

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

   構造体の名前はプロパティ名から決まります。プロジェクトに構造体がすでにある場合、ポップオーバーには構造体ごとに **New rows of** も表示されます。同じ手順でリストも接続されます。`id` が行キーになり、`{row.title}` を表示する Text を含む Row が繰り返される行になります。その時点までに構造体を変更していなければ、Undo を 1 回実行するだけで、Go の変更も含めてすべて取り消せます。キャンバスと Preview には 3 つのサンプル行が表示され、最初の行が編集対象になります。
3. リストを右クリックして **Bind selected (the chosen record)…** を選択し、Enter キーを押します。これにより `Selected fluidui.Property[Note]` が追加され、選択した行の値がそこに保持されます。
4. `Note` にフィールドを追加すると、そのフィールドを使用できるすべての場所で候補として表示されます。行内のコントロールを右クリックし、**Show a row field…** を選択すると、入力せずに `{row.title}` を指定できます。または、Inspector の **Row field** を使用します。別の場所にある Input を右クリックして **Bind value…** を選択すると、`home.selected.title` が候補に表示され、選択したレコードのそのフィールドを編集できます。
5. リストの **On click…** は、行を受け取るアクション `func (h *Home)
   Opened(row Note) error` を作成します。行内のボタンも同様に動作し、これを使用して行に Delete を追加します。

#### 行キーを選択する

Inspector の **Row key** では、構造体のフィールドから選択します。Constructor は、まず `id`、次に `uuid` または `guid`、次に `noteID` のような構造体固有のフィールド、次に `ID` で終わるフィールド、最後に `key` または `slug` を選びます。いずれも存在しなければ何も選ばず、その旨を表示します。タイトルは使用しません。同じタイトルを持つ 2 つのノートが 1 行として扱われてしまうためです。

#### ビューファイル内のリスト

同じリストをビューファイルで記述すると、次のようになります。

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

- 唯一の子要素が行になります。行内に複数のコントロールを配置するには、`row` または `card` を使用します。
- そのテキスト内にある `{row.title}` は行の `Title` を表し、`ID` は `{row.id}` を表します。行はその値から構築されるため、これらはありますが `bindings` はありません。構造体に存在しないフィールドを指定すると、アプリケーションがビューを読み込む際にそのフィールド名を報告します。`wails3 edit check` は構造体を参照できないため、サンプル行にそのフィールドがない場合にのみ警告します。
- 行の外観も同じ方法で選択します。バッジでは `"variant": "{row.tone}"` を使用するか、その `style` で `"background": "{row.colour}"` を使用します。コンポーネントが受け取れない値の場合はデフォルトが表示され、その値について一度だけ報告されます。行の外では、代わりに `variant` または `style.background` を文字列プロパティにバインドします。
- `rows` は一方向で、`selected` には `rowKey` が必要です。`string`、`bool`、`float64`、`[]string` のいずれかである `selected` のフィールドは、`home.selected.title` のように名前でバインドできます。
- 構造体を受け取るアクションには、リストの `click` または行内のコントロールから、その行が渡されます。それ以外の場所では、`"with": { "click": "home.selected" }` を使用して値の取得元を指定します。

#### プレーンテキストのリスト

テキストだけのリストも `fluidui.Property[[]string]` にできます。行には `items`、選択した項目を保持する `fluidui.Property[string]` には `value` を使用し、**Selectable** をオンにします。`value` をバインドすると、Constructor は Selectable をオンにします。`props` 内の `items` はキャンバス用のサンプル行であり、アプリケーションでは代わりにプロパティが表示されます。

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

テキスト行は、表示されるテキストだけで識別されます。同じ内容の 2 行は 1 つの選択肢になります。`value` がテキストを保持するため、どちらが押されたかを判別できず、選択状態を示すマークも両方に付きます。ユーザーが保存または削除できる項目には、この形式を使用しないでください。2 行が一致すると、`wails3 edit check` はサンプル行について警告します。行が Go から渡された場合は、開発実行時にターミナルと Console に警告が出力されます。

Go から `value` を設定すると、`selected` を設定した場合と同様にマークが移動し、クリアすると何も選択されなくなります。

### アプリケーションの起動時にデータを読み込む

ページを右クリックし、<strong>読み込み時…</strong>を選択します。これにより、ビューの型に空のメソッドが追加されます。

```go
// Load is an action home.view.json can call.
func (h *Home) Load() error {
	return nil
}
```

`h.Notes.Set([]Note{{ID: "1", Title: "First note"}})`など、読み込む内容をそのメソッドに実装します。

このメソッドは、ビューを最初に開いたときに UI スレッド外で一度だけ実行されます。保存によってビューが再読み込みされても再実行されず、ウィンドウを閉じて再度開いた場合も実行されません。`LoadView` より前に `main.go` で実行することもできます。Settings はこの方法で `preferences.Open()` を呼び出します。

保存するデータは、書き込めない場所に配置される可能性があるアプリケーションの隣ではなく、`os.UserConfigDir()` に保持してください。Settings の `views/preferences.go` はこの方法を使用します。

## Go とビューを組み合わせる

### ビュー内に Go を配置する

ビューには Go を含めることができます。`fluidui.Element` を返すメソッドをビューの型に追加します。

```go
// Stamp is Go inside the view.
func (h *Home) Stamp() fluidui.Element {
	return fluidui.Button("Drawn by Go").Do(func() error {
		h.Message.Set("Pressed in Go")
		return nil
	})
}
```

Library から **Go element** を追加し、Inspector の **Slot** に `home.stamp` を選択します。Constructor は Go を実行しないため、キャンバスと Preview には `Go element · home.stamp` と表示されたプレースホルダーが現れ、実行中のアプリケーションにはボタンが表示されます。ビューファイルでは 1 つのノードになります。

```json
{ "id": "stamp", "type": "go-element", "props": { "slot": "home.stamp" } }
```

`views.Register` がメソッドを自動的に接続します。ビューの型に属さない関数の場合は、`LoadView` より前に `bindings.Slot("home.stamp", build)` を呼び出します。

### Go 内にビューを配置する

Go にビューを含めることもできます。`Element` は、読み込んだビューを構築済みのツリー内に配置します。そのビューには周囲のスキンが適用され、バインディングとアクションはウィンドウ内と同様に機能します。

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

## ビューを Go に変換する（eject）

画面がビューでは扱いきれなくなったら、一度だけ Go として書き出します。

```sh
wails3 edit eject --view home.view.json
```

これにより、入力するはずだったコンストラクターを使って、`func HomeView(home *Home) fluidui.Element` を含む `views/home_view.go` が書き出されます。行のリストは、`Key`、`Select`、`OnRow` を持つ `fluidui.List` として出力されます。このファイルは自由に編集できます。生成済みであることを示すヘッダーはなく、ファイルが再び読み込まれることもないため、変換は一方向だけです。また、eject はこのファイルの上書きを拒否します。`main.go` から表示します。

```go
home := &views.Home{}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 560, Height: 620,
	Content: window.Content(func() fluidui.Element { return views.HomeView(home) }),
})
```

### 引き継がれないもの

Eject は引き継がれなかったものを出力し、それぞれがコード内の `TODO` になります。典型的なのはバインドされたテキストです。ビューではプロパティに値が設定されるまでビュー自身のテキストが表示されますが、Go ではプロパティが表示されるため、Go から値を設定してください。Constructor にはこの操作用のボタンがないため、ターミナルで実行してください。

次へ：[データファイルから作るメモアプリ](/experimental/constructor/notes-app/)。
