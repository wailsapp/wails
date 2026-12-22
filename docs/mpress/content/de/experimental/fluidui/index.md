---
title: "FluidUI"
description: "Erstellen Sie eine native Desktopanwendung in Go ohne Web-Frontend: eine einzelne Go-Datei, von der GPU gezeichnet und für einen KI-Agenten sichtbar."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="Ein von FluidUI gezeichnetes Vertriebs-Dashboard im dunklen Theme: Kennzahlen-Kacheln, ein Liniendiagramm, ein Ringdiagramm, ein Balkendiagramm und eine Tabelle der letzten Bestellungen" expand}

*Das auf der GPU gezeichnete Beispiel `demo-dashboard`. Mit `wails3 init -n dashboard -t demo-dashboard` erstellen Sie Ihr eigenes.*

@note{type="caution" title="Experimentell"}
FluidUI ist ein optionales Experiment. Es bleibt deaktiviert, bis Sie es [aktivieren](#aktivieren). Seine APIs und Dateiformate können sich zwischen Releases ändern.

@end

Mit FluidUI erstellen Sie eine native Desktopanwendung in Go ohne Web-Frontend. Sie schreiben die gesamte Benutzeroberfläche von Hand in eine einzige Go-Datei, die GPU zeichnet sie, und ein KI-Agent kann dasselbe tun und sich sein Ergebnis ansehen.

**Dieser Leitfaden dauert etwa 15 Minuten.** Sie installieren das Toolkit, erstellen eine Anwendung, lesen deren Code Zeile für Zeile, schreiben eine Notizen-App in einer einzigen Datei, ändern ihr Erscheinungsbild, machen sie für einen Agenten sichtbar und bauen sie. Views – dieselben in einfachen Dateien beschriebenen Widgets – und [Constructor](/experimental/constructor/), der visuelle Editor dafür, sind optional und werden auf einer eigenen Seite behandelt.

## Voraussetzungen

Sie benötigen [Go 1.26](https://go.dev/dl/) oder neuer sowie Git. Go lädt selbstständig jede benötigte neuere Toolchain herunter. Der Renderer, eine gepatchte Version von Ebitengine, und der Text-Shaper sind Teil des Toolkits. Daher müssen Sie nichts Weiteres installieren oder vorbereiten. Falls Go fehlt, zeigt `wails3` dies an und nennt die Bezugsquelle. Installieren Sie es, öffnen Sie ein neues Terminal und führen Sie den Befehl erneut aus.

### Systemvoraussetzungen

Weitere Systemvoraussetzungen:

@tabs{sync-key="platform"}
[macOS]
Die Xcode Command Line Tools:

```sh
xcode-select --install
```

[Windows]
Nichts weiter. Kein C-Compiler.

[Linux]
Einen C-Compiler, `pkg-config` sowie die Entwicklungspakete für GTK 4 und WebKitGTK 6.0. Unter Ubuntu oder Debian:

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

`wails3 doctor` listet sie für Ihre Distribution auf.

GPU-Fenster benötigen GTK 4. Deshalb verweigert `wails3` bei diesen Projekten `-tags gtk3`.

@end

`wails3 build`, `wails3 dev` und Constructor bauen Ihre Projekte unter macOS und Linux wie ein Webprojekt mit cgo und unter Windows ohne cgo. Das Bauen für ein anderes System funktioniert wie bei einem Webprojekt: von macOS oder Linux aus mit Docker oder Podman und von Windows aus nur für Windows, da die Container dort nicht laufen. Die Registerkarte **Tools** in Constructor zeigt an, was fehlt.

Ein einfaches `go build` funktioniert ebenfalls.

Um ohne cgo, C-Compiler oder Entwicklungspakete zu bauen, setzen Sie `CGO_ENABLED: "0"` für jedes macOS- und Linux-Ziel in `wails.yaml`. Für Smartphones wird immer mit cgo gebaut. Daher gehört die Einstellung in die Desktopziele und nicht in die gesamte Build-Konfiguration:

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

Diese Ziele verwenden dann das reine Go-Backend, mit dem sie sich von jedem anderen System aus ohne Container bauen und paketieren lassen, einschließlich Windows. Bei einem ausgelassenen Ziel bleibt cgo aktiviert. Ein Projekt, das ein mit cgo geschriebenes Paket importiert, kann auf diese Weise nicht gebaut werden.

### Smartphones und Tablets

Wenn die Anwendung optional auch auf einem Smartphone oder Tablet laufen soll, benötigen Sie Xcode auf einem Mac oder das Android SDK, NDK und ein JDK. Siehe [Smartphones und Tablets](/experimental/fluidui/mobile/).

### Einrichtung prüfen

`wails3 doctor` zeigt an, was gefunden wurde. Führen Sie es in einem FluidUI-Projekt aus. Dort kennzeichnet es npm, das nur Webprojekte verwenden, als nicht erforderlich und berücksichtigt es nicht bei der Bereitschaftsprüfung. Außerhalb eines solchen Projekts verlangt es auch npm.

### Rechner ohne GPU

Ansichten werden von der GPU gerendert. Führen Sie diesen Befehl in einer virtuellen Windows- oder Linux-Maschine ohne GPU in jedem verwendeten Terminal aus. Andernfalls verweigert die Anwendung den Start und nennt den Grund. macOS verfügt über keinen Software-Renderer und benötigt daher eine GPU.

@tabs{sync-key="platform"}
[Windows]
In PowerShell:

```powershell
$env:WAILS_FLUIDUI_SOFTWARE = "1"
```

[Linux]
```sh
export WAILS_FLUIDUI_SOFTWARE=1
```

@end


Wenn Ihre Anwendung den Start verweigert, bietet die Konsole von Constructor dieselbe Umschaltmöglichkeit als Schaltfläche an. Eine gebaute Anwendung, die vom Desktop aus gestartet wird, bietet sie in einem Dialog an. Siehe [Bauen und paketieren](/experimental/fluidui/build/).

## Aktivieren

FluidUI ist ein Experiment. Daher lässt `wails3` es deaktiviert, bis Sie es ausdrücklich anfordern. Installieren Sie `wails3` wie gewohnt:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Sie aktivieren die Funktion, indem Sie ein Projekt aus einer FluidUI-Vorlage erstellen:

```sh
wails3 init -n myapp -t fluid-starter
```

Die Datei `wails.yaml` des Projekts weist es als FluidUI-Projekt aus (`native: true`). Daher funktionieren in diesem Ordner `wails3 build`, `wails3 dev`, `wails3 edit` und `wails3 constructor`, ohne dass Sie etwas anderes festlegen müssen. Eine mit FluidUI gebaute Anwendung läuft auf jedem Computer ganz ohne Einstellung.

`wails3 constructor` funktioniert überall, ohne dass Sie etwas festlegen müssen. Um die FluidUI-Vorlagen in `wails3 init -l` anzuzeigen, setzen Sie `WAILS_EXP_FLUIDUI`. Für Bash oder Zsh:

```sh
export WAILS_EXP_FLUIDUI=1
```

In PowerShell unter Windows:

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

Wenn Sie die Einstellung auf `0` oder `false` setzen, wird FluidUI sowohl in Projekten als auch für `wails3 mcp` deaktiviert.
`wails3 constructor` ist die Ausnahme: Damit wird FluidUI immer aktiviert. Ohne ein FluidUI-Projekt oder diese Einstellung ändert sich nichts an Ihren vorhandenen Projekten oder Ihrem bisherigen Workflow.

FluidUI-Projekte werden mit [Wake](/experimental/yaml-builds/) gebaut, demselben optional aktivierbaren Build-System. `wails3` aktiviert es für diese Projekte automatisch. Setzen Sie `WAILS_EXP_USE_WAKE` nicht selbst.

### PATH prüfen

Wenn Wails bereits installiert ist, prüfen Sie, welches `wails3` ausgeführt wird. Eine ältere Version, die in Ihrem `PATH` weiter vorn steht, kennt `constructor` oder `edit` nicht und meldet dies auch nicht: Sie gibt ihre Hilfe aus und wird beendet, als wäre alles in Ordnung. Stellen Sie den bin-Ordner von Go an den Anfang und prüfen Sie:

@tabs{sync-key="platform"}
[macOS]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

[Windows]
In PowerShell:

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
wails3 version
```

[Linux]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

@end

Wenn `wails3` nicht gefunden wird oder nicht der gerade installierten Version entspricht, wurde die Zeile `PATH` nicht auf dieses Terminal angewendet. `which -a wails3` (`where.exe wails3` in PowerShell) listet alle vorhandenen Versionen in der Reihenfolge auf, in der sie ausprobiert werden.

## Anwendung erstellen

Erstellen Sie ein Projekt:

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

### Der erste Start

Beim ersten Mal löst `wails3 init` die Go-Module auf, und beim ersten Build wird das Toolkit kompiliert. Dies dauert daher ein bis zwei Minuten. Anschließend öffnet sich ein Fenster und fragt nach Ihrem Namen. Geben Sie einen Namen ein und klicken Sie auf **Begrüßen**. Lassen Sie die Anwendung für die nächste Seite weiterlaufen.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="Die Starter-Anwendung: eine Überschrift mit der Frage nach Ihrem Namen, ein Namensfeld und eine Schaltfläche „Begrüßen“" expand}

### Projektdateien

Mit diesen Dateien werden Sie arbeiten:

| Datei | Beschreibung |
| --- | --- |
| `main.go` | Die gesamte Anwendung |
| `AGENTS.md` | Anweisungen für KI-Agenten, die am Projekt arbeiten |
| `wails.yaml`, `build/` | Wie die Anwendung gebaut und paketiert wird und welche Bilder sie verwendet |

### Projektoptionen

Das Projekt enthält ein Git-Repository und einen ersten Commit. Fügen Sie `--no-git` hinzu, um beides wegzulassen, und `--look australis`, um mit dem anderen Erscheinungsbild zu beginnen. `wails3 init -l` listet die übrigen Optionen auf. Ohne `-t` erstellt `wails3 init` das übliche Wails-Web-Frontend oder die in Ihren Wails-Standardeinstellungen gespeicherte Vorlage.

### Mit einem Layout beginnen

Auch diese Vorlagen sind `main.go`. Jede enthält bereits eine gängige Anwendungsstruktur, die Sie nur noch ausfüllen müssen. Verwenden Sie eine davon anstelle von `fluid-starter`, wie in `wails3 init -n hello -t fluid-sidebar`:

| Vorlage | Beschreibung |
| --- | --- |
| `fluid-sidebar` | Ein Standardfenster: eine Seitenleiste mit Seiten auf dem milchglasartigen Systemhintergrund neben einem einfarbigen Inhaltsbereich |
| `fluid-tray` | Eine Anwendung im Infobereich beziehungsweise unter macOS in der Menüleiste, deren Symbol ein kleines Panel öffnet |
| `fluid-navbar` | Eine Navigationsleiste am oberen Rand, darunter eine Seitenleiste mit Seiten und die ausgewählte Seite |
| `fluid-list-detail` | Eine Liste neben den Details des ausgewählten Eintrags, getrennt durch eine verschiebbare Trennlinie |
| `fluid-wizard` | Ein Einrichtungsassistent mit Schritten, Fortschrittsbalken sowie „Zurück“ und „Weiter“ |
| `fluid-launcher` | Ein rahmenloser Befehlsstarter nach Art von Spotlight, der sich mit einem globalen Tastenkürzel wieder einblenden lässt |

Die README-Datei jedes Projekts erläutert, was sich wo befindet und was Sie zuerst ändern sollten.

## Der Leitfaden

Lesen Sie ihn der Reihe nach: Jede Seite baut auf der vorherigen auf.

1. [Schnellstart](/experimental/fluidui/first-app/)
2. [Eine Notizen-App erstellen](/experimental/fluidui/notes-app/)
3. [Fenster](/experimental/fluidui/windows/)
4. [Themes und Skins](/experimental/fluidui/themes/)
5. [Screenshots und KI-Agenten](/experimental/fluidui/agents/)
6. [Erstellen und paketieren](/experimental/fluidui/build/)
7. [Smartphones und Tablets](/experimental/fluidui/mobile/)
8. [Befehlsreferenz](/experimental/fluidui/reference/) und [Komponenten](/experimental/fluidui/reference/components/)
9. [Bekannte Einschränkungen](/experimental/fluidui/what-to-expect/)

Drei Leitfäden gehen über das Tutorial hinaus: [Hintergründe](/experimental/fluidui/backgrounds/) für die Farbe, den Farbverlauf oder das Bild hinter beliebigen Elementen, [Bewegung](/experimental/fluidui/motion/), um Elemente zu animieren, sowie die [Komponentengalerie](/experimental/fluidui/components/), ein Projekt, das alle Komponenten enthält.

Als Nächstes: [Schnellstart](/experimental/fluidui/first-app/).

## Berichten Sie uns von Ihren Erfahrungen

FluidUI ist ein Experiment. Deshalb möchten wir wissen, wie es Ihnen damit ergeht. Schreiben Sie in der [Kategorie „Experiments“ in GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Geben Sie an, was Sie ausprobiert haben, was passiert ist und welche Plattform Sie verwenden. Screenshots sind hilfreich. Besonders interessiert uns, an welcher Stelle dieser Leitfaden nicht mehr funktioniert hat und was Sie erstellen wollten, aber nicht konnten.
