---
title: "ウィンドウ"
description: "2つ目のウィンドウ、ウィンドウの外観、Web ウィンドウと FluidUI ウィンドウの併用、そしてウィンドウの外側にあるメニュー、トレイ、ダイアログ、通知について説明します。"
slug: "experimental/fluidui/windows"
sourcePath: "experimental/fluidui/windows.md"
---

## 2つ目のウィンドウ

2つ目のウィンドウは、2回目の呼び出しで作成します。各ウィンドウには独自のウィジェットと ID があります。2つのウィンドウが同じプロパティにバインドすると、その値は両方で同じになります。`main.go` を次のコードに置き換えます。

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	pressed := fluidui.NewProperty(0)
	total := fluidui.Computed(pressed, func(n int) string { return fmt.Sprint("Pressed ", n, " times") })

	app := application.New(application.Options{
		Name: "Windows",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Button", Width: 300, Height: 200,
		Content: window.Content(func() fluidui.Element {
			return fluidui.FlexColumn(
				fluidui.Button("Press").Do(func() error {
					pressed.Set(pressed.Get() + 1)
					return nil
				}),
				fluidui.Button("One more window").Do(func() error {
					app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
						Title: "Another", Width: 240, Height: 120,
						Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(total).Padding(24) }),
					})
					return nil
				}),
			).Padding(24).Gap(12)
		}),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Total", Width: 240, Height: 120,
		Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(total).Padding(24) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/windows-light.webp" dark="/assets/fluidui/windows-dark.webp" alt="「Press」と「One more window」がある最初のウィンドウ" expand}

### ウィンドウを開く、検索する

**One more window** ボタンが示すように、`NewFluidUIWindow` は `app.Run` の前でも、その後の任意の時点でも機能します。戻り値は Wails ウィンドウなので、ほかの Wails ウィンドウと同様に `SetTitle`、`Close` をはじめとする API を利用でき、`app.Window.GetByName` と `GetAll` で検索できます。検索に使う `Name` を指定してください。`FluidUIWindowOptions` には、Web ページを必要としない `WebviewWindowOptions` のフィールドが、同じ名前とデフォルト値で用意されています。たとえば、`MinWidth`、`X`、`Frameless`、`Mac` などです。デフォルトのサイズは、Wails の 800 × 600 です。
`Width` と `Height` は、Constructor が描画するコンテンツのサイズを、すべてのシステムで表します。Web ビューウィンドウのサイズにフレームが含まれる Windows では、FluidUI ウィンドウはそのフレームとタイトルバーの分だけ大きく開きます。

### コンテンツに合わせたサイズ設定

ウィンドウのサイズを内容に合わせるには、`SizeToContent: true` を設定し、サイズを省略します。ウィンドウは内容が見えるそのサイズで開き、タイトルバーはその外側に配置されます。`Width` は固定され、高さが計算されます。そのため、`fluidui.Text` または `fluidui.NewTypography` のテキストはそこで折り返されます。ただし、`.Truncate()` で1行に固定した場合を除きます。`MinWidth` などで結果のサイズを制限でき、画面内に収まります。この処理はウィンドウを開くときに一度だけ行われるため、その後は通常どおりサイズを変更できます。リストは各行に必要なサイズを要求しますが、高さは最大 400 ピクセルです。`Grow` だけを含むページには要求できるサイズがないため、デフォルトが適用されます。

## 背景を設定する

どの要素にも、色、グラデーション、画像のいずれかを1行で背景として設定できます。テーマカラーはライトテーマとダークテーマに追従します。[背景](/experimental/fluidui/backgrounds/)には、完全なプログラムと背景に関するその他すべての情報があります。

## ウィンドウの外観

`FluidUIWindowOptions` の残りの部分は Web ウィンドウと同様に機能しますが、いくつか知っておくべき点があります。

### ウィンドウを移動する

つかめるタイトルバーがないウィンドウや、タイトルバーを非表示にしたウィンドウは、マークした部分を使って移動します。Web ページで `--wails-draggable` が行うように、要素で `.WindowDrag()` を呼び出します。その中のコントロールは引き続き機能し、ダブルクリックすると、そのプラットフォームでタイトルバーをダブルクリックしたときと同じ動作をします。macOS では、Web の場合と同様に、非表示のインセットタイトルバーでもコンテンツの上に信号ボタンが残ります。そのため、上部に約 28 ピクセル、ツールバーがある場合は 52 の余白を確保してください。ビューの `titlebar` も同じものです。

### 透過ウィンドウ

Windows と Linux では、シースルーウィンドウは `BackgroundType:
application.BackgroundTypeTranslucent` または `Transparent` で実現し、Windows では
`Windows.BackdropType` によって Mica または Acrylic を選択します。macOS で重要なのは `BackgroundType` ではありません。Liquid Glass にもできる
`Mac.Backdrop` がウィンドウをシースルーにします。ページの描画が停止するため背後の背景が見えるようになり、その上にウィジェットやテキストが通常どおり描画されます。これはテーマの `Background` です。テーマ自体で透明度を指定していない限りクリアされ、指定している場合はその色が背後の背景に重なります。コンテンツ領域など、不透明なままにする部分は `fluidui.ColorCard` で塗りつぶしてください。

### サイドバー

`fluidui.NewSidebar` も同じ方法で扱え、`fluid-sidebar` テンプレートはこのようにレイアウトされたウィンドウです。実現方法はシステムごとに異なります。ぼかしが分かるように、画像では複雑な背景を使用しています。ウィンドウの周囲では鮮明で、サイドバーの下では柔らかく見えます。

@tabs{sync-key="platform"}
[macOS]
半透明のウィンドウにはシステムのすりガラス効果が適用され、サイドバーはクリアされます。そのため Finder と同様に、すりガラス自体がサイドバーになります。

@image{src="/assets/fluidui/sidebar-macos.webp" alt="明るい縞、円、市松模様の帯を背景にした macOS 上の fluid-sidebar テンプレート。これらはウィンドウの周囲では鮮明で、信号ボタンの下にあるすりガラスのサイドバーの背後では柔らかな色の形になり、その横には不透明なコンテンツ領域がある" expand}

[Windows]
半透明のウィンドウにはシステムのすりガラス効果である Mica が適用され、サイドバーはクリアされます。そのため、すりガラス自体がサイドバーになります。システム標準の Settings アプリケーションと同様に、Mica は背後のウィンドウではなくデスクトップ画像から色を取得します。

@image{src="/assets/fluidui/sidebar-windows.webp" alt="Windows 11 上の fluid-sidebar テンプレート。サイドバーとタイトルバーには、デスクトップ画像の色がかすかに反映された Mica が適用され、その横には白いコンテンツ領域がある" expand}

[Linux]
半透明のウィンドウは、その背後をぼかすようコンポジターに要求します。サイドバーには、そのぼかしの上に自身の色を薄く重ねます。KDE Plasma ではぼかしが機能します。確認できているのは、GTK 4.24 以降を使用する Plasma 6.8 です。GNOME と X11 セッションではぼかされず、デスクトップがかすかに見える、より濃い色がサイドバーに重なります。次は KDE Plasma です。

@image{src="/assets/fluidui/sidebar-kde.webp" alt="明るい縞、円、市松模様の帯を背景にした KDE Plasma 上の fluid-sidebar テンプレート。これらはウィンドウの周囲では鮮明で、サイドバーの背後ではぼかされて柔らかく混ざり、その横には不透明なコンテンツ領域がある" expand}

@end

### ファイルのドロップ

`EnableFileDrop: true` を指定すると、システムのファイルマネージャーからドラッグされたファイルをウィンドウで受け取れます。要素の `OnFileDrop` はその要素にドロップされたものを受け取り、ウィンドウの `WindowFilesDropped` はすべてのドロップを受け取ります。対象となった要素の ID は `DropTargetDetails` に入ります。

### 何も行わないオプション

ここでは意味を持たないオプションは、黙って何もしないのではなく、その旨をログに記録します。`ExecJS` などの呼び出しも同様です。

| オプション | FluidUI ウィンドウでの動作 |
| --- | --- |
| `Mac.Backdrop`, `DisableShadow`, `CornerRadius`, `TitleBar`, `Appearance`, `InvisibleTitleBarHeight`, `WindowLevel`, `CollectionBehavior`, `TabbingMode`, `LiquidGlass`, `WindowClass`, `PanelPreferences` | 機能します。フレームのないウィンドウは、`CornerRadius` を設定しない限り角が直角になりますが、Web ウィンドウでは角が丸くなります |
| `Mac.WebviewPreferences`, `Mac.EnableFraudulentWebsiteWarnings` | Web のみ |
| `Windows.BackdropType`, `DisableIcon`, `Theme`, `CustomTheme`, `DisableFramelessWindowDecorations`, `WindowMask`, `HiddenOnTaskbar`, `Menu`, `DisableMenu`, `ExStyle`, `WindowDidMoveDebounceMS` | 機能します |
| `Windows.NonClientRegionSupport`, `WebView2CompositionHosting`, `EnableSwipeGestures`, `Permissions`, `GeneralAutofillEnabled`, `PasswordAutosaveEnabled` | Web のみ |
| `Linux.Menu`, `MenuStyle` | 機能します |
| `Linux.WebviewGpuPolicy` | Web のみ |
| `Linux.Icon`, `WindowIsTranslucent`, `WindowDidMoveDebounceMS` | 現時点では、どの Linux ウィンドウでも何も行いません。アプリケーションのアイコンと `BackgroundType` を使用してください |

## Web ウィンドウと FluidUI ウィンドウを併用する

これらと並べて Web ウィンドウを配置できます。`app.Window.NewWithOptions` は同じアプリケーション内に Web ウィンドウを開き、`app.Event.Emit` は両方のウィンドウに到達し、`app.Event.On` は両方からの通知を受け取ります。`ExecJS` や `SetURL` など、Web ページを必要とする呼び出しは FluidUI ウィンドウでは何も行わず、警告をログに記録します。

## ウィンドウの外側

ウィンドウの周囲にあるものはすべて Wails の機能なので、Wails のドキュメントが適用されます。次に示すのは、確認、ショートカット、メニュー、トレイアイコン、ファイル選択ダイアログを備えた完全なプログラムです。

<!-- compile: beyond -->
```go
package main

import (
	"log"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	chosen := fluidui.NewProperty("No file chosen")
	asking := fluidui.NewProperty(false)
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})

	// A file picker waits for an answer, so it runs in an action.
	choose := func() error {
		path, err := app.Dialog.OpenFile().SetTitle("Open a note").
			AttachToWindow(app.Window.Current()).PromptForSingleSelection()
		if err == nil && path != "" {
			chosen.Set(path)
		}
		return err
	}

	// CloseTarget and CancelID name these, so they have IDs.
	const (
		confirmDialog = "confirm"
		keepButton    = "keep"
	)

	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(chosen).Muted(),
			fluidui.Button("Open").Do(choose),
			fluidui.Button("Delete").Variant(fluidui.Outline).OnClick(func() { asking.Set(true) }),
			fluidui.AlertDialog(
				fluidui.FlexRow(
					fluidui.Button("Keep").ID(keepButton).Variant(fluidui.Outline).CloseTarget(confirmDialog),
					fluidui.Button("Delete").CloseTarget(confirmDialog).
						OnClick(func() { chosen.Set("No file chosen") }),
				),
			).ID(confirmDialog).Title("Forget this file?").Description("The file stays where it is.").
				CancelID(keepButton).BindOpen(asking),
		).Padding(24).Gap(12)
	}

	// CmdOrCtrl is Command on macOS and Control elsewhere.
	app.KeyBinding.Add("CmdOrCtrl+K", func(application.Window) { asking.Set(true) })

	menu := app.Menu.New()
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}
	menu.AddSubmenu("File").Add("Forget").SetAccelerator("CmdOrCtrl+D").
		OnClick(func(*application.Context) { asking.Set(true) })
	app.Menu.Set(menu)

	tray := app.SystemTray.New()
	tray.SetLabel("Notes")
	tray.SetMenu(menu)

	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", UseApplicationMenu: true,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/beyond-light.webp" dark="/assets/fluidui/beyond-dark.webp" alt="ウィンドウの上に表示された、「Forget this file?」という確認ダイアログと「Keep」「Delete」ボタン" expand}

### ダイアログ、メニュー、キー

`AlertDialog` に行が1つだけある場合、その行がフッターになります。`CancelID` はフォーカスを受け取るボタンなので、Enter キーを押しても確定されません。`Dialog` は子要素を縦に並べ、最後のボタン行をフッターとして扱います。`UseApplicationMenu` は、Web ウィンドウの場合と同様に、`app.Menu.Set` のメニューを Windows と Linux のウィンドウに配置します。macOS では、いずれの場合もメニューは画面上部に表示されます。`KeyBinding` はウィンドウ内のどこでも機能します。`UI.OnKey` が最初にキーを受け取り、フォーカスされたフィールドに入力された内容はそのフィールドに渡されます。応答を待つダイアログはアクション内に配置し、Linux では `AttachToWindow` によってウィンドウより前面に維持します。トレイアイコンからも、`tray.AttachWindow` を使って FluidUI ウィンドウを開けます。

### ダイアログのタイトルをバインドする

ユーザーの選択に応じて変わるタイトルは、`BindTitle` でプロパティに追従させます。その下の行には `BindDescription` を使うと同じことができます。これらは `Dialog`、`AlertDialog`、`Sheet`、`Popover`、ホバーカードで一方向に機能し、開いているものには変更がすぐに反映されます。

```go
name := fluidui.NewProperty("gaming-pc")
title := fluidui.Computed(name, func(n string) string { return "Remove " + n + "?" })

fluidui.AlertDialog(keep, remove).BindTitle(title).CancelID(keepButton).BindOpen(asking)
```

それ以外の種類の要素では使用できません。これは、テキストを持たないものを `BindText` が拒否するのと同じです。

### サービス

サービスは、ほかの Wails アプリケーションと同様に、`Services: []application.Service{application.NewService(&Store{})}` を使用して `application.Options` に追加すると、アプリケーションとともに起動および停止します。ウィンドウ内の Go から直接呼び出せるため、併設する Web ウィンドウで使用したり、ライフサイクルを共有したりできます。

### macOS での終了処理

macOS では、アプリケーションの終了時に `app.Run` が戻らないため、`main` で開いたものは `defer` ではなく `OnShutdown` で閉じてください。その時点までに、`fluidui.Keep` からの保存とキューに入っているアクションは完了しているか、少なくとも数秒間は処理を実行できています。

```go
app := application.New(application.Options{
	Name:       "Notes",
	Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	OnShutdown: func() { db.Close() },
})
```

次へ：[テーマとスキン](/experimental/fluidui/themes/)。
