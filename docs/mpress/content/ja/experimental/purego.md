---
title: "CGO なしのビルド（purego）"
description: "CGO_ENABLED=0 で macOS および Linux アプリケーションをビルドします。C ツールチェーンは不要で、Docker を使わずにクロスコンパイルできます。"
slug: "experimental/purego"
sourcePath: "experimental/purego.md"
---

@note{type="caution" title="実験的機能"}
CGO なしのバックエンドは、`purego` ビルドタグ（または `WAILS_PUREGO=1`）によって明示的に有効化する必要があり、**デフォルトではありません**。このタグを指定しない場合、macOS および Linux のビルドでは従来どおり cgo バックエンドが使用されます。動作はリリース間で変更される可能性があります。

@end

## 概要

通常、macOS および Linux 上の Wails は、cgo を介してシステムの UI ライブラリ（macOS では AppKit と WKWebView、Linux では GTK と WebKitGTK）を呼び出します。CGO なしのバックエンドでは、実行時にシステムライブラリを読み込む [purego](https://github.com/ebitengine/purego) を使用し、同じ呼び出しを純粋な Go から行います。

公開アプリケーション API に変更はありません。ビルド時にバックエンドを選択するだけで、アプリケーションコードを変更する必要はありません。配布前に、配布先のシステムでアプリをテストしてください。

得られる利点：

- **Go のコンパイルに C ツールチェーンが不要です。** Go のビルドには、Xcode コマンドラインツール、`gcc`、Linux の開発用ヘッダーは必要ありません。フロントエンドのビルドには、引き続き通常の JavaScript ツールが必要です。
- **Docker を使わずにクロスコンパイルできます。** 任意の OS から、標準の `go build` を使用して macOS または Linux のバイナリをビルドできます。

Windows はすでに cgo なしでビルドされるため、影響を受けません。

## 有効化する前に

この実験的機能を含む CLI とフレームワークのバージョンを組み合わせて使用してください。CLI だけを更新しても、アプリケーションの `go.mod` に含まれる古いフレームワーク依存関係には、このバックエンドは追加されません。開発版を試すには、アプリケーションのディレクトリで次のコマンドを実行します：

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@master
go get github.com/wailsapp/wails/v3@master
```

どちらのコマンドも更新され続ける `master` ブランチを追跡します。再現可能なビルドにするには、CLI とフレームワークで同じテスト済みコミットを使用してください。Go ツールチェーンと CLI のセットアップについては、[インストールガイド](/getting-started/installation/)に従ってください。

実験的な macOS および Linux バックエンドは、`amd64` と `arm64` をサポートしています。クロスコンパイルでは指定したターゲット用の実行ファイルが生成されますが、その実行ファイルをビルドマシン上で実行することはできません。ターゲットのオペレーティングシステムとアーキテクチャ上でテストしてください。

## 使用方法

次のいずれかの方法でバックエンドを選択します。

### Wails CLI を使用する場合

このバージョンの CLI で生成したプロジェクトでは、`WAILS_PUREGO` を有効にすると、`build`、`package`、`dev` で実験的なバックエンドが使用されます。POSIX シェルでは次のようにします：

```sh
WAILS_PUREGO=1 wails3 dev
WAILS_PUREGO=1 wails3 build
WAILS_PUREGO=1 wails3 package
```

PowerShell では次のようにします：

```powershell
$env:WAILS_PUREGO = "1"
wails3 build
```

CLI は、大文字と小文字および前後の空白を区別せず、`1`、`true`、`on`、`yes` を認識します。空の値では、この実験的機能は有効になりません。

または、1 回のビルドコマンドまたはパッケージングコマンドにタグを渡します：

```sh
wails3 build -tags purego
wails3 package -tags purego
```

タグを設定すると、更新済みの標準 Taskfile は、ホストの Go ツールチェーンで `CGO_ENABLED=0` を使用してビルドします。たとえば、macOS または Windows から Linux ARM64 の実行ファイルをビルドするには、次のようにします：

```sh
wails3 build -tags purego GOOS=linux ARCH=arm64
```

古いプロジェクトでは、既存の Taskfile がそのまま維持されます。カスタムビルドタスクを更新済みテンプレートと比較するか、それらのタスクを変更せずにバックエンドをテストするには標準の Go を使用してください。環境変数は Wails CLI コマンドでタグを選択しますが、標準の `go build` ではタグを明示的に指定する必要があります。

### 標準の Go を使用する場合

`go:embed` が参照するアセットが存在するように、まずフロントエンドをビルドしてから、アプリケーションをコンパイルします：

```sh
CGO_ENABLED=0 go build -tags purego,production .
```

`CGO_ENABLED=1 go build -tags purego` も使用できます。バックエンドは同じで、プログラムのその他の部分でも cgo を引き続き利用できるだけです。

クロスビルドでは、`GOOS` と `GOARCH` も設定します：

```sh
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -tags purego,production -o myapp .
```

Linux では、`-tags purego,gtk3,production` を指定して GTK3 スタックを選択します。

デフォルトのバックエンドに戻すには、`purego` タグを削除し、`WAILS_PUREGO` の設定を解除します（POSIX シェルでは `unset WAILS_PUREGO`、PowerShell では `Remove-Item Env:WAILS_PUREGO`）。macOS または Linux の cgo バックエンドに戻す場合は、明示的な `CGO_ENABLED=0` の設定も削除してください。

`CGO_ENABLED=0` でビルドするときにタグの指定を忘れると、修正方法を示す 1 件のエラーでビルドが停止します：

```
undefined: requires_CGO_ENABLED_1_or_build_tag_purego
```

## 実行時要件

アプリは起動時にシステムライブラリを読み込むため、cgo ビルドと同様に、ターゲットマシンにそれらがインストールされている必要があります：

| プラットフォーム | ライブラリ | サポートされる最も古いバージョン |
|---|---|---|
| macOS | AppKit、WebKit（OS の一部） | cgo バックエンドと同じ |
| Linux（デフォルト） | GTK 4、WebKitGTK 6.0 | GTK 4.8、WebKitGTK 2.40（Debian 12） |
| Linux（`gtk3`） | GTK 3、WebKit2GTK 4.1 | GTK 3.24、WebKit2GTK 2.36（Ubuntu 22.04） |

これらの最低バージョンより新しい関数は、アプリの起動時に検索され、インストール済みライブラリに存在する場合にのみ使用されます。そのため、同じバイナリを古いシステムと新しいシステムの両方で実行できます。

アプリは引き続きネイティブ UI ライブラリを使用し、Linux の libc などのシステムライブラリに動的リンクする場合があります。`CGO_ENABLED=0` は、完全に静的な実行ファイルであることを意味しません。必要なランタイムライブラリがない場合は、配布先のシステムに対応する GTK/WebKit スタックをインストールしてください。ビルドマシンに C ヘッダーをインストールしても、欠落しているランタイムライブラリの問題は解決しません。

## パッケージングと署名

このバックエンドにより、コンパイル時の C ツールチェーン要件はなくなります。ただし、各パッケージ形式には固有の要件があります。特に、`purego` を選択しても、既存の AppImage 配布ツールがクロスプラットフォーム対応になるわけではありません。[Linux のパッケージング](/guides/build/linux/)を参照してください。

クロスビルドした macOS アプリケーションも、配布前に適切な署名と公証が必要です。Windows インストーラーにも、引き続きインストーラー用ツールが必要です。[macOS のパッケージング](/guides/build/macos/)および[Windows のパッケージング](/guides/build/windows/)を参照してください。cgo を使用する依存関係がある場合、`CGO_ENABLED=1` には C コンパイラーとターゲット用のヘッダーまたはライブラリも必要です。Wails の純粋な Go バックエンドを選択しても、それらの依存関係が持つ要件はなくなりません。

## 検証

生成されたバインディングのチェックと `puregocheck` では、ネイティブシンボル、オプション機能のバージョンガード、バックエンドの網羅性を検査します。Linux の同等性ワークフローでは、アセットリクエスト、バイナリのリクエスト本文、ネイティブディスパッチを含め、両方のバックエンドで GTK4 と GTK3 を実行します。また、Linux ARM64 ターゲットのクロスコンパイルも行います。クロスコンパイルのチェックではコードがビルドできることを確認し、実行時チェックではテストマシンにインストールされたネイティブライブラリを実際に使用します。

[バックエンドのテストガイド](https://github.com/wailsapp/wails/blob/master/v3/TESTING.md)では、同等性の確認とエンドツーエンドの入力テストについて説明しています。問題を報告する際は、コンパイルの失敗と、実行時またはパッケージングの失敗を区別してください。

## 既知の相違点

- **Linux のメニューアクセラレーターには、アプリケーションレベルの登録が使用されます。** 異なるメニューに競合するアクセラレーターを割り当てないでください。`SetMenu(nil)` でウィンドウのメニューを明示的に削除すると、削除されたメニューのショートカットもそのウィンドウでは作動しなくなります。その他のウィンドウでは、メニューとショートカットが維持されます。
- **macOS の「開く」パネルと「保存」パネル**は、cgo の場合と同様に別のシステムプロセスで実行されます。テストでは、パネルが開き、問題なくキャンセルできることを確認します。

ほかに何か見つかりましたか？ぜひお知らせください。

## フィードバック

[Experiments](https://github.com/wailsapp/wails/discussions/categories/experiments) の **CGO-free builds** スレッドで、試した結果をお知らせください。お使いの OS とそのバージョン、ビルド方法、動作した点と動作しなかった点を記載してください。`wails3 doctor` の出力を添えた失敗事例が、最も有用な報告となります。
