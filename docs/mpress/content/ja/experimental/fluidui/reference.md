---
title: "コマンドリファレンス"
description: "FluidUI プロジェクト用のすべての wails3 コマンドと更新方法。"
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## コマンド

| コマンド | 機能 |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | [アプリケーションを作成する](/experimental/fluidui/#create-an-application)と同様に、Go でプロジェクトを作成します。別の外観にするには `--look australis` を追加し、リポジトリを作成しない場合は `--no-git` を追加します |
| `wails3 init -n <name> -t fluid-sidebar` | [レイアウトから始める](#heading-1)と同様に、`fluid-sidebar`、`fluid-tray`、`fluid-navbar`、`fluid-list-detail`、`fluid-wizard`、または `fluid-launcher` のレイアウトからプロジェクトを作成します |
| `wails3 init -n <name> -t fluid-motion` | あらゆる種類のアニメーションを収録した 1 つの `main.go` として、モーションツアーを作成します |
| `wails3 init -n <name> -t fluid-components` | コンポーネントギャラリーを作成します。[コンポーネントのギャラリー](/experimental/fluidui/components/)を実際に動かしながら確認でき、Go コードをコピーして利用できます |
| `wails3 init -n <name> -t demo-notes` | `demo-notes`、`demo-tasks`、`demo-dashboard`、`demo-chat`、`demo-gallery`、または `demo-settings` のサンプルを作成します。それぞれにサンプルデータと、確認すべき箇所を説明する README が付属します |
| `wails3 init -l --json` | テンプレートを JSON 形式で一覧表示します |
| `wails3 docs` | Wails ドキュメントの最初のアプリケーションに関するガイドをブラウザーで開きます |
| `wails3 dev` | Run と同様に、ライブリロードを有効にして実行します。プロジェクトごとに実行できるのは 1 つです。再ビルド時にはアプリの状態が維持されます。`--fresh` では何も維持されず、`n` に続けて Enter を押すと、何も維持せずに一度再起動します。詳しくは、[再ビルド後も状態を維持する](/experimental/fluidui/rebuild-state/)を参照してください |
| `wails3 build` | アプリケーションをビルドします |
| `wails3 package` | `.app`、インストーラー、または Linux パッケージを作成します |
| `wails3 shot` | 画面にウィンドウを表示せず、最初のウィンドウを `shot.png` に描画します。画面外に配置された実際のウィンドウが、利用可能なグラフィックスデバイス上でディスプレイのスケールに合わせて画像を撮影します。`--out`、`--dark`、`--width`、`--height` は省略可能です。`--view <file>` はプロジェクトを実行せずにビューを描画します |
| `wails3 mcp` | プロジェクトの MCP サーバーを実行します。ビュー用ツールや、`wails3 edit data` と同じ処理を行う `wails_data_*` ツールなど、34 個のツールを提供します |

ビューと Constructor 用のコマンドについては、[Constructor コマンド](/experimental/constructor/commands/)を参照してください。

## レイアウトから始める

これらのテンプレートも `main.go` の一種です。それぞれに一般的なアプリケーション構成があらかじめレイアウトされており、内容を追加するだけで使用できます。次の `wails3 init -n hello -t fluid-sidebar` のように、`fluid-starter` の代わりにいずれかを使用します。

| テンプレート | 内容 |
| --- | --- |
| `fluid-sidebar` | 標準ウィンドウ。システムのすりガラス調の背景上にあるページのサイドバーと、その横の単色のコンテンツ領域で構成されます |
| `fluid-tray` | システムトレイ（macOS ではメニューバー）に常駐し、アイコンをクリックすると小さなパネルが開くアプリケーション |
| `fluid-navbar` | 上部に横断するナビゲーションバーがあり、その下にページのサイドバーと選択したページが配置されたレイアウト |
| `fluid-list-detail` | 選択した項目の詳細の横にリストを配置し、その間にドラッグ可能な仕切りを設けたレイアウト |
| `fluid-wizard` | セットアップアシスタント。手順、進行状況バー、Back、Next で構成されます |
| `fluid-launcher` | Spotlight のようなフレームレスのコマンドランチャー。グローバルショートカットで再表示できます |

@carousel{label="wails3 init で作成されるレイアウトテンプレート"}
@image{light="/assets/fluidui/templates/fluid-sidebar-light.webp" dark="/assets/fluidui/templates/fluid-sidebar-dark.webp" alt="新しい fluid-sidebar プロジェクト：プロジェクト名と Home、Projects、Settings を表示するサイドバーが Home ページの横に配置されている"}

**`fluid-sidebar`.** 選択したページの横に配置されるページ用サイドバー。
---
@image{light="/assets/fluidui/templates/fluid-tray-light.webp" dark="/assets/fluidui/templates/fluid-tray-dark.webp" alt="fluid-tray パネル：プロジェクト名、実行時間、Running と Notifications のスイッチ、および Quit"}

**`fluid-tray`.** トレイアイコンから開く小さなパネル。
---
@image{light="/assets/fluidui/templates/fluid-navbar-light.webp" dark="/assets/fluidui/templates/fluid-navbar-dark.webp" alt="新しい fluid-navbar プロジェクト：検索、Help、アバターを備えた上部バーの下に、ページ用サイドバーと3つの数値を表示する Overview が配置されている"}

**`fluid-navbar`.** サイドバーとページの上部に横いっぱいに配置されるナビゲーションバー。
---
@image{light="/assets/fluidui/templates/fluid-list-detail-light.webp" dark="/assets/fluidui/templates/fluid-list-detail-dark.webp" alt="新しい fluid-list-detail プロジェクト：左側に連絡先の一覧、右側に選択した連絡先の詳細が表示され、その間に区切り線がある"}

**`fluid-list-detail`.** 選択した項目の横に配置され、区切り線をドラッグできるリスト。
---
@image{light="/assets/fluidui/templates/fluid-wizard-light.webp" dark="/assets/fluidui/templates/fluid-wizard-dark.webp" alt="新しい fluid-wizard プロジェクトの最初のステップ：進行状況バー、Welcome ページ、Back ボタンと Next ボタンを備えた、全 4 ステップ中のステップ 1"}

**`fluid-wizard`.** 進行状況バー、Back、Next を備えたステップ。
---
@image{light="/assets/fluidui/templates/fluid-launcher-light.webp" dark="/assets/fluidui/templates/fluid-launcher-dark.webp" alt="fluid-launcher ウィンドウ：コマンド一覧の上に検索フィールドがあり、Ctrl+Shift+Space で再表示できることを示すヒントがある"}

**`fluid-launcher`.** グローバルショートカットで再表示できるコマンドランチャー。
@end

各プロジェクトの README には、何がどこにあり、最初に何を変更すべきかが記載されています。

## FluidUI を更新する

更新するには、`go install github.com/wailsapp/wails/v3/cmd/wails3@latest` をもう一度実行します。レンダラーは、ツールキットの他の部分と同様にリリースに含まれています。

次へ：[再ビルド後の状態](/experimental/fluidui/rebuild-state/)。
