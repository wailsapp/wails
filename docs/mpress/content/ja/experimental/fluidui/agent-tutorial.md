---
title: "チュートリアル：AI エージェントを使ってビルドする"
description: "コーディングエージェントを Wails に接続し、アプリケーションを作成してコンポーネントを追加させ、作成されたものを操作します。"
slug: "experimental/fluidui/agent-tutorial"
sourcePath: "experimental/fluidui/agent-tutorial.md"
---

このチュートリアルでは、コーディングエージェントが作業し、その様子をあなたが見守ります。エージェントはアプリケーションを作成し、描画した内容を確認してコンポーネントを追加し、それを 3 回使用してから、実行中のアプリケーションのボタンを押します。後半では、ビューで構成されたプロジェクトに、まずファイルとして、次にあなたが見守る中で Constructor を使ってコンポーネントを追加します。

@image{light="/assets/fluidui/agent-tutorial-light.webp" dark="/assets/fluidui/agent-tutorial-dark.webp" alt="このチュートリアルでエージェントが作成するアプリケーション：1 つのコンポーネントから作られた 3 つのタイルの上にある挨拶フォーム" expand}

所要時間は約 20 分です。必要なものは次のとおりです。

- [有効にする](/experimental/fluidui/#turn-it-on)の説明に従って FluidUI を有効にした状態でインストールされた `wails3`。`wails3 doctor` が成功する必要があります。
- [MCP](https://modelcontextprotocol.io) に対応するエージェント。ここで示すコマンドは [Claude Code](https://claude.com/claude-code) 用ですが、Codex 用の同等のコマンドと、一般的な JSON 設定を読み取る任意のエージェント向けの設定も示します。

## 3 つのサーバー

エージェントは 3 つの MCP サーバーを介して Wails にアクセスします。このチュートリアルでは、そのすべてを使用します。

| サーバー | 起動方法 | エージェントが行うこと |
| --- | --- | --- |
| `wails3 mcp` | エージェントが起動する | プロジェクトの作成と描画、ビュー、コンポーネント、データファイルの編集、ビルド |
| 実行中のアプリケーション | `WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev` | ウィジェットの確認、クリックと入力、スクリーンショットの撮影、発生したことの読み取り |
| Constructor | **新しいコンポーネント**、続いて **エージェントにビルドを依頼** | あなたが見守る中、元に戻す操作 1 回分ずつ、Component Editor でコンポーネントを構築する |

エージェントは、すべての新規プロジェクトに含まれる `AGENTS.md` も読み取ります。これは、その種類のプロジェクトについて、実行方法、ウィジェット、状態、コンポーネントの仕組み、各ツールの用途を説明するガイドです。その横にある `CLAUDE.md` は、Claude Code にこのガイドを参照させます。

これらは、`mcp` タグを使用して構築された Web アプリケーション向けの [LLM Control (MCP)](/guides/mcp-service/) サーバーではありません。

## 1. `wails3 mcp` に接続する

### サーバーを追加する

エージェントが作業するフォルダーを作成し、そこにサーバーを追加します。

```sh
mkdir agent-apps
cd agent-apps
claude mcp add wails -- wails3 mcp
```

### その他のエージェント

Codex の場合は `codex mcp add wails -- wails3 mcp` を使用します。その他のエージェントでは、次の設定を使用します。

```json
{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }
```

### 接続を確認する

接続できることを確認します。

```sh
claude mcp list
```

```text
wails: wails3 mcp - ✔ Connected
```

### 動作範囲とトークン

エージェントは作業中のフォルダーでサーバーを起動し、サーバーはそのフォルダー内でのみ動作します。エージェントが接続時に読み取るサーバーの指示には、トークンが含まれています。エージェントは、何かを変更するかプロセスを開始する各ツールで、そのトークンを `token` として送信します。読み取りまたは描画だけを行うツールには必要ありません。トークンをコピーする必要はありません。

`claude mcp add` を使用すると、このフォルダー専用のサーバーになります。`--scope project` を使用すると、代わりに `.mcp.json` が書き込まれ、このフォルダーを開くすべてのユーザーが利用できます。その場合、Claude Code では「承認待ち」と表示され、そこで `claude` を起動して承認するまで使用できません。

## 2. アプリケーションを作成させる

### アプリケーションの作成を依頼する

`agent-apps` でエージェントを起動し、次のように依頼します。

```text
Use the wails MCP server to make a native Wails application called pulse. It has a
greeting form, and under it two tiles: Visits 1,204 and Sign-ups 87. Show me a picture.
```

### エージェントが呼び出すもの

エージェントが何を呼び出すか確認します。

1. `wails_project_templates` はテンプレートを一覧表示します。`native` と記されたテンプレートは、Web フロントエンドを使わず GPU で描画されます。`fluid-starter` は空のテンプレートです。`fluid-sidebar` や `fluid-tray` など 6 種類のレイアウトには、あらかじめアプリケーションの構成が配置されています。
2. `name: pulse` および `template: fluid-starter` を指定して `wails_project_init` を実行すると `agent-apps/pulse` が作成され、その内容が返されます。
3. エージェントは `pulse/AGENTS.md` と `main.go` を読み取り、独自のファイルツールで `main.go` を変更します。インターフェース全体がその 1 つのファイルに収められています。
4. `wails_project_shot` はアプリケーションをビルドし、画面上にウィンドウを表示せずに最初のウィンドウを描画して、その画像を返します。ビルドに失敗した場合は、代わりにコンパイラーのメッセージが返されます。各メッセージにはファイルと行が示され、エージェントはコードを修正して再試行します。

### ウィンドウのサイズと画像

スターターのウィンドウサイズは 420 × 220 で、画像にはその範囲に収まるものだけが表示されます。最初の画像ではタイルが切れたり押しつぶされたりして見えるため、`AGENTS.md` の指示に従い、エージェントは `FluidUIWindowOptions` の `Width` と `Height` を増やします。560 × 300 なら、フォームと横一列のタイルが収まります。画像はディスプレイのスケールで描画されます。Retina Mac では 1120 × 600、100% のディスプレイでは 560 × 300 です。

代わりに Web アプリケーションが作成された場合は、デフォルトのテンプレートが選択されています。`fluid-starter` を名前で指定してください。

## 3. コンポーネントを追加する

### 変更を依頼する

同じインターフェース要素を複数回必要とする変更を依頼します。

```text
Make the tile a component, and add a third one: Revenue £3,420.
```

### Go のコンポーネント

Go では、コンポーネントは `Element` を返す関数です。`AGENTS.md` に方法が示されているため、エージェントは次のような関数を記述します。

```go
// statTile is a caption over a large number.
func statTile(id, caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).ID(id+"-caption").FontSize(12).Muted(),
		fluidui.Text("").ID(id+"-value").BindText(value).FontSize(28).Weight(700),
	).ID(id).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

```go
visits, signups, revenue := fluidui.NewProperty("1,204"), fluidui.NewProperty("87"), fluidui.NewProperty("£3,420")
fluidui.FlexRow(
	statTile("visits", "Visits", visits),
	statTile("signups", "Sign-ups", signups),
	statTile("revenue", "Revenue", revenue),
).ID("tiles").Gap(12)
```

### 再利用を可能にする仕組み

再利用を可能にする要素は 2 つあります。ウィンドウ内で ID は一意であるため、内部の各 ID は渡された ID で始まります。そのため、2 番目のタイルの数値の ID は `signups-value` になります。また、値を `fluidui.Ref` として受け取るため、プロパティによって制御されます。アクションから `revenue` を設定すると、タイルも追従します。`Grow(1).Basis(fluidui.Px(0))` により、3 つのタイルには行が均等に割り当てられます。

`wails_project_shot` は、このページ上部の画像と同じ結果を、幅 560 のウィンドウに表示します。これより狭いウィンドウでは「£3,420」が折り返されるため、エージェントは再びウィンドウを広げます。

## 4. 実行中のアプリケーションを操作させる

画像は最初のフレームにすぎません。ボタンを押すには、アプリケーションが実行されており、エージェントから到達できるループバックアドレスが必要です。自分のターミナルで、`agent-apps/pulse` に移動して次を実行します。

@tabs{sync-key="platform"}
[macOS]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
PowerShell では次を実行します。

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

### 実行中のアプリケーションに接続する

ウィンドウが開くと、ログに `View automation: http://127.0.0.1:8765/mcp` と表示されます。`agent-apps` から、そのサーバーをエージェントに追加します。

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp
```

Codex の場合は `codex mcp add app --url http://127.0.0.1:8765/mcp` を使用します。新しいサーバーを認識させるためにエージェントを再起動し、次のように依頼します。

```text
In the running app, type Ada in the name field, press Greet, and show me the window.
```

### エージェントが行うこと

エージェントは、各ウィジェットの ID と位置を取得するために `inspect` を呼び出します。次に、人が操作するのと同じように `input` を使ってフィールドをクリックし、文字を入力して **挨拶** をクリックします。`view_trace` には、その結果として発生したフィールドの変更、ボタンのアクション、挨拶が「Who are you?」から「Hello, Ada」に変わったことが表示されます。`screenshot` は、画面上に表示されている状態のウィンドウを返します。

### 保存時の再ビルド

`main.go` を保存するたびに、アプリケーションは同じアドレスで再ビルドおよび再起動され、入力した内容も復元されます。再起動中にツールが失敗した場合、エージェントは再試行します。エージェントの操作を確認するには、最初に `show_input` を呼び出すよう依頼してください。その後のスクリーンショットには、ポインター、クリックした位置、入力した内容が表示されます。

`WAILS_FLUIDUI_MCP` を設定しない限り、待ち受けは行われません。また、ビルド済みのアプリケーションでは提供できません。

## 5. ビュープロジェクトのコンポーネント

ビューで構成されるプロジェクトでは、インターフェースを JSON ファイルで記述します。Constructor がそのファイルを編集し、実行中のアプリケーションが変更に応じて再描画します。この場合、コンポーネントは `views/components/` 内のファイルであり、Constructor のライブラリに表示されます。次のように依頼します。

```text
Make a views project called stats with a component stat-tile, a caption over a number.
Use it twice on the home view, for Visits 1,204 and Sign-ups 87, and show me.
```

### コンポーネントファイルを作成する

エージェントは `template: views-blank` を指定して `wails_project_init` を呼び出し、コンポーネントファイルについて記述された新しい `AGENTS.md` を読み取り、`wails_view_write` を指定して `views/components/stat-tile.component.json` を作成します。

```json
{
  "version": 1,
  "description": "A number with a caption",
  "category": "display",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 2 } }
    ]
  }
}
```

### ビューで使用する

ファイル名が新しい型の名前になるため、ビューでは `"type": "stat-tile"` として使用します。エージェントは、`windows[0].root.children` にある `views/home.view.json` 内のページの `children` に、2つの要素からなる行を追加します。`flex-basis` がゼロの `flex-grow` を指定すると、行が均等に分割されます。

```json
{
  "id": "tiles",
  "type": "row",
  "style": { "gap": "12px" },
  "children": [
    { "id": "visits", "type": "stat-tile", "props": { "caption": "Visits", "value": "1,204" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } },
    { "id": "signups", "type": "stat-tile", "props": { "caption": "Sign-ups", "value": "87" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } }
  ]
}
```

### 結果を確認する

`wails_view_catalog` は、ビューで使用できるすべての型を一覧表示し、その中には新しい型も含まれます。書き込みのたびに `ok` と、問題があるファイル、ノード、プロパティを示す `problems` が返されるため、エージェントはその内容に従って修正します。`wails_view_shot` は1つのビューを描画し、バインドされたプロパティの名前を表示します。`wails_project_shot` は実際の値を使ってアプリケーション全体を描画します。再ビルドは不要です。実行中のアプリケーションでは、ファイルが書き込まれるとすぐにコンポーネントを使用できます。

## 6. 画面で確認しながら Constructor でコンポーネントを作成する

変更を加えるたびに結果を確認し、気に入らない変更を元に戻したい場合は、エージェントに Constructor 内で作業させます。

1. プロジェクト `wails3 constructor stats` を開きます。
2. ライブラリで **新しいコンポーネント…**、**エージェントに作成を依頼する**、**次へ** の順に選択します。
3. `trend-badge` などの名前を付け、用途を「数値の増減を小さなバッジで示す」のように説明します。**次へ** を選択します。

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="エージェントによる新しいコンポーネント作成の最終手順：Claude Code に Constructor を追加するコマンド、別のエージェント用の MCP サーバー、依頼内容" expand}

### エージェントを接続する

最後の手順には、コピーする項目が3つあります。

- システムによって開かれたシェルで Constructor を Claude Code に追加する **コマンド**。形式は次のとおりです。

  ```sh
  cd <project> && claude mcp add --transport http constructor http://127.0.0.1:8766/mcp --header "Authorization: Bearer <token>"
  ```

  トークンはこのコンピューターに保存されるため、サーバーを追加するのは一度だけです。
- ほかの任意のエージェントで使用する、JSON 形式の **MCP サーバー**。
- **依頼内容**。コンポーネントの名前、プロジェクト、用途を、ツール名を含む言葉で記述したものです。

コマンドを実行し、プロジェクト内でエージェントを起動して、依頼内容を貼り付けます。エージェントが接続すると、その下の点が緑色になり、**接続済み** と表示されます。ここで **エディターを開く** を選択することも、エージェントによる最初の変更時にエディターが開くまで待つこともできます。

### エージェントが使用するツール

エージェントは次のツールを使って作成します。各変更は1回の操作で元に戻せます。また、`component_save` まではプロジェクトに何も反映されません。

| ツール | 機能 |
| --- | --- |
| `component_get` | 開いているコンポーネントのプロパティ、イベント、ツリー、問題を表示する |
| `component_create`, `component_open` | 新しいコンポーネントを作成するか、プロジェクト内の既存のコンポーネントを開く |
| `component_catalog` | コンポーネントを構成できる要素を表示し、`type` を指定した場合はその要素のプロパティも表示する |
| `component_set_tree`, `component_set_node` | ツリー全体を置き換えるか、1つのノードを変更する |
| `component_set_props` | ラベル、説明、ライブラリのセクション、プロパティ、イベントを設定する |
| `component_expose` | 使用箇所ごとに内部ノードのプロパティを設定できるようにするか、コンポーネント独自のイベントを発生させる |
| `component_preview` | キャンバスとすべての状態を、ライトモードとダークモードで画像表示する |
| `component_save`, `component_delete` | `views/components/<name>.component.json` を書き込むか、削除する |

このバッジでは、`badge` と控えめな `text` を1つの行に配置し、バッジのテキストを `change`、バリアントを `tone`、テキストを `period` として公開します。これにより、使用箇所ごとに `{ "change": "-3%", "tone": "danger" }` と指定できます。

### アクセス制限

Constructor はこのコンピューター上でのみ、ウィザードまたはコンポーネントを開いている間だけ待ち受けます。提供されるのはコンポーネント用ツールだけです。エージェントは、マウス、キーボード、閉じるボタンにはアクセスできません。

## 問題が発生した場合

- **サーバーに「Pending approval」と表示される。** `--scope project` を指定して追加されています。そのフォルダーで `claude` を起動して承認するか、`--scope` を指定せずにもう一度追加してください。
- **「is outside the allowed MCP root」と表示される。** `wails3 mcp` は、エージェントを起動したフォルダー内でのみ機能します。プロジェクトが格納されているフォルダーでエージェントを起動してください。
- **アプリケーションのツールが応答しなくなる。** 保存するたびにアプリケーションが再起動します。ログに `View automation` と表示されるまで待ってから、もう一度試してください。
- **仮想マシンで画像が表示されない。** `wails3 shot` には GPU は不要です。Windows または Linux で `wails3 dev` を使用する場合は、`WAILS_FLUIDUI_SOFTWARE=1` を設定してください。
- **Constructor のコマンドで 8766 以外のポートが指定されている。** 8766 がほかで使用されていたため、Constructor は空いているポートを使用しました。正しいポートが指定された、画面に表示されているコマンドを実行してください。

最初の2つのサーバーの全ツールは [スクリーンショットと AI エージェント](/experimental/fluidui/agents/)に、ビューツールは [AI エージェントを利用する](/experimental/constructor/agents/)に一覧表示されています。

次へ：[ビルドとパッケージ化](/experimental/fluidui/build/)。
