---
title: "窗口"
description: "介绍第二个窗口、窗口外观、Web 窗口与 FluidUI 窗口的共存方式，以及窗口之外的菜单、托盘、对话框和通知。"
slug: "experimental/fluidui/windows"
sourcePath: "experimental/fluidui/windows.md"
---

## 第二个窗口

要创建第二个窗口，再调用一次即可。每个窗口都有自己的小部件和 ID，而两个窗口绑定的同一属性在两者中具有相同的值。将`main.go`替换为：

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

@image{light="/assets/fluidui/windows-light.webp" dark="/assets/fluidui/windows-dark.webp" alt="第一个窗口，其中包含 Press 和 One more window" expand}

### 打开和查找窗口

`NewFluidUIWindow`可在`app.Run`之前及之后的任意时刻使用，如**One more window**按钮所示。它返回的是 Wails 窗口，因此与任何 Wails 窗口一样，可以使用`SetTitle`、`Close`及其余 API，并可通过`app.Window.GetByName`和`GetAll`找到它。为它指定`Name`，即可据此查找。`FluidUIWindowOptions`包含`WebviewWindowOptions`中不需要网页的字段，并采用相同的名称和默认值，例如`MinWidth`、`X`、`Frameless`、`Mac`等。默认尺寸为 Wails 的800×600。在所有系统上，`Width`和`Height`都是 Constructor 绘制的内容尺寸：在 Windows 上，Web 视图窗口的尺寸包含窗口框架，而 FluidUI 窗口打开时会额外加上窗口框架和标题栏的尺寸。

### 根据内容调整尺寸

要让窗口尺寸适应其中的内容，请设置`SizeToContent: true`并省略尺寸。窗口会以该尺寸打开，不会显示其他尺寸下才可见的空白，标题栏围绕在内容之外。指定`Width`后，宽度保持固定并自动计算高度，因此来自`fluidui.Text`或`fluidui.NewTypography`的文本会在该宽度处换行，除非`.Truncate()`将其限制为单行。`MinWidth`等选项会限制计算结果，并使窗口适合屏幕。此计算只在窗口打开时执行一次，之后仍可照常调整窗口尺寸。列表会根据其行请求尺寸，最高为400像素；如果页面中只有`Grow`，便没有可请求的尺寸，因此会使用默认值。

## 添加背景

任何元素都可以用一行代码添加颜色、渐变或图像背景，主题颜色会随浅色和深色模式变化。[背景](/experimental/fluidui/backgrounds/)一节提供了完整程序及背景相关的其他全部内容。

## 窗口的外观

`FluidUIWindowOptions`的其余部分与 Web 窗口中的用法相同，但有几点需要注意。

### 移动窗口

对于没有可供拖动的标题栏或标题栏已隐藏的窗口，可标记用于拖动的区域：在元素上调用`.WindowDrag()`，就像`--wails-draggable`在网页上所做的那样。该区域内的控件仍可正常工作；双击该区域的效果与在当前平台上双击标题栏相同。在 macOS 上，隐藏式内嵌标题栏会像 Web 窗口一样，将红黄绿三个窗口按钮留在内容上方，因此要为它们留出空间：顶部约留28像素；如果有工具栏，则留出52。视图的`titlebar`作用相同。

### 透明窗口

在 Windows 和 Linux 上，透视窗口由`BackgroundType:
application.BackgroundTypeTranslucent`或`Transparent`实现；在 Windows 上，`Windows.BackdropType`用于选择 Mica 或 Acrylic。在 macOS 上，`BackgroundType`并不起决定作用：真正让窗口透视的是`Mac.Backdrop`，它可以是 Liquid Glass。页面将停止绘制，因而显露出背景，而你的微件和文本仍会照常绘制在背景之上。这就是主题的`Background`：除非主题本身为其设置了一定的透明度，否则它会被清除；如果设置了透明度，则会为背景着色。对于内容区域等应保持不透明的部分，请使用`fluidui.ColorCard`进行绘制。

### 侧边栏

`fluidui.NewSidebar`的处理方式相同，`fluid-sidebar`模板就是按此方式布局的窗口。每个系统的实现方式各不相同。图片使用了复杂背景，以便显示模糊效果：窗口周围清晰，侧边栏下方柔和。

@tabs{sync-key="platform"}
[macOS]
半透明窗口采用系统的磨砂玻璃效果，并清除侧边栏，使磨砂玻璃本身成为侧边栏，就像 Finder 中一样。

@image{src="/assets/fluidui/sidebar-macos.webp" alt="macOS 上的 fluid-sidebar 模板，叠加在明亮条纹、圆形和棋盘格带之上：窗口周围的图案清晰；在红黄绿三个窗口按钮下方的磨砂侧边栏中，它们变成柔和的彩色形状；旁边是纯色内容区域" expand}

[Windows]
半透明窗口采用系统的磨砂玻璃效果 Mica，并清除侧边栏，使 Mica 本身成为侧边栏。Mica 的颜色取自桌面图片，而非后方的窗口，效果与系统自带的“设置”应用相同。

@image{src="/assets/fluidui/sidebar-windows.webp" alt="Windows 11上的 fluid-sidebar 模板：侧边栏和标题栏采用 Mica，并被桌面图片略微着色；旁边是白色内容区域" expand}

[Linux]
半透明窗口会请求合成器模糊其后方的内容，侧边栏则是在该模糊效果上叠加自身颜色的色调。根据我们在 Plasma 6.8上的观察，KDE Plasma 配合 GTK 4.24或更高版本时会进行模糊。GNOME 和 X11 会话不会进行模糊，此时侧边栏会使用更浓的色调，让桌面隐约透出。以下是 KDE Plasma：

@image{src="/assets/fluidui/sidebar-kde.webp" alt="KDE Plasma 上的 fluid-sidebar 模板，叠加在明亮条纹、圆形和棋盘格带之上：窗口周围的图案清晰；在侧边栏下方，它们被模糊成柔和的色彩；旁边是纯色内容区域" expand}

@end

### 文件拖放

启用`EnableFileDrop: true`后，窗口可接收从系统文件管理器拖入的文件。元素上的`OnFileDrop`会监听落在该元素上的内容，窗口上的`WindowFilesDropped`则会监听每一次拖放，并在`DropTargetDetails`中提供对应元素的 ID。

### 不起作用的选项

在这里没有意义的选项不会悄无声息地不起作用，而是会在日志中说明；`ExecJS`等调用也是如此。

| 选项 | 在 FluidUI 窗口上 |
| --- | --- |
| `Mac.Backdrop`, `DisableShadow`, `CornerRadius`, `TitleBar`, `Appearance`, `InvisibleTitleBarHeight`, `WindowLevel`, `CollectionBehavior`, `TabbingMode`, `LiquidGlass`, `WindowClass`, `PanelPreferences` | 有效。无边框窗口默认使用直角，除非设置`CornerRadius`；Web 窗口则使用圆角 |
| `Mac.WebviewPreferences`, `Mac.EnableFraudulentWebsiteWarnings` | 仅限 Web |
| `Windows.BackdropType`, `DisableIcon`, `Theme`, `CustomTheme`, `DisableFramelessWindowDecorations`, `WindowMask`, `HiddenOnTaskbar`, `Menu`, `DisableMenu`, `ExStyle`, `WindowDidMoveDebounceMS` | 有效 |
| `Windows.NonClientRegionSupport`, `WebView2CompositionHosting`, `EnableSwipeGestures`, `Permissions`, `GeneralAutofillEnabled`, `PasswordAutosaveEnabled` | 仅限 Web |
| `Linux.Menu`, `MenuStyle` | 有效 |
| `Linux.WebviewGpuPolicy` | 仅限 Web |
| `Linux.Icon`, `WindowIsTranslucent`, `WindowDidMoveDebounceMS` | 目前在所有 Linux 窗口上均不起作用：请使用应用程序图标和`BackgroundType` |

## Web 窗口与 FluidUI 窗口共存

Web 窗口可以与这些窗口并存。`app.Window.NewWithOptions`会在同一应用程序中打开一个 Web 窗口，`app.Event.Emit`可以访问两类窗口，`app.Event.On`也会监听两类窗口。需要网页的调用（如`ExecJS`或`SetURL`）在 FluidUI 窗口上不起作用，并会记录警告。

## 窗口之外

窗口周边的一切都由 Wails 提供，因此适用 Wails 文档。以下是一个完整程序，其中包含确认对话框、快捷键、菜单、托盘图标和文件选择器：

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

@image{light="/assets/fluidui/beyond-light.webp" dark="/assets/fluidui/beyond-dark.webp" alt="窗口上方的确认对话框，标题为 Forget this file?，包含 Keep 和 Delete" expand}

### 对话框、菜单和按键

`AlertDialog`中单独的一行会作为其页脚，而`CancelID`是获得焦点的按钮，因此按 Enter 不会确认操作。`Dialog`会纵向排列其子元素，并将最后一行按钮作为页脚。与 Web 窗口一样，`UseApplicationMenu`会在 Windows 和 Linux 上把来自`app.Menu.Set`的菜单放到窗口中；在 macOS 上，菜单始终位于屏幕顶部。`KeyBinding`可在窗口中的任意位置使用：`UI.OnKey`会先监听按键，而焦点字段接收的输入会传给该字段。等待用户回答的对话框应放在操作中；在 Linux 上，`AttachToWindow`会使它保持在窗口上方。托盘图标也可以通过`tray.AttachWindow`打开 FluidUI 窗口。

### 绑定对话框标题

如果标题取决于用户的选择，可通过`BindTitle`让它跟随属性变化；`BindDescription`可对标题下方的文本行执行相同操作。它们可以单向用于`Dialog`、`AlertDialog`、`Sheet`、`Popover`和悬停卡片；如果相应界面已经打开，会立即显示更改：

```go
name := fluidui.NewProperty("gaming-pc")
title := fluidui.Computed(name, func(n string) string { return "Remove " + n + "?" })

fluidui.AlertDialog(keep, remove).BindTitle(title).CancelID(keepButton).BindOpen(asking)
```

任何其他类型的元素都会拒绝它们，就像`BindText`会拒绝没有文本的对象一样。

### 服务

服务与任何 Wails 应用一样放在`application.Options`中，并使用`Services: []application.Service{application.NewService(&Store{})}`；它会随应用一起启动和停止。窗口中的 Go 代码可以直接调用它，因此可将其提供给旁边的 Web 窗口，或用来共享生命周期。

### 在 macOS 上关闭应用

在 macOS 上，应用退出时`app.Run`不会返回，因此请用`OnShutdown`关闭`main`打开的内容，不要使用`defer`。此时，`fluidui.Keep`触发的保存和排队的操作都已完成，或者已有几秒钟的时间来完成：

```go
app := application.New(application.Options{
	Name:       "Notes",
	Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	OnShutdown: func() { db.Close() },
})
```

下一篇：[主题和皮肤](/experimental/fluidui/themes/)。
