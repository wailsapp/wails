---
title: "FluidUI"
description: "Ein Go-Toolkit für native Benutzeroberflächen auf Desktops und Smartphones, die auf der GPU gezeichnet werden – ohne HTML oder JavaScript."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="Ein von FluidUI gezeichnetes Vertriebs-Dashboard im dunklen Theme: Kennzahlen-Kacheln, ein Liniendiagramm, ein Ringdiagramm, ein Balkendiagramm und eine Tabelle der letzten Bestellungen" expand}

*Das auf der GPU gezeichnete Beispiel `demo-dashboard`.*

@note{type="caution" title="Experimentell"}
FluidUI ist ein optionales Experiment. Es bleibt deaktiviert, bis Sie es [aktivieren](#aktivieren). Seine APIs und Dateiformate können sich zwischen Releases ändern.

@end

FluidUI ist ein Toolkit zum Erstellen von Benutzeroberflächen in Go. Sie beschreiben das Fenster mit Go-Funktionen, und FluidUI zeichnet es auf der GPU. Es gibt weder HTML noch JavaScript oder eine Webview.

Es ist Teil von Wails v3. Ein FluidUI-Fenster ist ein Wails-Fenster. Daher funktionieren Menüs, Dialoge, der Infobereich des Systems, Ereignisse und Dienste wie in jeder anderen Wails-Anwendung. Verwenden Sie FluidUI, wenn Sie die gesamte Anwendung in Go schreiben möchten.

## Ein kleines Programm

Dies ist eine vollständige Anwendung: ein Fenster mit einer Textzeile und einer Schaltfläche.

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`greeting` ist eine `Property`: ein Wert, dem das Fenster folgt. Wenn Sie die Schaltfläche drücken, ändert sich die Eigenschaft und damit auch der Text.

## Funktionsumfang

- **Komponenten:** Schaltflächen, Felder, Tabellen, Listen, Diagramme, Dialoge und vieles mehr. Weitere Informationen finden Sie in der [Komponentengalerie](/experimental/fluidui/components/).
- **Themes:** zwei Erscheinungsbilder, jeweils in einer hellen und dunklen Variante, sowie eigene Farben.
- **Animationen:** Einblenden, Ausblenden, Übergänge und Morphing für jedes Element.
- **Constructor:** ein optionaler [visueller Editor](/experimental/constructor/) für Ansichten, die als View-Dateien geschrieben sind.
- **Agenten:** Ein KI-Agent kann einen Screenshot Ihrer Anwendung erstellen und ihn während der Entwicklung verwenden.

FluidUI läuft unter macOS, Windows und Linux sowie unter iOS und Android, deren Unterstützung [neuer als die Desktop-Unterstützung ist](/experimental/fluidui/mobile/).

## Aktivieren

[Installieren](/experimental/fluidui/install/) Sie Go und `wails3`. Wenn Sie ein Projekt aus einer FluidUI-Vorlage erstellen, wird FluidUI dafür aktiviert. Sie müssen nichts weiter konfigurieren. Informationen zur Umgebungsvariable finden Sie unter [FluidUI aktivieren](/experimental/fluidui/install/#turn-fluidui-on).

## Eine Anwendung erstellen

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

Beim ersten Start werden die Go-Module aufgelöst und das Toolkit kompiliert. Das dauert ein bis zwei Minuten. Anschließend wird ein Fenster geöffnet, das Sie nach Ihrem Namen fragt. Geben Sie einen Namen ein und drücken Sie **Begrüßen**.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="Die Startanwendung: eine Überschrift mit der Frage nach Ihrem Namen, ein Namensfeld und eine Schaltfläche „Begrüßen“" expand}

Das Projekt enthält folgende Dateien:

| Datei | Bedeutung |
| --- | --- |
| `main.go` | Die gesamte Anwendung |
| `AGENTS.md` | Anweisungen für KI-Agenten, die am Projekt arbeiten |
| `wails.yaml`, `build/` | Wie die Anwendung gebaut und paketiert wird sowie die verwendeten Bilder |

Es enthält außerdem ein Git-Repository und einen ersten Commit. Fügen Sie `--no-git` hinzu, um diese wegzulassen, oder `--look australis`, um mit dem anderen Erscheinungsbild zu beginnen.

### Mit einem Layout beginnen

Es gibt außerdem Vorlagen mit einer Seitenleiste, einem Tray-Panel, einem Assistenten und anderen gängigen Strukturen. Weitere Informationen finden Sie unter [Mit einem Layout beginnen](/experimental/fluidui/reference/#start-from-a-layout).

## Erste Schritte

Lesen Sie diese Seiten in der angegebenen Reihenfolge.

**Erste Schritte**

1. [Installation](/experimental/fluidui/install/)
2. [Schnellstart](/experimental/fluidui/first-app/)
3. [Tutorial: eine Notizen-App](/tutorials/05-notes-fluidui/)
4. [Funktionsweise von FluidUI](/experimental/fluidui/how-it-works/)

**Benutzeroberfläche erstellen**

- [Layout](/experimental/fluidui/layout/)
- [Zustand und Bindung](/experimental/fluidui/state/)
- [Ereignisse und Aktionen](/experimental/fluidui/events/)
- [Listen, Formulare und Daten](/experimental/fluidui/notes-app/)
- [Ansichten und Navigation](/experimental/fluidui/screens/)
- [Eigene Komponenten](/experimental/fluidui/components-in-go/)
- [Fenster](/experimental/fluidui/windows/)

**Erscheinungsbild und Bedienung**

- [Themes und Skins](/experimental/fluidui/themes/)
- [Hintergründe](/experimental/fluidui/backgrounds/)
- [Animationen](/experimental/fluidui/motion/)

**Testen und veröffentlichen**

- [Screenshots und KI-Agenten](/experimental/fluidui/agents/)
- [Tutorial: Entwicklung mit einem KI-Agenten](/experimental/fluidui/agent-tutorial/)
- [Bauen und paketieren](/experimental/fluidui/build/)
- [Smartphones und Tablets](/experimental/fluidui/mobile/)

**Referenz**

- [Komponentengalerie](/experimental/fluidui/components/)
- [Komponenten](/experimental/fluidui/reference/components/)
- [Befehle](/experimental/fluidui/reference/)
- [Zustand über einen erneuten Build hinweg](/experimental/fluidui/rebuild-state/)
- [Bekannte Einschränkungen](/experimental/fluidui/what-to-expect/)

## Teilen Sie uns Ihre Erfahrungen mit

FluidUI ist ein Experiment. Deshalb möchten wir erfahren, wie es bei Ihnen funktioniert. Veröffentlichen Sie einen Beitrag in der [Kategorie „Experiments“ in GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Beschreiben Sie, was Sie ausprobiert haben, was passiert ist und welche Plattform Sie verwenden. Screenshots sind hilfreich. Besonders interessiert uns, an welchen Stellen diese Seiten nicht mehr funktioniert haben und was Sie erstellen wollten, aber nicht konnten.

Weiter: [Installation](/experimental/fluidui/install/).
