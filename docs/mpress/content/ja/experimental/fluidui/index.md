---
title: "FluidUI"
description: "Web フロントエンドを使わずに、Go でネイティブデスクトップアプリケーションを構築します。1 つの Go ファイルで構成され、GPU で描画され、AI エージェントがその内容を確認できます。"
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="FluidUI で描画されたダークテーマのセールスダッシュボード：統計タイル、折れ線グラフ、ドーナツグラフ、棒グラフ、最近の注文の表" expand}

*GPU で描画された `demo-dashboard` の例です。`wails3 init -n dashboard -t demo-dashboard`を使うと、独自のものを作成できます。*

@note{type="caution" title="試験的機能"}
FluidUI はオプトイン方式の試験的機能です。[有効にする](#heading-4)までは無効であり、API とファイル形式はリリース間で変更される可能性があります。

@end

FluidUI を使うと、Web フロントエンドなしで Go のネイティブデスクトップアプリケーションを構築できます。インターフェース全体を 1 つの Go ファイルに手作業で記述し、GPU で描画します。AI エージェントも同じことを行い、作成したものを確認できます。

**このガイドの所要時間は約 15 分です。** ツールキットをインストールし、アプリケーションを作成して、そのコードを 1 行ずつ読み、1 つのファイルでメモアプリを作成し、外観を変更し、エージェントが確認できるようにしてからビルドします。プレーンファイルに同じウィジェットを記述する Views と、そのビジュアルエディターである [Constructor](/experimental/constructor/) は任意であり、それぞれ専用のページがあります。

## 要件

[Go 1.26](https://go.dev/dl/) 以降と Git が必要です。必要な新しいツールチェーンは Go が自動的にダウンロードします。レンダラーであるパッチ適用版 Ebitengine とテキストシェイパーはツールキットに含まれているため、ほかにインストールや準備は必要ありません。Go がない場合は、`wails3` にその旨と入手先が表示されます。Go をインストールし、新しいターミナルを開いて、もう一度コマンドを実行してください。

### システム要件

システムに必要なその他のものは次のとおりです。

@tabs{sync-key="platform"}
[macOS]
Xcode Command Line Tools：

```sh
xcode-select --install
```

[Windows]
ほかには何も必要ありません。C コンパイラも不要です。

[Linux]
C コンパイラ、`pkg-config`、GTK 4 および WebKitGTK 6.0 の開発パッケージが必要です。Ubuntu または Debian では次のようにします。

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

`wails3 doctor` を実行すると、使用しているディストリビューションに必要なものが一覧表示されます。

GPU ウィンドウには GTK 4 が必要なため、これらのプロジェクトでは `wails3` が `-tags gtk3` を拒否します。

@end

`wails3 build`、`wails3 dev`、Constructor は、Web プロジェクトと同様に、macOS と Linux では cgo を使用し、Windows では使用せずにプロジェクトをビルドします。別のシステム向けのビルドも Web プロジェクトと同様です。macOS または Linux からは Docker か Podman を使用でき、Windows からは Windows 向けにのみビルドできます。Windows ではコンテナが動作しないためです。Constructor の **Tools** タブには、不足しているものが表示されます。

通常の `go build` も使用できます。

C コンパイラや開発パッケージを使わず、cgo なしでビルドするには、`wails.yaml` 内の各 macOS および Linux ターゲットに `CGO_ENABLED: "0"` を設定します。スマートフォン向けは常に cgo でビルドされるため、ビルド全体ではなくデスクトップターゲットに設定します。

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

これらのターゲットでは Go のみのバックエンドが使用され、Windows を含むほかの任意のシステムから、コンテナなしでビルドおよびパッケージ化できるようになります。設定を省略したターゲットでは、引き続き cgo が使用されます。cgo で記述されたパッケージをインポートするプロジェクトは、この方法ではビルドできません。

### スマートフォンとタブレット

任意でスマートフォンやタブレットでも実行するには、Mac 上の Xcode、または Android SDK、NDK、JDK が必要です。[スマートフォンとタブレット](/experimental/fluidui/mobile/)を参照してください。

### セットアップを確認する

`wails3 doctor` を実行すると、検出されたものが表示されます。FluidUI プロジェクト内で実行すると、Web プロジェクトでのみ使用する npm は不要と表示され、準備状況の判定には影響しません。それ以外の場所で実行すると、npm も要求されます。

### GPU のないマシン

ビューの描画には GPU が使用されます。GPU のない Windows または Linux の仮想マシンでは、使用するすべてのターミナルでこのコマンドを実行してください。実行しない場合、アプリケーションは起動を拒否し、その理由を表示します。macOS にはソフトウェアレンダラーがないため、GPU が必要です。

@tabs{sync-key="platform"}
[Windows]
PowerShell では次のようにします。

```powershell
$env:WAILS_FLUIDUI_SOFTWARE = "1"
```

[Linux]
```sh
export WAILS_FLUIDUI_SOFTWARE=1
```

@end


アプリケーションが起動を拒否した場合、Constructor の Console では同じ切り替えをボタンで行えます。また、ビルド済みアプリケーションをデスクトップから起動した場合は、ダイアログで切り替えられます。[ビルドとパッケージ化](/experimental/fluidui/build/)を参照してください。

## 有効にする

FluidUI は試験的機能であるため、明示的に要求するまで `wails3` では無効になっています。通常の方法で `wails3` をインストールしてください。

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

FluidUI テンプレートからプロジェクトを作成することで、オプトインします。

```sh
wails3 init -n myapp -t fluid-starter
```

プロジェクトの `wails.yaml` には FluidUI プロジェクトであること（`native: true`）が記載されているため、そのフォルダーでは追加設定なしで `wails3 build`、`wails3 dev`、`wails3 edit`、`wails3 constructor` を使用できます。FluidUI でビルドしたアプリケーションは、設定なしでどのコンピューターでも動作します。

`wails3 constructor` は設定なしでどこでも動作します。`wails3 init -l` で FluidUI テンプレートを表示するには、`WAILS_EXP_FLUIDUI` を設定します。Bash または Zsh では次のようにします。

```sh
export WAILS_EXP_FLUIDUI=1
```

Windows の PowerShell では次のようにします。

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

`0` または `false` に設定すると、プロジェクトでも `wails3 mcp` でも FluidUI が無効になります。
例外は `wails3 constructor` で、常に FluidUI を有効にします。FluidUI プロジェクトではなく、この設定も行っていない場合、既存のプロジェクトやワークフローには何も変更されません。

FluidUI プロジェクトは、同じくオプトイン方式のビルドシステムである [Wake](/experimental/yaml-builds/) でビルドされ、`wails3` によって自動的に有効になります。`WAILS_EXP_USE_WAKE` を自分で設定する必要はありません。

### PATH を確認する

Wails がすでにインストールされている場合は、どの `wails3` が実行されるか確認してください。`PATH` 内で先に見つかる古いバージョンは `constructor` や `edit` を認識しませんが、その旨を表示しません。問題がないかのようにヘルプを出力して終了します。Go の bin フォルダーを先頭に置き、次のように確認してください。

@tabs{sync-key="platform"}
[macOS]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

[Windows]
PowerShell では次のようにします。

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
wails3 version
```

[Linux]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

@end

`wails3` が見つからない場合、または直前にインストールしたものではない場合、`PATH` の行がこのターミナルに適用されていません。`which -a wails3`（PowerShell では `where.exe wails3`）を実行すると、すべてのコピーが試行順に一覧表示されます。

## アプリケーションを作成する

プロジェクトを作成します。

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

### 初回実行

初回は `wails3 init` が Go モジュールを解決し、最初のビルドでツールキットをコンパイルするため、1～2 分かかります。その後、ウィンドウが開き、名前を尋ねられます。名前を入力し、**Greet** を押してください。次のページでも使用するため、実行したままにしておきます。

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="名前を尋ねる見出し、名前フィールド、Greet ボタンがあるスターターアプリケーション" expand}

### プロジェクトファイル

作業対象となるファイルは次のとおりです。

| ファイル | 内容 |
| --- | --- |
| `main.go` | アプリケーション全体 |
| `AGENTS.md` | プロジェクトで作業する AI エージェント向けの指示 |
| `wails.yaml`, `build/` | ビルドとパッケージ化の方法、および使用する画像 |

### プロジェクトのオプション

プロジェクトには Git リポジトリと最初のコミットが含まれます。これらを省略するには `--no-git` を追加し、もう一方の外観から始めるには `--look australis` を追加します。その他のオプションは `wails3 init -l` で一覧表示できます。`-t` を指定しない場合、`wails3 init` は通常の Wails Web フロントエンド、または Wails のデフォルトに保存したテンプレートを作成します。

### レイアウトから始める

これらのテンプレートも`main.go`です。それぞれ一般的な構成のアプリケーションがあらかじめレイアウトされており、内容を追加するだけで使えます。`fluid-starter`の代わりに、次の`wails3 init -n hello -t fluid-sidebar`のように指定してください。

| テンプレート | 内容 |
| --- | --- |
| `fluid-sidebar` | 標準ウィンドウ：システムのすりガラス風の背景上に配置されたページのサイドバーと、その横にある単色のコンテンツ領域 |
| `fluid-tray` | システムトレイ（macOSではメニューバー）に常駐し、アイコンをクリックすると小さなパネルが開くアプリケーション |
| `fluid-navbar` | 上部に横断するナビゲーションバー、その下にページのサイドバーと選択したページを配置したレイアウト |
| `fluid-list-detail` | リストと選択項目の詳細を横に並べ、間にドラッグ可能な仕切りを配置したレイアウト |
| `fluid-wizard` | セットアップアシスタント：手順、進行状況バー、［戻る］と［次へ］ |
| `fluid-launcher` | Spotlightのようにグローバルショートカットで再表示できる、フレームのないコマンドランチャー |

各プロジェクトのREADMEには、何がどこにあり、最初に何を変更すべきかが記載されています。

## ガイド

各ページは前のページの内容を前提としているため、順番に読んでください。

1. [クイックスタート](/experimental/fluidui/first-app/)
2. [メモアプリを作成する](/experimental/fluidui/notes-app/)
3. [ウィンドウ](/experimental/fluidui/windows/)
4. [テーマとスキン](/experimental/fluidui/themes/)
5. [スクリーンショットとAIエージェント](/experimental/fluidui/agents/)
6. [ビルドとパッケージ化](/experimental/fluidui/build/)
7. [スマートフォンとタブレット](/experimental/fluidui/mobile/)
8. [コマンドリファレンス](/experimental/fluidui/reference/)と[コンポーネント](/experimental/fluidui/reference/components/)
9. [既知の制限事項](/experimental/fluidui/what-to-expect/)

チュートリアルより詳しく掘り下げるガイドが3つあります。あらゆる要素の背後に表示する色、グラデーション、画像を扱う[背景](/experimental/fluidui/backgrounds/)、要素を動かすための[モーション](/experimental/fluidui/motion/)、そしてすべてのコンポーネントを収録したプロジェクトである[コンポーネントギャラリー](/experimental/fluidui/components/)です。

次へ：[クイックスタート](/experimental/fluidui/first-app/)。

## 見つけたことをお知らせください

FluidUIは実験的な取り組みです。実際に使ってみた結果をぜひお聞かせください。[GitHub DiscussionsのExperimentsカテゴリ](https://github.com/wailsapp/wails/discussions/categories/experiments)に投稿してください。試したこと、起きたこと、使用したプラットフォームを記載してください。スクリーンショットも役立ちます。特に、このガイドのどの箇所から手順どおりに進められなくなったか、また、何を作ろうとして実現できなかったかをお知らせください。
