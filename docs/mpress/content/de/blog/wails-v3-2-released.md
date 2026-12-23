---
title: "Wails v3.2.0: FluidUI und Constructor"
description: "FluidUI, ein GPU-gerendertes UI-Toolkit, mit dem die gesamte Anwendung in Go geschrieben wird, und Constructor, ein damit entwickelter visueller Editor. Außerdem verlassen Smartphones und wails3 mcp den experimentellen Status, hinzu kommen 136 Fehlerkorrekturen."
authors: ["leaanthony"]
tags: ["wails", "v3", "release", "fluidui", "constructor"]
date: "2026-12-23"
slug: "blog/wails-v3-2-released"
image: "/assets/blog-images/v3-2-share.jpg"
sourcePath: "blog/wails-v3-2-released.md"
---

@video{src="/assets/videos/fluidui-release-av1.mp4, /assets/videos/fluidui-release-h264.mp4" poster="/assets/videos/fluidui-release-poster.webp" title="Vorstellung von FluidUI, einem Wails-Experiment" width="1280" height="720"}

In der Welt der Desktopanwendungen geht es derzeit verrückt zu. Anscheinend erscheint jede Woche ein neues Framework oder eine neue Sprache mit einem UI-Framework. Als ich 2018 mit Wails begann, war das heilige Dreigespann aus HTML, JS und CSS die beste verfügbare Option für umfangreiche Desktop-UIs. Dank der Fortschritte bei KI lassen sich heute schnelle, ansprechende UIs ohne Webtechnologien entwickeln.

Wails hatte stets das Ziel, die bestmögliche Entwicklungserfahrung für Desktopanwendungen zu bieten, und dieses Release führt dieses Engagement fort. Heute veröffentlichen wir FluidUI, ein GPU-gerendertes UI-Framework für Wails-Anwendungen. Es enthält mehr als 100 Komponenten, doch die API ist flexibel genug, um bestehende Wails-Anwendungen darauf zu portieren. Das haben wir mit `wails3 setup` gemacht: Wir baten Claude, es auf FluidUI zu portieren, und die Ergebnisse waren unglaublich. Zusammen mit FluidUI veröffentlichen wir außerdem Constructor, eine IDE für die Entwicklung von Anwendungen mit FluidUI. Constructor ist ein ambitionierter Versuch, bessere Methoden für die Anwendungsentwicklung, tiefere Einblicke in den Betrieb und vertraute Entwicklungswerkzeuge bereitzustellen. Während der experimentellen Phase wird es noch viele Ecken und Kanten geben, aber wir hoffen, dass Sie damit genauso viel Spaß haben wie wir.

## Vorstellung von FluidUI

FluidUI ist ein Toolkit zum Erstellen von Benutzeroberflächen in Go. Sie beschreiben das Fenster mit Go-Funktionen, und FluidUI zeichnet es auf der GPU. Es gibt weder HTML noch JavaScript oder eine Webview.

Es ist Teil von Wails und kein Ersatz dafür. Ein FluidUI-Fenster ist ein Wails-Fenster. Menüs, Dialoge, der Infobereich, Ereignisse und Dienste funktionieren daher genauso wie bisher. Wenn Sie mit Ihrem Web-Frontend zufrieden sind, ändert sich für Sie nichts. Falls Sie sich je gewünscht haben, die gesamte Anwendung in Go schreiben zu können, ist das nun möglich.

Hier ist eine vollständige Anwendung: eine Textzeile und eine Schaltfläche.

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

@columns
@column
@image{light="/assets/blog-images/v3-2-hello-light.webp" dark="/assets/blog-images/v3-2-hello-dark.webp" alt="Das Hello-Fenster beim Öffnen: „Hello“ über einer breiten Schaltfläche „Greet“" caption="Beim Öffnen."}
@end
@column
@image{light="/assets/blog-images/v3-2-hello-greeted-light.webp" dark="/assets/blog-images/v3-2-hello-greeted-dark.webp" alt="Das Hello-Fenster nach dem Drücken von „Greet“: „Hello from Go“ über der Schaltfläche „Greet“" caption="Nach dem Drücken von „Greet“."}
@end
@end

`greeting` ist eine `Property`, also ein Wert, dem das Fenster folgt. Drücken Sie die Schaltfläche, ändert sich die Eigenschaft und damit auch der Text. Das ist das gesamte Modell: Ihr Zustand befindet sich in Go, und das Fenster bleibt damit synchron.

### Was enthalten ist

- **Komponenten.** Schaltflächen, Felder, Tabellen, Datenraster, Baumansichten, Diagramme, Dialoge, andockbare Bereiche, ein PDF-Viewer, Videos, Karten und vieles mehr – jeweils mit einer [eigenen Referenzseite](/experimental/fluidui/reference/).
- **Zwei Erscheinungsbilder, hell und dunkel.** Borealis und Australis, jeweils mit hellem und dunklem Theme, oder mit Ihren eigenen Farben.
- **Animation.** Einblendungen, Ausblendungen, Übergänge und Morphing für jedes Element sowie eigene, in Kage geschriebene Shader für alles Weitere.
- **Zustand und Aktionen.** Eigenschaften, Bindings, Formulare und Listen sowie `Job` für langwierige Aufgaben mit Fortschrittsanzeige und Abbruchfunktion und `ReportError` für Fehler, die außerhalb des UI-Threads auftreten.
- **Jeder Desktop und Smartphones.** macOS, Windows und Linux, wobei dieselbe Anwendung auch unter iOS und Android läuft.
- **Für Agenten entwickelt.** `wails3 shot` zeichnet ein Fenster ohne Bildschirm in eine PNG-Datei. Während der Entwicklung kann ein KI-Agent außerdem Ihre laufende Anwendung betrachten und bedienen.

@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="Die Komponentengalerie: eine Seitenleiste mit Abschnitten und einem Suchfeld darüber sowie ein Dashboard mit Statistik-Kacheln, Diagrammen, einem Kalender und einer Aufgabentabelle" expand}

*Die Komponentengalerie aus `wails3 init -t fluid-components`. Jeder Abschnitt ist interaktiv, und der zugehörige Go-Code kann direkt kopiert werden.*

### Was die GPU ermöglicht

Da FluidUI jedes Pixel selbst zeichnet, muss ein Fenster kein stillstehendes Rechteck sein. Das hier ist Forma, ein kleines Studio für Farbverläufe. Sein Inspector löst sich als eigenes Fenster und dockt anschließend wieder an, wobei ein Shader den Übergang zeichnet:

@video{src="/assets/videos/forma-shaders-av1.mp4, /assets/videos/forma-shaders-h264.mp4" poster="/assets/videos/forma-shaders-poster.webp" title="Forma: Ein Inspector löst sich als eigenes Fenster und dockt wieder an, mit Shadern gezeichnet" width="1920" height="1202"}

Dieses Beispiel hingegen soll einfach nur beeindrucken. Drücken Sie die Schaltfläche, und das gesamte Fenster wird zu einer im Wind wehenden Flagge. Die darauf befindlichen Bedienelemente funktionieren weiterhin: Ändern Sie die Farbe, ändert sich auch der Stoff.

@video{src="/assets/videos/flag-demo-av1.mp4, /assets/videos/flag-demo-h264.mp4" poster="/assets/videos/flag-demo-poster.webp" title="Ein FluidUI-Fenster verwandelt sich in eine wehende Flagge und bleibt während der Bewegung anklickbar" width="1920" height="1202"}

### Mit FluidUI entwickelt

FluidUI eignet sich nicht nur für kleine Werkzeuge. Firebird ist ein Werkzeug zum Portieren von Spielen von Windows oder Intel-Macs auf Apple Silicon und wurde mit FluidUI entwickelt: Bibliothek, Suche, Downloads und Konvertierungsfortschritt werden vollständig auf der GPU gezeichnet.

@video{src="/assets/videos/firebird-demo-av1.mp4, /assets/videos/firebird-demo-h264.mp4" poster="/assets/videos/firebird-demo-poster.webp" title="Das mit FluidUI entwickelte Firebird findet ein Spiel, lädt es herunter und portiert es auf Apple Silicon" width="1920" height="1268"}

### Mit einem Layout beginnen

`wails3 init` bietet Vorlagen für die typischen Layouts von Desktopanwendungen:

@carousel{label="Die von wails3 init erzeugten Layoutvorlagen"}
@image{light="/assets/blog-images/v3-2-fluid-sidebar-light.webp" dark="/assets/blog-images/v3-2-fluid-sidebar-dark.webp" alt="Ein neues fluid-sidebar-Projekt: eine Seitenleiste mit dem Projektnamen sowie „Home“, „Projects“ und „Settings“ neben der Seite „Home“"}

**`fluid-sidebar`.** Eine Seitenleiste mit Seiten neben der ausgewählten Seite.
---
@image{light="/assets/blog-images/v3-2-fluid-tray-light.webp" dark="/assets/blog-images/v3-2-fluid-tray-dark.webp" alt="Der fluid-tray-Bereich: Projektname, bisherige Laufzeit, Schalter für „Running“ und „Notifications“ sowie „Quit“"}

**`fluid-tray`.** Der kleine Bereich, den das Symbol im Infobereich öffnet.
---
@image{light="/assets/blog-images/v3-2-fluid-navbar-light.webp" dark="/assets/blog-images/v3-2-fluid-navbar-dark.webp" alt="Ein neues fluid-navbar-Projekt: eine obere Leiste mit Suche, „Help“ und einem Avatar über einer Seitenleiste mit Seiten und einer Übersicht mit drei Kennzahlen"}

**`fluid-navbar`.** Eine Navigationsleiste am oberen Rand über einer Seitenleiste und der Seite.
---
@image{light="/assets/blog-images/v3-2-fluid-list-detail-light.webp" dark="/assets/blog-images/v3-2-fluid-list-detail-dark.webp" alt="Ein neues fluid-list-detail-Projekt: links eine Kontaktliste und rechts die Details des ausgewählten Kontakts, dazwischen eine Trennlinie"}

**`fluid-list-detail`.** Eine Liste neben dem ausgewählten Eintrag mit einer verschiebbaren Trennlinie.
---
@image{light="/assets/blog-images/v3-2-fluid-wizard-light.webp" dark="/assets/blog-images/v3-2-fluid-wizard-dark.webp" alt="Der erste Schritt eines neuen fluid-wizard-Projekts: Schritt 1 von 4 mit Fortschrittsbalken, einer Willkommensseite sowie den Schaltflächen „Back“ und „Next“"}

**`fluid-wizard`.** Schritte mit Fortschrittsbalken sowie „Back“ und „Next“.
---
@image{light="/assets/blog-images/v3-2-fluid-launcher-light.webp" dark="/assets/blog-images/v3-2-fluid-launcher-dark.webp" alt="Das fluid-launcher-Fenster: ein Suchfeld über einer Befehlsliste und ein Hinweis, dass Strg+Umschalt+Leertaste es zurückholt"}

**`fluid-launcher`.** Ein Befehlsstarter, der sich über ein globales Tastenkürzel zurückholen lässt.
@end

### Auf Ihrem Smartphone

Dieselbe Anwendung läuft auf iPhone, iPad und Android. Auf einem schmalen Bildschirm wird die Seitenleiste der Galerie zu einem Auswahlfeld, und jeder Abschnitt füllt die gesamte Breite aus. Kein Teil des Codes ist plattformspezifisch.

@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="Die Komponentengalerie auf zwei Android-Smartphones: Das eine zeigt das Dashboard mit Statistik-Kacheln und einer Profilkarte, das andere den Diagrammabschnitt, jeweils unter dem Wails-Logo und einem Auswahlfeld für Abschnitte" expand}

## Vorstellung von Constructor

Constructor ist ein visueller Editor für FluidUI und wurde selbst mit FluidUI entwickelt. Sie erstellen einen Bildschirm aus einer Komponentenbibliothek, verbinden ihn mit Ihrem Go-Code, führen ihn aus und beobachten, was in seinem Inneren geschieht.

Er begleitet eine Anwendung von Anfang bis Ende:

- **Entwurf.** Ziehen Sie Komponenten auf die Zeichenfläche und legen Sie deren Eigenschaften, Stil und Animation im Inspector fest. Ein Bildschirm ist eine einfache JSON-Ansichtsdatei, die sich neben Ihrem Go-Code im Projekt befindet.
- **Code.** Bearbeiten Sie den Go-Code hinter der Ansicht – mit Codevervollständigung und Problemmeldungen von gopls.
- **Testen.** Führe die Anwendung aus und verfolge einen Klick durch die ausgelösten Aktionen, Eigenschaftsänderungen und Steuerelemente. Setze einen Haltepunkt und zeige mit dem Mauszeiger auf eine Variable, um ihren Wert zu sehen.
- **Bereitstellen.** Erstelle, paketierte und signiere Builds für macOS, Windows und Linux sowie für iOS und Android.

@carousel{label="Phasen von Constructor"}
@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Entwurf: links die Komponentenbibliothek, in der Mitte die Arbeitsfläche mit der Ansicht und ihren Verknüpfungen und rechts der Inspector"}

**Entwerfen.** Die Library, die Arbeitsfläche und der Inspector.
---
@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Test: die Timeline einer laufenden Anwendung mit einem ausgewählten Klick auf „Speichern“ sowie der dadurch ausgelösten Aktion, Eigenschaftsänderung und Steuerung"}

**Testen.** Die Timeline einer laufenden Anwendung.
---
@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Bereitstellung: links die Identität der Anwendung und die von Package erzeugten Artefakte, darunter Build und Package; rechts die Pipeline von den Ansichten über die Kompilierung bis zu den einzelnen Linux-Paketen"}

**Bereitstellen.** Was Package erzeugt und die Pipeline, die es erzeugt.
@end

Beim ersten Öffnen bietet der Startbildschirm sechs kurze Tutorials von jeweils zwei bis vier Minuten – vom ersten Bildschirm bis zur Paketierung für andere. Constructor kann eine Komponente auch an einen KI-Agenten übergeben: Beschreibe, was du möchtest, und beobachte, wie der Agent sie in Constructor erstellt.

```sh
wails3 constructor
```

## Ausprobieren

FluidUI und Constructor sind **experimentell**. Ihre APIs und Dateiformate können sich zwischen Releases ändern, und es gibt noch Ecken und Kanten, die unter [Bekannte Einschränkungen](/experimental/fluidui/what-to-expect/) offen aufgeführt sind. Genau deshalb möchten wir, dass du sie jetzt ausprobierst.

[Installiere Go und `wails3`](/experimental/fluidui/install/) und führe dann Folgendes aus:

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

Ersetze `fluid-starter` durch `fluid-components`, um die vollständige Galerie zu erhalten. Unter macOS benötigst du die Xcode Command Line Tools; unter Windows brauchst du nichts weiter, nicht einmal einen C-Compiler. Builds verwenden unter macOS und Linux cgo, wie Webprojekte auch. Ein Projekt kann zum reinen Go-Backend wechseln, mit dem sich Builds für macOS und Linux auf jedem Computer ohne Container erstellen lassen.

Von dort aus:

- [Schnelleinstieg](/experimental/fluidui/first-app/) für deine erste Anwendung.
- [Notizen in Go mit FluidUI](/tutorials/05-notes-fluidui/), ein Tutorial, in dem du Schritt für Schritt eine echte Anwendung erstellst.
- [Constructor](/experimental/constructor/) für den visuellen Editor.

## Ebenfalls neu in v3.2.0

- **Smartphones sind nicht mehr experimentell.** Ab diesem Release werden iOS und Android als Plattformen unterstützt. iOS-Apps verwenden jetzt den UIScene-Lebenszyklus und starten daher unter iOS 27 [#6636](https://github.com/wailsapp/wails/pull/6636); Seiten mit `viewport-fit=cover` füllen den Bildschirm aus [#6738](https://github.com/wailsapp/wails/pull/6738). Weitere Informationen findest du im [Leitfaden für Mobilgeräte](/guides/mobile/).
- **`wails3 mcp` ist nicht mehr experimentell.** Es stellt jetzt auch die Werkzeuge von FluidUI bereit: Ein Agent kann ein Projekt erstellen, Komponenten hinzufügen und Screenshots aufnehmen. Weitere Informationen findest du unter [LLM-Steuerung](/guides/mcp-service/).
- **`wails3 update` aktualisiert sich selbst.** Es ersetzt selbstständig die laufende CLI und bleibt auf deinem Kanal, stable oder nightly [#6702](https://github.com/wailsapp/wails/pull/6702).
- **Ein Frontend-Aufruf, der eine Panic auslöst, bringt die Anwendung nicht mehr zum Absturz.** Stattdessen gibt er einen Fehler zurück [#6716](https://github.com/wailsapp/wails/pull/6716).

## Fehlerbehebungen und Verbesserungen in diesem Release

Seit v3.1.0 enthält dieses Release **136 Fehlerbehebungen, 25 neue Funktionen, sechs Leistungsverbesserungen und zwei Änderungen zur Sicherheitshärtung**. Einige der wichtigsten Änderungen:

- **Linux.** Ein Tray-Icon mit Menü, aber ohne Klickaktion, öffnet das Menü bei einem Linksklick [#6687](https://github.com/wailsapp/wails/pull/6687), und Tray-Menüs werden bei `Menu.Update` aktualisiert [#6314](https://github.com/wailsapp/wails/pull/6314). Anwendungen ohne Session-Bus werden jetzt ausgeführt, statt sich zu beenden [#6281](https://github.com/wailsapp/wails/pull/6281). Eine blockierte WebKit-Sandbox wird erkannt und von `wails3 doctor` erläutert [#6310](https://github.com/wailsapp/wails/pull/6310). Außerdem wird eine für ein verborgenes GTK4-Fenster festgelegte Position beim Anzeigen des Fensters angewendet [#6736](https://github.com/wailsapp/wails/pull/6736).
- **Windows.** WebView2 kann sich mit dem Windows-Konto anmelden [#6612](https://github.com/wailsapp/wails/pull/6612), `app.SetIcon` funktioniert [#6502](https://github.com/wailsapp/wails/pull/6502), Shutdown-Hooks werden beim Schließen des letzten Fensters ausgeführt [#6507](https://github.com/wailsapp/wails/pull/6507) und Kontextmenüs öffnen sich unterhalb des Mauszeigers [#6335](https://github.com/wailsapp/wails/pull/6335).
- **macOS.** Wähle mit `Mac.TranslucentMaterial` das Material eines durchscheinenden Hintergrunds [#6648](https://github.com/wailsapp/wails/pull/6648). Die Fn-/Globus-Taste erreicht jetzt Eingabemethoden, sodass Gedrückthalten zum Diktieren funktioniert [#6035](https://github.com/wailsapp/wails/pull/6035).
- **Android.** Bindings enthalten deine Services [#6642](https://github.com/wailsapp/wails/pull/6642), und die Benutzerkonfigurations- und Datenverzeichnisse von Go funktionieren.
- **Herunterfahren.** Beim Beenden werden alle Fenster zerstört [#6615](https://github.com/wailsapp/wails/pull/6615). Im Servermodus werden Shutdown-Hooks ausgeführt, wenn ein Signal den Server stoppt [#6379](https://github.com/wailsapp/wails/pull/6379).
- **Build-Assets.** `wails3 update build-assets` behält deine eigenen plist-Dateien [#6740](https://github.com/wailsapp/wails/pull/6740) und die Ausführungsebene des Windows-Manifests bei [#6731](https://github.com/wailsapp/wails/pull/6731).
- **Sicherheit.** Der Updater entfernt Anmeldedaten, wenn eine Weiterleitung HTTPS verlässt [#6715](https://github.com/wailsapp/wails/pull/6715). Außerdem wurden Abhängigkeiten aufgrund von Sicherheitswarnungen aktualisiert [#6684](https://github.com/wailsapp/wails/pull/6684).

Das [Änderungsprotokoll](/changelog/) enthält alle Änderungen.

## Upgrade

Dieses Release enthält keine inkompatiblen API-Änderungen, einige Verhaltensweisen haben sich jedoch geändert:

- **iOS-Projekte benötigen neue Build-Assets, um unter iOS 27 zu starten.** Führe `wails3 update build-assets` aus, um den Scene-Eintrag zu `Info.plist` hinzuzufügen.
- **Die iOS-Simulator-App heißt jetzt `bin/<name>-ios.app`** und überschreibt daher nicht mehr die macOS-App. Aktualisiere alle Skripte, die `bin/<name>.app` erwarten.
- **`wails3 generate icons` schreibt standardmäßig `build/darwin/icons.icns`** statt `icon.icns` [#6180](https://github.com/wailsapp/wails/pull/6180).
- **Unter Linux öffnet ein Linksklick auf ein Tray-Icon ohne Klickaktion dessen Menü**. Die Rücktaste löst außerdem nicht mehr den Eintrag „Löschen“ im Menü „Bearbeiten“ aus [#6735](https://github.com/wailsapp/wails/pull/6735).
- **Ohne Session-Bus wird eine Single-Instance-Anwendung ohne ihre Sperre ausgeführt**, sodass zwei Instanzen gleichzeitig ausgeführt werden können [#6281](https://github.com/wailsapp/wails/pull/6281).
- **Shutdown-Hooks werden jetzt auch in Fällen ausgeführt, in denen sie zuvor übersprungen wurden** [#6507](https://github.com/wailsapp/wails/pull/6507), [#6379](https://github.com/wailsapp/wails/pull/6379). Prüfe, ob deine Hooks dort sicher ausgeführt werden können.

## Vielen Dank

Ein großes Dankeschön an alle, die zu diesem Release beigetragen haben: Damon Blais, Grant Martin, DangTAnh, Julian Storer, Aloneangel20, Anguel, Caleb Jasik, catinkayak, Cyril Tovena, GeiserX, gilad-ch, HypherionSA, Ivan Mercedes, John Maguire, lethusang, Melon, Stefan und Yuval Meshorer. Damon, zehn Pull Requests in einem einzigen Release sind beeindruckend. Vielen Dank!

Vielen Dank auch an die frühen Tester, die FluidUI ausprobiert haben, als es noch aus Einzelteilen bestand, und uns gezeigt haben, wo es hakte. Und vielen Dank an die Sponsoren, die uns die Zeit geben, Dinge wie dieses zu entwickeln.

## Abschließende Worte

FluidUI ist das ambitionierteste Projekt, das wir je für Wails entwickelt haben. Probiert es aus, entwickelt etwas damit, bringt es an seine Grenzen und sagt uns, was ihr davon haltet. Besucht uns auf [Discord](https://discord.gg/JDdSxwjhGf), in den [GitHub Discussions](https://github.com/wailsapp/wails/discussions) oder im [Subreddit](https://www.reddit.com/r/wails/).

Viel Spaß!

&dash;&nbsp;Lea

PS: Wenn ihr oder euer Unternehmen Wails nützlich findet, erwägt bitte, [das Projekt zu sponsern](https://github.com/sponsors/leaanthony). Danke!
