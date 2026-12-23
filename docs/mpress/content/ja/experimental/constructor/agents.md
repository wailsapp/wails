---
title: "AI エージェントと連携する"
description: "AI エージェントにビューの編集、確認、表示を任せ、エージェントが構築したものを操作させます。"
slug: "experimental/constructor/agents"
sourcePath: "experimental/constructor/agents.md"
---

ビュー、コンポーネント、テーマ、データは通常のファイルなので、エージェントもこのガイドのすべての操作を実行できます。また、各プロジェクトにはその方法を説明する `AGENTS.md` が含まれています。作業を確認できるようにアプリケーションを実行したままにして、「新しいコンポーネントを使用して通知セクションを追加する」などの変更を依頼してみてください。
[チュートリアル：AI エージェントを使って構築する](/experimental/fluidui/agent-tutorial/)では、作業を見ながら Constructor でコンポーネントを構築する手順も含め、順を追って説明します。

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="エージェントが新しいコンポーネントを構築するときの最終ステップ：Claude Code に Constructor を追加するコマンド、別のエージェント用の MCP サーバー、エージェントへの依頼内容" expand}

## エージェントが使用できるツール

エージェントは、ユーザーが使用できるものと同じツールを使用します。

```sh
wails3 edit list --json       # every component, property and theme token
wails3 edit check --json      # problems, naming the node and property at fault
wails3 edit shot --out a.png  # a picture of the view; add --height 900 for a long one
```

MCP に対応するエージェントは、`wails3 mcp` を使ってこれを直接実行できます。エージェントがこれを起動します。起動したフォルダー内でのみ動作するため、そのフォルダーに追加してください。

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

別のエージェントは `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }` を使用します。
ターミナルで手動実行すると、`wails3 mcp` は代わりに空いているポートで Streamable HTTP を提供し、アドレスとトークンを表示します。`--stdio` と `--http` で方式を選択し、`--port` でポートを、`--root` で作業を許可するフォルダーを設定します。

このサーバーには 34 個のツールがあります。そのうち 14 個はビュー用です：`wails_view_catalog`、`wails_view_files`、`wails_view_read`、`wails_view_write`、`wails_view_check`、`wails_view_shot`、`wails_view_add_property`、`wails_view_add_action`、`wails_view_method_read`、`wails_view_method_write`、`wails_view_file_read`、`wails_view_file_write`、`wails_view_remove_property`、`wails_view_remove_action`。8 個はデータオブジェクト用で、何もコンパイルしません：`wails_data_list`、`wails_data_read`、`wails_data_new`、`wails_data_add_field`、`wails_data_rename_field`、`wails_data_remove_field`、`wails_data_scaffold`、`wails_data_add_hook`。12 個はプロジェクトの作成と実行に使用します：`wails_project_templates`、`wails_project_init`、`wails_project_inspect`、`wails_project_shot`、`wails_project_doctor`、`wails_project_task_list`、`wails_project_task_run`、`wails_project_build`、`wails_project_dev_start`、`wails_project_generate_bindings`、`wails_job_status`、`wails_job_stop`。
`wails_project_shot` は実際の値を使用してアプリケーション全体を描画し、`wails_view_shot` は 1 つのビューを描画して、バインドされたプロパティの名前を表示します。

書き込みは毎回 `views/` に反映されるため、実行中のアプリケーションが再描画され、作業内容もすでに保存されています。エージェントは検証に通らない状態を経由することがよくあるため、`wails_view_write` は検証に通らないファイルも書き込み、`wails_view_check` と同様に `ok` と `problems` を返します。書き込みにはセッショントークンが必要です。`wails3 mcp` が指示の中でこのトークンをエージェントに渡します。独自のトークンを指定するには `WAILS_MCP_TOKEN` を設定します。

## 実行中のアプリをエージェントに使用させる

実行中のアプリケーションもエージェントが確認して操作できるようにするには、ループバックアドレスを指定して起動します。

@tabs{sync-key="platform"}
[macOS]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
PowerShell では次のように実行します。

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

これでエージェントは `inspect`、`screenshot`、`input` のために `http://127.0.0.1:8765/mcp` に接続し、構築したばかりのものを操作して、コンポーネントイベントが届くことを確認できます。[スクリーンショットと AI エージェント](/experimental/fluidui/agents/)で示すように、Go から作成したウィンドウでも機能します。

### ポートが有効になる場合

通常の `wails3 dev` では、そのアドレスを設定しない限り、この機能は無効です。コンピューター上のどのプログラムからでもアクセスできるためです。Constructor から実行すると、Preview と検査で使用するため、その実行中は有効になります。`127.0.0.1` 上の空いているポートだけで待ち受け、Console にアドレスが表示されます。ビルド済みのアプリケーションでは、この機能が有効になることはありません。

## 作業を見ながら構築されるコンポーネント

エージェントはビューと同じように、`wails_view_write` を使ってコンポーネントファイルを書き込めます。代わりに、エージェントがコンポーネントを構築する様子を確認し、気に入らない変更を元に戻すには、Library で <strong>新しいコンポーネント…</strong>を選択し、次に <strong>エージェントに構築を依頼</strong>を選択します。最後のステップには、Constructor を Claude Code に追加するコマンド、別のエージェント向けに JSON で示した同じサーバー、エージェントへの依頼内容が表示されます。Component Editor で <strong>エージェントに依頼…</strong>を選択すると、開いているコンポーネントについて、このステップを再表示できます。

### エージェントに提供されるツール

ウィザードまたはコンポーネントを開いている間、Constructor はこのコンピューター上でのみ `http://127.0.0.1:8766/mcp` を待ち受けます。そのポートが使用中の場合は、空いているポートを使用します。コマンドに含まれるトークンが必要ですが、このトークンは保持されるため、コマンドが必要なのは一度だけです。エージェントに提供されるのは次のツールであり、マウス、キーボード、閉じるボタンは提供されません。

| ツール | 機能 |
| --- | --- |
| `component_get` | 開いているコンポーネント：名前、ファイル、保存済みかどうか、プロパティ、イベント、ツリー、`ok`、`problems` |
| `component_create`, `component_open` | 新しいコンポーネントを開始します。`clone` で型を基に開始するか、プロジェクト内のコンポーネントを開きます |
| `component_catalog` | コンポーネントの構築元にできるものと、`type` を指定した場合は、その構築元のプロパティ、オプション、イベント |
| `component_set_tree`, `component_set_node` | ツリー全体を置き換えるか、1 つのノードの `props`、`style`、`children` を変更します |
| `component_set_props` | ラベル、説明、Library のセクション、プロパティ、イベント |
| `component_expose` | 利用時にそれぞれ独自の名前でノードのプロパティを設定できるようにするか、ノードのイベントをコンポーネントのイベントの 1 つに変換します |
| `component_preview` | キャンバスとすべての状態を、ライト表示とダーク表示で示した画像 |
| `component_save` | `views/components/<name>.component.json` を書き込みます。読み込めなくなる内容は拒否します |
| `component_delete` | コンポーネントを 1 つ削除します。`inline_uses` が true でない限り、何かが使用中のコンポーネントは削除を拒否します |

各変更は Undo の 1 ステップになり、`component_save` までは何もプロジェクトに反映されません。

次へ：[背景、shadcn のインポート、モーション、ウィンドウ、ビルド](/experimental/constructor/more/)。
