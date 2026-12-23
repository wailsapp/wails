---
title: "ビルド、パッケージ化、署名"
description: "アプリケーションに名前を付け、各システムで Package が作成するものを選択して署名し、Constructor の Deploy ステージから Pipeline でビルドの進行を確認します。"
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

**Deploy** ステージでは、プロジェクトをほかの人に渡せる形にします。左側のパネルには、アプリケーションの名前と作成するものが表示されます。下部には **Build** と **Package** があり、右側の **Pipeline** では、実行中の各ステップを確認できます。

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy：左側にアプリケーションの識別情報と Package が作成するもの、下部に Build と Package、右側にビューからコンパイルを経て各 Linux パッケージに至る Pipeline" expand}

## 名前を付ける

Deploy パネルの上部には、アプリケーションの識別情報として **Product name**、**Company**、**Application ID**、**Version** があり、**Details** の下には **Description** があります。各項目は、フィールドから移動すると `project:` の下の `wails.yaml` に保存されます。製品名を変更すると、タイトルが以前の名前だったウィンドウの名前も変更されます。

アイコンには、すべてのシステムで共通の画像を使用します。正方形の PNG または JPEG が必要で、最適なサイズは 1024 × 1024 です。画像は `build/appicon.png` として保存されます。別の画像を選ぶには、**Change…** を押します。正方形でない画像は拒否されます。小さい画像は使用できますが、ぼやけて見えるという警告が表示されます。

## ビルドとパッケージ化

- **Build** は `wails3 build` です。このコンピューター用のアプリケーションを、パッケージ化せずに作成します。
- **Package** は `wails3 package` です。アプリケーションと、**Package makes** で選択したパッケージを作成します。

Console には出力が表示され、完了すると見出しに「Built」または「Packaged」と表示されます。**Reveal** を使うとファイルマネージャーで結果を表示でき、**Open built app** を使うとアプリケーションを起動できます。処理に失敗した場合は、見出しに理由が表示され、失敗したステップが Pipeline で赤くなり、それ以降のステップには「Blocked」と表示されます。

## Package が作成するものを選ぶ

**Package makes** には、このコンピューターで作成できるものが一覧表示されます。アプリケーション自体は常に作成されます。各パッケージにはスイッチがあり、その横の **>** を押すと設定が開きます。

@tabs{sync-key="platform"}
[macOS]
- **Disk image**（`.dmg`）：アプリケーションを Applications にドラッグするためのウィンドウです。デフォルトで有効です。

[Windows]
- **Installer**（`.exe`）：NSIS インストーラーです。デフォルトで有効です。標準のインストーラーは Go で構築されているため、NSIS 自体が必要になるのは、独自のスクリプトや定義を使用する場合、または英語以外の言語を使用する場合だけです。
- **MSIX**。

[Linux]
- **Debian and Ubuntu**（`.deb`）、**Fedora**（`.rpm`）、**Arch**（`.pkg.tar.zst`）、**Void**（`.xbps`）：GTK と WebKitGTK をシステムに要求します。
- **AppImage**：GTK と WebKitGTK を同梱します。デフォルトで有効です。

@end

選択内容は、各システムの `formats:` として `wails.yaml` に保存されます。必要なツールがないパッケージでは、スイッチの横に **Needs NSIS** などの警告ボタンが表示されます。

下部の **Other targets** には、ほかのシステムと、それぞれで作成するパッケージ数が一覧表示されます。このコンピューターで可能な場合は、システムを選択すると、作成するものを設定し、ここからそのシステム向けにパッケージ化できます。**Tools** には、別のシステム向けのビルドに必要な Docker や Podman などが表示されます。

## 署名する

**Sign** を有効にすると、Package が作成するものに署名し、ほかの人のコンピューターで警告なしに開けるようにします。その横には、「Signed and notarised」や「Not signed」など、署名でどこまで処理されるかを示す注記が表示されます。Sign を使用するには、あらかじめ次のいずれかを設定する必要があります。

@tabs{sync-key="platform"}
[macOS]
macOS 設定の **Signing** で、**Signing identity** または **Certificate file**（`.p12`）を設定します。どちらもない場合、アプリケーションはこの Mac だけで使用できるアドホック署名になります。`xcrun notarytool store-credentials` で作成した **Keychain profile**、または App Store Connect API キーとその ID および発行者 ID がある場合、Package は公証も行います。

[Windows]
Windows 設定の **Signing** で、**Certificate file**（`.pfx`）または **Certificate thumbprint** を設定します。拇印を使用するには SignTool が必要です。別のサーバーを設定しない限り、**Timestamp server** は `http://timestamp.digicert.com` です。

[Linux]
Linux 設定の **Signing** で、**PGP key file** を設定します。AppImage と Void パッケージには署名できないため、ほかのパッケージに署名するにはこれらを無効にしてください。

@end

Sign は `signed` というプロファイルを `wails.yaml` に書き込みます。Sign が有効な場合、Package は `wails3 build signed` になります。`wails.yaml` に同名のプロファイルがすでに存在し、それが Sign によって書き込まれたものではない場合は、先にその名前を変更してください。

## システムごとの設定

パッケージの横にある **>**、または **Other targets** にあるシステムを選択すると、**Targets** パネルでその設定が開きます。このパネルは閉じるまで Pipeline と Console の代わりに表示されます。タブには **macOS**、**Windows**、**Linux**、**Defaults**、**Tools** があります。

@tabs{sync-key="platform"}
[macOS]
- **App**：**Minimum macOS**。
- **Disk image**：**Design disk image…** を押すと、ウィンドウのデザイナーが開きます。アイコンをドラッグして配置し、サイズと、背景の色、グラデーション、または画像を選択します。変更内容は、その都度 `build/darwin/dmg.json` に保存されます。
- 前述の **Signing** と **Notarising**。

[Windows]
- **Installer**：**Install for** で全ユーザーまたはインストールするユーザーだけを選択し、**Language**、**Shortcuts**、**Compression**、**Install folder**、**License file** を設定します。Web ビューを使用するアプリケーションでは、**WebView2** がない場合にインストールするかどうかも設定します。独自の **Installer script** を指定すると、標準のスクリプトが置き換えられます。
- **MSIX**：証明書のサブジェクトと一致する必要がある **Publisher** と、**Manifest**。
- 前述の **Signing**。

[Linux]
- **All packages**：`Name <email>` 形式の **Maintainer**。
- 各パッケージの **Dependencies** と、`.deb` の **Section**。
- **AppImage**：**カテゴリ**、**GTK** 3 または 4、**更新情報**、および
  **チェックサムファイル**。
- 上記の**署名**。

@end

設定値は、プロジェクトの `wails.yaml`、ユーザー独自のデフォルト、組み込み値の順に取得され、ラベルにはどれが使われているかが表示されます。設定項目にポインターを置くと、このプロジェクトで値を設定したり、デフォルトに戻したり、**すべてのプロジェクトのデフォルトとして保存**したりできます。**デフォルト**タブにはユーザー独自のデフォルトが一覧表示されます。これらはすべてのシステムで `~/.config/wails/defaults.yaml` に保存されますが、`$XDG_CONFIG_HOME` が設定されている場合はその配下に保存されます。

## スマートフォンとタブレット

**その他のターゲット**には、iOS と Android も表示されます。いずれかを選択し、プロジェクトがまだそのターゲット向けにビルドできない場合は、**iOS を追加**または**Android を追加**で追加できます。この操作で `wails.yaml` に書き込まれるのはターゲットだけです。ビューと Go コードはそのまま維持され、Wake はビルドするたびに `.wails` 配下にスマートフォン用プロジェクトを作成します。Taskfile でビルドするプロジェクトは、先に Wake へ移行する必要があります。

- **iOS** は、Xcode を使用して Mac 上でビルドします。Windows または Linux 上でも追加と設定はできますが、ビルドはその後 Mac 上で行います。**シミュレータ向けにビルド**では iOS Simulator 用のアプリが作成され、Apple アカウントは必要ありません。**iOS 向けにパッケージ化**では、デバイスまたは App Store 用の `.ipa` が作成され、**署名 ID**と**プロビジョニングプロファイル**が必要です。
- **Android** には Java、Android SDK、Android NDK が必要です。**ツール**タブには、それぞれのインストール方法が表示されます。**Android 向けにパッケージ化**では未署名のパッケージが作成されるため、Play Console では受け付けられません。**パッケージ化して署名**では署名済みのパッケージが作成され、**キーストア**、**キーエイリアス**、**パスワード変数**が必要です。パスワード変数にはパスワードを保持する環境変数の名前を指定し、その環境変数は Constructor を起動する前に設定します。

スマートフォンのページには不足しているツールが表示され、各ビルドで作成されるものはパイプラインに表示されます。[スマートフォンとタブレット](/experimental/fluidui/mobile/)では、ツールと、シミュレータ、エミュレータ、またはデバイス上での実行について説明しています。

## ツール

**ツール**タブには、このコンピューターにインストールされているものが表示されます。必須なのは Go だけです。その他は、NSIS、Docker または Podman、Xcode、SignTool など、それらを必要とするパッケージやターゲットにのみ必要です。不足しているツールには**インストール方法**が表示され、使用中のシステム向けのコマンドを確認できます。インストール後に**再確認**を選択すると、もう一度検出されます。

## パイプライン

**パイプライン**には、ビルドシステムである [Wake](/experimental/wake/) のプランに基づき、Build と Package の実行前に、ビュー、アイコン、コンパイル、署名、各パッケージの処理手順が図示されます。実行中は各ステップが点灯し、完了すると所要時間が表示されます。変更がない場合は「最新」と表示されます。完了したステップをクリックすると作成されたものが表示され、失敗したステップをクリックするとその理由がコンソールに表示されます。ドラッグすると表示範囲を移動できます。マウスホイール、ピンチ操作、または Ctrl キーを押しながらのスクロールで拡大縮小できます。

Wake より前に作成されたプロジェクトは Taskfile でビルドされます。Deploy ステージは動作しますが、一部の設定は淡色表示され、Sign には「Wake のみ」と表示されます。`wails3 migrate` はまだこのようなプロジェクトを移行できません。Wake へ移行するには、`wails3 init` で新しいプロジェクトを作成し、[既知の制限](/experimental/fluidui/what-to-expect/)の説明に従って、`main.go`、`views/`、画像をコピーしてください。

次へ：[設定とチュートリアル](/experimental/constructor/settings/)。
