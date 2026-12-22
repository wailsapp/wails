---
title: "ビルド、パッケージ化、署名"
description: "アプリケーションに名前を付け、各システムで Package が作成するものを選択して署名し、Constructor の Deploy ステージから Pipeline でビルドの進行を確認します。"
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

**Deploy** ステージでは、プロジェクトを他の人に渡せる形にします。左側のパネルでは、アプリケーション名と作成する成果物を指定します。下部には **Build** と **Package** があり、右側の **Pipeline** では、実行中の各ステップを確認できます。

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy：左側にアプリケーションの識別情報と Package が作成するもの、その下部に Build と Package、右側にビューからコンパイルを経て各 Linux パッケージに至る Pipeline" expand}

## 名前を付ける

Deploy パネルの上部には、アプリケーションの識別情報である **Product name**、**Company**、**Application ID**、**Version**、および **Details** の下にある **Description** が表示されます。各項目は、フィールドからフォーカスを外すと `project:` の下の `wails.yaml` に保存されます。製品名を変更すると、タイトルが以前の名前になっていたウィンドウの名前も変更されます。

アイコンには、すべてのシステムで共通の画像を1つ使用します。正方形の PNG または JPEG を使用し、最適なサイズは 1024 × 1024 です。この画像は `build/appicon.png` として保存されます。別の画像を選択するには、**Change…** を押します。正方形でない画像は拒否され、小さい画像はぼやけて見えるという警告とともに受け入れられます。

## ビルドとパッケージ化

- **Build** は `wails3 build` です。このコンピューター用のアプリケーションを、パッケージ化せずに作成します。
- **Package** は `wails3 package` です。アプリケーションと、**Package makes** で選択したパッケージを作成します。

Console には出力が表示され、処理が完了すると、その見出しに「Built」または「Packaged」と表示されます。**Reveal** を使用すると結果をファイルマネージャーに表示でき、**Open built app** を使用すると起動できます。何かが失敗した場合は、見出しに理由が表示され、Pipeline では失敗したステップが赤色になり、後続のステップには「Blocked」と表示されます。

## Package が作成するものを選ぶ

**Package makes** には、このコンピューターで作成できるものが一覧表示されます。アプリケーション自体は常に作成されます。各パッケージにはスイッチがあり、その横の **>** を押すと設定が開きます。

@tabs{sync-key="platform"}
[macOS]
- **Disk image**（`.dmg`）：アプリケーションを Applications にドラッグするためのウィンドウです。デフォルトでオンになっています。

[Windows]
- **Installer**（`.exe`）：NSIS インストーラーです。デフォルトでオンになっています。標準のインストーラーは Go で構築されるため、NSIS 自体が必要になるのは、独自のスクリプトや define を使用する場合、または英語以外の言語を使用する場合だけです。
- **MSIX**。

[Linux]
- **Debian and Ubuntu**（`.deb`）、**Fedora**（`.rpm`）、**Arch**（`.pkg.tar.zst`）、**Void**（`.xbps`）。これらは GTK と WebKitGTK をシステムに要求します。
- **AppImage**：GTK と WebKitGTK が同梱されます。デフォルトでオンになっています。

@end

選択内容は、システムごとに `formats:` として `wails.yaml` に保存されます。必要なツールがないパッケージでは、切り替えスイッチの横に **NSIS が必要** のような警告ボタンが表示されます。

下の **Other targets** には、ほかのシステムと、それぞれで作成されるパッケージ数が一覧表示されます。このコンピューターで可能な場合は、システムを選択して作成するものを設定し、ここからそのシステム向けにパッケージ化できます。**Tools** には、Docker や Podman など、別のシステム向けのビルドに必要なものが表示されます。

## 署名する

**Sign** をオンにすると、Package が作成するものに署名し、ほかの人のコンピューターで警告なしに開けるようにします。その横には、「Signed and notarised」や「Not signed」など、署名がどの範囲まで行われるかを示す注記が表示されます。Sign を使用するには、あらかじめ次のものを設定する必要があります。

@tabs{sync-key="platform"}
[macOS]
macOS 設定の **Signing** で、**Signing identity** または **Certificate file**（`.p12`）を指定します。どちらも指定しない場合、アプリケーションはこの Mac でのみ使用できるアドホック署名になります。`xcrun notarytool store-credentials` から取得した **Keychain profile**、または App Store Connect API キーとその ID および発行者 ID を指定すると、Package はアプリケーションの公証も行います。

[Windows]
Windows 設定の **Signing** にある **Certificate file**（`.pfx`）または **Certificate thumbprint**。拇印を使用するには SignTool が必要です。別のサーバーを設定しない限り、**Timestamp server** は `http://timestamp.digicert.com` です。

[Linux]
Linux 設定の **Signing** にある **PGP key file**。AppImage と Void パッケージには署名できないため、ほかのパッケージに署名するには、これらをオフにします。

@end

Sign は `signed` という名前のプロファイルを `wails.yaml` に書き込みます。Sign がオンの場合、Package は `wails3 build signed` になります。`wails.yaml` に同名のプロファイルがすでにあり、それが Sign によって書き込まれたものではない場合は、先に名前を変更してください。

## システムごとの設定

パッケージの横にある **>**、または **Other targets** にあるシステムを選択すると、**Targets** パネルにその設定が表示されます。このパネルを閉じるまで、Pipeline と Console の代わりに表示されます。タブには **macOS**、**Windows**、**Linux**、**Defaults**、**Tools** があります。

@tabs{sync-key="platform"}
[macOS]
- **App**：**Minimum macOS**。
- **Disk image**：**Design disk image…** を押すと、そのウィンドウのデザイナーが開きます。アイコンをドラッグして配置し、サイズ、背景色、グラデーション、または画像を選択します。変更内容は、その都度 `build/darwin/dmg.json` に保存されます。
- 前述の **Signing** と **Notarising**。

[Windows]
- **Installer**：**Install for** では、全ユーザー向けかインストールを実行するユーザーだけかを選択します。そのほか、**Language**、**Shortcuts**、**Compression**、**Install folder**、**License file**、および Web ビューを使用するアプリケーションでは、**WebView2** がない場合にインストールするかどうかを設定します。独自の **Installer script** を指定すると、標準のスクリプトが置き換えられます。
- **MSIX**：証明書のサブジェクトと一致する必要がある **Publisher** と、**Manifest**。
- 前述の **Signing**。

[Linux]
- **All packages**：`Name <email>` 形式の **Maintainer**。
- 各パッケージの **Dependencies** と、`.deb` の **Section**。
- **AppImage**：**カテゴリ**、**GTK** 3 または 4、**更新情報**、および
  **チェックサムファイル**。
- 上記の**署名**。

@end

設定値は、プロジェクトの `wails.yaml`、独自に指定したデフォルト、組み込み値の順に取得され、ラベルには取得元が表示されます。設定項目にポインターを合わせると、このプロジェクトで値を設定する、デフォルトに戻す、または**すべてのプロジェクト用のデフォルトとして保存**できます。**デフォルト**タブには独自に指定したデフォルトが一覧表示されます。これらはすべてのシステムで `~/.config/wails/defaults.yaml` に保存されますが、`$XDG_CONFIG_HOME` が設定されている場合は、その配下に保存されます。

## ツール

**ツール**タブには、このコンピューターにインストールされているツールが表示されます。必須なのは Go だけです。それ以外は、NSIS、Docker または Podman、Xcode、SignTool など、そのツールを指定するパッケージやターゲットでのみ必要です。インストールされていないツールには**インストール方法**が表示され、使用中のシステム向けのコマンドを確認できます。インストール後、**再確認**を選択すると、もう一度確認されます。

## パイプライン

**パイプライン**には、ビルドシステムである [Wake](/experimental/wake/) のプランに基づき、Build と Package の実行前に、ビュー、アイコン、コンパイル、署名、各パッケージの処理手順が図示されます。実行時には各ステップが点灯し、完了すると所要時間が表示されます。変更がない場合は「最新」と表示されます。完了したステップをクリックすると生成物を確認でき、失敗したステップをクリックすると Console で原因を確認できます。ドラッグすると表示位置を移動できます。マウスホイール、ピンチ操作、または Ctrl キーを押しながらのスクロールで拡大・縮小できます。

Wake より前に作成されたプロジェクトは、Taskfile を使用してビルドされます。Deploy ステージは機能しますが、一部の設定はグレー表示になり、Sign には「Wake のみ」と表示されます。`wails3 migrate` では、このようなプロジェクトをまだ移行できません。Wake に移行するには、`wails3 init` で新しいプロジェクトを作成し、[既知の制限](/experimental/fluidui/what-to-expect/) の説明に従って、`main.go`、`views/`、画像をコピーしてください。

次へ：[設定とチュートリアル](/experimental/constructor/settings/)。
