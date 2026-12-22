---
title: "CGO-freie Builds (purego)"
description: "macOS- und Linux-Anwendungen mit CGO_ENABLED=0 erstellen: ohne C-Toolchain und Cross-Kompilierung ohne Docker."
slug: "experimental/purego"
sourcePath: "experimental/purego.md"
---

@note{type="caution" title="Experimentelle Funktion"}
Das CGO-freie Backend muss über das Build-Tag `purego` (oder `WAILS_PUREGO=1`) explizit aktiviert werden und ist **nicht** die Standardeinstellung. Ohne dieses Tag verwenden macOS- und Linux-Builds wie bisher das cgo-Backend. Das Verhalten kann sich zwischen Releases ändern.

@end

## Was es ist

Unter macOS und Linux kommuniziert Wails normalerweise über cgo mit den UI-Bibliotheken des Systems (AppKit und WKWebView unter macOS, GTK und WebKitGTK unter Linux). Das CGO-freie Backend führt dieselben Aufrufe aus reinem Go mithilfe von [purego](https://github.com/ebitengine/purego) aus, das die Systembibliotheken zur Laufzeit lädt.

Die öffentliche Anwendungs-API bleibt unverändert. Wähle das Backend beim Erstellen des Builds aus; der Anwendungscode muss nicht geändert werden. Teste deine Anwendung vor der Verteilung auf dem Zielsystem.

Vorteile:

- **Keine C-Toolchain für die Go-Kompilierung.** Der Go-Build benötigt weder die Xcode-Befehlszeilenwerkzeuge noch `gcc` oder Linux-Entwicklungsheader. Frontend-Builds benötigen weiterhin ihre üblichen JavaScript-Werkzeuge.
- **Cross-Kompilierung ohne Docker.** Erstelle mit einfachem `go build` auf jedem Betriebssystem ein Binärprogramm für macOS oder Linux.

Windows-Builds kommen bereits ohne cgo aus und sind nicht betroffen.

## Vor der Aktivierung

Verwende eine CLI- und Framework-Version, die beide dieses Experiment enthalten. Wenn du nur die CLI aktualisierst, wird das Backend nicht zu einer älteren Framework-Abhängigkeit in der `go.mod` deiner Anwendung hinzugefügt. Führe zum Ausprobieren der Entwicklungsversion diese Befehle im Verzeichnis deiner Anwendung aus:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@master
go get github.com/wailsapp/wails/v3@master
```

Beide Befehle folgen dem veränderlichen Branch `master`. Verwende für reproduzierbare Builds denselben getesteten Commit für CLI und Framework. Befolge den [Installationsleitfaden](/getting-started/installation/) zum Einrichten der Go-Toolchain und der CLI.

Die experimentellen Backends für macOS und Linux unterstützen `amd64` und `arm64`. Bei der Cross-Kompilierung wird ein ausführbares Programm für das angeforderte Ziel erstellt; es wird nicht auf dem Build-Rechner ausgeführt. Teste es auf dem Zielbetriebssystem und der Zielarchitektur.

## Verwendung

Wähle eine der folgenden Möglichkeiten aus, um das Backend festzulegen.

### Mit der Wails-CLI

In einem mit dieser CLI-Version erzeugten Projekt verwenden `build`, `package` und `dev` das experimentelle Backend, wenn `WAILS_PUREGO` aktiviert ist. In einer POSIX-Shell:

```sh
WAILS_PUREGO=1 wails3 dev
WAILS_PUREGO=1 wails3 build
WAILS_PUREGO=1 wails3 package
```

In PowerShell:

```powershell
$env:WAILS_PUREGO = "1"
wails3 build
```

Die CLI erkennt `1`, `true`, `on` und `yes` unabhängig von Groß- und Kleinschreibung sowie umgebenden Leerzeichen. Ein leerer Wert aktiviert dieses Experiment nicht.

Alternativ kannst du das Tag an einen einzelnen Build- oder Paketierungsbefehl übergeben:

```sh
wails3 build -tags purego
wails3 package -tags purego
```

Wenn das Tag gesetzt ist, erstellen die aktualisierten Standard-Taskfiles den Build mit `CGO_ENABLED=0` und der Go-Toolchain des Hosts. So erstellst du beispielsweise unter macOS oder Windows ein ausführbares Linux-ARM64-Programm:

```sh
wails3 build -tags purego GOOS=linux ARCH=arm64
```

Ältere Projekte behalten ihre vorhandenen Taskfiles. Vergleiche benutzerdefinierte Build-Tasks mit den aktualisierten Vorlagen oder teste das Backend mit einfachem Go, ohne diese Tasks zu ändern. Die Umgebungsvariable wählt das Tag in Befehlen der Wails-CLI aus; bei einfachem `go build` muss das Tag ausdrücklich angegeben werden.

### Mit einfachem Go

Erstelle zuerst dein Frontend, damit alle von `go:embed` referenzierten Assets vorhanden sind, und kompiliere anschließend die Anwendung:

```sh
CGO_ENABLED=0 go build -tags purego,production .
```

`CGO_ENABLED=1 go build -tags purego` funktioniert ebenfalls: Das Backend ist dasselbe, cgo bleibt lediglich für den Rest deines Programms verfügbar.

Setze für einen Cross-Build zusätzlich `GOOS` und `GOARCH`:

```sh
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -tags purego,production -o myapp .
```

Wähle unter Linux den GTK3-Stack mit `-tags purego,gtk3,production` aus.

Um zum Standard-Backend zurückzukehren, entferne das Tag `purego` und hebe die Einstellung von `WAILS_PUREGO` auf (mit `unset WAILS_PUREGO` in einer POSIX-Shell oder `Remove-Item Env:WAILS_PUREGO` in PowerShell). Entferne außerdem eine explizite Einstellung von `CGO_ENABLED=0`, wenn du zum cgo-Backend für macOS oder Linux zurückkehrst.

Wenn du mit `CGO_ENABLED=0` baust, aber das Tag vergisst, wird der Build mit einer Fehlermeldung abgebrochen, die die erforderliche Korrektur nennt:

```
undefined: requires_CGO_ENABLED_1_or_build_tag_purego
```

## Laufzeitanforderungen

Die Anwendung lädt die Systembibliotheken beim Start. Daher müssen sie wie bei einem cgo-Build auf dem Zielrechner installiert sein:

| Plattform | Bibliotheken | Älteste unterstützte Version |
|---|---|---|
| macOS | AppKit, WebKit (Bestandteil des Betriebssystems) | Wie beim cgo-Backend |
| Linux (Standard) | GTK 4, WebKitGTK 6.0 | GTK 4.8, WebKitGTK 2.40 (Debian 12) |
| Linux (`gtk3`) | GTK 3, WebKit2GTK 4.1 | GTK 3.24, WebKit2GTK 2.36 (Ubuntu 22.04) |

Funktionen, die neuer als diese Mindestversionen sind, werden beim Start der Anwendung nachgeschlagen und nur verwendet, wenn die installierte Bibliothek sie bereitstellt. Dadurch läuft dasselbe Binärprogramm auf alten und neuen Systemen.

Die Anwendung verwendet weiterhin native UI-Bibliotheken und kann Systembibliotheken wie die libc unter Linux dynamisch einbinden. `CGO_ENABLED=0` bedeutet nicht, dass das ausführbare Programm vollständig statisch ist. Wenn eine erforderliche Laufzeitbibliothek fehlt, installiere den passenden GTK-/WebKit-Stack auf dem Zielsystem. Die Installation von C-Headern auf dem Build-Rechner behebt keine fehlende Laufzeitbibliothek.

## Paketierung und Signierung

Das Backend beseitigt die Anforderung einer C-Toolchain für die Kompilierung. Jedes Paketformat behält seine eigenen Anforderungen. Insbesondere macht die Auswahl von `purego` die vorhandenen AppImage-Bereitstellungswerkzeuge nicht plattformübergreifend nutzbar. Siehe [Linux-Paketierung](/guides/build/linux/).

Für macOS-Anwendungen, die per Cross-Build erstellt wurden, sind vor der Verteilung weiterhin die entsprechende Signierung und Notarisierung erforderlich. Windows-Installationsprogramme benötigen weiterhin ihre Installationswerkzeuge. Siehe [macOS-Paketierung](/guides/build/macos/) und [Windows-Paketierung](/guides/build/windows/). Bei Abhängigkeiten, die cgo verwenden, erfordert `CGO_ENABLED=1` außerdem einen C-Compiler sowie alle Header oder Bibliotheken für das Ziel. Die Auswahl des Pure-Go-Backends von Wails hebt die Anforderungen dieser Abhängigkeiten nicht auf.

## Validierung

Prüfungen der generierten Bindings und `puregocheck` untersuchen native Symbole, Schutzmechanismen für optionale Versionen und die Backend-Abdeckung. Der Linux-Paritätsworkflow testet GTK4 und GTK3 mit beiden Backends, einschließlich Asset-Anfragen, binärer Anfragekörper und nativer Weiterleitung; außerdem kompiliert er Linux-ARM64-Ziele über Cross-Kompilierung. Cross-Kompilierungsprüfungen bestätigen, dass sich der Code erstellen lässt, während Laufzeitprüfungen die auf dem Testrechner installierten nativen Bibliotheken testen.

Der [Backend-Testleitfaden](https://github.com/wailsapp/wails/blob/master/v3/TESTING.md) beschreibt die Paritätsprüfungen und End-to-End-Eingabetests. Unterscheide beim Melden eines Problems zwischen einem Kompilierungsfehler und einem Laufzeit- oder Paketierungsfehler.

## Bekannte Unterschiede

- **Menükürzel unter Linux werden auf Anwendungsebene registriert.** Weise verschiedenen Menüs keine miteinander in Konflikt stehenden Kürzel zu. Wenn du das Menü eines Fensters mit `SetMenu(nil)` ausdrücklich entfernst, können die entfernten Menükürzel in diesem Fenster ebenfalls nicht mehr ausgelöst werden; andere Fenster behalten ihre Menüs und Kürzel.
- **Dialogfelder zum Öffnen und Speichern unter macOS** werden wie bei cgo in einem separaten Systemprozess ausgeführt; die Tests prüfen, ob sie sich ordnungsgemäß öffnen und abbrechen lassen.

Hast du noch etwas gefunden? Bitte teile es uns mit.

## Feedback

Berichten Sie uns im Thread **CGO-freie Builds** unter [Experimente](https://github.com/wailsapp/wails/discussions/categories/experiments), wie es gelaufen ist: welches Betriebssystem und welche Version Sie verwenden, wie Sie den Build erstellt haben und was funktioniert hat oder nicht. Am hilfreichsten ist für uns ein Fehlerfall zusammen mit der Ausgabe von `wails3 doctor`.
