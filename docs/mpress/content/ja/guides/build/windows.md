---
title: "Windows 向けパッケージング"
description: "Wails アプリケーションを Windows で配布できるようにパッケージ化します"
slug: "guides/build/windows"
sourcePath: "guides/build/windows.md"
---

## NSIS インストーラー

デフォルトのパッケージ形式では、NSIS インストーラーが作成されます。

```bash
wails3 package GOOS=windows
```

これにより `wails3 task windows:package` が実行され、次の処理が行われます。

1. アプリケーションをビルドする
2. WebView2 ブートストラッパーを生成する
3. NSIS インストーラーを作成する

出力: `bin/<AppName>-<arch>-installer.exe`。NSIS ソーススクリプトは `build/windows/nsis/` に残ります。

### MSIX パッケージ

Microsoft Store での配布または最新の Windows 展開を行う場合:

```bash
wails3 package GOOS=windows FORMAT=msix
```

出力: `bin/<AppName>-<arch>.msix`

@note{type="note"}
MSIX には、`makeappx.exe`（Windows SDK）またはスタンドアロンの MSIX ツールが必要です。Windows の Taskfile では、インストールタスクが `wails3 task install:msix:tools` として提供されています。

@end

## インストーラーのオプション

Wake プロジェクトでは、`wails.yaml`または Constructor の Deploy ステージでインストーラーのオプションを設定します。

```yaml
packages:
  nsis:
    install_scope: user        # machine or user
    language: Welsh            # one of NSIS's language files
    license: build/eula.txt    # a .txt or .rtf that has to be accepted
    install_directory: Acme\Notes # under Program Files, or the user's Programs folder
    shortcuts: start_menu      # both, start_menu, desktop or none
    compression: lzma          # zlib, bzip2 or lzma
    webview2: skip             # install or skip
```

## すべてのプロジェクトに適用するデフォルト値

プロジェクトで省略した値には`~/.config/wails/defaults.yaml`の値が使用されます。プロジェクトで値を設定した場合は、空の値であっても、その設定が優先されます。このファイルの`targets`セクションには形式ごとのブロックがあり、すべての Linux パッケージに共通する設定には`linux`があります。

```yaml
targets:
  nsis:
    install_scope: user
    language: Welsh
  dmg:
    window_width: 640
  linux:
    maintainer: Ada <ada@example.com>
```

`wails3 build --plan --json`には各値の取得元が表示されます。デフォルトファイルから取得した値については、操作の`origins`にそのデフォルトファイルが示されます。デフォルト内のパスはフルパスで指定する必要があります。シークレットはここには保存されません。署名用パスワードはキーチェーンまたは環境に保持されます。

## インストーラーのカスタマイズ

NSIS の設定は `build/windows/nsis/project.nsi` にあります。このファイルを編集すると、次の項目をカスタマイズできます。

- インストーラーの UI とブランディング
- インストール先ディレクトリ
- スタートメニューとデスクトップのショートカット
- ファイルの関連付け
- 使用許諾契約

アプリケーションのメタデータは `build/windows/info.json` から取得されます。

```json
{
  "fixed": {
    "file_version": "1.0.0"
  },
  "info": {
    "0409": {
      "ProductVersion": "1.0.0",
      "CompanyName": "My Company",
      "FileDescription": "My Application",
      "ProductName": "MyApp"
    }
  }
}
```

## コード署名

SmartScreen の警告を回避するには、実行可能ファイルとインストーラーに署名します。

```bash
# Using the wrapper (auto-detects platform)
wails3 sign GOOS=windows

# Or using tasks directly
wails3 task windows:sign
wails3 task windows:sign:installer
```

署名は `build/windows/Taskfile.yml` で設定します。

```yaml
vars:
  SIGN_CERTIFICATE: "path/to/certificate.pfx"
  # Or use thumbprint for certificates in Windows store
  SIGN_THUMBPRINT: "certificate-thumbprint"
  TIMESTAMP_SERVER: "http://timestamp.digicert.com"
```

証明書のパスワードを安全に保管します。

```bash
wails3 signing
```

詳しくは、[アプリケーションへの署名](/guides/build/signing/)を参照してください。

## ARM 向けのビルド

```bash
wails3 build GOOS=windows GOARCH=arm64
wails3 package GOOS=windows GOARCH=arm64
```

## トラブルシューティング

### makensis が見つからない

NSIS をインストールします。

```bash
# Windows
winget install NSIS.NSIS

# Or download from https://nsis.sourceforge.io/
```

### SmartScreen の警告

実行可能ファイルが署名されていません。上記の[コード署名](#heading-3)を参照してください。

### WebView2 が見つからない

インストーラーには、必要に応じてランタイムをダウンロードする WebView2 ブートストラッパーが含まれています。オフラインでインストールする必要がある場合は、Microsoft から Evergreen Standalone Installer をダウンロードしてください。
