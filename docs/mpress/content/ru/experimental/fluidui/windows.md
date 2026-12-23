---
title: "Окна"
description: "Второе окно, внешний вид окна, совместное использование веб-окон и окон FluidUI, а также возможности за пределами окна: меню, системный лоток, диалоговые окна и уведомления."
slug: "experimental/fluidui/windows"
sourcePath: "experimental/fluidui/windows.md"
---

## Второе окно

Чтобы создать второе окно, выполните второй вызов. У каждого окна свои виджеты и идентификаторы, а значение свойства, к которому привязаны два окна, одинаково в обоих. Замените `main.go` следующим кодом:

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

@image{light="/assets/fluidui/windows-light.webp" dark="/assets/fluidui/windows-dark.webp" alt="Первое окно с кнопками «Нажать» и «Ещё одно окно»" expand}

### Открытие и поиск окон

`NewFluidUIWindow` работает до `app.Run` и в любое время после него, как показывает кнопка **Ещё одно окно**. Этот вызов возвращает окно Wails, поэтому для него, как и для любого окна Wails, доступны `SetTitle`, `Close` и остальная часть API, а `app.Window.GetByName` и `GetAll` позволяют его найти. Задайте ему `Name`, чтобы находить его по этому значению. В `FluidUIWindowOptions` доступны поля `WebviewWindowOptions`, которым не нужна веб-страница, с теми же именами и значениями по умолчанию: `MinWidth`, `X`, `Frameless`, `Mac` и так далее. Размер по умолчанию в Wails — 800 на 600. На всех системах `Width` и `Height` задают размер содержимого, как его отрисовывает Constructor. В Windows размер окна веб-представления включает рамку, поэтому окно FluidUI открывается больше на величину рамки и строки заголовка.

### Подгонка размера под содержимое

Чтобы подогнать размер окна под его содержимое, задайте `SizeToContent: true` и не указывайте размер. Окно откроется точно такого размера, без пустого пространства, а строка заголовка расположится вокруг него. Значение `Width` остаётся фиксированным, а высота вычисляется, поэтому текст из `fluidui.Text` или `fluidui.NewTypography` переносится с учётом этой ширины, если только `.Truncate()` не удерживает его в одной строке. `MinWidth` и аналогичные параметры ограничивают результат, который также подгоняется под экран. Расчёт выполняется один раз при открытии окна, после чего размер окна можно изменять как обычно. Список запрашивает место для своих строк в пределах 400 пикселей по высоте, а у страницы, содержащей только `Grow`, нет размера, который можно было бы запросить, поэтому она получает размер по умолчанию.

## Добавление фона

Любому элементу можно одной строкой задать цвет, градиент или фоновое изображение, причём цвета темы переключаются вместе со светлой и тёмной темами. В разделе [Фоны](/experimental/fluidui/backgrounds/) приведены полноценная программа и все остальные сведения о них.

## Внешний вид окна

Остальная часть `FluidUIWindowOptions` работает так же, как для веб-окна, но следует учитывать несколько особенностей.

### Перемещение окна

Окно без строки заголовка, за которую можно взяться, или со скрытой строкой заголовка перемещается за отмеченную вами область: вызовите `.WindowDrag()` для элемента, как `--wails-draggable` делает на веб-странице. Элементы управления внутри него продолжают работать, а двойной щелчок выполняет действие, назначенное платформой двойному щелчку по строке заголовка. В macOS скрытая встроенная строка заголовка оставляет кнопки управления окном поверх содержимого, как в веб-окне, поэтому оставьте для них место: около 28 пикселей сверху или 52 при наличии панели инструментов. `titlebar` представления означает то же самое.

### Прозрачные окна

В Windows и Linux прозрачность окна задаётся с помощью `BackgroundType:
application.BackgroundTypeTranslucent` или `Transparent`, а в Windows
`Windows.BackdropType` выбирает эффект Mica или Acrylic. В macOS значение имеет не `BackgroundType`, а
`Mac.Backdrop`, который может использовать Liquid Glass и делает окно прозрачным. Страница перестаёт отрисовывать фон, поэтому
становится видна подложка, а виджеты и текст отображаются поверх неё как обычно. Это `Background` темы: он
становится прозрачным, если только тема не задаёт ему собственную частичную прозрачность, которая в таком случае тонирует
подложку. Области, которые должны оставаться непрозрачными, например область содержимого, закрасьте с помощью `fluidui.ColorCard`.

### Боковые панели

`fluidui.NewSidebar` используется таким же образом, а шаблон `fluid-sidebar` представляет собой окно с такой компоновкой. Каждая система реализует её по-своему. Изображения показаны на пёстром фоне, чтобы было видно размытие: вокруг окна фон резкий, а под боковой панелью — размытый.

@tabs{sync-key="platform"}
[macOS]
Полупрозрачное окно использует системное матовое стекло, а фон боковой панели очищается, чтобы сама панель выглядела как стекло, как в Finder.

@image{src="/assets/fluidui/sidebar-macos.webp" alt="Шаблон fluid-sidebar в macOS поверх ярких полос, кругов и клетчатой области: вокруг окна они резкие, а под матовой боковой панелью, ниже кнопок управления окном и рядом с непрозрачной областью содержимого, превращаются в мягкие цветные фигуры" expand}

[Windows]
Полупрозрачное окно использует системное матовое стекло Mica, а фон боковой панели очищается, чтобы сама панель выглядела как стекло. Mica получает цвет из изображения рабочего стола, а не из расположенных позади окон, как в системном приложении «Параметры».

@image{src="/assets/fluidui/sidebar-windows.webp" alt="Шаблон fluid-sidebar в Windows 11: боковая панель и строка заголовка используют Mica и слегка тонируются изображением рабочего стола, а рядом находится белая область содержимого" expand}

[Linux]
Полупрозрачное окно запрашивает у композитора размытие расположенного позади содержимого, а боковая панель накладывает на это размытие оттенок своего цвета. KDE Plasma выполняет размытие при использовании GTK 4.24 или новее; мы наблюдали это в Plasma 6.8. GNOME и сеанс X11 размытие не выполняют, поэтому там боковая панель получает более насыщенный оттенок, через который слабо просвечивает рабочий стол. Вот как это выглядит в KDE Plasma:

@image{src="/assets/fluidui/sidebar-kde.webp" alt="Шаблон fluid-sidebar в KDE Plasma поверх ярких полос, кругов и клетчатой области: вокруг окна они резкие, а под боковой панелью размываются в мягкую цветную заливку рядом с непрозрачной областью содержимого" expand}

@end

### Перетаскивание файлов

С `EnableFileDrop: true` окно принимает файлы, перетаскиваемые из системного файлового менеджера. `OnFileDrop` элемента получает уведомления о том, что было перетащено на него, а `WindowFilesDropped` окна — обо всех перетаскиваниях; идентификатор элемента передаётся в `DropTargetDetails`.

### Параметры, которые ничего не делают

Если параметр здесь не имеет смысла, об этом сообщается в журнале, а не просто ничего не происходит. То же относится к вызовам наподобие `ExecJS`.

| Параметры | В окне FluidUI |
| --- | --- |
| `Mac.Backdrop`, `DisableShadow`, `CornerRadius`, `TitleBar`, `Appearance`, `InvisibleTitleBarHeight`, `WindowLevel`, `CollectionBehavior`, `TabbingMode`, `LiquidGlass`, `WindowClass`, `PanelPreferences` | Работают. У окна без рамки углы квадратные, если не задано `CornerRadius`, тогда как у веб-окна они скруглены |
| `Mac.WebviewPreferences`, `Mac.EnableFraudulentWebsiteWarnings` | Только для веб-окон |
| `Windows.BackdropType`, `DisableIcon`, `Theme`, `CustomTheme`, `DisableFramelessWindowDecorations`, `WindowMask`, `HiddenOnTaskbar`, `Menu`, `DisableMenu`, `ExStyle`, `WindowDidMoveDebounceMS` | Работают |
| `Windows.NonClientRegionSupport`, `WebView2CompositionHosting`, `EnableSwipeGestures`, `Permissions`, `GeneralAutofillEnabled`, `PasswordAutosaveEnabled` | Только для веб-окон |
| `Linux.Menu`, `MenuStyle` | Работают |
| `Linux.WebviewGpuPolicy` | Только для веб-окон |
| `Linux.Icon`, `WindowIsTranslucent`, `WindowDidMoveDebounceMS` | В настоящее время ничего не делают ни в одном окне Linux: используйте значок приложения и `BackgroundType` |

## Совместное использование веб-окон и окон FluidUI

Веб-окно может находиться рядом с такими окнами. `app.Window.NewWithOptions` открывает его в том же приложении, `app.Event.Emit` обращается к обоим типам окон, а `app.Event.On` получает события от обоих. Вызовы, которым нужна веб-страница, например `ExecJS` или `SetURL`, ничего не делают в окне FluidUI и записывают предупреждение в журнал.

## За пределами окна

Всё вокруг окна предоставляет Wails, поэтому здесь применима документация Wails. Ниже приведена полноценная программа с подтверждением, сочетанием клавиш, меню, значком в системном лотке и средством выбора файла:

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

@image{light="/assets/fluidui/beyond-light.webp" dark="/assets/fluidui/beyond-dark.webp" alt="Поверх окна показан диалог подтверждения «Забыть этот файл?» с кнопками «Сохранить» и «Удалить»" expand}

### Диалоговые окна, меню и клавиши

Единственная строка в `AlertDialog` служит его нижней панелью, а `CancelID` — кнопкой, которая получает фокус, поэтому нажатие Enter не подтверждает действие. `Dialog` располагает дочерние элементы вертикально, а последнюю строку кнопок использует как нижнюю панель. `UseApplicationMenu` помещает меню из `app.Menu.Set` в окно в Windows и Linux, как и для веб-окна; в macOS меню в любом случае находится в верхней части экрана. `KeyBinding` работает в любой области окна: `UI.OnKey` первым получает нажатие клавиши, а ввод в поле с фокусом передаётся этому полю. Диалоговое окно, ожидающее ответа, должно находиться внутри действия, а `AttachToWindow` удерживает его поверх окна в Linux. Значок в системном лотке также может открыть окно FluidUI с помощью `tray.AttachWindow`.

### Привязка заголовков диалоговых окон

Заголовок, зависящий от выбора пользователя, отслеживает свойство с помощью `BindTitle`, а `BindDescription` делает то же самое для расположенной под ним строки. Эти средства работают в одном направлении для `Dialog`, `AlertDialog`, `Sheet`, `Popover` и всплывающей карточки; уже открытый элемент сразу отображает изменение:

```go
name := fluidui.NewProperty("gaming-pc")
title := fluidui.Computed(name, func(n string) string { return "Remove " + n + "?" })

fluidui.AlertDialog(keep, remove).BindTitle(title).CancelID(keepButton).BindOpen(asking)
```

Любой элемент другого типа отклоняет их, подобно тому как `BindText` отклоняет элемент без текста.

### Сервисы

Сервис добавляется в `application.Options` так же, как и в любом приложении Wails, с помощью
`Services: []application.Service{application.NewService(&Store{})}`, и запускается и
останавливается вместе с приложением. Код Go в окне может вызывать его напрямую, поэтому сервис нужен для расположенного рядом веб-окна
или для совместного управления жизненным циклом.

### Завершение работы в macOS

В macOS `app.Run` не возвращает управление при завершении приложения, поэтому закрывайте то, что открыл `main`,
с помощью `OnShutdown`, а не `defer`. К этому моменту сохранения из `fluidui.Keep` и действия в очереди уже завершены
либо получили несколько секунд на завершение:

```go
app := application.New(application.Options{
	Name:       "Notes",
	Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	OnShutdown: func() { db.Close() },
})
```

Далее: [Темы и стили оформления](/experimental/fluidui/themes/).
