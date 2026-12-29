---
title: "Fenster"
description: "Ein zweites Fenster, das Erscheinungsbild eines Fensters, Web- und FluidUI-Fenster gemeinsam sowie alles außerhalb des Fensters: Menüs, Taskleistensymbol, Dialoge und Benachrichtigungen."
slug: "experimental/fluidui/windows"
sourcePath: "experimental/fluidui/windows.md"
---

## Ein zweites Fenster

Ein zweites Fenster entsteht durch einen zweiten Aufruf. Jedes Fenster hat eigene Widgets und eigene IDs. Eine Eigenschaft, an die zwei Fenster gebunden sind, hat jedoch in beiden denselben Wert. Ersetzen Sie `main.go` durch Folgendes:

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

@image{light="/assets/fluidui/windows-light.webp" dark="/assets/fluidui/windows-dark.webp" alt="Das erste Fenster mit „Drücken“ und „Noch ein Fenster“" expand}

### Fenster öffnen und finden

`NewFluidUIWindow` funktioniert vor `app.Run` und jederzeit danach, wie die Schaltfläche **Noch ein Fenster** zeigt. Der Rückgabewert ist ein Wails-Fenster. Daher stehen `SetTitle`, `Close` und die übrige API wie bei jedem Wails-Fenster zur Verfügung; `app.Window.GetByName` und `GetAll` finden es. Weisen Sie ihm einen `Name` zu, um es darüber zu finden. `FluidUIWindowOptions` enthält die Felder von `WebviewWindowOptions`, die keine Webseite benötigen, mit denselben Namen und Standardwerten: `MinWidth`, `X`, `Frameless`, `Mac` und so weiter. Die Standardgröße von Wails beträgt 800 mal 600. `Width` und `Height` geben auf jedem System die Größe des Inhalts so an, wie Constructor ihn zeichnet: Unter Windows, wo die Größe eines Webview-Fensters dessen Rahmen einschließt, öffnet sich ein FluidUI-Fenster um seinen Rahmen und seine Titelleiste größer.

### Größe an den Inhalt anpassen

Um die Größe eines Fensters an seinen Inhalt anzupassen, setzen Sie `SizeToContent: true` und geben keine Größe an. Es wird in dieser Größe geöffnet, ohne sichtbaren Bereich außerhalb davon; die Titelleiste umschließt es. Ein `Width` bleibt fest, während die Höhe berechnet wird. Text aus `fluidui.Text` oder `fluidui.NewTypography` wird daher dort umgebrochen, sofern `.Truncate()` ihn nicht auf eine Zeile beschränkt. `MinWidth` und ähnliche Optionen begrenzen das Ergebnis, das außerdem an den Bildschirm angepasst wird. Dies geschieht einmalig beim Öffnen des Fensters; anschließend lässt sich das Fenster wie gewohnt skalieren. Eine Liste fordert Platz für ihre Zeilen bis zu einer Höhe von 400 Pixeln an. Eine Seite, die ausschließlich `Grow` enthält, kann keine Größe anfordern und erhält daher die Standardgröße.

## Einen Hintergrund hinzufügen

Jedes Element kann mit einer einzigen Zeile eine Farbe, einen Farbverlauf oder ein Bild als Hintergrund erhalten; Designfarben folgen dem hellen und dunklen Modus. [Hintergründe](/experimental/fluidui/backgrounds/) enthält ein vollständiges Programm und alle weiteren Informationen dazu.

## Das Erscheinungsbild eines Fensters

Der übrige Teil von `FluidUIWindowOptions` funktioniert wie bei einem Webfenster, wobei einige Besonderheiten zu beachten sind.

### Ein Fenster verschieben

Ein Fenster ohne greifbare oder mit ausgeblendeter Titelleiste lässt sich über den markierten Bereich verschieben: Rufen Sie `.WindowDrag()` für ein Element auf, wie es `--wails-draggable` auf einer Webseite tut. Darin enthaltene Steuerelemente funktionieren weiterhin. Ein Doppelklick darauf bewirkt dasselbe wie ein Doppelklick auf die Titelleiste der jeweiligen Plattform. Unter macOS lässt eine ausgeblendete, eingerückte Titelleiste die Ampelschaltflächen wie im Web über dem Inhalt stehen. Lassen Sie deshalb Platz für sie: oben etwa 28 Pixel oder mit einer Symbolleiste 52. Das `titlebar` einer Ansicht erfüllt denselben Zweck.

### Transparente Fenster

Unter Windows und Linux wird ein Fenster mit `BackgroundType:
application.BackgroundTypeTranslucent` oder `Transparent` transparent; unter Windows wählt `Windows.BackdropType` Mica oder Acrylic aus. Unter macOS ist nicht `BackgroundType` entscheidend: `Mac.Backdrop`, das Liquid Glass sein kann, macht das Fenster transparent. Die Seite wird nicht mehr gezeichnet, sodass der Hintergrund durchscheint; Ihre Widgets und Texte werden wie gewohnt darauf gezeichnet. Dabei handelt es sich um `Background` des Themes: Diese Fläche wird transparent dargestellt, sofern Ihr Theme ihr nicht selbst eine gewisse Deckkraft verleiht, die dann den Hintergrund einfärbt. Zeichnen Sie Bereiche, die deckend bleiben sollen, etwa einen Inhaltsbereich, mit `fluidui.ColorCard`.

### Seitenleisten

Ein `fluidui.NewSidebar` funktioniert auf dieselbe Weise, und die Vorlage `fluid-sidebar` ist ein entsprechend angeordnetes Fenster. Jedes System setzt dies auf eigene Weise um. Die Abbildungen liegen über einem unruhigen Hintergrund, damit die Unschärfe sichtbar wird: scharf um das Fenster herum und weich unter der Seitenleiste.

@tabs{sync-key="platform"}
[macOS]
Ein durchscheinendes Fenster verwendet das Milchglas des Systems. Die Seitenleiste wird transparent, sodass das Glas selbst die Seitenleiste bildet, wie im Finder.

@image{src="/assets/fluidui/sidebar-macos.webp" alt="Die Vorlage fluid-sidebar unter macOS über leuchtenden Streifen, Kreisen und einem karierten Band: Um das Fenster herum sind sie scharf; unter der Milchglas-Seitenleiste erscheinen sie als weiche farbige Formen, unterhalb der Ampelschaltflächen und neben einem deckenden Inhaltsbereich" expand}

[Windows]
Ein durchscheinendes Fenster verwendet das Milchglas des Systems, Mica. Die Seitenleiste wird transparent, sodass das Glas selbst die Seitenleiste bildet. Mica übernimmt seine Farbe vom Desktophintergrund statt von den dahinterliegenden Fenstern, genau wie die systemeigene Einstellungen-App.

@image{src="/assets/fluidui/sidebar-windows.webp" alt="Die Vorlage fluid-sidebar unter Windows 11: Seiten- und Titelleiste bestehen aus Mica und sind durch den Desktophintergrund leicht eingefärbt; daneben liegt ein weißer Inhaltsbereich" expand}

[Linux]
Ein durchscheinendes Fenster fordert den Compositor auf, den Bereich dahinter weichzuzeichnen. Die Seitenleiste legt eine Tönung ihrer Farbe über diese Unschärfe. KDE Plasma zeichnet mit GTK 4.24 oder neuer weich, wie wir es unter Plasma 6.8 beobachtet haben. GNOME und eine X11-Sitzung tun dies nicht; dort verwendet die Seitenleiste eine stärkere Tönung, durch die der Desktop schwach sichtbar bleibt. So sieht es unter KDE Plasma aus:

@image{src="/assets/fluidui/sidebar-kde.webp" alt="Die Vorlage fluid-sidebar unter KDE Plasma über leuchtenden Streifen, Kreisen und einem karierten Band: Um das Fenster herum sind sie scharf; unter der Seitenleiste verschwimmen sie zu einer weichen Farbfläche neben einem deckenden Inhaltsbereich" expand}

@end

### Dateien ablegen

Mit `EnableFileDrop: true` nimmt das Fenster Dateien an, die aus dem Dateimanager des Systems hineingezogen werden. `OnFileDrop` auf einem Element erkennt, was darauf abgelegt wird; `WindowFilesDropped` auf dem Fenster erkennt jedes Ablegen und stellt die ID des Elements in `DropTargetDetails` bereit.

### Wirkungslose Optionen

Eine Option, die hier keine Bedeutung hat, weist im Protokoll darauf hin, statt stillschweigend wirkungslos zu bleiben. Dasselbe gilt für Aufrufe wie `ExecJS`.

| Optionen | In einem FluidUI-Fenster |
| --- | --- |
| `Mac.Backdrop`, `DisableShadow`, `CornerRadius`, `TitleBar`, `Appearance`, `InvisibleTitleBarHeight`, `WindowLevel`, `CollectionBehavior`, `TabbingMode`, `LiquidGlass`, `WindowClass`, `PanelPreferences` | Funktionieren. Ein rahmenloses Fenster hat eckige Ecken, sofern Sie nicht `CornerRadius` setzen; ein Webfenster ist dagegen abgerundet |
| `Mac.WebviewPreferences`, `Mac.EnableFraudulentWebsiteWarnings` | Nur Web |
| `Windows.BackdropType`, `DisableIcon`, `Theme`, `CustomTheme`, `DisableFramelessWindowDecorations`, `WindowMask`, `HiddenOnTaskbar`, `Menu`, `DisableMenu`, `ExStyle`, `WindowDidMoveDebounceMS` | Funktionieren |
| `Windows.NonClientRegionSupport`, `WebView2CompositionHosting`, `EnableSwipeGestures`, `Permissions`, `GeneralAutofillEnabled`, `PasswordAutosaveEnabled` | Nur Web |
| `Linux.Menu`, `MenuStyle` | Funktionieren |
| `Linux.WebviewGpuPolicy` | Nur Web |
| `Linux.Icon`, `WindowIsTranslucent`, `WindowDidMoveDebounceMS` | Derzeit bei allen Linux-Fenstern wirkungslos: Verwenden Sie das Anwendungssymbol und `BackgroundType` |

## Web- und FluidUI-Fenster gemeinsam

Daneben kann ein Webfenster verwendet werden. `app.Window.NewWithOptions` öffnet eines in derselben Anwendung, `app.Event.Emit` erreicht beide und `app.Event.On` empfängt Ereignisse von beiden. Aufrufe, die eine Webseite benötigen, etwa `ExecJS` oder `SetURL`, sind in einem FluidUI-Fenster wirkungslos und protokollieren eine Warnung.

## Außerhalb des Fensters

Alles um das Fenster herum stammt von Wails, daher gilt die Wails-Dokumentation. Dies ist ein vollständiges Programm mit einer Bestätigung, einem Tastenkürzel, einem Menü, einem Taskleistensymbol und einer Dateiauswahl:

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

@image{light="/assets/fluidui/beyond-light.webp" dark="/assets/fluidui/beyond-dark.webp" alt="Ein Bestätigungsdialog mit „Diese Datei vergessen?“ sowie „Behalten“ und „Löschen“ über dem Fenster" expand}

### Dialoge, Menüs und Tasten

Eine einzelne Zeile in einem `AlertDialog` bildet dessen Fußzeile. `CancelID` ist die Schaltfläche, die den Fokus erhält, damit die Eingabetaste nicht bestätigt. Ein `Dialog` ordnet seine untergeordneten Elemente übereinander an und verwendet eine letzte Schaltflächenzeile als Fußzeile. `UseApplicationMenu` fügt unter Windows und Linux das Menü aus `app.Menu.Set` wie bei einem Webfenster in ein Fenster ein; unter macOS befindet sich das Menü ohnehin am oberen Bildschirmrand. `KeyBinding` funktioniert überall im Fenster: `UI.OnKey` empfängt eine Taste zuerst; Eingaben für ein fokussiertes Feld werden anschließend an das Feld weitergegeben. Ein Dialog, der auf eine Antwort wartet, gehört in eine Aktion. Unter Linux hält `AttachToWindow` ihn über dem Fenster. Mit `tray.AttachWindow` kann auch ein Taskleistensymbol ein FluidUI-Fenster öffnen.

### Dialogtitel binden

Ein Titel, der von der Auswahl des Benutzers abhängt, folgt mit `BindTitle` einer Eigenschaft; `BindDescription` bewirkt dasselbe für die darunterliegende Zeile. Beide funktionieren in einer Richtung auf einem `Dialog`, `AlertDialog`, `Sheet`, `Popover` und einer Hover-Karte. Ein geöffnetes Element zeigt die Änderung sofort an:

```go
name := fluidui.NewProperty("gaming-pc")
title := fluidui.Computed(name, func(n string) string { return "Remove " + n + "?" })

fluidui.AlertDialog(keep, remove).BindTitle(title).CancelID(keepButton).BindOpen(asking)
```

Alle anderen Elementtypen lehnen sie ab, so wie `BindText` Elemente ohne Text ablehnt.

### Dienste

Ein Dienst wird wie in jeder Wails-Anwendung mit
`Services: []application.Service{application.NewService(&Store{})}` in `application.Options` eingetragen und zusammen mit der Anwendung gestartet und
beendet. Go-Code in einem Fenster kann ihn direkt aufrufen. Er ist daher für ein danebenliegendes Webfenster oder für einen gemeinsamen Lebenszyklus vorgesehen.

### Beenden unter macOS

Unter macOS kehrt `app.Run` beim Beenden der Anwendung nicht zurück. Schließen Sie daher, was `main` geöffnet hat,
mit `OnShutdown` und nicht mit `defer`. Speichervorgänge aus `fluidui.Keep` und Aktionen in der Warteschlange sind
bis dahin abgeschlossen oder hatten einige Sekunden Zeit dafür:

```go
app := application.New(application.Options{
	Name:       "Notes",
	Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	OnShutdown: func() { db.Close() },
})
```

Weiter: [Themes und Skins](/experimental/fluidui/themes/).
