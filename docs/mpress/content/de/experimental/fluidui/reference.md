---
title: "Befehlsreferenz"
description: "Alle wails3-Befehle für FluidUI-Projekte und die Aktualisierung."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## Befehle

| Befehl | Funktion |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | Erstellt ein Projekt in Go, wie unter [Anwendung erstellen](/experimental/fluidui/#create-an-application) beschrieben. Fügen Sie `--look australis` für das andere Erscheinungsbild hinzu oder `--no-git`, um das Repository wegzulassen |
| `wails3 init -n <name> -t fluid-sidebar` | Erstellt ein Projekt aus einem Layout: `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard` oder `fluid-launcher`, wie unter [Mit einem Layout beginnen](/experimental/fluidui/#start-from-a-layout) beschrieben |
| `wails3 init -n <name> -t fluid-motion` | Erstellt die Animationstour: eine `main.go` mit jeder Art von Animation |
| `wails3 init -n <name> -t fluid-components` | Erstellt die Komponentengalerie: [jede Komponente](/experimental/fluidui/components/) live und in Go als Kopiervorlage |
| `wails3 init -n <name> -t demo-notes` | Erstellt ein Beispiel: `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery` oder `demo-settings`. Jedes enthält Beispieldaten und eine README mit Hinweisen dazu, was Sie sich ansehen sollten |
| `wails3 init -l --json` | Listet die Vorlagen als JSON auf |
| `wails3 docs` | Öffnet die Wails-Dokumentation im Browser beim Leitfaden zur ersten Anwendung |
| `wails3 dev` | Führt das Projekt wie „Run“ mit Live-Neuladen aus. Pro Projekt ist eine Ausführung möglich. Bei einer Neuerstellung bleibt der Zustand der Anwendung erhalten; `--fresh` behält nichts bei, und `n` gefolgt von der Eingabetaste startet einmal neu, ohne etwas beizubehalten: siehe [Zustand über eine Neuerstellung hinweg beibehalten](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | Erstellt die Anwendung |
| `wails3 package` | Erstellt eine `.app`, ein Installationsprogramm oder Linux-Pakete |
| `wails3 shot` | Rendert das erste Fenster ohne sichtbares Fenster nach `shot.png`: Ein reales Fenster außerhalb des Bildschirms nimmt das Bild im Anzeigemaßstab auf dem jeweils vorhandenen Grafikgerät auf. `--out`, `--dark`, `--width` und `--height` sind optional; `--view <file>` rendert eine Ansicht, ohne das Projekt auszuführen |
| `wails3 mcp` | Führt den MCP-Server des Projekts aus: 34-Werkzeuge einschließlich der Ansichtswerkzeuge und der `wails_data_*`-Werkzeuge, die dieselbe Funktion wie `wails3 edit data` erfüllen |

Die Befehle für Ansichten und Constructor finden Sie unter [Constructor-Befehle](/experimental/constructor/commands/).

## FluidUI aktualisieren

Führen Sie zum Aktualisieren `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` erneut aus. Der Renderer ist wie der Rest des Toolkits in der Version enthalten.

Weiter: [Bekannte Einschränkungen](/experimental/fluidui/what-to-expect/).
