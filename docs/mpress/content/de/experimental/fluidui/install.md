---
title: "Installation"
description: "Installieren Sie Go und wails3, aktivieren Sie FluidUI und prüfen Sie unter macOS, Windows oder Linux, ob Ihr Computer FluidUI ausführen kann."
slug: "experimental/fluidui/install"
sourcePath: "experimental/fluidui/install.md"
---

Auf dieser Seite bereiten Sie Ihren Computer vor. Anschließend kann `wails3` ein FluidUI-Projekt erstellen und ausführen.

## Voraussetzungen

Sie benötigen [Go 1.26](https://go.dev/dl/) oder neuer sowie Git. Der Renderer und die Textformungs-Engine sind Teil des Toolkits; dafür müssen Sie nichts weiter herunterladen.

Ihr System benötigt außerdem Folgendes:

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

Bei einer anderen Distribution listet `wails3 doctor` diese Pakete auf, sobald `wails3` installiert ist.

FluidUI-Fenster benötigen GTK 4. Deshalb lehnt `wails3` in FluidUI-Projekten `-tags gtk3` ab.

@end

Wenn die Anwendung optional auch auf einem Smartphone oder Tablet ausgeführt werden soll, finden Sie die zusätzlichen Voraussetzungen unter [Smartphones und Tablets](/experimental/fluidui/mobile/).

## Go und wails3 installieren

Installieren Sie [Go](https://go.dev/dl/), öffnen Sie ein neues Terminal und prüfen Sie die Installation:

```sh
go version
```

Installieren Sie anschließend den Befehl `wails3`:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Go legt ihn im Ordner `bin` Ihres `GOPATH` ab. Dieser Ordner muss in Ihrem `PATH` enthalten sein. Wenn Ihr Terminal `wails3` nicht findet, lesen Sie [PATH prüfen](#path-prfen).

## FluidUI aktivieren

FluidUI ist experimentell. Deshalb bietet `wails3` FluidUI erst an, wenn Sie es anfordern. Das Erstellen eines Projekts aus einer FluidUI-Vorlage gilt als solche Anforderung:

```sh
wails3 init -n myapp -t fluid-starter
```

Die Datei `wails.yaml` des Projekts weist es als FluidUI-Projekt aus (`native: true`). Daher müssen Sie in diesem Ordner nichts weiter festlegen. Die erstellte Anwendung wird auf einem Computer ganz ohne entsprechende Einstellung ausgeführt.

Damit die FluidUI-Vorlagen auch in `wails3 init -l` angezeigt werden, setzen Sie `WAILS_EXP_FLUIDUI`:

@tabs{sync-key="platform"}
[macOS]
```sh
export WAILS_EXP_FLUIDUI=1
```

[Windows]
In PowerShell:

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

[Linux]
```sh
export WAILS_EXP_FLUIDUI=1
```

@end

`wails3 constructor` und `wails3 mcp` aktivieren FluidUI selbstständig. Wenn Sie die Variable auf `0` oder `false` setzen, wird FluidUI sowohl in FluidUI-Projekten als auch für `wails3 mcp` deaktiviert. Die Ausnahme ist `wails3 constructor`: Dieser Befehl aktiviert FluidUI immer. Ihre Webprojekte ändern sich nicht.

FluidUI-Projekte werden mit [Wake](/experimental/yaml-builds/) erstellt, einem optionalen Build-System. `wails3` aktiviert es für diese Projekte, sodass Sie `WAILS_EXP_USE_WAKE` nicht selbst festlegen müssen.

## Einrichtung prüfen

Nachdem `wails3` installiert ist, lassen Sie den Befehl prüfen, was er findet:

```sh
wails3 doctor
```

Innerhalb eines FluidUI-Projekts kennzeichnet der Befehl npm als nicht erforderlich, da es nur von Webprojekten verwendet wird. Wenn Sie ihn an anderer Stelle ausführen, verlangt er auch npm. FluidUI benötigt npm nicht.

## Computer ohne GPU

FluidUI zeichnet mithilfe der GPU. Aktivieren Sie in einer virtuellen Windows- oder Linux-Maschine ohne GPU in jedem verwendeten Terminal das Software-Rendering. Andernfalls verweigert die Anwendung den Start und nennt den Grund. Für macOS gibt es keinen Software-Renderer, daher ist dort eine GPU erforderlich.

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

Wenn Ihre Anwendung den Start verweigert, bietet Constructor's Console dieselbe Option als Schaltfläche an. Eine über den Desktop gestartete, erstellte Anwendung bietet sie in einem Dialog an. Weitere Informationen finden Sie unter [Erstellen und paketieren](/experimental/fluidui/build/).

## PATH prüfen

Wenn Wails bereits installiert war, prüfen Sie, welches `wails3` ausgeführt wird. Eine ältere Version, die in Ihrem `PATH` weiter vorne steht, kennt `constructor` oder `edit` nicht und weist auch nicht darauf hin: Sie gibt ihre Hilfe aus und wird beendet, als wäre alles in Ordnung. Stellen Sie den Ordner `bin` von Go an die erste Stelle und prüfen Sie:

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

Wenn `wails3` nicht gefunden wird oder nicht die gerade installierte Version ist, wurde die Zeile für `PATH` nicht auf dieses Terminal angewendet. `which -a wails3` (`where.exe wails3` in PowerShell) listet alle vorhandenen Versionen in der Reihenfolge auf, in der sie ausprobiert werden.

## Cgo und Cross-Kompilierung

Sie können diesen Abschnitt überspringen, bis Sie für ein anderes System kompilieren möchten.

`wails3 build`, `wails3 dev` und Constructor erstellen Ihr Projekt unter macOS und Linux mit cgo, wie bei einem Webprojekt, und unter Windows ohne cgo. Auch ein einfacher Aufruf von `go build` funktioniert. Das Erstellen für ein anderes System funktioniert wie bei einem Webprojekt: unter macOS oder Linux mit Docker oder Podman und unter Windows nur für Windows, da die Container dort nicht ausgeführt werden. Auf der Registerkarte **Tools** von Constructor wird angezeigt, was fehlt.

Um ohne cgo, C-Compiler oder Entwicklungspakete zu kompilieren, setzen Sie für jedes macOS- und Linux-Ziel in `wails.yaml` die Option `CGO_ENABLED: "0"`. Für Smartphones wird immer mit cgo kompiliert. Daher gehört die Option zu den Desktop-Zielen und nicht zum gesamten Build:

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

Diese Ziele verwenden dann das reine Go-Backend. Damit lassen sie sich von jedem anderen System aus, einschließlich Windows, ohne Container erstellen und paketieren. Für ein ausgelassenes Ziel bleibt cgo aktiviert. Ein Projekt, das ein mit cgo geschriebenes Paket importiert, kann auf diese Weise nicht erstellt werden.

Weiter: [Schnellstart](/experimental/fluidui/first-app/).
