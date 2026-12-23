---
title: "Wails v3.2.0：FluidUI と Constructor"
description: "アプリケーション全体を Go で記述できる、GPU 描画の UI ツールキット FluidUI と、それを使って構築されたビジュアルエディター Constructor。さらに、スマートフォン対応と wails3 mcp の実験段階からの移行、および 136 件の修正。"
authors: ["leaanthony"]
tags: ["wails", "v3", "release", "fluidui", "constructor"]
date: "2026-12-23"
slug: "blog/wails-v3-2-released"
image: "/assets/blog-images/v3-2-share.jpg"
sourcePath: "blog/wails-v3-2-released.md"
---

@video{src="/assets/videos/fluidui-release-av1.mp4, /assets/videos/fluidui-release-h264.mp4" poster="/assets/videos/fluidui-release-poster.webp" title="Wails の実験的機能 FluidUI の紹介" width="1280" height="720"}

今、デスクトップアプリケーションの世界は目まぐるしく動いています。毎週のように、新しいフレームワークや、UI フレームワークを備えた新しい言語が登場しているように思えます。2018 に Wails の開発を始めた当時、リッチなデスクトップ UI を実現するための最良の選択肢は、HTML、JS、CSS の三位一体でした。現在では AI の進歩により、Web 技術を必要とせず、高速で美しい UI を構築できます。

Wails は常に、デスクトップアプリケーション開発に最高の体験をもたらすことを目指してきました。このリリースでも、その姿勢を貫いています。本日、Wails アプリケーション向けの GPU レンダリング UI フレームワーク FluidUI をリリースします。100 個を超えるコンポーネントが付属し、既存の Wails アプリを移植して利用できるほど柔軟な API を備えています。私たちは `wails3 setup` で実際にこれを行いました。Claude に FluidUI への移植を依頼したところ、驚くべき結果が得られました。FluidUI と併せて、FluidUI を使ったアプリ構築を支援する IDE、Constructor もリリースします。Constructor は、アプリを構築するためのより優れた方法、その動作に対する深い洞察、使い慣れた開発者向けツールの提供を目指す意欲的な試みです。実験段階の間は未完成な部分も数多くありますが、私たちと同じくらい皆さんにも楽しんでいただければ幸いです。

## FluidUI の紹介

FluidUI は、Go でユーザーインターフェースを構築するためのツールキットです。Go の関数でウィンドウを記述すると、FluidUI がそれを GPU で描画します。HTML も JavaScript も Web ビューもありません。

FluidUI は Wails の一部であり、Wails を置き換えるものではありません。FluidUI のウィンドウは Wails のウィンドウなので、メニュー、ダイアログ、システムトレイ、イベント、サービスはすべて、現在と同じように動作します。Web フロントエンドに満足しているなら、何も変わりません。アプリケーション全体を Go だけで書きたいと思ったことがあるなら、今ではそれが可能です。

完全なアプリケーションの例を示します。テキスト 1 行とボタンだけです。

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

@columns
@column
@image{light="/assets/blog-images/v3-2-hello-light.webp" dark="/assets/blog-images/v3-2-hello-dark.webp" alt="起動直後の Hello ウィンドウ：幅広の Greet ボタンの上に Hello と表示されている" caption="起動直後。"}
@end
@column
@image{light="/assets/blog-images/v3-2-hello-greeted-light.webp" dark="/assets/blog-images/v3-2-hello-greeted-dark.webp" alt="Greet を押した後の Hello ウィンドウ：Greet ボタンの上に Hello from Go と表示されている" caption="Greet を押した後。"}
@end
@end

`greeting` は `Property`、つまりウィンドウが追従する値です。ボタンを押すとプロパティが変わり、それに伴ってテキストも変わります。これがモデルのすべてです。状態は Go にあり、ウィンドウがその変化に追従します。

### 含まれるもの

- **コンポーネント。** ボタン、フィールド、テーブル、データグリッド、ツリー、チャート、ダイアログ、ドッキングパネル、PDF ビューアー、動画、地図など多数を備え、それぞれに[リファレンスページがあります](/experimental/fluidui/reference/)。
- **ライトとダーク、2 種類の外観。** Borealis と Australis には、それぞれライトテーマとダークテーマがあります。独自の配色も使用できます。
- **モーション。** あらゆる要素に登場、退出、トランジション、モーフィングを適用できます。それ以外の表現には、Kage で記述した独自のシェーダーを使用できます。
- **状態とアクション。** プロパティ、バインディング、フォーム、リストに加え、進捗表示とキャンセルを伴う長時間処理用の `Job`、UI スレッド外で発生したエラー用の `ReportError` を備えています。
- **すべてのデスクトップとスマートフォン。** macOS、Windows、Linux に対応し、同じアプリが iOS と Android でも動作します。
- **エージェント向けの設計。** `wails3 shot` は画面を使わずにウィンドウを PNG に描画します。また開発中は、AI エージェントが実行中のアプリケーションを確認し、操作できます。

@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="コンポーネントギャラリー：上部に検索ボックスがあるセクションのサイドバーと、統計タイル、チャート、カレンダー、タスクテーブルを備えたダッシュボード" expand}

*`wails3 init -t fluid-components` のコンポーネントギャラリー。すべてのセクションが実際に動作し、その Go コードをコピーできます。*

### GPU だからこそ可能になること

FluidUI はすべてのピクセルを自ら描画するため、ウィンドウは静止した長方形である必要がありません。これは小さなグラデーションスタジオ Forma です。Inspector が独立したウィンドウとして飛び出し、再びドッキングします。そのトランジションはシェーダーによって描画されます。

@video{src="/assets/videos/forma-shaders-av1.mp4, /assets/videos/forma-shaders-h264.mp4" poster="/assets/videos/forma-shaders-poster.webp" title="Forma：独立したウィンドウとして飛び出して再びドッキングする、シェーダー描画の Inspector" width="1920" height="1202"}

こちらは純粋なデモです。ボタンを押すと、ウィンドウ全体が風にはためく旗に変わります。その上のコントロールは引き続き機能します。色を変えると、それに合わせて布の色も変わります。

@video{src="/assets/videos/flag-demo-av1.mp4, /assets/videos/flag-demo-h264.mp4" poster="/assets/videos/flag-demo-poster.webp" title="波打つ旗に変形し、動いている間もクリックできる FluidUI ウィンドウ" width="1920" height="1202"}

### FluidUI で構築

FluidUI は小さなツールだけのものではありません。Firebird は、Windows または Intel Mac のゲームを Apple silicon に移植するためのツールで、FluidUI を使って構築されています。ライブラリ、検索、ダウンロード、変換の進捗は、すべて GPU で描画されます。

@video{src="/assets/videos/firebird-demo-av1.mp4, /assets/videos/firebird-demo-h264.mp4" poster="/assets/videos/firebird-demo-poster.webp" title="FluidUI で構築された Firebird が、ゲームを検索、ダウンロードし、Apple silicon に移植する様子" width="1920" height="1268"}

### レイアウトから始める

`wails3 init` には、一般的なデスクトップアプリケーションの構成に対応するテンプレートがあります。

@carousel{label="wails3 init が生成するレイアウトテンプレート"}
@image{light="/assets/blog-images/v3-2-fluid-sidebar-light.webp" dark="/assets/blog-images/v3-2-fluid-sidebar-dark.webp" alt="新しい fluid-sidebar プロジェクト：プロジェクト名と Home、Projects、Settings が並ぶサイドバーが、Home ページの横にある"}

**`fluid-sidebar`。** 選択したページの横に、各ページのサイドバーを配置します。
---
@image{light="/assets/blog-images/v3-2-fluid-tray-light.webp" dark="/assets/blog-images/v3-2-fluid-tray-dark.webp" alt="fluid-tray パネル：プロジェクト名、実行時間、Running と Notifications のスイッチ、および Quit"}

**`fluid-tray`。** トレイアイコンから開く小さなパネルです。
---
@image{light="/assets/blog-images/v3-2-fluid-navbar-light.webp" dark="/assets/blog-images/v3-2-fluid-navbar-dark.webp" alt="新しい fluid-navbar プロジェクト：検索、Help、アバターを含むトップバーが、各ページのサイドバーと 3 つの数値を表示する Overview の上にある"}

**`fluid-navbar`。** サイドバーとページの上部を横切るナビゲーションバーです。
---
@image{light="/assets/blog-images/v3-2-fluid-list-detail-light.webp" dark="/assets/blog-images/v3-2-fluid-list-detail-dark.webp" alt="新しい fluid-list-detail プロジェクト：左側に連絡先のリスト、右側に選択した連絡先の詳細があり、その間に区切り線がある"}

**`fluid-list-detail`。** 選択した項目の横にリストを配置し、その間の区切り線をドラッグできます。
---
@image{light="/assets/blog-images/v3-2-fluid-wizard-light.webp" dark="/assets/blog-images/v3-2-fluid-wizard-dark.webp" alt="新しい fluid-wizard プロジェクトの最初のステップ：進捗バー、Welcome ページ、Back ボタン、Next ボタンがある全 4 ステップ中のステップ 1"}

**`fluid-wizard`。** 進捗バー、Back、Next を備えたステップ形式です。
---
@image{light="/assets/blog-images/v3-2-fluid-launcher-light.webp" dark="/assets/blog-images/v3-2-fluid-launcher-dark.webp" alt="fluid-launcher ウィンドウ：コマンド一覧の上に検索フィールドがあり、Ctrl+Shift+Space で再表示できることを示すヒントがある"}

**`fluid-launcher`。** グローバルショートカットで再表示できるコマンドランチャーです。
@end

### スマートフォンでも

同じアプリが iPhone、iPad、Android で動作します。狭い画面では、ギャラリーのサイドバーが選択コントロールに変わり、各セクションが横幅いっぱいに表示されます。コードのどの部分も、特定のプラットフォーム専用ではありません。

@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="2 台の Android スマートフォンに表示されたコンポーネントギャラリー：一方には統計タイルのダッシュボードとプロフィールカード、もう一方にはチャートセクションが表示され、どちらも Wails ロゴとセクション選択コントロールの下にある" expand}

## Constructor の紹介

Constructor は FluidUI 用のビジュアルエディターであり、それ自体も FluidUI で構築されています。コンポーネントライブラリから画面をレイアウトし、Go コードに接続して実行し、内部で何が起きているかを観察できます。

アプリケーションを最初から最後まで扱えます。

- **設計。** コンポーネントをキャンバスへドラッグし、Inspector でプロパティ、スタイル、モーションを設定します。画面はプロジェクト内で Go コードの隣に置かれる、単純な JSON ビューファイルです。
- **コード。** ビューの背後にある Go コードを編集でき、gopls による補完と問題の表示を利用できます。
- **テスト。** アプリケーションを実行し、クリックを起点に、それによって呼び出されたアクション、プロパティの変更、コントロールを追跡します。ブレークポイントを設定し、変数にカーソルを合わせて値を確認します。
- **デプロイ。** macOS、Windows、Linux、および iOS と Android 向けにビルド、パッケージ化、署名を行います。

@carousel{label="Constructor の各ステージ"}
@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="デザイン：左側にコンポーネントの Library、中央にビューとその接続先を表示するキャンバス、右側に Inspector"}

**デザイン。** Library、キャンバス、Inspector。
---
@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="テスト：実行中のアプリケーションの Timeline。Save のクリックが選択され、それによって呼び出されたアクション、プロパティの変更、コントロールが表示されている"}

**テスト。** 実行中のアプリケーションの Timeline。
---
@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="デプロイ：左側にアプリケーションの識別情報と Package が生成するもの、その下部に Build と Package、右側にビューからコンパイルを経て各 Linux パッケージに至る Pipeline"}

**デプロイ。** Package が生成するものと、それを生成するパイプライン。
@end

初めて開くと、Start 画面には、最初の画面の作成から他の人に渡すためのパッケージ化までを扱う、各 2～4 分の短いチュートリアルが 6 本あります。Constructor では、コンポーネントを AI エージェントに任せることもできます。作りたいものを説明すると、エージェントが作業する様子を見ている間に、Constructor 内でそれを構築します。

```sh
wails3 constructor
```

## 試してみる

FluidUI と Constructor は**試験的機能**です。API とファイル形式はリリース間で変更される可能性があり、未完成な部分もあります。それらは[既知の制限](/experimental/fluidui/what-to-expect/)に包み隠さず記載しています。だからこそ、今すぐ試してほしいのです。

[Go と `wails3`](/experimental/fluidui/install/)をインストールしてから、次を実行します。

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

ギャラリー全体を入手するには、`fluid-starter`を`fluid-components`に置き換えます。macOS では Xcode Command Line Tools が必要です。Windows では、C コンパイラさえ含め、ほかには何も必要ありません。ビルドでは、Web プロジェクトと同様に macOS と Linux で cgo を使用します。また、プロジェクトを Go のみのバックエンドに切り替えると、コンテナを使わず、どのコンピューターからでも macOS と Linux 向けにビルドできます。

続いて、以下を参照してください。

- 最初のアプリケーションを作るための[クイックスタート](/experimental/fluidui/first-app/)。
- 実際のアプリケーションを段階的に構築するチュートリアル、[FluidUI で作る Go の Notes](/tutorials/05-notes-fluidui/)。
- ビジュアルエディターについては、[Constructor](/experimental/constructor/)。

## v3.2.0のその他の変更

- **スマートフォン対応は試験的機能ではなくなりました。** このリリースから、iOS と Android はサポート対象プラットフォームです。iOS アプリは UIScene ライフサイクルを使用するようになったため、iOS 27 で起動できるようになりました[#6636](https://github.com/wailsapp/wails/pull/6636)。また、`viewport-fit=cover`を含むページが画面全体に表示されるようになりました[#6738](https://github.com/wailsapp/wails/pull/6738)。[モバイルガイド](/guides/mobile/)を参照してください。
- **`wails3 mcp`は試験的機能ではなくなりました。** FluidUI のツールも利用できるようになり、エージェントがプロジェクトの作成、コンポーネントの追加、スクリーンショットの撮影を行えます。[LLM による制御](/guides/mcp-service/)を参照してください。
- **`wails3 update`は自己更新するようになりました。** 実行中の CLI を自動的に置き換え、stable または nightly の現在のチャンネルを維持します[#6702](https://github.com/wailsapp/wails/pull/6702)。
- **フロントエンドからの呼び出しで panic が発生しても、アプリがクラッシュしなくなりました。** 代わりにエラーを返します[#6716](https://github.com/wailsapp/wails/pull/6716)。

## このリリースの修正と改善

v3.1.0以降、このリリースには**136件の修正、25件の新機能、6 件のパフォーマンス改善、2 件のセキュリティ強化**が含まれています。主な変更は次のとおりです。

- **Linux。** メニューがありクリックアクションがないトレイでは、左クリックでメニューが開くようになりました[#6687](https://github.com/wailsapp/wails/pull/6687)。また、トレイメニューが`Menu.Update`時に更新されるようになりました[#6314](https://github.com/wailsapp/wails/pull/6314)。セッションバスがないアプリは終了せずに実行されるようになり[#6281](https://github.com/wailsapp/wails/pull/6281)、WebKit サンドボックスがブロックされている場合は`wails3 doctor`によって検出され、説明が表示されます[#6310](https://github.com/wailsapp/wails/pull/6310)。さらに、非表示の GTK4 ウィンドウに設定した位置が、表示時に適用されるようになりました[#6736](https://github.com/wailsapp/wails/pull/6736)。
- **Windows。** WebView2 で Windows アカウントを使ってサインインできるようになり[#6612](https://github.com/wailsapp/wails/pull/6612)、`app.SetIcon`が機能するようになりました[#6502](https://github.com/wailsapp/wails/pull/6502)。最後のウィンドウを閉じるとシャットダウンフックが実行されるようになり[#6507](https://github.com/wailsapp/wails/pull/6507)、コンテキストメニューがカーソルの下に開くようになりました[#6335](https://github.com/wailsapp/wails/pull/6335)。
- **macOS。** `Mac.TranslucentMaterial`で半透明の背景に使用するマテリアルを選択できるようになりました[#6648](https://github.com/wailsapp/wails/pull/6648)。また、Fn/Globe キーが入力メソッドに届くようになったため、長押しによる音声入力が機能します[#6035](https://github.com/wailsapp/wails/pull/6035)。
- **Android。** バインディングに独自のサービスが含まれるようになり[#6642](https://github.com/wailsapp/wails/pull/6642)、Go のユーザー設定フォルダーとデータフォルダーが機能するようになりました。
- **シャットダウン。** 終了時にすべてのウィンドウが破棄されるようになりました[#6615](https://github.com/wailsapp/wails/pull/6615)。また、サーバーモードでは、シグナルによってサーバーが停止するとシャットダウンフックが実行されます[#6379](https://github.com/wailsapp/wails/pull/6379)。
- **ビルドアセット。** `wails3 update build-assets`は、独自の plist ファイル[#6740](https://github.com/wailsapp/wails/pull/6740)と Windows マニフェストの実行レベル[#6731](https://github.com/wailsapp/wails/pull/6731)を維持するようになりました。
- **セキュリティ。** リダイレクト先が HTTPS でなくなる場合、アップデーターは認証情報を破棄するようになりました[#6715](https://github.com/wailsapp/wails/pull/6715)。また、セキュリティ警告に対応するため依存関係を更新しました[#6684](https://github.com/wailsapp/wails/pull/6684)。

すべての変更は[変更履歴](/changelog/)に記載されています。

## アップグレード

このリリースには破壊的な API 変更はありませんが、いくつかの動作が変更されています。

- **iOS 27で起動するには、iOS プロジェクトに新しいビルドアセットが必要です。** `Info.plist`に scene エントリーを追加するには、`wails3 update build-assets`を実行してください。
- <strong>iOS Simulator アプリは`bin/<name>-ios.app`</strong>になったため、macOS アプリを上書きしなくなりました。`bin/<name>.app`を前提としているスクリプトを更新してください。
- <strong>`wails3 generate icons`は、デフォルトで`icon.icns`ではなく`build/darwin/icons.icns`</strong>を書き込むようになりました[#6180](https://github.com/wailsapp/wails/pull/6180)。
- **Linux では、クリックアクションがないトレイを左クリックするとメニューが開くようになりました**。また、Backspace キーで Edit メニューの Delete 項目が実行されることはなくなりました[#6735](https://github.com/wailsapp/wails/pull/6735)。
- **セッションバスがない場合、シングルインスタンスアプリはロックなしで実行される**ため、同時に 2 つのコピーを実行できます[#6281](https://github.com/wailsapp/wails/pull/6281)。
- **以前はスキップされていた場合にも、シャットダウンフックが実行されるようになりました**[#6507](https://github.com/wailsapp/wails/pull/6507)、[#6379](https://github.com/wailsapp/wails/pull/6379)。その場合でも安全に実行できることを確認してください。

## 謝辞

このリリースに貢献してくださった皆さんに、心から感謝します：Damon Blais、Grant Martin、DangTAnh、Julian Storer、Aloneangel20、Anguel、Caleb Jasik、catinkayak、Cyril Tovena、GeiserX、gilad-ch、HypherionSA、Ivan Mercedes、John Maguire、lethusang、Melon、Stefan、Yuval Meshorer。Damon、1 回のリリースで 10 件ものプルリクエストは驚異的です。ありがとうございます！

FluidUI がまだ断片的な状態だった頃に試し、問題点を教えてくださった初期テスターの皆さんにも感謝します。そして、このようなものを開発する時間を与えてくださるスポンサーの皆さんにも感謝します。

## 最後に

FluidUI は、私たちが Wails のためにこれまで開発してきた中で最も意欲的なものです。ぜひ試して、何かを作り、壊してみて、感想をお聞かせください。[Discord](https://discord.gg/JDdSxwjhGf)、[GitHub Discussions](https://github.com/wailsapp/wails/discussions)、または [subreddit](https://www.reddit.com/r/wails/) で気軽に声をかけてください。

お楽しみください！

&dash;&nbsp;Lea

追伸：Wails があなたやあなたの会社のお役に立っているなら、ぜひ [プロジェクトへのスポンサー支援](https://github.com/sponsors/leaanthony)をご検討ください。ありがとうございます！
