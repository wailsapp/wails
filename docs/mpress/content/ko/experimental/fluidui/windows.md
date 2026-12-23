---
title: "창"
description: "두 번째 창, 창의 모양, 웹 창과 FluidUI 창을 함께 사용하는 방법, 그리고 창 밖의 요소인 메뉴, 트레이, 대화 상자 및 알림을 설명합니다."
slug: "experimental/fluidui/windows"
sourcePath: "experimental/fluidui/windows.md"
---

## 두 번째 창

두 번째 창은 두 번째 호출로 만듭니다. 각 창에는 자체 위젯과 ID가 있으며, 두 창이 같은 속성에 바인딩되면 두 창에서 같은 값을 사용합니다. `main.go`을 다음으로 바꾸세요:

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

@image{light="/assets/fluidui/windows-light.webp" dark="/assets/fluidui/windows-dark.webp" alt="Press와 One more window가 있는 첫 번째 창" expand}

### 창 열기 및 찾기

**One more window** 버튼에서 볼 수 있듯이 `NewFluidUIWindow`은 `app.Run` 전에도, 그 후 언제든지 사용할 수 있습니다. 반환값은 Wails 창이므로 다른 모든 Wails 창과 마찬가지로 `SetTitle`, `Close` 및 나머지 API를 사용할 수 있으며, `app.Window.GetByName`과 `GetAll`으로 이 창을 찾을 수 있습니다. 조회에 사용할 `Name`을 지정하세요. `FluidUIWindowOptions`에는 웹 페이지가 필요하지 않은 `WebviewWindowOptions`의 필드가 같은 이름과 기본값으로 포함되어 있습니다. 여기에는 `MinWidth`, `X`, `Frameless`, `Mac` 등이 있습니다. 기본 크기는 Wails의 800 × 600입니다. `Width`과 `Height`은 모든 시스템에서 Constructor가 그리는 콘텐츠의 크기입니다. 웹 뷰 창의 크기에 프레임이 포함되는 Windows에서는 FluidUI 창이 프레임과 제목 표시줄만큼 더 크게 열립니다.

### 콘텐츠에 맞게 크기 조정

창 크기를 콘텐츠에 맞추려면 `SizeToContent: true`을 설정하고 크기는 생략하세요. 창은 해당 크기로 열리며 다른 크기에서 표시할 내용은 없고, 제목 표시줄이 그 둘레를 감쌉니다. `Width`은 고정된 상태로 높이가 계산되므로, `.Truncate()`이 한 줄로 유지하지 않는 한 `fluidui.Text` 또는 `fluidui.NewTypography`의 텍스트는 그 너비에서 줄바꿈됩니다. `MinWidth` 등은 결과 크기를 제한하며, 결과는 화면에 맞춰집니다. 이 작업은 창이 열릴 때 한 번만 수행되므로 이후에는 평소처럼 창 크기를 조절할 수 있습니다. 목록은 최대 400픽셀 높이까지 행에 필요한 크기를 요청합니다. `Grow`만 있는 페이지는 요청할 크기가 없으므로 기본 크기를 사용합니다.

## 배경 지정

어떤 요소든 한 줄로 색상, 그라데이션 또는 이미지를 배경에 적용할 수 있으며, 테마 색상은 라이트 모드와 다크 모드를 따릅니다. [배경](/experimental/fluidui/backgrounds/)에서는 전체 프로그램과 배경에 관한 나머지 모든 내용을 확인할 수 있습니다.

## 창의 모양

`FluidUIWindowOptions`의 나머지 부분은 웹 창에서와 동일하게 작동하지만, 몇 가지 알아둘 사항이 있습니다.

### 창 이동

잡을 수 있는 제목 표시줄이 없거나 제목 표시줄이 숨겨진 창은 지정한 요소로 이동할 수 있습니다. 웹 페이지에서 `--wails-draggable`이 하는 것처럼 요소에서 `.WindowDrag()`을 호출하세요. 그 안의 컨트롤은 계속 작동하며, 해당 요소를 두 번 클릭하면 플랫폼에서 제목 표시줄을 두 번 클릭할 때와 같은 동작을 합니다. macOS에서 숨겨진 인셋 제목 표시줄은 웹에서와 마찬가지로 콘텐츠 위에 신호등 버튼을 남기므로, 상단에 약 28픽셀의 공간을 두세요. 도구 모음이 있다면 52만큼 두세요. 뷰의 `titlebar`도 같은 기능입니다.

### 투명 창

Windows와 Linux에서는 창을 투명하게 만들려면 `BackgroundType:
application.BackgroundTypeTranslucent` 또는 `Transparent`을 사용하며, Windows에서는
`Windows.BackdropType`로 Mica 또는 Acrylic을 선택합니다. macOS에서는 `BackgroundType`이 중요한 것이 아니라,
Liquid Glass로 설정할 수도 있는 `Mac.Backdrop`가 창을 투명하게 만듭니다. 페이지 배경은 더 이상 그려지지 않아 뒤쪽 배경이 드러나며,
위젯과 텍스트는 평소처럼 그 위에 렌더링됩니다. 이것이 테마의 `Background`입니다. 테마 자체에서 투명도를 지정하지 않으면
이 값은 지워지고, 투명도를 지정하면 뒤쪽 배경에 해당 색조가 입혀집니다. 콘텐츠 영역처럼 불투명하게 유지해야 하는 부분은
`fluidui.ColorCard`으로 칠하세요.

### 사이드바

`fluidui.NewSidebar`도 같은 방식으로 만들며, `fluid-sidebar` 템플릿은 이와 같이 배치된 창입니다. 각 시스템은 고유한 방식으로 처리합니다. 흐림 효과를 보여 주기 위해 복잡한 배경 위에서 캡처한 이미지입니다. 창 주변은 선명하고 사이드바 아래는 부드럽게 보입니다.

@tabs{sync-key="platform"}
[macOS]
반투명 창은 시스템의 불투명 유리 효과를 사용하며, 사이드바를 투명하게 처리하여 Finder처럼 유리 효과 자체가 사이드바가 되도록 합니다.

@image{src="/assets/fluidui/sidebar-macos.webp" alt="밝은 줄무늬, 원, 체크무늬 띠 위에 표시된 macOS의 fluid-sidebar 템플릿. 창 주변에서는 이 무늬들이 선명하고, 신호등 버튼 아래의 불투명 유리 사이드바 밑에서는 부드러운 색상의 도형으로 보이며, 그 옆에는 불투명한 콘텐츠 영역이 있음" expand}

[Windows]
반투명 창은 시스템의 불투명 유리 효과인 Mica를 사용하며, 사이드바를 투명하게 처리하여 유리 효과 자체가 사이드바가 되도록 합니다. 시스템의 설정 앱처럼 Mica는 뒤에 있는 창이 아니라 바탕 화면 이미지에서 색상을 가져옵니다.

@image{src="/assets/fluidui/sidebar-windows.webp" alt="Windows 11의 fluid-sidebar 템플릿. 사이드바와 제목 표시줄은 바탕 화면 이미지의 색조가 은은하게 입혀진 Mica이며, 그 옆에는 흰색 콘텐츠 영역이 있음" expand}

[Linux]
반투명 창은 컴포지터에 뒤쪽을 흐리게 처리하도록 요청하며, 사이드바에는 흐려진 배경 위로 자체 색상의 색조가 입혀집니다. 확인된 바로는 KDE Plasma가 GTK 4.24 이상에서 흐림 효과를 적용하며, Plasma 6.8에서 이를 확인했습니다. GNOME과 X11 세션은 흐림 효과를 적용하지 않습니다. 이 환경에서는 사이드바에 더 강한 색조를 입혀 바탕 화면이 희미하게 비치도록 합니다. 다음은 KDE Plasma입니다:

@image{src="/assets/fluidui/sidebar-kde.webp" alt="밝은 줄무늬, 원, 체크무늬 띠 위에 표시된 KDE Plasma의 fluid-sidebar 템플릿. 창 주변에서는 이 무늬들이 선명하고 사이드바 밑에서는 흐려져 부드럽게 섞여 보이며, 그 옆에는 불투명한 콘텐츠 영역이 있음" expand}

@end

### 파일 놓기

`EnableFileDrop: true`을 사용하면 시스템의 파일 관리자에서 끌어 온 파일을 창이 받을 수 있습니다. 요소의 `OnFileDrop`은 그 요소에 놓인 파일을 감지하고, 창의 `WindowFilesDropped`은 모든 놓기 동작을 감지하며 `DropTargetDetails`에 요소 ID가 포함됩니다.

### 효과가 없는 옵션

여기서 의미가 없는 옵션은 아무 동작 없이 조용히 넘어가지 않고 로그에 이를 알립니다. `ExecJS` 같은 호출도 마찬가지입니다.

| 옵션 | FluidUI 창에서 |
| --- | --- |
| `Mac.Backdrop`, `DisableShadow`, `CornerRadius`, `TitleBar`, `Appearance`, `InvisibleTitleBarHeight`, `WindowLevel`, `CollectionBehavior`, `TabbingMode`, `LiquidGlass`, `WindowClass`, `PanelPreferences` | 작동함. 프레임 없는 창은 `CornerRadius`을 설정하지 않으면 모서리가 직각이지만, 웹 창은 둥글게 표시됨 |
| `Mac.WebviewPreferences`, `Mac.EnableFraudulentWebsiteWarnings` | 웹 전용 |
| `Windows.BackdropType`, `DisableIcon`, `Theme`, `CustomTheme`, `DisableFramelessWindowDecorations`, `WindowMask`, `HiddenOnTaskbar`, `Menu`, `DisableMenu`, `ExStyle`, `WindowDidMoveDebounceMS` | 작동함 |
| `Windows.NonClientRegionSupport`, `WebView2CompositionHosting`, `EnableSwipeGestures`, `Permissions`, `GeneralAutofillEnabled`, `PasswordAutosaveEnabled` | 웹 전용 |
| `Linux.Menu`, `MenuStyle` | 작동함 |
| `Linux.WebviewGpuPolicy` | 웹 전용 |
| `Linux.Icon`, `WindowIsTranslucent`, `WindowDidMoveDebounceMS` | 현재는 모든 Linux 창에서 아무 동작도 하지 않음. 애플리케이션 아이콘과 `BackgroundType`을 사용하세요 |

## 웹 창과 FluidUI 창 함께 사용하기

이 창들과 웹 창을 나란히 둘 수 있습니다. `app.Window.NewWithOptions`은 같은 애플리케이션에서 웹 창을 열고, `app.Event.Emit`은 두 종류의 창 모두에 접근하며, `app.Event.On`은 두 종류의 창 모두를 감지합니다. `ExecJS`이나 `SetURL`처럼 웹 페이지가 필요한 호출은 FluidUI 창에서 아무 동작도 하지 않고 경고를 기록합니다.

## 창 밖의 요소

창 주변의 모든 요소는 Wails에서 제공하므로 Wails 문서의 내용이 적용됩니다. 다음은 확인 대화 상자, 바로 가기 키, 메뉴, 트레이 아이콘 및 파일 선택기가 있는 전체 프로그램입니다:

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

@image{light="/assets/fluidui/beyond-light.webp" dark="/assets/fluidui/beyond-dark.webp" alt="창 위에 표시된 Forget this file? 확인 대화 상자와 Keep 및 Delete 버튼" expand}

### 대화 상자, 메뉴 및 키

`AlertDialog`에 행이 하나만 있으면 그 행이 바닥글이 되며, `CancelID`은 포커스를 받는 버튼이므로 Enter를 눌러도 확인되지 않습니다. `Dialog`은 자식 요소를 세로로 쌓고 마지막 버튼 행을 바닥글로 사용합니다. `UseApplicationMenu`은 웹 창에서와 마찬가지로 Windows와 Linux의 창에 `app.Menu.Set`의 메뉴를 배치합니다. macOS에서는 원래 메뉴가 화면 상단에 표시됩니다. `KeyBinding`은 창 안 어디서나 작동합니다. `UI.OnKey`이 키 입력을 먼저 감지하고, 포커스된 필드에 입력한 내용은 해당 필드로 전달됩니다. 응답을 기다리는 대화 상자는 액션 안에 있어야 하며, Linux에서는 `AttachToWindow`이 대화 상자를 창 위에 유지합니다. 트레이 아이콘에서도 `tray.AttachWindow`을 사용해 FluidUI 창을 열 수 있습니다.

### 대화 상자 제목 바인딩

사용자의 선택에 따라 달라지는 제목은 `BindTitle`을 사용해 속성을 따르며, `BindDescription`은 그 아래 줄에 같은 작업을 수행합니다. 이들은 `Dialog`, `AlertDialog`, `Sheet`, `Popover` 및 호버 카드에서 단방향으로 작동하며, 열려 있는 항목에는 변경 사항이 즉시 표시됩니다:

```go
name := fluidui.NewProperty("gaming-pc")
title := fluidui.Computed(name, func(n string) string { return "Remove " + n + "?" })

fluidui.AlertDialog(keep, remove).BindTitle(title).CancelID(keepButton).BindOpen(asking)
```

`BindText`이 텍스트가 없는 항목을 거부하듯이, 다른 종류의 요소에서는 이들을 사용할 수 없습니다.

### 서비스

서비스는 다른 Wails 애플리케이션과 마찬가지로 `Services: []application.Service{application.NewService(&Store{})}`을 사용해 `application.Options`에 추가하며, 애플리케이션과 함께 시작되고 중지됩니다. 창의 Go 코드는 서비스를 직접 호출할 수 있으므로, 서비스는 함께 있는 웹 창에서 사용하거나 수명 주기를 공유하는 데 이용할 수 있습니다.

### macOS에서 종료하기

macOS에서는 애플리케이션이 종료될 때 `app.Run`이 반환되지 않으므로, `main`이 연 항목은 `defer`이 아니라 `OnShutdown`로 닫으세요. 그때까지 `fluidui.Keep`에서 수행한 저장 작업과 대기열에 추가된 작업은 완료되었거나, 완료할 시간을 몇 초간 확보한 상태입니다:

```go
app := application.New(application.Options{
	Name:       "Notes",
	Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	OnShutdown: func() { db.Close() },
})
```

다음: [테마와 스킨](/experimental/fluidui/themes/).
