---
title: "Erstellen und paketieren"
description: "Eine Anwendung für Ihren Computer erstellen und paketieren sowie auf einem Computer ohne GPU ausführen."
slug: "experimental/fluidui/build"
sourcePath: "experimental/fluidui/build.md"
---

Führen Sie Folgendes aus:

```sh
wails3 build
```

Die Anwendung befindet sich in `bin/`. Sie benötigt keine weiteren Dateien und überwacht keine Änderungen.

## Anwendung paketieren

Um sie weiterzugeben, führen Sie Folgendes aus:

```sh
wails3 package
```

Dadurch werden unter macOS ein `.app` und ein `.dmg`, unter Windows `.exe` und ein Installationsprogramm sowie unter Linux das Programm mit Paketen für `.deb`, `.rpm`, Arch und AppImage erstellt – alle in `bin/`. `.app` und `.dmg` übernehmen den Produktnamen des Projekts. Pakete, die dieser Computer nicht erstellen kann, werden unter Angabe des Grundes übersprungen; die übrigen werden dennoch erstellt. Das Installationsprogramm wird in Go erstellt. NSIS wird nur benötigt, wenn das Projekt Funktionen verlangt, die ausschließlich NSIS bietet, etwa ein eigenes Installationsskript. Ein AppImage kann nur unter Linux erstellt werden.

### Paketformate auswählen

Ihr Code, Ihre Ansichten, Bilder und Themes werden in die Anwendung kompiliert, daher müssen keine Dateien ausgewählt werden. In `wails.yaml` können Sie jedoch auswählen, worin die Anwendung verpackt wird:

```yaml
darwin:
  formats: [dmg]
windows:
  formats: [nsis]
linux:
  formats: [deb, rpm, archlinux, appimage]
```

Wenn Sie ein Format entfernen, erstellt `wails3 package` es nicht. `.app`, `.exe` und das Programm werden immer erstellt. Jeder Computer liest seine eigene Liste.

## Smartphones und Tablets

Dasselbe Projekt lässt sich für iOS und Android erstellen: `wails3 build --targets ios/arm64` erstellt `bin/<product_name>-ios.app` für den iOS-Simulator und `wails3 build --targets android/arm64` ein AAB für Google Play. Welche Voraussetzungen jeweils gelten und wie Sie eine solche Anwendung ausführen und signieren, erfahren Sie unter [Smartphones und Tablets](/experimental/fluidui/mobile/).

## Symbole und der Build

`build/appicon.png` ist auf jeder Plattform das Symbol der Anwendung. Ersetzen Sie es, damit der nächste `wails3 package`-Vorgang das neue Symbol verwendet. Ein quadratisches Bild mit 1024 × 1024 eignet sich am besten. Das Fenster des Datenträgerabbilds zeigt `build/darwin/dmg-background.png` mit 540 × 380. Anfänglich ist dort das Wails-Bild hinterlegt; ersetzen Sie es daher ebenfalls, bevor Sie die Anwendung weitergeben.

### Wake und Build-Pläne

Ein natives Projekt wird mit Wake, der Build-Engine von Wails, erstellt. Dafür wird lediglich `project.native: true` in `wails.yaml` benötigt. `wails3 build --plan` gibt aus, was ein Build tun würde, ohne es tatsächlich auszuführen. Die von einem Build erzeugten Dateien werden in `.wails/` gespeichert, das nicht in Git enthalten ist.

## Auf einem Computer ohne GPU

Eine erstellte Anwendung verweigert die Verwendung eines Software-Renderers, sofern dies nicht ausdrücklich erlaubt wurde. Sie schreibt den Grund sofort nach stderr – unabhängig davon, wohin stderr geleitet wird – und wird mit dem Status 1 beendet. Mit `WAILS_FLUIDUI_SOFTWARE=1` darf sie dieses eine Mal ausgeführt werden.

### Der Dialog für Software-Rendering

Wird die Anwendung über einen Dateimanager gestartet, wo stderr nicht gelesen werden kann, fragt sie zusätzlich in einem Dialog nach: **Software-Rendering verwenden** startet sie erneut. Diese Auswahl wird für die betreffende Anwendung in `Wails/software-rendering` in Ihrem Benutzerkonfigurationsordner gespeichert. Löschen Sie dort die Datei, damit die Frage erneut angezeigt wird. Die Auswahl erlaubt lediglich die Verwendung eines Softwaregeräts. Verfügt der Computer über eine GPU, verwendet die Anwendung diese GPU. Es wird kein Dialog angezeigt, wenn stderr ein Terminal, eine Pipe oder eine Datei ist, wenn `CI` oder `SSH_CONNECTION` gesetzt ist oder wenn kein Display verfügbar ist. SIGTERM oder SIGINT beendet eine Anwendung, die auf eine Antwort wartet. Unter Windows gibt eine aus PowerShell gestartete erstellte Anwendung den Grund erst nach der Eingabeaufforderung aus, und PowerShell erkennt ihren Exitstatus nicht. macOS bietet keinen Software-Renderer.

Als Nächstes: [Smartphones und Tablets](/experimental/fluidui/mobile/).
