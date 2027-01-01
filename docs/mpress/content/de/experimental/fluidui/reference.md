---
title: "Befehlsreferenz"
description: "Alle wails3-Befehle für FluidUI-Projekte und wie du FluidUI aktualisierst."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## Befehle

| Befehl | Funktion |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | Erstellt ein Go-Projekt wie unter [Anwendung erstellen](/experimental/fluidui/#create-an-application). Füge `--look australis` für das andere Erscheinungsbild oder `--no-git` hinzu, um das Repository wegzulassen |
| `wails3 init -n <name> -t fluid-sidebar` | Erstellt ein Projekt aus einem Layout: `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard` oder `fluid-launcher`, wie unter [Mit einem Layout beginnen](#mit-einem-layout-beginnen) |
| `wails3 init -n <name> -t fluid-motion` | Erstellt die Animationstour, eine einzelne `main.go` mit allen Animationsarten |
| `wails3 init -n <name> -t fluid-components` | Erstelle die Komponentengalerie: [eine Live-Galerie mit Komponenten](/experimental/fluidui/components/), aus der du Go-Code kopieren kannst |
| `wails3 init -n <name> -t demo-notes` | Erstellt ein Beispiel: `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery` oder `demo-settings`. Jedes enthält Beispieldaten und eine README mit Hinweisen dazu, was du dir ansehen solltest |
| `wails3 init -l --json` | Listet die Vorlagen als JSON auf |
| `wails3 docs` | Öffnet die Wails-Dokumentation im Browser beim Leitfaden zur ersten Anwendung |
| `wails3 dev` | Führt das Projekt wie „Run“ mit Live-Neuladen aus. Pro Projekt ist eine Ausführung möglich. Bei einem Neubau bleibt der Anwendungszustand erhalten; `--fresh` verwirft alles, und `n` gefolgt von der Eingabetaste startet einmal neu, ohne etwas beizubehalten: siehe [Zustand über einen Neubau hinweg beibehalten](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | Erstellt die Anwendung |
| `wails3 package` | Erstellt eine `.app`, ein Installationsprogramm oder Linux-Pakete |
| `wails3 shot` | Rendert das erste Fenster ohne sichtbares Fenster nach `shot.png`: Ein echtes Fenster außerhalb des Bildschirms nimmt das Bild mit der Anzeigeskalierung auf dem jeweils vorhandenen Grafikgerät auf. `--out`, `--dark`, `--width` und `--height` sind optional; `--view <file>` rendert eine Ansicht, ohne das Projekt auszuführen |
| `wails3 mcp` | Führt den MCP-Server des Projekts aus: 34-Werkzeuge einschließlich der Ansichtswerkzeuge und der `wails_data_*`-Werkzeuge, die dasselbe wie `wails3 edit data` tun |

Die Befehle für Ansichten und Constructor findest du unter [Constructor-Befehle](/experimental/constructor/commands/).

## Mit einem Layout beginnen

Auch diese Vorlagen sind jeweils eine `main.go`. Sie enthalten bereits eine gängige Anwendungsstruktur, die du nur noch ausfüllen musst. Verwende eine davon anstelle von `fluid-starter`, beispielsweise `wails3 init -n hello -t fluid-sidebar`:

| Vorlage | Beschreibung |
| --- | --- |
| `fluid-sidebar` | Ein Standardfenster: eine Seitenleiste mit Seiten auf dem milchglasartigen Systemhintergrund neben einem einfarbigen Inhaltsbereich |
| `fluid-tray` | Eine Anwendung im Infobereich des Systems beziehungsweise in der Menüleiste unter macOS, deren Symbol ein kleines Panel öffnet |
| `fluid-navbar` | Eine Navigationsleiste am oberen Rand über einer Seitenleiste mit Seiten und der ausgewählten Seite |
| `fluid-list-detail` | Eine Liste neben den Details des ausgewählten Eintrags mit einer verschiebbaren Trennlinie |
| `fluid-wizard` | Ein Einrichtungsassistent mit Schritten, Fortschrittsanzeige sowie „Zurück“ und „Weiter“ |
| `fluid-launcher` | Ein rahmenloser Befehlsstarter nach Art von Spotlight, den ein globales Tastenkürzel wieder einblendet |

@carousel{label="Die Layoutvorlagen, wie sie von wails3 init erstellt werden"}
@image{light="/assets/fluidui/templates/fluid-sidebar-light.webp" dark="/assets/fluidui/templates/fluid-sidebar-dark.webp" alt="Ein neues fluid-sidebar-Projekt: eine Seitenleiste mit dem Projektnamen sowie Home, Projects und Settings neben der Home-Seite"}

**`fluid-sidebar`.** Eine Seitenleiste mit Seiten neben der ausgewählten Seite.
---
@image{light="/assets/fluidui/templates/fluid-tray-light.webp" dark="/assets/fluidui/templates/fluid-tray-dark.webp" alt="Das fluid-tray-Panel: der Projektname, die bisherige Laufzeit, Schalter für Running und Notifications sowie Quit"}

**`fluid-tray`.** Das kleine Panel, das über das Taskleistensymbol geöffnet wird.
---
@image{light="/assets/fluidui/templates/fluid-navbar-light.webp" dark="/assets/fluidui/templates/fluid-navbar-dark.webp" alt="Ein neues fluid-navbar-Projekt: eine obere Leiste mit Suche, Help und einem Avatar über einer Seitenleiste mit Seiten und einer Overview mit drei Kennzahlen"}

**`fluid-navbar`.** Eine Navigationsleiste am oberen Rand über einer Seitenleiste und der Seite.
---
@image{light="/assets/fluidui/templates/fluid-list-detail-light.webp" dark="/assets/fluidui/templates/fluid-list-detail-dark.webp" alt="Ein neues fluid-list-detail-Projekt: links eine Kontaktliste und rechts die Details des ausgewählten Kontakts, dazwischen eine Trennlinie"}

**`fluid-list-detail`.** Eine Liste neben dem ausgewählten Eintrag mit einer verschiebbaren Trennlinie.
---
@image{light="/assets/fluidui/templates/fluid-wizard-light.webp" dark="/assets/fluidui/templates/fluid-wizard-dark.webp" alt="Der erste Schritt eines neuen fluid-wizard-Projekts: Schritt 1 von 4 mit Fortschrittsbalken, einer Welcome-Seite sowie den Schaltflächen Back und Next"}

**`fluid-wizard`.** Schritte mit Fortschrittsbalken sowie Back und Next.
---
@image{light="/assets/fluidui/templates/fluid-launcher-light.webp" dark="/assets/fluidui/templates/fluid-launcher-dark.webp" alt="Das fluid-launcher-Fenster: ein Suchfeld über einer Befehlsliste und ein Hinweis, dass Strg+Umschalt+Leertaste es wieder aufruft"}

**`fluid-launcher`.** Ein Befehlsstarter, der über ein globales Tastenkürzel wieder aufgerufen wird.
@end

Die README jedes Projekts beschreibt, wo sich was befindet und was du zuerst ändern solltest.

## FluidUI aktualisieren

Führe zum Aktualisieren `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` erneut aus. Der Renderer ist wie der Rest des Toolkits in der Version enthalten.

Als Nächstes: [Zustand über einen Neubau hinweg](/experimental/fluidui/rebuild-state/).
