---
title: "スマートフォンとタブレット"
description: "同じ main.go から iOS と Android で FluidUI アプリケーションを実行するために必要なもの、実行およびビルド方法、スマートフォンで利用できる機能について説明します。"
slug: "experimental/fluidui/mobile"
sourcePath: "experimental/fluidui/mobile.md"
---

同じ`main.go`が、iPhone、iPad、Android デバイスで動作します。iOS ではウィンドウを Metal で描画し、Android では OpenGL ES で描画します。コードに特定のプラットフォーム専用の部分はありません。`app.Window.NewFluidUIWindow`で最初に開くウィンドウは画面全体に表示され、ウィジェットはマウスやキーボードだけでなくタッチでも操作できます。幅の広いウィンドウ向けのレイアウトは、スマートフォンでは折り返しが必要になる場合があります。その方法は、[notes チュートリアル](/tutorials/05-notes-fluidui/)の最後の手順で説明しています。

@carousel{label="Android 上のコンポーネントギャラリー"}
@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="2 台の Android スマートフォンに表示されたコンポーネントギャラリー。一方には統計タイルとプロフィールカードのダッシュボード、もう一方にはチャートセクションが表示され、どちらも Wails ロゴとセクション選択欄の下に配置されている" expand}

**スマートフォン。** 狭い画面では、ギャラリーのサイドバーが上部の選択欄に変わり、各セクションが画面の幅いっぱいに表示されます。
---
@image{light="/assets/fluidui/mobile-tablet-light.webp" dark="/assets/fluidui/mobile-tablet-dark.webp" alt="横向きの Android タブレットに表示されたコンポーネントギャラリー。左側にセクションのサイドバー、その隣にダッシュボードがある" expand}

**タブレット。** タブレットには、デスクトップと同じレイアウトを表示できるだけの領域があります。どちらもシステムのライトまたはダーク設定に従います。
@end

@video{src="/assets/videos/gallery-android-av1.mp4, /assets/videos/gallery-android-h264.mp4" poster="/assets/videos/gallery-android-poster.webp" title="Android Emulator 上のコンポーネントギャラリー：ダッシュボードはスクロール可能で、ダークテーマが有効になっており、ピッカーからチャートを開いています" width="540" height="1212"}

@note{type="caution" title="新機能"}
スマートフォンとタブレットへの対応は、デスクトップへの対応より新しいものです。入力とインストールは iPhone で検証済みで、それ以外は iOS Simulator と Android Emulator で検証されています。Android の実機ではまだ何も実行されていません。動作しないことが判明している項目については、[既知の制限](/experimental/fluidui/what-to-expect/)を参照してください。
@end

## 必要なもの

| プラットフォーム | 追加で必要なもの |
| --- | --- |
| iOS と iPadOS | コマンドラインツールだけでなく、Xcode 一式がインストールされた Mac |
| Android | platform-tools、SDK プラットフォーム（API 36）、build-tools、NDK（r29）を含む Android SDK、Gradle 用の OpenJDK 21 などの JDK、および SDK を指すように設定した `ANDROID_HOME` |

### Android ツール

`wails3 doctor` は、検出できる iOS SDK と Android ツールを一覧表示します。コマンドラインツールを使って Android の各コンポーネントをインストールし、エミュレーターを作成するには、次のようにします。

```sh
sdkmanager "platform-tools" "platforms;android-36" "build-tools;36.0.0" \
           "ndk;29.0.14206865" "emulator" "system-images;android-36;google_apis;arm64-v8a"
avdmanager create avd --name wails --device pixel_7 \
           --package "system-images;android-36;google_apis;arm64-v8a"
```

Intel または AMD のコンピューターでは、エミュレーター用の `arm64-v8a` の代わりに `x86_64` を使用してください。

## 実行する

プロジェクトから実行します。

```sh
# The iOS Simulator
wails3 run --target ios/arm64
# A connected iPhone or iPad, by its identifier
wails3 run --target ios/arm64 --destination device --device <udid>
# A connected Android device, or the Android Emulator on a Mac with Apple silicon
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

どちらもアプリケーションをビルドしてインストールし、起動します。Android ではさらにログも表示します。`--device` は特定のデバイスまたはシミュレーターを選択するもので、iPhone または iPad では必須です。Android では、`--emulator` に起動する仮想デバイスの名前を指定します。`wails3 dev` でも同じ `--target` を指定できます。

`data` または SQLite サービスを使用してデータを保存するアプリケーションは、x86_64 Android を実行する PC 上の Android Emulator では即座に停止します。これらが使用する SQLite が、x86_64 Android で禁止されているシステムコールを行うためです。この問題がアップストリームで修正されるまでは、まずプロジェクト内で `go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1` と `go mod tidy` を実行してください。実機のスマートフォンと arm64 エミュレーターには影響しません。

Android Emulator は、コンピューターの GPU を使用して描画する必要があります。使用できる GPU がない場合にエミュレーターが行うような、SwiftShader によるソフトウェア描画は拒否されます。アプリケーションは起動後すぐに終了し、ログには `hardware GPU required` と表示されます。スマートフォンでは、現時点でソフトウェア描画を許可する設定はありません。そのため、GPU を有効にしてエミュレーターを起動してください：
`emulator -avd <name> -gpu host`。

## ビルドする

```sh
# An .app for the iOS Simulator: bin/<product_name>-ios.app, beside the macOS .app
wails3 build --targets ios/arm64
# An AAB for Google Play: bin/<binary_name>.aab (wails3 run makes the APK it installs)
wails3 build --targets android/arm64
```

`product_name` と `binary_name` は、`wails.yaml` の `project` 以下にある名前です。

### 署名とストア

デバイス、App Store、Google Play では署名が必要です。`wails.yaml` の `ios` ブロック内の `signing` に署名 ID とプロビジョニングプロファイルを設定し、`android` ブロック内の `signing` にキーストアを設定してください。`wails3 package --targets android/arm64 --formats aab` は `.aab` を作成し、`wails3 sign --targets android/arm64 --formats aab` はそれに Google Play 用の署名を行います。どちらのストアへのアップロードも自分で行う必要があります。

iPhone、iPad、App Store には、Simulator 用ではなくデバイス用にビルドされた `.ipa` が必要です。そのためのプロファイルを `wails.yaml` に追加します。

```yaml
profiles:
  appstore:
    targets:
      ios/arm64:
        destination: device
        formats: [ipa]
        sign: true
```

上記の iOS 署名を設定すると、`wails3 package --profile appstore` は署名済みの `bin/<binary_name>.ipa` を作成します。これには Mac が必要です。

## スマートフォンでの動作

### 画面とタッチ操作

- <strong>画面：</strong>最初の FluidUI ウィンドウは画面全体に表示されます。そのコンテンツはノッチ、ステータスバー、ナビゲーションバーを避けてセーフエリア内に収まり、周囲の領域にはページの色が使用されます。
- <strong>タッチ：</strong>タップ、ドラッグ、スクロールは、一般的なタッチ画面と同じように機能します。フィールドに触れた指を離すとそのフィールドにフォーカスが移り、フィールド上でドラッグするとスクロールします。

### テキストとキーボード

- <strong>テキスト：</strong>フォーカスされたフィールドは、ツールキットが描画するテキストの上に重なる、各プラットフォーム固有のコントロールで編集されます。キャレット、選択範囲とそのハンドル、拡大鏡、編集メニュー、候補を表示するキーボードには、iOS または Android のものが使用されます。フィールドはキーボードより上に表示されたままになります。ワンタイムコード、時刻、リッチテキスト用のフィールドでは、ツールキット独自の編集機能が引き続き使用されます。
- <strong>キーボード、マウス、トラックパッド：</strong>ハードウェアキーボードからコンテンツを操作でき、矢印キーやショートカットなど、すべての機能を利用できます。トラックパッドまたはマウスを使うとポインターが移動するため、各要素のホバー状態が表示され、デスクトップと同じようにスクロールできます。

### クリップボードとシステム設定

- **コピーと貼り付け**では、ツールキットがコピーするリッチ形式を含め、システムのクリップボードを使用します。iOS では他のすべてのアプリと同様に、別のアプリがコピーした内容を貼り付ける前にユーザーの許可を求めます。
- **ステータスバー**は、アプリケーションがスタイルを設定していない限り、ページの色に合うようにダークまたはライトになります。
- <strong>設定：</strong>コンテンツは、ライト／ダークモード、文字サイズ、視差効果を減らす設定、コントラストを上げる設定、言語、地域の変更に追従します。Android では、24時間制の時計とシステムのアクセントカラーにも追従します。

### アクセシビリティとファイル

- **VoiceOver と TalkBack**は、コンテンツを読み上げます。テキスト、フィールド、ボタン、トグル、スライダー、スクロール領域とそれぞれの状態を読み上げ順に読み上げ、コンテンツからの通知も音声で伝えます。
- iPad の Files や、Android の分割画面の反対側などから**ドロップされたファイル**は、アプリ独自のフォルダーにコピーされ、ドロップされたファイルとしてコンテンツに渡されます。

### ライフサイクルと制限

- <strong>バックグラウンドへの移行と復帰：</strong>アプリがバックグラウンドにある間は何も描画されず、復帰すると以前の状態から動作を続けます。Android では、Home と同様に Back でもアプリがバックグラウンドに移行します。iOS アプリは終了しません。
- <strong>機能しないもの：</strong>ウィンドウのサイズと位置、タイトルバー、カーソル、メニューを設定しても何も起こらず、最初のウィンドウだけが表示されます。FluidUI ウィンドウ内のシステム WebView は、まだ表示されません。
- **iOS ではエージェントサーバーを利用できません：** iOS アプリは `WAILS_FLUIDUI_MCP` を提供しないため、エージェントはアプリを検査したり操作したりできません。同じ `main.go` を使用してデスクトップで実行してください。

## デスクトップと 1 つの main.go を共有する

スマートフォンでは、`runtime.GOOS` は `"ios"` または `"android"` です。Mac 専用としてビルドするファイルには `//go:build darwin && !ios` が必要です。これは、`ios` が `darwin` として扱われるためです。Linux デスクトップ専用のファイルには `//go:build linux && !android` が必要です。これは、`android` が `linux` として扱われるためです。

### ダイアログとフォルダー

ファイル保存ダイアログはどちらのプラットフォームでもエラーを返し、Android ではフォルダーを選択できません。代わりにアプリ独自のストレージ内へ書き込み、作成したものを共有できるようにしてください。

次へ：[コンポーネントギャラリー](/experimental/fluidui/components/)。
