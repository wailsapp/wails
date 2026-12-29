---
title: "FluidUI"
description: "デスクトップとモバイルで、HTML や JavaScript を使わず、GPU で描画するネイティブユーザーインターフェース向け Go ツールキット。"
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="FluidUI で描画されたダークテーマの営業ダッシュボード：統計タイル、折れ線グラフ、ドーナツグラフ、棒グラフ、最近の注文の表" expand}

*GPU で描画された `demo-dashboard` の例。*

@note{type="caution" title="試験的機能"}
FluidUI はオプトインの試験的機能です。[有効にする](#heading-2)までは無効であり、API とファイル形式はリリース間で変更される可能性があります。

@end

FluidUI は、Go でユーザーインターフェースを構築するためのツールキットです。Go の関数でウィンドウを記述すると、FluidUI がそれを GPU で描画します。HTML、JavaScript、Web ビューは使用しません。

FluidUI は Wails v3 の一部です。FluidUI ウィンドウは Wails ウィンドウなので、メニュー、ダイアログ、システムトレイ、イベント、サービスは、ほかの Wails アプリケーションと同じように機能します。アプリケーション全体を Go で記述したい場合に使用してください。

## 小さなプログラム

これは、1 行のテキストとボタンを備えたウィンドウからなる完全なアプリケーションです。

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`greeting` は `Property`、つまりウィンドウが追従する値です。ボタンを押すとプロパティが変化し、それに伴ってテキストも変化します。

## 利用できる機能

- <strong>コンポーネント：</strong>ボタン、フィールド、表、リスト、グラフ、ダイアログなど多数。[コンポーネントギャラリー](/experimental/fluidui/components/)を参照してください。
- <strong>テーマ：</strong>それぞれにライトとダークがある 2 種類の外観と、独自の色。
- <strong>モーション：</strong>任意の要素に適用できる登場、退場、トランジション、モーフィング。
- <strong>Constructor：</strong>ビューファイルとして記述された画面向けの、オプションの[ビジュアルエディター](/experimental/constructor/)。
- <strong>エージェント：</strong>AI エージェントはアプリケーションの画像を撮影し、開発中にその画像を利用できます。

FluidUI は macOS、Windows、Linux に加え、デスクトップ版より[新しい](/experimental/fluidui/mobile/) iOS 版と Android 版でも動作します。

## 有効にする

Go と `wails3` を[インストール](/experimental/fluidui/install/)してください。FluidUI テンプレートからプロジェクトを作成すると、そのプロジェクトで FluidUI が有効になるため、ほかに設定するものはありません。環境変数については、[FluidUI を有効にする](/experimental/fluidui/install/#turn-fluidui-on)を参照してください。

## アプリケーションを作成する

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

初回は Go モジュールを解決してツールキットをコンパイルするため、1～2 分かかります。その後ウィンドウが開き、名前を尋ねられます。名前を入力して**挨拶する**を押してください。

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="名前を尋ねる見出し、名前フィールド、挨拶するボタンを備えたスターターアプリケーション" expand}

プロジェクトには次のファイルがあります。

| ファイル | 内容 |
| --- | --- |
| `main.go` | アプリケーション全体 |
| `AGENTS.md` | プロジェクトで作業する AI エージェント向けの指示 |
| `wails.yaml`、`build/` | ビルドとパッケージ化の方法、および使用する画像 |

Git リポジトリと最初のコミットも含まれます。これらを作成しない場合は `--no-git` を追加し、もう一方の外観から始める場合は `--look australis` を追加してください。

### レイアウトから始める

サイドバー、トレイパネル、ウィザードなど、一般的な形を備えたテンプレートもあります。[レイアウトから始める](/experimental/fluidui/reference/#start-from-a-layout)を参照してください。

## 最初に読むページ

次の順番で読んでください。

**はじめに**

1. [インストール](/experimental/fluidui/install/)
2. [クイックスタート](/experimental/fluidui/first-app/)
3. [チュートリアル：メモアプリ](/tutorials/05-notes-fluidui/)
4. [FluidUI の仕組み](/experimental/fluidui/how-it-works/)

**インターフェースを構築する**

- [レイアウト](/experimental/fluidui/layout/)
- [状態とバインディング](/experimental/fluidui/state/)
- [イベントとアクション](/experimental/fluidui/events/)
- [リスト、フォーム、データ](/experimental/fluidui/notes-app/)
- [画面とナビゲーション](/experimental/fluidui/screens/)
- [独自のコンポーネント](/experimental/fluidui/components-in-go/)
- [ウィンドウ](/experimental/fluidui/windows/)

**外観と操作感**

- [テーマとスキン](/experimental/fluidui/themes/)
- [背景](/experimental/fluidui/backgrounds/)
- [モーション](/experimental/fluidui/motion/)

**テストとリリース**

- [スクリーンショットと AI エージェント](/experimental/fluidui/agents/)
- [チュートリアル：AI エージェントで構築する](/experimental/fluidui/agent-tutorial/)
- [ビルドとパッケージ化](/experimental/fluidui/build/)
- [スマートフォンとタブレット](/experimental/fluidui/mobile/)

**リファレンス**

- [コンポーネントギャラリー](/experimental/fluidui/components/)
- [コンポーネント](/experimental/fluidui/reference/components/)
- [コマンド](/experimental/fluidui/reference/)
- [再ビルド後も状態を維持する](/experimental/fluidui/rebuild-state/)
- [既知の制限](/experimental/fluidui/what-to-expect/)

## 見つけたことをお知らせください

FluidUI は試験的機能なので、使用した結果をぜひお知らせください。[GitHub Discussions の Experiments カテゴリ](https://github.com/wailsapp/wails/discussions/categories/experiments)に投稿してください。試したこと、起きたこと、使用したプラットフォームを記載してください。スクリーンショットも役立ちます。特に、これらのページの手順がどこで機能しなくなったか、何を構築しようとしてできなかったかをお知らせください。

次へ：[インストール](/experimental/fluidui/install/)。
