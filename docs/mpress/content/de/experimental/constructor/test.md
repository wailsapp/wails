---
title: "Testen und debuggen"
description: "Führe deine Anwendung in Constructor aus, lies ihre Konsolenausgabe, beobachte ihren Zustand und debugge ihren Go-Code mit Haltepunkten, Einzelschritten und im Code angezeigten Werten."
slug: "experimental/constructor/test"
sourcePath: "experimental/constructor/test.md"
---

In der Phase **Test** wird deine Anwendung ausgeführt. Klicke in einer beliebigen Phase auf **Ausführen**. Constructor speichert alle ungespeicherten Änderungen, erstellt die Anwendung und öffnet sie in einem eigenen Fenster. Während sie ausgeführt wird, löst jedes Speichern einen neuen Build aus.

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Test: die Zeitleiste einer laufenden Anwendung mit einem ausgewählten Klick auf „Speichern“ sowie der daraus hervorgegangenen Aktion, Eigenschaftsänderung und dem zugehörigen Steuerelement" expand}

## Ausführen

„Ausführen“ entspricht `wails3 dev` im Projektordner. Die **Konsole** zeigt die Ausgaben an. Ihre Überschrift gibt mit „Wird gestartet…“, „Wird ausgeführt“ oder dem Grund für das Beenden den aktuellen Stand an.

- Während die Anwendung ausgeführt wird, ersetzt **Beenden** die Schaltfläche „Ausführen“.
- **Neu starten** beendet die Anwendung und startet sie mit zurückgesetztem Zustand erneut.
- **Anwendung anzeigen** unter „Test“ bringt ihr Fenster in den Vordergrund. Unter Windows hält das System es möglicherweise im Hintergrund und lässt stattdessen seine Taskleistenschaltfläche blinken.
- Es wird jeweils nur ein Befehl ausgeführt. Während „Erstellen“ oder „Paket erstellen“ ausgeführt wird, ist „Ausführen“ abgeblendet. Wenn du bei laufender Anwendung auf „Erstellen“ oder „Paket erstellen“ klickst, wirst du gefragt, ob sie zuerst beendet werden soll.
- Wenn `wails3 dev` das Projekt bereits in einem Terminal ausführt, weist die Konsole darauf hin und bietet **Beenden und ausführen** an.

Wenn deine Änderungen nicht kompiliert werden können, führt die Anwendung weiterhin den letzten erfolgreichen Build aus. Die Konsole meldet „Der letzte erfolgreich kompilierte Build wird ausgeführt“ und bietet **Datei öffnen** an, um zur Problemstelle zu springen. Unter „Code“ führt **Probleme** alle betroffenen Zeilen auf.

Wenn die Anwendung keine GPU findet, etwa in einer virtuellen Maschine, wird sie beendet und die Konsole bietet **Software-Rendering verwenden** an.

## Ausgeführte Vorgänge anzeigen

„Ausführen“ zeichnet außerdem die Vorgänge der Anwendung auf. Die **Zeitleiste** neben der Konsole stellt jeden Klick, jede Aktion und jede Eigenschaftsänderung auf einer Zeitachse dar. Für den ausgewählten Vorgang zeigt sie, was ihn ausgelöst hat und wo sich der zugehörige Code befindet. Der Bereich **Zustand** führt die benannten Eigenschaften der Anwendung auf. Du kannst sie während der Ausführung ändern. Beides wird unter [Mit der Zeitleiste debuggen](/experimental/constructor/visual-editor/#debug-with-the-timeline) und [Der Bereich „Zustand“](/experimental/constructor/visual-editor/#the-state-panel) erläutert.

Die Aufzeichnung verbleibt auf deinem Computer. Ein Produktions-Build kann keine Aufzeichnung erstellen.

## Go-Code debuggen

**Debuggen** führt die Anwendung unter [Delve](https://github.com/go-delve/delve), dem Go-Debugger, aus. Sie wird ohne Optimierungen erstellt, damit jede Variable ausgelesen werden kann. Falls Delve beim ersten Mal fehlt, bietet die Konsole **Delve installieren** an. Dadurch wird `go install github.com/go-delve/delve/cmd/dlv@latest` ausgeführt.

Um die Ausführung an einer Stelle anzuhalten, öffne die Datei unter **Code** und klicke auf eine Zeilennummer. Alternativ kannst du den Cursor in die Zeile setzen und F9 drücken. Klicke dann auf **Debuggen** oder drücke F5 und verwende die Anwendung, bis sie diese Stelle erreicht. Constructor wechselt zu „Code“, markiert die Zeile und öffnet unter dem Editor drei Bereiche:

- **Threads und Variablen**: die angehaltene Goroutine, ihr Aufrufstapel sowie ihre lokalen Variablen und Argumente. Gib einen Ausdruck in das Feld ein, um ihn auszuwerten, oder drücke die Eingabetaste, um ihn zu beobachten.
- **Goroutines**: alle Goroutines, gruppiert nach ihrem aktuellen Ort. **Goroutines der Runtime anzeigen** fügt die Go-eigenen Goroutines hinzu.
- **Haltepunkte**: alle Haltepunkte, jeweils mit einem Kontrollkästchen zum Deaktivieren und **×** zum Entfernen. Wähle einen Haltepunkt aus, um ihn an eine Bedingung zu knüpfen („Nur anhalten, wenn dies wahr ist, beispielsweise count > 3“), erst nach einer bestimmten Anzahl von Durchläufen anzuhalten oder eine Meldung zu protokollieren und die Ausführung fortzusetzen.

Während die Ausführung angehalten ist, erscheinen Werte neben dem Code. Wenn du den Mauszeiger auf einen Namen hältst, wird dessen Wert angezeigt. Unter **Einstellungen** kannst du beide Anzeigen deaktivieren.

| Taste | Funktion |
| --- | --- |
| F5 | Debuggen oder angehaltene Ausführung fortsetzen |
| Shift+F5 | Beenden |
| F6 | Anhalten |
| F9 | Haltepunkt in der Zeile des Cursors |
| F10 | Prozedurschritt |
| F11 | Einzelschritt |
| Shift+F11 | Prozedur verlassen |

**Bei Panics anhalten** in der Symbolleiste des Debuggers und unter „Einstellungen“ hält die Ausführung bei einer Panic an, bevor die Anwendung beendet wird, damit du die Ursache untersuchen kannst.

Wenn du bei angehaltener Ausführung speicherst, muss die Anwendung weiterlaufen, damit ihr Zustand erhalten bleibt. Daher sind die Haltepunkte deaktiviert, bis die neu erstellte Anwendung startet.

## Eine Größe ausprobieren

Die Fenstergröße der Anwendung wird in Design festgelegt. Öffnen Sie im Inspector die Registerkarte **Projekt** und
wählen Sie eine **Viewport-Voreinstellung** aus – von „Kompakter Desktop · 800 × 600“ über „Smartphone · 390 × 844“ bis
„Tablet · 820 × 1180“ – oder geben Sie Breite und Höhe ein. **Ausrichtung drehen** vertauscht die beiden Werte.
Fenstergrößen werden in logischen Pixeln angegeben.

Als Nächstes: [Erstellen, paketieren und signieren](/experimental/constructor/deploy/).
