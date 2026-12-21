---
title: "コマンドリファレンス"
description: "FluidUI プロジェクトで使用するすべての wails3 コマンドと、更新方法。"
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## コマンド

| コマンド | 機能 |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | [アプリケーションを作成する](/experimental/fluidui/#create-an-application)の説明に従って、Go でプロジェクトを作成します。別の外観にするには `--look australis` を追加し、リポジトリを含めない場合は `--no-git` を追加します |
| `wails3 init -n <name> -t fluid-sidebar` | `fluid-sidebar`、`fluid-tray`、`fluid-navbar`、`fluid-list-detail`、`fluid-wizard`、`fluid-launcher` のいずれかのレイアウトからプロジェクトを作成します。詳しくは、[レイアウトから始める](/experimental/fluidui/#start-from-a-layout)を参照してください |
| `wails3 init -n <name> -t fluid-motion` | あらゆる種類のアニメーションを収録した 1 つの `main.go` として、モーションツアーを作成します |
| `wails3 init -n <name> -t fluid-components` | コピーして利用できる Go の実例として、[すべてのコンポーネント](/experimental/fluidui/components/)を実際に動かせるコンポーネントギャラリーを作成します |
| `wails3 init -n <name> -t demo-notes` | `demo-notes`、`demo-tasks`、`demo-dashboard`、`demo-chat`、`demo-gallery`、`demo-settings` のいずれかのサンプルを作成します。それぞれにサンプルデータと、注目すべき点を説明する README が付属します |
| `wails3 init -l --json` | テンプレートを JSON 形式で一覧表示します |
| `wails3 docs` | Wails ドキュメントの最初のアプリケーションに関するガイドをブラウザーで開きます |
| `wails3 dev` | Run と同様に、ライブリロードを有効にして実行します。プロジェクトごとに一度に実行できるのは 1 つです。再ビルドしてもアプリの状態は維持されます。`--fresh` では何も維持されず、`n` に続けて Enter キーを押すと、何も維持せずに一度再起動します。詳しくは、[再ビルド後も状態を維持する](/experimental/fluidui/rebuild-state/)を参照してください |
| `wails3 build` | アプリケーションをビルドします |
| `wails3 package` | `.app`、インストーラー、または Linux パッケージを作成します |
| `wails3 shot` | ウィンドウを表示せずに、最初のウィンドウを `shot.png` に描画します。画面外に配置した実際のウィンドウが、利用可能なグラフィックスデバイス上でディスプレイのスケールに合わせて画像を撮影します。`--out`、`--dark`、`--width`、`--height` は省略可能です。`--view <file>` を指定すると、プロジェクトを実行せずにビューを描画します |
| `wails3 mcp` | プロジェクトの MCP サーバーを実行します。34 ツールには、ビューツールと、`wails3 edit data` と同じ処理を行う `wails_data_*` ツールが含まれます |

ビューと Constructor のコマンドについては、[Constructor のコマンド](/experimental/constructor/commands/)を参照してください。

## FluidUI を更新する

更新するには、`go install github.com/wailsapp/wails/v3/cmd/wails3@latest` をもう一度実行します。レンダラーは、ツールキットの他の部分と同様にリリースに含まれています。

次へ：[既知の制限事項](/experimental/fluidui/what-to-expect/)。
