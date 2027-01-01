---
title: "Ansichten und Navigation"
description: "Mehrere Ansichten in einem FluidUI-Fenster, mit Seitenleiste, Zurück und Vorwärts sowie beibehaltenem Zustand jeder Ansicht."
slug: "experimental/fluidui/screens"
sourcePath: "experimental/fluidui/screens.md"
---

Eine FluidUI-Anwendung mit mehreren Ansichten benötigt nicht mehrere Fenster. `fluidui.Pages`
enthält die Ansichten und zeigt jeweils eine davon an; `fluidui.Nav` gibt an, welche.

## Pages und Nav

```go
nav := fluidui.NewNav("home")

fluidui.Pages(nav).
	Page("home", fluidui.Text("Welcome back.")).
	Page("settings", fluidui.Input().Placeholder("Your name"))
```

- `NewNav("home")` startet auf der Seite namens `"home"`. Dieser Name ist keine Element-ID. Er
entspricht dem ersten Argument eines `Page`.
- `Page` fügt eine Ansicht hinzu: zuerst ihren Namen, dann ihren Inhalt.
- Ein Name, der keiner Seite entspricht, wird als Fehler gemeldet, und die Ansicht bleibt unverändert.

## Zu einer Ansicht wechseln

Rufe `Set` aus einem Handler oder einer Aktion mit dem Namen einer Seite auf:

```go
fluidui.Button("Settings").OnClick(func() { nav.Set("settings") })
```

`Nav` führt wie ein Webbrowser einen Verlauf. `Back` und `Forward` navigieren darin;
`CanBack` und `CanForward` geben an, ob dies eine Wirkung hätte. Wenn du die bereits angezeigte
Seite festlegst, wird dem Verlauf nichts hinzugefügt.

`CanBack` ist eine Methode, die `bool` zurückgibt. Damit eine Schaltfläche deaktiviert ist, wenn es kein
Navigationsziel gibt, wandle das Ergebnis mit `fluidui.Computed` in einen Wert um, der `Nav` folgt:

```go
canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })

fluidui.Button("Back").OnClick(nav.Back).BindEnabled(canBack)
```

## Eine Seitenleiste oder Tabs

`Nav` enthält eine Zeichenkette und kann daher durch ein Widget gesteuert werden, das eine Zeichenkette auswählt. Binde mit
`BindValue` eine Seitenleiste daran und weise jedem Eintrag den Namen einer Seite zu:

```go
fluidui.NewSidebar(fluidui.SidebarOptions{
	Items: []fluidui.SidebarItem{
		{Value: "home", Text: "Home"},
		{Value: "settings", Text: "Settings"},
	},
	Active: "home",
}).BindValue(nav)
```

Die Bindung funktioniert in beide Richtungen: Wenn du einen Eintrag auswählst, wechselt die Seite, und `nav.Back` verschiebt die
Hervorhebung.

Bei Tabs enthält `fluidui.Tabs` die Ansichten selbst und benötigt daher kein `Pages`:

```go
fluidui.Tabs().
	Tab("home", "Home", fluidui.Text("Welcome back.")).
	Tab("settings", "Settings", fluidui.Input().Placeholder("Your name")).
	BindValue(nav)
```

## Was eine Ansicht beibehält

`Pages` erstellt beim Öffnen des Fensters alle Ansichten und blendet die derzeit nicht angezeigten aus. Dadurch
bleiben Texteingaben, Auswahlen und Scrollpositionen bei der Rückkehr erhalten, und der Fokus
kehrt an seine vorherige Position zurück. Du musst nichts speichern oder wiederherstellen.

## Zurück nach oben scrollen

Manchmal soll eine Ansicht stattdessen bei jedem Aufruf ganz oben beginnen. Gib jeder
Ansicht einen [Scrollbereich](/experimental/fluidui/layout/#scrolling) mit einer ID, überwache `Nav`
und rufe `ScrollTo` für `*fluidui.UI` des Fensters auf.

`window.WithView` stellt dir beim Öffnen des Fensters `UI` bereit:

```go
var screen *fluidui.UI

window.Content(content, window.WithView(func(v *window.View) { screen = v.UI }))
```

`Watch` wird in der Goroutine ausgeführt, welche die Seite geändert hat; Widgets gehören jedoch zum UI-Thread.
`Post` führt den Aufruf dort aus:

```go
nav.Watch(func(place string) {
	if screen != nil {
		screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
	}
})
```

`screen` wird festgelegt, sobald die Widgets des Fensters erstellt sind. `Nav` kann sich jedoch schon vorher ändern,
beispielsweise wenn `wails3 dev` dich zur zuvor angezeigten Seite zurückbringt. Daher ist die Prüfung erforderlich.

`ScrollToSmooth` akzeptiert dieselben Argumente und scrollt stattdessen mit einer Übergangsanimation dorthin.

## Das vollständige Programm

Drei Ansichten, eine Seitenleiste sowie Schaltflächen für Zurück und Vorwärts. Jede Ansicht beginnt ganz oben:

<!-- compile: screens -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// The names of the pages. A scroll area's ID is its page's name and "-scroll".
const (
	homePage     = "home"
	booksPage    = "books"
	settingsPage = "settings"
)

// screen is the window's UI, which ScrollTo is called on.
var screen *fluidui.UI

// page is one screen: a title over its content, in a scroll area of its own.
func page(name, title string, children ...fluidui.Element) fluidui.Element {
	body := append([]fluidui.Element{fluidui.Text(title).FontSize(24).Weight(600)}, children...)
	return fluidui.ScrollArea(
		fluidui.FlexColumn(body...).Gap(12).Padding(24).Fluid(),
	).ID(name + "-scroll").Fill()
}

func content() fluidui.Element {
	nav := fluidui.NewNav(homePage)
	nav.Watch(func(place string) {
		if screen != nil { // not yet set while the window is being built
			screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
		}
	})
	canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })
	canForward := fluidui.Computed(nav, func(string) bool { return nav.CanForward() })

	var books []fluidui.Element
	for i := range 30 {
		books = append(books, fluidui.Text(fmt.Sprintf("Book %d", i+1)))
	}

	home := page(homePage, "Home",
		fluidui.Text("Welcome back."),
		fluidui.Button("Browse books").OnClick(func() { nav.Set(booksPage) }),
	)
	library := page(booksPage, "Books", books...)
	settings := page(settingsPage, "Settings",
		fluidui.Input().Placeholder("Your name").Fluid(),
	)

	return fluidui.FlexRow(
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Items: []fluidui.SidebarItem{
				{Value: homePage, Text: "Home"},
				{Value: booksPage, Text: "Books"},
				{Value: settingsPage, Text: "Settings"},
			},
			Active: homePage,
		}).BindValue(nav),
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Button("Back").Variant(fluidui.Outline).OnClick(nav.Back).BindEnabled(canBack),
				fluidui.Button("Forward").Variant(fluidui.Outline).OnClick(nav.Forward).BindEnabled(canForward),
			).Gap(8).Padding(12),
			fluidui.Pages(nav).
				Page(homePage, home).
				Page(booksPage, library).
				Page(settingsPage, settings),
		).Grow(1),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Screens",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Screens", Width: 800, Height: 500,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`Nav` wird innerhalb von `content` erstellt, das für jedes Fenster einmal ausgeführt wird. Daher besitzt jedes Fenster einen
eigenen Verlauf. `screen` enthält `UI` eines Fensters: Wenn du mehrere Fenster öffnest, verwende für jedes ein eigenes.

Wie du mit einer Animation zwischen Ansichten wechselst, bei der eine Karte in einer Ansicht zu einer Überschrift
in der nächsten wächst, erfährst du unter [Zwischen Ansichten wechseln](/experimental/fluidui/motion/scenes/). Wie du
die aktuelle Ansicht während der Arbeit am Code beibehältst, erfährst du unter
[Zustand über einen erneuten Build hinweg beibehalten](/experimental/fluidui/rebuild-state/).

Als Nächstes: [Eigene Komponenten](/experimental/fluidui/components-in-go/).
