---
title: "Juggler"
description: "ローカルとリモートのコーディングエージェントのための GUI"
slug: "community/showcase/juggler"
sourcePath: "community/showcase/juggler.md"
---

![Juggler のスクリーンショット](/assets/showcase-images/juggler.webp)

[Juggler](https://juggler.studio) は、会話の横に Git、ターミナル、ライブプレビューを備えたコーディングエージェントです。ノート PC でも、画面のない Linux マシンでも動作します。macOS、Windows、Linux 向けに Wails v3 で構築されており、Wails の機能を幅広く活用しています。

- **1 つのプロセスで多数のウィンドウ。** 各ウィンドウは、ローカルまたはリモートのエージェントサーバーを表示するフレームレスのビューです。Juggler は複数の画面にまたがるウィンドウの配置とサイズ、ズーム、単一インスタンスへの引き継ぎを扱います。
- **ネイティブ統合。** アプリケーションメニューとキーボードショートカット、ファイルダイアログ、実行時にオン・オフを切り替えられるネイティブのファイルドロップ、自己アップデーターを使用しています。
- **ウィンドウのない Webview。** エージェントサーバーはウィンドウを持たないバックグラウンドアプリで、そのツールは非表示の間も動作し続ける隠し Webview で実行されます。
- **Wails の Webview でのテスト。** ブラウザーテストスイートは、3 つのプラットフォームすべてで、画面外の Wails Webview のプールで実行されます。

Juggler に必要で Wails にまだなかった機能は、提案とプルリクエストとしてアップストリームに提供しています。

[ウェブサイト](https://juggler.studio) | [GitHubで見る](https://github.com/juggler-ai/juggler)
