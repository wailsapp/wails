---
title: "Constructor"
description: "FluidUI ツールキット上で Constructor を使ってビューを視覚的にレイアウトし、Go に接続して、アプリケーションをビルドおよびパッケージ化します。"
slug: "experimental/constructor"
sourcePath: "experimental/constructor/index.md"
---

@note{type="caution" title="試験的機能"}
Constructor はオプトイン方式の試験的機能です。まず[有効にして](/experimental/fluidui/#turn-it-on)ください。また、リリース間でファイル形式が変更される可能性があります。

@end

Constructor はビュー用のビジュアルエディターです。ビューとはプレーンな JSON ファイルで記述された画面であり、Go で記述された [FluidUI](/experimental/fluidui/) アプリケーションと同じウィジェットで構成されます。
Constructor は、コンピューター上の Go、gopls、デバッガーを使用するため、macOS、Windows、Linux で動作します。Constructor で作成したアプリケーションは、[スマートフォンやタブレット](/experimental/fluidui/mobile/)でも実行できます。

始める前に、FluidUI のページにある[有効にする](/experimental/fluidui/#turn-it-on)手順に従ってください。このページでは、[アプリケーションを作成する](/experimental/fluidui/#create-an-application)で作成した `hello` プロジェクトを手元に用意していることを前提としています。また、そこに記載された[コマンド](/experimental/constructor/commands/)と[想定される動作](/experimental/fluidui/what-to-expect/)は、ここでも同様に当てはまります。

## Constructor を開く

Constructor は、[ビューファイル](/experimental/constructor/views/)で説明されている JSON ファイル形式のビュー用ビジュアルエディターです。Go コードと同じツールキットおよびウィジェットを使用して、画面を手早くレイアウトできます。Go で構築した UI は編集しないため、`hello` には開くものがなく、その旨が表示されます。

### コンパイルに必要なもの

Constructor は Wails アプリケーションであり、初回実行時に使用中のマシン上でコンパイルされます。必要なものが不足している場合は、その旨が表示されます。

@tabs{sync-key="platform"}
[macOS]
Xcode Command Line Tools が必要です。

```sh
xcode-select --install
```

[Windows]
ほかに必要なものはなく、コンパイラーも不要です。

[Linux]
コンパイラーは不要です。必要なのは GTK 4 だけで、WebKitGTK は不要です。

@end

### Constructor を起動する

`hello` から移動して、Constructor を起動します。

```sh
cd ..
wails3 constructor
```

代わりに `wails3` がコマンド一覧を表示する場合は、使用中の`PATH`で古い `wails3` が先に見つかっています。`wails3 version` で実行されるものを確認でき、`which -a wails3`（PowerShell では `where.exe wails3`）ですべてのコピーを一覧表示できます。

### スタート画面

初回は Constructor のコンパイルに 1 分ほどかかります。その後、スタート画面が開きます。初回はチュートリアルが表示され、その下に各ウィンドウの画像付きでテンプレートが並びます。プロジェクトを作成すると、プロジェクトが先に表示され、その横にテンプレートが並びます。

@image{light="/assets/constructor/start-light.webp" dark="/assets/constructor/start-dark.webp" alt="初回のスタート画面。ようこそ画面、6 つのチュートリアル、各ウィンドウの画像で示されたテンプレートが表示されている" expand}

テンプレートは、作成の出発点となる**スターター**、**レイアウト**、**サンプル**の 3 つのタブに分かれています。

@image{light="/assets/constructor/start-examples-light.webp" dark="/assets/constructor/start-examples-dark.webp" alt="サンプルタブを開いたスタート画面。各サンプルのウィンドウ画像が表示されている" expand}

### プロジェクトを作成する

**設定**を選択し、プロジェクト名を `prefs` にして、**プロジェクトを作成**を押します。確定する前に使用されるパスを確認でき、外観も選択できます。ダイアログには、選択した外観を適用したテンプレートの画像が表示されます。プロジェクトは Git リポジトリおよび最初のコミットとともに作成され、すぐに Constructor で開きます。

@image{light="/assets/constructor/new-project-light.webp" dark="/assets/constructor/new-project-dark.webp" alt="新規プロジェクトダイアログ。選択した外観を適用したテンプレートの画像の横に、名前、作成先フォルダー、テンプレート、外観、Git リポジトリの設定が表示されている" expand}

### アプリケーションを実行する

実行にターミナルは必要ありません。Constructor のツールバーで**実行**を押します。

Preferences という名前のウィンドウが Constructor の背後に開くため、作業中の場所にそのままとどまれます。
**Test** に切り替え、**Show app** を押して前面に表示します。最初のビルドには少し時間がかかります。チュートリアルの残りの手順が終わるまで、実行したままにしてください。コードがコンパイルできない場合、エラーが Console に表示されます。そこには、Constructor の Code ワークスペースで該当行のファイルを開くボタンがあります。アプリケーションは開いたままで、エラーを修正すると再ビルドされます。ウィンドウを閉じると実行が終了します。

### ウィンドウの位置とサイズ

2 回目以降の各実行時、およびターミナルで `wails3 dev` を実行したとき、ウィンドウは前回閉じた位置とサイズに戻ります。再ビルド時も同様で、ウィンドウがフォーカスを得るのは、再ビルド前にもフォーカスがあった場合だけです。ターミナルで初めて `wails3 dev` を実行したときは、通常のアプリケーションと同様に前面で開きます。プロジェクトタブでウィンドウの**幅**または**高さ**を変更すると、アプリケーションにその設定が反映された後は、そのサイズが優先されます。保存済みの状態に保持されるのは、ドラッグして変更した値だけです。

### Constructor でできること

Constructor では次のことができます。

| Constructor での操作 | 動作 |
| --- | --- |
| **実行**と**停止** | すべてを保存してからライブリロード付きでアプリケーションを起動するか、停止します。`wails3 dev` と同じです。再ビルド時には、アプリケーションが保持していたものが維持されます。[再ビルド後も状態を維持する](/experimental/fluidui/rebuild-state/)を参照してください |
| **新規状態で再起動** | アプリケーションの実行中に停止し、何も保持せずに再起動します |
| **ビルド** | `bin/` にアプリケーションを生成します。`wails3 build` と同じです |
| **パッケージ** | 他の人に渡す成果物を作成し、それぞれを**開く**および**表示**とともに一覧表示します。`wails3 package` と同じです |
| **アプリを表示** | アプリケーションの実行中に、そのウィンドウを前面に出します。Windows に拒否された場合は、その旨がステータスに表示され、タスクバーボタンが点滅します |
| **コード** | Go 用のワークスペースです。エディターと、`main.go` を含むプロジェクト内のすべての Go ファイルにアクセスできる一覧があります |
| **コンソール** | 実行中のアプリケーションの出力、ログ、コンパイルエラーを表示します。**ビルド済みアプリを開く**はビルドまたはパッケージで作成したものを実行し、**表示**はファイルマネージャー内でそれを選択します |
| **タイムライン** | 実行中のアプリケーションで何が起きたか、その理由とともに表示します。イベント、アクション、プロパティの変更が時間軸上に示されます。[タイムラインでデバッグする](/experimental/constructor/visual-editor/#debug-with-the-timeline)を参照してください |
| **状態** | 実行中のアプリケーションの名前付きプロパティと、その値を表示します。実行中に値を変更するには、新しい値を入力して Enter を押します。[状態パネル](/experimental/constructor/visual-editor/#the-state-panel)を参照してください |
| **プレビュー** | インターフェイスを編集する代わりに、キャンバス上で操作を試します。Go コードが実行されるのは、**実行**を押した後だけです |
| **デプロイ** | アプリケーションの名前、バージョン、識別子、アイコン、パッケージで作成されるもの、およびビルドとパッケージの各手順を順にたどる**パイプライン**を表示します。完了した手順をクリックすると作成物が表示され、失敗した手順をクリックするとコンソールが表示されます。ピンチ操作または Ctrl キーを押しながらスクロールすると拡大縮小できます |
| インスペクターの**プロジェクト**タブ | 外観、ウィンドウのタイトルとサイズ、新しいビュー、コンポーネント、テーマを設定します。プロジェクトテーマを外観として選択した場合は、ここでプライマリカラー、背景、角の半径を編集できます。変更内容はテーマファイルに書き込まれ、変更に合わせてキャンバスにも表示されます |
| ライブラリ内のプロジェクトコンポーネントを右クリックします | 対象を<strong>編集</strong>、<strong>複製…</strong>、または<strong>削除…</strong>します。削除では、実行内容が最初に示されます。Design の「元に戻す」を使うと、コンポーネントを復元できます。行の情報ボタンを押すとプレビューが表示され、そこから編集や削除もできます |
| キャンバスまたは Layers でコントロールを右クリックする | JSON に触れずに接続できます。<strong>クリック時…</strong>ではアクションを選択または作成し、<strong>テキストをバインド…</strong>ではプロパティを選択または作成します。同じメニューには、<strong>コードを編集</strong>、<strong>定義へ移動</strong>、<strong>コンポーネントを作成…</strong>もあります。「コンポーネントを作成…」を選ぶと、コントロールの位置に新しいコンポーネントが配置され、そのテキストはプロパティになり、イベントとバインディングは接続されたままになります。「元に戻す」を使うとコントロールが復元され、コンポーネントは Library に残ります |
| **コードを編集** | アクションの Go コードを**Code**ワークスペースで開きます。コードは`views/`に保存され、コンパイルできるかどうかが表示されます |

プロジェクトは一度に1つしか実行できないため、Run と`wails3 dev`を同時に使用しないでください。`wails3 dev`ですでに実行中の場合、Run はその旨を示して停止するか確認し、2つ目の`wails3 dev`は起動を拒否します。Constructor を閉じると、Constructor が起動したプロセスは停止します。その前に確認が表示されます。

### ターミナルから同じ操作を行う

Constructor でできることは、すべてコマンドラインでも実行できます。内部では、Start 画面が次のコマンドを実行しています。

```sh
wails3 init -n prefs -d . -t fluid-views -mod prefs -productname prefs --look borealis
```

必要に応じて、このコマンドを自分で実行したり、スクリプトで使用したりできます。`wails3 init -l`を実行するとテンプレートの一覧が表示されます。`fluid-views`は Settings、`views-blank`は1つの Go プロパティと1つのアクションを含む単一ページ、`fluid-starter`は Blank Go です。プロジェクトが入っているフォルダーで`wails3 constructor`を実行すると、`wails3 edit`と同様にそのプロジェクトが開きます。代わりに Start 画面を開くには`--start`を追加し、そこで New Project を開始するにはパスを指定します。

### サンプルプロジェクト

Start 画面の**Examples**タブには、完成済みの小さなアプリケーションが6つあります。それぞれにサンプルデータと、注目すべき点を説明する README が含まれています。ターミナルでは、ほかのテンプレートと同じように使用できます。

| テンプレート | 概要 | 実例として示す内容 |
| --- | --- | --- |
| `demo-notes` | 検索、エディター、保存機能を備えたノート | リスト、テキスト、カスタムコンポーネント、ディスクへの保存 |
| `demo-tasks` | 3列のタスクボード | ドラッグ＆ドロップ、並べ替え、フォームを含むダイアログ、ビュー内の Go |
| `demo-dashboard` | 数値がリアルタイムに更新される売上ダッシュボード | Go にバインドされたグラフ、プロパティにデータを供給する goroutine、カスタム要素 |
| `demo-chat` | 同梱の鳥類ガイドを基に回答するチャット | 増えていく内容に追従する会話、テキストのストリーミング、モーション |
| `demo-gallery` | お気に入り機能を備えた画像ギャラリー | 画像、仮想グリッド、詳細パネル、フルサイズのダイアログ |
| `demo-settings` | リアルタイムに切り替わるスキン、ライトとダーク、アクセントを備えた設定 | 検証付きフォーム、テーマファイル、ディスクへの保存 |

### Blank Go とレイアウト

**Starters**にある**Blank Go**は、[アプリケーションを作成](/experimental/fluidui/#create-an-application)で作成されるプロジェクトです。Constructor はプロジェクトを作成した後も Start 画面に留まり、次に進む場所を示します。描画するビューがないためです。

**Layouts**タブには、Go で記述されたプロジェクトがさらに6つあります。それぞれ、半透明のサイドバー、トレイアプリケーション、サイドバー上部のナビゲーションバー、リストとその詳細を並べた画面、手順形式のセットアップ、コマンドランチャーという、一般的なアプリケーション構成があらかじめレイアウトされています。いずれかを選ぶと、Constructor は Blank Go と同じ方法でプロジェクトを作成します。[レイアウトから始める](/experimental/fluidui/#start-from-a-layout)では、各レイアウトの内容を説明しています。

## 新機能

アップデート後に初めて Constructor を起動すると、**FluidUI の新機能**ウィンドウに変更内容が一覧表示されます。各リリースノートのセットにつき一度だけ表示されます。もう一度読むには、**Help**、**FluidUI の新機能**の順に選択します。

## 次に読むもの

1. [エディターを使用する](/experimental/constructor/visual-editor/)：4つのステージ、アプリケーションの実行中にビューを変更する方法、Timeline。
2. [Constructor ウィンドウ](/experimental/constructor/window/)：各パネル、各項目の保存場所、キーボードショートカット。
3. [ビューファイル](/experimental/constructor/views/)：ビューとは何か、ビューを手作業で編集する方法。
4. [ビューを Go に接続する](/experimental/constructor/go/)：プロパティ、アクション、フォーム、リストとデータ、Go とビューの組み合わせ。
5. [データファイルから作るノートアプリ](/experimental/constructor/notes-app/)。
6. 独自の[コンポーネントとテーマ](/experimental/constructor/components-themes/)。
7. [AI エージェントと連携する](/experimental/constructor/agents/)。
8. [テストとデバッグ](/experimental/constructor/test/)：Run、Console、ブレークポイント、ステップ実行。
9. [ビルド、パッケージ化、署名](/experimental/constructor/deploy/)：アプリケーションの識別情報、各システム向けのパッケージ、署名、Pipeline。
10. [背景、shadcn のインポート、モーション、ウィンドウ、ビルド](/experimental/constructor/more/)：背景、shadcn/ui、モーション、複数のウィンドウ、ビルド。
11. [設定、チュートリアル、Start 画面](/experimental/constructor/settings/)。

## 見つけたことをお知らせください

Constructor は実験的な機能です。ぜひ使用結果をお聞かせください。[GitHub Discussions の Experiments カテゴリ](https://github.com/wailsapp/wails/discussions/categories/experiments)に投稿してください。試したこと、発生したこと、使用したプラットフォームを記載してください。スクリーンショットも役立ちます。特に、このガイドの手順が機能しなくなった箇所や、作ろうとして作れなかったものについてお知らせください。
