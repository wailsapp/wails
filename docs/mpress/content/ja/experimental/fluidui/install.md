---
title: "インストール"
description: "macOS、Windows、Linux で Go と wails3 をインストールし、FluidUI を有効にして、コンピューターで実行できることを確認します。"
slug: "experimental/fluidui/install"
sourcePath: "experimental/fluidui/install.md"
---

このページでは、コンピューターで開発を始めるための準備を行います。最後まで進めると、`wails3` で FluidUI プロジェクトを作成して実行できるようになります。

## 必要なもの

[Go 1.26](https://go.dev/dl/) 以降と Git が必要です。レンダラーとテキストシェーパーはツールキットに含まれているため、これらについて別途ダウンロードするものはありません。

さらに、システムごとに次のものが必要です。

@tabs{sync-key="platform"}
[macOS]
Xcode Command Line Tools：

```sh
xcode-select --install
```

[Windows]
ほかには何も必要ありません。C コンパイラーも不要です。

[Linux]
C コンパイラー、`pkg-config`、GTK 4 および WebKitGTK 6.0 の開発パッケージが必要です。Ubuntu または Debian では、次のようにします。

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

ほかのディストリビューションでは、`wails3` のインストール後に `wails3 doctor` を実行すると、必要なパッケージが一覧表示されます。

FluidUI ウィンドウには GTK 4 が必要なため、FluidUI プロジェクトでは `wails3` が `-tags gtk3` を拒否します。

@end

任意でスマートフォンやタブレットでも実行する場合は、ほかに必要なものを [スマートフォンとタブレット](/experimental/fluidui/mobile/) で確認してください。

## Go と wails3 のインストール

[Go](https://go.dev/dl/) をインストールし、新しいターミナルを開いて確認します。

```sh
go version
```

次に、`wails3` コマンドをインストールします。

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Go は、このコマンドを `GOPATH` の `bin` フォルダーに配置します。このフォルダーを `PATH` に含める必要があります。ターミナルで `wails3` が見つからない場合は、[PATH の確認](#path-) を参照してください。

## FluidUI の有効化

FluidUI は実験的な機能であるため、明示的に要求するまで `wails3` には表示されません。FluidUI テンプレートからプロジェクトを作成すると、FluidUI の使用を要求したことになります。

```sh
wails3 init -n myapp -t fluid-starter
```

プロジェクトの `wails.yaml` に FluidUI プロジェクトであること（`native: true`）が記載されているため、そのフォルダーではほかに何も設定する必要はありません。ビルドしたアプリケーションは、コンピューター上で設定なしに実行できます。

`wails3 init -l` にも FluidUI テンプレートを表示するには、`WAILS_EXP_FLUIDUI` を設定します。

@tabs{sync-key="platform"}
[macOS]
```sh
export WAILS_EXP_FLUIDUI=1
```

[Windows]
PowerShell では、次のようにします。

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

[Linux]
```sh
export WAILS_EXP_FLUIDUI=1
```

@end

`wails3 constructor` と `wails3 mcp` は、それ自体で FluidUI を有効にします。変数を `0` または `false` に設定すると、FluidUI プロジェクトと `wails3 mcp` の両方で FluidUI が無効になります。例外は `wails3 constructor` で、常に FluidUI を有効にします。Web プロジェクトには影響しません。

FluidUI プロジェクトは、オプトイン方式のビルドシステムである [Wake](/experimental/yaml-builds/) を使用してビルドされます。`wails3` がプロジェクト用に Wake を有効にするため、`WAILS_EXP_USE_WAKE` を自分で設定する必要はありません。

## セットアップの確認

`wails3` をインストールしたら、検出された環境を確認します。

```sh
wails3 doctor
```

FluidUI プロジェクト内で実行すると、Web プロジェクトだけが使用する npm は不要と表示されます。それ以外の場所で実行すると、npm も要求されます。FluidUI には npm は必要ありません。

## GPU のないマシン

FluidUI は GPU を使用して描画します。GPU のない Windows または Linux 仮想マシンでは、使用するすべてのターミナルでソフトウェアレンダリングを有効にしてください。有効にしない場合、アプリケーションは起動を拒否し、その理由を表示します。macOS にはソフトウェアレンダラーがないため、GPU が必要です。

@tabs{sync-key="platform"}
[Windows]
PowerShell では、次のようにします。

```powershell
$env:WAILS_FLUIDUI_SOFTWARE = "1"
```

[Linux]
```sh
export WAILS_FLUIDUI_SOFTWARE=1
```

@end

アプリケーションが起動を拒否した場合、Constructor の Console では同じ切り替え機能がボタンとして表示されます。また、デスクトップから起動したビルド済みアプリケーションでは、ダイアログに表示されます。詳しくは、[ビルドとパッケージ化](/experimental/fluidui/build/) を参照してください。

## PATH の確認

Wails をすでにインストールしていた場合は、どの `wails3` が実行されるか確認してください。`PATH` の前方にある古いバージョンは `constructor` や `edit` を認識せず、そのことも通知しません。問題がなかったかのようにヘルプを表示して終了します。Go の `bin` フォルダーを先頭に置き、次のように確認します。

@tabs{sync-key="platform"}
[macOS]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

[Windows]
PowerShell では、次のようにします。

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

`wails3` が見つからない場合、または今インストールしたものではない場合、`PATH` の行がこのターミナルに適用されていません。`which -a wails3`（PowerShell では `where.exe wails3`）を実行すると、すべてのコピーが試行順に一覧表示されます。

## Cgo とクロスコンパイル

別のシステム向けにビルドするまでは、このセクションを読み飛ばしてかまいません。

`wails3 build`、`wails3 dev`、Constructor は、Web プロジェクトと同様に、macOS と Linux では cgo を使用し、Windows では使用せずにプロジェクトをビルドします。通常の `go build` も使用できます。別のシステム向けのビルドも Web プロジェクトと同様です。macOS または Linux からは Docker または Podman を使用でき、Windows ではコンテナーが動作しないため、Windows 向けにしかビルドできません。Constructor の **Tools** タブには、不足しているものが表示されます。

C コンパイラーや開発パッケージを使用せず、cgo なしでビルドするには、`wails.yaml` 内の macOS および Linux の各ターゲットに `CGO_ENABLED: "0"` を設定します。スマートフォン向けのビルドでは常に cgo を使用するため、ビルド全体ではなくデスクトップターゲットに設定します。

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

設定したターゲットは Go のみのバックエンドを使用するようになり、Windows を含むほかのどのシステムからでも、コンテナーを使わずにビルドしてパッケージ化できます。設定しなかったターゲットでは、引き続き cgo が使用されます。cgo で記述されたパッケージをインポートするプロジェクトは、この方法ではビルドできません。

次へ：[クイックスタート](/experimental/fluidui/first-app/)。
