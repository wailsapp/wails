---
title: "Komponentengalerie"
description: "Erstellen Sie ein Projekt mit einer interaktiven Galerie von FluidUI-Komponenten, darunter Schaltflächen, Diagramme, eine Karte und ein PDF-Betrachter, und kopieren Sie den Go-Code für eine beliebige Komponente."
slug: "experimental/fluidui/components"
sourcePath: "experimental/fluidui/components.md"
---

Eine Vorlage zeigt viele der Komponenten in funktionsfähiger Form. Erstellen Sie daraus ein Projekt:

```sh
wails3 init -n components -t fluid-components
cd components
wails3 dev
```

## Galerie durchsuchen

@carousel{label="Die Komponentengalerie"}
@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="Die Komponentengalerie: eine Seitenleiste mit Abschnitten und einem darüberliegenden Suchfeld sowie ein Dashboard mit Statistik-Kacheln, Diagrammen, einem Kalender und einer Aufgabentabelle" expand}

**Dashboard.** Die Seitenleiste führt alle Abschnitte auf. Gib zum Eingrenzen unter **Komponente suchen** einen Suchbegriff ein und wähle einen Abschnitt aus, um dorthin zu springen.
---
@image{light="/assets/fluidui/components-buttons-light.webp" dark="/assets/fluidui/components-buttons-dark.webp" alt="Schaltflächen in vier Varianten, eine Gedrückthalten-zum-Bestätigen-Schaltfläche, Avatargruppen, ein Bildvergleich mit Trennlinie, Eingabefelder, eine Schlagworteingabe, Datums- und Zeitauswahlfelder, Schieberegler und ein Drehregler" expand}

**Steuerelemente.** Schaltflächen, eine nur durch Gedrückthalten bestätigende Schaltfläche, Avatare, ein Bildvergleich, Eingabefelder, Schlagwörter, Datum und Uhrzeit, Schieberegler und ein Drehregler.
---
@image{light="/assets/fluidui/components-charts-light.webp" dark="/assets/fluidui/components-charts-dark.webp" alt="Ein Balkendiagramm der wöchentlichen Aktivität nach Region, ein Ringdiagramm mit einer Gesamtsumme und eine Treemap des Speicherplatzes im Arbeitsbereich" expand}

**Diagramme.** Balken, ein Ringdiagramm und eine Treemap mit Hover-Effekten, Auswahl und Legenden.
---
@image{light="/assets/fluidui/components-data-grid-light.webp" dark="/assets/fluidui/components-data-grid-dark.webp" alt="Ein Datenraster mit 800 Dateien, größenveränderbaren Spalten und Seitennavigation, ein Pixelraster in Herzform und ein Rich-Text-Editor mit Symbolleiste" expand}

**Datenraster und Rich Text.** Sortieren, Größenänderung, Umordnen und Seitennavigation, ein Pixelraster und bearbeitbarer Rich Text.
---
@image{light="/assets/fluidui/components-graph-light.webp" dark="/assets/fluidui/components-graph-dark.webp" alt="Ein Beziehungsgraph, ein Workflow-Editor mit verbundenen Knoten und einer Minikarte, ein virtuelles Kartenraster und ein bearbeitbares Raster" expand}

**Graphen und Raster.** Ein Beziehungsgraph, ein Workflow-Editor, ein virtuelles Raster mit 1,200 Karten und ein Raster mit bearbeitbaren Zellen.
---
@image{light="/assets/fluidui/components-inspectors-light.webp" dark="/assets/fluidui/components-inspectors-dark.webp" alt="Ein Inspektor mit Suchfeld, Pfadleiste, Gliederung, Eigenschaftenliste und Boxmodell über einem andockbaren Arbeitsbereich" expand}

**Inspektoren und Andocken.** Suche, eine Gliederung, eine Eigenschaftenliste und ein Boxmodell sowie Bereiche, die du auseinanderziehen und wieder zusammensetzen kannst.
---
@image{light="/assets/fluidui/components-terminal-light.webp" dark="/assets/fluidui/components-terminal-dark.webp" alt="Ein Terminal mit ANSI-Farben, Symbolschaltflächen und Umschaltern, ein Dialogstarter, Benachrichtigungen in drei Tonlagen, eine Fortschrittsanzeige und ein Kartenstapel" expand}

**Terminal und Rückmeldungen.** Ein Terminal, Symbolwerkzeuge, Dialoge, Benachrichtigungen, eine Fortschrittsanzeige und ein Kartenstapel.
---
@image{light="/assets/fluidui/components-conversation-light.webp" dark="/assets/fluidui/components-conversation-dark.webp" alt="Benachrichtigungen, eine Fortschrittsanzeige, ein Kartenstapel, Typografiebeispiele und eine Unterhaltung mit Nachrichten, einer Aktivitätszeile und einem Eingabebereich" expand}

**Unterhaltung.** Nachrichten mit Avataren und Aktivitäten sowie ein Eingabebereich zum Verfassen der nächsten Nachricht.
---
@image{light="/assets/fluidui/components-map-light.webp" dark="/assets/fluidui/components-map-dark.webp" alt="Der Kartenabschnitt: ein Suchfeld für eine Stadt über OpenStreetMap-Kacheln von Sydney, mit einer Markierung auf der Stadt und Zoomschaltflächen" expand}

**Karte.** Beim Verschieben lädt sie OpenStreetMap-Kacheln, und über ihr Suchfeld lässt sich eine Stadt finden.
---
@image{light="/assets/fluidui/components-pdf-light.webp" dark="/assets/fluidui/components-pdf-dark.webp" alt="Der PDF-Betrachter mit der Broschüre „This is Wales“: links Miniaturansichten der Seiten im Hochformat mit darunterstehenden Seitennummern und daneben das Deckblatt mit 173 %, unter Steuerelementen für Seite und Zoom" expand}

**PDF-Betrachter.** Er liest und zeichnet ein Dokument in Go und bietet Seitenminiaturen sowie Steuerelemente für Seite und Zoom.
@end

### Zwischen hellem und dunklem Modus wechseln

Mit dem Schalter in der Kopfzeile wechseln Sie zwischen dem hellen und dem dunklen Design; das Fenster übernimmt dabei die Einstellung Ihres Desktops. Nachdem Sie den Schalter betätigt haben, bleibt Ihre Auswahl bestehen, bis sich die Desktop-Einstellung das nächste Mal ändert.

## Enthaltene Komponenten

- Steuerelemente: Schaltflächen, eine nur durch Gedrückthalten bestätigende Schaltfläche, Umschalter, Schieberegler, ein Drehregler, Eingabefelder, Schlagwörter, Datum und Uhrzeit, Farbe, Menüs und Kontextmenüs.
- Daten: Datengrids mit Sortierung, Größenänderung, Umordnung und Seitennavigation sowie eines mit bearbeitbaren Zellen, ein virtuelles Grid mit
  1,200 Karten, eine Baumansicht, eine Eigenschaftenliste und eine Gliederung.
- Diagramme: Balken, ein Ringdiagramm und eine Treemap, eine Tonwertkurve und ein Beziehungsgraph.
- Dokumente: bearbeitbarer Rich Text, Markdown, ein vereinheitlichter Diff, ein Terminal und ein PDF-Betrachter.
- Layout: andockbare Bereiche, die du auseinanderziehen und wieder zusammensetzen kannst, ein Rasterlayout, Kartenstapel und Dialoge.
- Unterhaltung: Nachrichten mit Avataren und Aktivitäten sowie ein Eingabebereich zum Verfassen der nächsten Nachricht.
- Medien: ein Bildvergleich mit Schieberegler, Avatare und Symbole.

## Code finden

`main.go` öffnet das Fenster. Der gesamte Inhalt gehört zum Paket `gallery` und wurde ausschließlich mit `github.com/wailsapp/wails/v3/pkg/fluidui` und keinen weiteren Bestandteilen von Wails erstellt. Jeder Abschnitt ist eine Methode von `Demo`, die den zugehörigen Teil des Fensters zurückgibt. Um zu sehen, wie eine Komponente erstellt wird, suche ihre Methode, beispielsweise `func (d *Demo) maps()` in `gallery/maps.go`, und kopiere das Benötigte in dein eigenes Projekt.

Die Galerie verwendet durchgehend die eigenen Widgets des Toolkits. Jedes hier sichtbare Widget kannst du daher selbst verwenden. `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid` und ähnliche Elemente beschreiben die einzelnen Widgets.

Als Nächstes: [Komponenten](/experimental/fluidui/reference/components/) – für jede Komponente eine Seite mit Abbildung, Beispiel und API.
