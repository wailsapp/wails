---
title: "Bekannte Einschränkungen"
description: "Was FluidUI derzeit noch nicht unterstützt."
slug: "experimental/fluidui/what-to-expect"
sourcePath: "experimental/fluidui/what-to-expect.md"
---

FluidUI ist ein Experiment, und seine Dateiformate können sich ändern.

## Einschränkungen bei Bearbeitung und Toolkit

- **Listen in Go:** Die Zeilen von `fluidui.List` und `fluidui.TableOf` sind alle gleich hoch, und zwar so hoch wie die bisher höchste angezeigte Zeile.
- **Kombinieren:** Constructor stellt ein Go-Element als Platzhalter dar und bearbeitet keine in Go erstellte Benutzeroberfläche. Nach dem Auswerfen gibt es keinen Weg zurück.
- **Benutzerdefiniertes Zeichnen:** Komponenten kombinieren vorhandene Steuerelemente. Für eigene Darstellungen sind `Widget` und `Renderer` öffentlich, aber noch nicht stabil.
- **Neuer Zustand erfordert Go:** Eine Komponente kann Eigenschaften verwenden, die Ihre Anwendung bereits besitzt. Eine neue Eigenschaft erfordert jedoch eine Änderung am Go-Code und einen erneuten Build.

## Linux-Desktops

- **Linux ohne Desktop-Sitzung:** Wenn nichts das Desktop-Portal starten kann, etwa über SSH oder auf einem reinen X-Server, wartet GTK ungefähr 25 Sekunden darauf. Daher benötigen Constructor und jeder Start einer Anwendung entsprechend lange zum Öffnen. Ein Desktop startet das Portal, sodass beide innerhalb weniger Sekunden geöffnet werden.
- **Transluzente Fenster unter Linux:** Der Desktop zeichnet den Bereich hinter einem transluzenten Fenster nur dann weich, wenn der Compositor dies unterstützt. Beobachtet haben wir dies unter KDE Plasma 6.8 mit GTK 4.24. Andernorts, etwa unter GNOME oder in einer X11-Sitzung, ist eine Seitenleiste in einem solchen Fenster lediglich getönt und lässt den Desktop ohne Weichzeichnung durchscheinen. macOS zeigt seinen Milchglaseffekt und Windows 11 seinen Mica-Effekt. Siehe [Darstellung eines Fensters](/experimental/fluidui/windows/#how-a-window-looks).
- **Taskleistensymbole unter GNOME:** Ohne die AppIndicator-Erweiterung zeigt GNOME keine Taskleistensymbole an. Daher erscheint das Symbol der Vorlage `fluid-tray` dort erst, nachdem die Erweiterung installiert wurde. KDE zeigt die Symbole unverändert an.
- **Globale Tastenkürzel unter Wayland:** Der Desktop kann ein von `app.GlobalShortcut` registriertes Tastenkürzel ablehnen, das funktionieren soll, während eine andere Anwendung den Fokus besitzt. Dies meldet er erst nach dem Start der Anwendung über `ErrorHandler`. Unter `wails3 dev` auf KDE wird es mit „Eine App-ID ist erforderlich“ abgelehnt. Die Vorlage `fluid-launcher` erkennt dies; Esc beendet sie dann, anstatt sie auszublenden. So bleibt sie nie ohne Rückkehrmöglichkeit verborgen.
- **NVIDIA-Grafik:** Mit dem NVIDIA-Treiber fordert eine FluidUI-Anwendung von GTK dessen OpenGL-Renderer an, weil der Vulkan-Renderer von GTK unter Wayland die Bildrate eines großen Fensters halbiert. Ist `GSK_RENDERER` beim Start der Anwendung bereits gesetzt, bleibt die Einstellung unverändert. Mit `GSK_RENDERER=vulkan` entscheidet GTK wieder selbst.

## Views, Smartphones und Tablets

- **`dropzone` und `database-form`:** Diese funktionieren noch nicht in einer View und werden daher von der Library nicht angeboten.
- **Smartphones und Tablets:** Auf einem Android-Gerät wurde noch nichts ausgeführt. Auf einem iPhone wurden bislang nur die Texteingabe und Installation erprobt: Es wurde noch nicht beobachtet, dass eine dort installierte Anwendung startet, und das Freihalten eines Feldes von der Tastatur wurde darauf noch nicht ausgeführt. Beim Drehen eines Android-Geräts geht die Auswahl eines Feldes verloren, und das Rückgängigmachen erfolgt dort buchstabenweise. Bei einem über anderen Fenstern schwebenden iPad-Fenster bleibt der Text der Statusleiste weiß. Nur das erste Fenster wird angezeigt, und eine System-Webview innerhalb eines FluidUI-Fensters wird noch nicht angezeigt. Siehe [Smartphones und Tablets](/experimental/fluidui/mobile/).

## Signieren unter macOS

- **Signieren:** `wails3 package` signiert eine macOS-App ad hoc. Sie lässt sich auf Ihrem eigenen Mac ausführen. Personen, denen Sie die App senden, sehen jedoch ein Dialogfenster mit dem Titel „Nicht geöffnet“. Darin steht, dass Apple die App nicht überprüfen konnte, und es bietet nur **In den Papierkorb bewegen** und **Fertig** an. Unter Systemeinstellungen > Datenschutz & Sicherheit wird die App anschließend mit der Schaltfläche **Dennoch öffnen** aufgeführt. Wir haben gesehen, dass diese angeboten wird, aber nicht überprüft, ob die App durch Betätigen der Schaltfläche geöffnet wird. Die eigentliche Lösung besteht aus einem Developer-ID-Zertifikat und einer Beglaubigung: Tragen Sie diese unter `signing` und `notarization` im Block `darwin` von `wails.yaml` ein und führen Sie anschließend `wails3 sign` aus.

## GNOME unter Wayland

- **Ein verdecktes Fenster wird nicht mehr gezeichnet.** GNOME fordert von einem vollständig verdeckten Fenster keine neuen Frames mehr an. Daher kann ein MCP-Automatisierungswerkzeug, das einen Frame benötigt, beispielsweise für einen Screenshot, nicht ausgeführt werden, solange ein anderes Fenster das Anwendungsfenster verdeckt. Legen Sie es zuerst frei.
- **`raise_window` kann ein Fenster nicht in den Vordergrund bringen.** Der Schutz von GNOME vor Fokusdiebstahl lehnt eine Anforderung der Anwendung selbst ab. Das Fenster bleibt daher an seiner aktuellen Position.
- **Die Zwischenablage ist auf die Sitzung beschränkt.** Bei der MCP-Automatisierung verbleiben Inhalte, die ein Werkzeug kopiert oder einfügt, standardmäßig innerhalb der Sitzung und wirken sich nicht auf die Zwischenablage des Desktops aus.

## Ältere Projekte

### Taskfile und Build-Dateien

Ein Projekt, das erstellt wurde, bevor native Projekte Wake verwendeten, besitzt ein `Taskfile.yml` und `build/config.yml` und wird weiterhin damit gebaut: Build, Package, Run und die Seite Deploy funktionieren nach wie vor, und ein Projekt wird niemals ohne Aufforderung migriert. Diese Dateien aktualisieren sich nicht selbst. Wenn sich eine Task daher anders verhält als in diesem Leitfaden, vergleichen Sie die Dateien mit den früheren Dateien von `wails3 init`.

`wails3 migrate`, das nur vorhanden ist, wenn `WAILS_EXP_USE_WAKE=1` festgelegt ist, migriert ein solches Projekt noch nicht: Es behandelt das native Taskfile als angepasst und weist Sie an, es beizubehalten.
Um ein Projekt manuell zu migrieren, erstellen Sie mit `wails3 init` ein neues Projekt. Kopieren Sie anschließend `main.go`, `views/` und Ihre Bilder sowie Ihren Namen und Ihre Version hinein.

Weiter: [Hintergründe](/experimental/fluidui/backgrounds/).
