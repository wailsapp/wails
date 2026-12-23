---
title: "視窗"
description: "第二個視窗、視窗的外觀、Web 與 FluidUI 視窗並用，以及視窗以外的功能：選單、系統匣、對話方塊和通知。"
slug: "experimental/fluidui/windows"
sourcePath: "experimental/fluidui/windows.md"
---

## 第二個視窗

第二個視窗就是第二次呼叫。每個視窗都有自己的小工具和 ID，而兩個視窗繫結的同一個屬性，在兩者中會有相同的值。請將`main.go`替換為以下內容：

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

@image{light="/assets/fluidui/windows-light.webp" dark="/assets/fluidui/windows-dark.webp" alt="第一個視窗，其中有 Press 和 One more window" expand}

### 開啟及尋找視窗

`NewFluidUIWindow`可在`app.Run`之前及之後的任何時間運作，如**One more window**按鈕所示。它傳回的是 Wails 視窗，因此和任何 Wails 視窗一樣，可以使用`SetTitle`、`Close`及其餘 API，而`app.Window.GetByName`和`GetAll`可以找到它。請為它指定`Name`，以便用來查找。`FluidUIWindowOptions`包含`WebviewWindowOptions`中不需要網頁的欄位，名稱和預設值也相同：`MinWidth`、`X`、`Frameless`、`Mac`等。預設大小是 Wails 的800乘以600。
`Width`和`Height`在每個系統上都是 Constructor 所繪製內容的大小：在 Windows 上，Web View 視窗的大小包含其外框，因此 FluidUI 視窗開啟時會比內容多出外框和標題列的大小。

### 依內容調整大小

若要讓視窗大小配合其內容，請設定`SizeToContent: true`並省略大小。視窗會以該大小開啟，其他大小下沒有任何可見內容，而標題列會環繞在外。`Width`會保持固定並計算高度，因此來自`fluidui.Text`或`fluidui.NewTypography`的文字會在該處換行，除非`.Truncate()`將其限制為單行。`MinWidth`等選項會限制結果，並使其符合螢幕大小。這只會在視窗開啟時執行一次，因此之後仍可照常調整視窗大小。清單會依其列數要求所需大小，高度上限為400像素；如果頁面只包含`Grow`，就沒有可要求的大小，因此會採用預設值。

## 為視窗加上背景

任何元素都能以一行設定，在其後方顯示色彩、漸層或圖片，而佈景主題色彩會隨淺色和深色模式變化。[背景](/experimental/fluidui/backgrounds/)提供一個完整程式，以及背景的所有其他相關資訊。

## 視窗的外觀

`FluidUIWindowOptions`的其餘部分和 Web 視窗中的運作方式相同，但有幾點需要注意。

### 移動視窗

如果視窗沒有可供拖曳的標題列，或標題列已隱藏，便可透過你標記的區域移動：在元素上呼叫`.WindowDrag()`，就像`--wails-draggable`在網頁上所做的一樣。其中的控制項仍可正常運作，而按兩下該區域的效果，與在該平台上按兩下標題列相同。在 macOS 上，隱藏的內嵌標題列仍會讓交通號誌按鈕覆蓋在內容上，就像 Web 視窗一樣，因此請為它們保留空間：頂端約28像素，若有工具列則為52。檢視的`titlebar`作用相同。

### 透明視窗

在 Windows 和 Linux 上，透視視窗使用`BackgroundType:
application.BackgroundTypeTranslucent`或`Transparent`；在 Windows 上，`Windows.BackdropType`可選擇 Mica 或 Acrylic。在 macOS 上，`BackgroundType`並非關鍵；讓視窗透視的是`Mac.Backdrop`，其可設為 Liquid Glass。頁面會停止繪製，因此背景可透顯出來，而小工具和文字仍會照常繪製於其上。這就是佈景主題的`Background`：除非佈景主題本身為其提供一定的透明度，否則會被清除；若有透明度，便會為背景染色。應保持不透明的部分（例如內容區域），請使用`fluidui.ColorCard`繪製。

### 側邊欄

`fluidui.NewSidebar`的處理方式相同，而`fluid-sidebar`範本就是依此方式配置的視窗。每個系統都有自己的呈現方式。圖片使用繁複的背景，以便看出模糊效果：視窗周圍清晰，側邊欄下方柔和。

@tabs{sync-key="platform"}
[macOS]
半透明視窗使用系統的毛玻璃效果，而側邊欄會被清除，讓毛玻璃本身成為側邊欄，就像 Finder 一樣。

@image{src="/assets/fluidui/sidebar-macos.webp" alt="macOS 上的 fluid-sidebar 範本覆蓋在鮮豔條紋、圓形和棋盤格帶上：視窗周圍的圖案清晰；在交通號誌按鈕下方、實色內容區域旁的毛玻璃側邊欄下，則呈現柔和的彩色形狀" expand}

[Windows]
半透明視窗使用系統的毛玻璃效果 Mica，而側邊欄會被清除，讓毛玻璃本身成為側邊欄。Mica 的色彩取自桌面圖片，而不是後方的視窗，就像系統本身的「設定」應用程式一樣。

@image{src="/assets/fluidui/sidebar-windows.webp" alt="Windows 11上的 fluid-sidebar 範本：側邊欄和標題列使用 Mica，略微染上桌面圖片的色彩，旁邊是白色內容區域" expand}

[Linux]
半透明視窗會要求合成器模糊其後方的內容，而側邊欄則是在該模糊效果上疊加自身色彩的色調。KDE Plasma 會進行模糊；搭配 GTK 4.24或更新版本時，我們已在 Plasma 6.8上看到此效果。GNOME 和 X11 工作階段不會進行模糊，此時側邊欄會使用較濃的色調，讓桌面隱約透出。以下是 KDE Plasma：

@image{src="/assets/fluidui/sidebar-kde.webp" alt="KDE Plasma 上的 fluid-sidebar 範本覆蓋在鮮豔條紋、圓形和棋盤格帶上：視窗周圍的圖案清晰，在實色內容區域旁的側邊欄下則模糊成柔和的色彩暈染" expand}

@end

### 檔案拖放

使用`EnableFileDrop: true`後，視窗可以接收從系統檔案管理員拖入的檔案。元素上的`OnFileDrop`會接收落在該元素上的內容，而視窗上的`WindowFilesDropped`會接收每一次拖放，元素 ID 位於`DropTargetDetails`中。

### 不起作用的選項

在此處沒有意義的選項不會默默地不起作用，而是會在記錄中說明；`ExecJS`之類的呼叫也是如此。

| 選項 | 在 FluidUI 視窗上 |
| --- | --- |
| `Mac.Backdrop`, `DisableShadow`, `CornerRadius`, `TitleBar`, `Appearance`, `InvisibleTitleBarHeight`, `WindowLevel`, `CollectionBehavior`, `TabbingMode`, `LiquidGlass`, `WindowClass`, `PanelPreferences` | 有效。無外框視窗的四角是直角；Web 視窗則是圓角，除非你設定`CornerRadius` |
| `Mac.WebviewPreferences`, `Mac.EnableFraudulentWebsiteWarnings` | 僅限 Web |
| `Windows.BackdropType`, `DisableIcon`, `Theme`, `CustomTheme`, `DisableFramelessWindowDecorations`, `WindowMask`, `HiddenOnTaskbar`, `Menu`, `DisableMenu`, `ExStyle`, `WindowDidMoveDebounceMS` | 有效 |
| `Windows.NonClientRegionSupport`, `WebView2CompositionHosting`, `EnableSwipeGestures`, `Permissions`, `GeneralAutofillEnabled`, `PasswordAutosaveEnabled` | 僅限 Web |
| `Linux.Menu`, `MenuStyle` | 有效 |
| `Linux.WebviewGpuPolicy` | 僅限 Web |
| `Linux.Icon`, `WindowIsTranslucent`, `WindowDidMoveDebounceMS` | 目前在任何 Linux 視窗上都不起作用：請使用應用程式的圖示和`BackgroundType` |

## 並用 Web 與 FluidUI 視窗

Web 視窗可以與這些視窗並存。`app.Window.NewWithOptions`會在同一個應用程式中開啟 Web 視窗，`app.Event.Emit`可以存取兩者，而`app.Event.On`可以接收兩者的事件。需要網頁的呼叫（例如`ExecJS`或`SetURL`）在 FluidUI 視窗上不會執行任何動作，並會記錄警告。

## 視窗以外

視窗周邊的一切都由 Wails 提供，因此適用 Wails 文件。以下是一個完整程式，其中包含確認對話方塊、快捷鍵、選單、系統匣圖示和檔案選擇器：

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

@image{light="/assets/fluidui/beyond-light.webp" dark="/assets/fluidui/beyond-dark.webp" alt="視窗上方顯示確認對話方塊「Forget this file?」，其中有 Keep 和 Delete 按鈕" expand}

### 對話方塊、選單和按鍵

`AlertDialog`中的單獨一列就是其頁尾，而`CancelID`是取得焦點的按鈕，因此按 Enter 不會確認。`Dialog`會垂直排列其子項，並將最後一列按鈕作為頁尾。`UseApplicationMenu`會在 Windows 和 Linux 上將來自`app.Menu.Set`的選單放入視窗中，和 Web 視窗的行為相同；在 macOS 上，選單原本就位於螢幕頂端。`KeyBinding`可在視窗中的任何位置運作：`UI.OnKey`會先接收按鍵，而焦點欄位所輸入的內容則會送往該欄位。等待回答的對話方塊應放在動作中，而`AttachToWindow`會讓它在 Linux 上保持位於視窗上方。系統匣圖示也可以使用`tray.AttachWindow`開啟 FluidUI 視窗。

### 繫結對話方塊標題

取決於使用者選擇的標題會透過`BindTitle`跟隨屬性變化，而`BindDescription`會對其下方的文字行執行相同操作。它們能以單向方式用於`Dialog`、`AlertDialog`、`Sheet`、`Popover`和懸停卡片，而已開啟的項目會立即顯示變更：

```go
name := fluidui.NewProperty("gaming-pc")
title := fluidui.Computed(name, func(n string) string { return "Remove " + n + "?" })

fluidui.AlertDialog(keep, remove).BindTitle(title).CancelID(keepButton).BindOpen(asking)
```

任何其他種類的元素都會拒絕它們，就像`BindText`會拒絕沒有文字的項目一樣。

### 服務

服務和任何 Wails 應用程式一樣，透過`Services: []application.Service{application.NewService(&Store{})}`加入`application.Options`，並隨應用程式啟動及停止。視窗中的 Go 程式碼可以直接呼叫它，因此它可供旁邊的網頁視窗使用，或用來共用生命週期。

### 在 macOS 上關閉

在 macOS 上，應用程式結束時`app.Run`不會返回，因此請在`OnShutdown`中關閉`main`所開啟的項目，而不是在`defer`中關閉。屆時，來自`fluidui.Keep`的儲存作業和排入佇列的動作都已完成，或已有數秒可供完成：

```go
app := application.New(application.Options{
	Name:       "Notes",
	Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	OnShutdown: func() { db.Close() },
})
```

下一篇：[主題與外觀](/experimental/fluidui/themes/)。
