---
title: "Einstellungen, Tutorials und der Startbildschirm"
description: "Die Einstellungen von Constructor, seine sechs Tutorials und die Möglichkeiten des Startbildschirms: zuletzt verwendete Projekte, Vorlagen und das Reparieren eines verschobenen Projekts."
slug: "experimental/constructor/settings"
sourcePath: "experimental/constructor/settings.md"
---

## Einstellungen

Öffnen Sie im Mehr-Menü (**⋯**) die Option **Einstellungen…** oder drücken Sie Strg+, (⌘, unter macOS). Änderungen werden sofort angewendet und für den nächsten Start gespeichert. **Auf Standard zurücksetzen** setzt alles zurück.

| Einstellung | Optionen |
| --- | --- |
| **Erscheinungsbild** | Digital Wales in den Farben der Wails-Marke oder Klassisch |
| **Hell oder dunkel** | Wie der Desktop, Hell oder Dunkel. Dies lässt sich auch über die Schaltfläche für das Erscheinungsbild in der oberen Leiste festlegen |
| **Markenfarbverläufe bei Hervorhebungen** | Mit Digital Wales ein oder aus |
| **Lichter** | Bis zu vier Lichtquellen für die Bedienelemente von Constructor; standardmäßig ist eine weiße Lichtquelle von oben aktiv. Klicken Sie auf eine Lichtquelle, um sie auf einem runden Feld zu positionieren und ihre Stärke und Farbe festzulegen, oder verwenden Sie **+**, um eine hinzuzufügen. |
| **Textgröße** | Kleiner, Standard, Größer oder Am größten für den gesamten Text in Constructor |
| **Oberflächenschriftart** | Inter oder eine andere auf Ihrem Computer vorhandene Schriftart; wirksam ab dem nächsten Start |
| **Bewegung reduzieren** | Deaktiviert die Animation von Bereichen, der Arbeitsflächenumschaltung und des Fortschritts |
| **Tutorials auf dem Startbildschirm** | Ein oder aus, um sie auszublenden |
| **Schriftart** und **Schriftgröße** | Die Schriftart des Editors; wirksam ab dem nächsten Start |
| **Werte neben dem Code bei angehaltener Ausführung** | Ein oder aus |
| **Werte unter dem Mauszeiger bei angehaltener Ausführung** | Ein oder aus |
| **Bei Panics anhalten** | Aus oder ein, um beim Debuggen bei einer Panic anzuhalten |
| **Goroutinen der Runtime anzeigen** | Aus oder ein, um die Goroutinen von Go selbst unter „Goroutinen“ aufzulisten |

Das Erscheinungsbild von Constructor entspricht nicht dem Ihrer Anwendung. Das Erscheinungsbild Ihrer Anwendung, Borealis oder Australis, wählen Sie beim Erstellen aus und ändern es im Inspector auf der Registerkarte **Projekt**.

## Tutorials

Sechs praktische Tutorials vermitteln die Bedienung von Constructor. Jedes verwendet ein eigenes Übungsprojekt, sodass keines Ihrer Projekte verändert wird. Zusammen dauern sie etwa 18 Minuten.

| Tutorial | Aufgabe | Dauer |
| --- | --- | --- |
| **Ihr erster Bildschirm** | Fügen Sie eine Schaltfläche hinzu, legen Sie ihre Aktion fest, verbreitern Sie sie und führen Sie Ihre App aus | 3 Minuten |
| **Mit Go verbinden** | Verbinden Sie eine Schaltfläche mit Go, schreiben Sie dafür eine Codezeile und probieren Sie sie in Ihrer App aus | 4 Minuten |
| **Sehen, was Ihre App getan hat** | Führen Sie Ihre App aus, drücken Sie darin eine Schaltfläche und finden Sie diesen Tastendruck in der Zeitleiste | 3 Minuten |
| **Zum Leben erwecken** | Fügen Sie einer Schaltfläche eine Eingangsanimation hinzu und spielen Sie sie auf der Arbeitsfläche ab. Kein Build erforderlich | 2 Minuten |
| **Eine Komponente erstellen** | Erstellen Sie ein eigenes Steuerelement, speichern Sie es in der Bibliothek und verwenden Sie es auf der Seite | 3 Minuten |
| **Veröffentlichen** | Benennen Sie Ihre App und paketieren Sie sie für andere | 3 Minuten |

Starten Sie ein Tutorial über den Startbildschirm oder im Menü über **Hilfe** › **Tutorial: <name>**. Eine Karte in der Ecke zeigt den nächsten Schritt an und wechselt automatisch weiter, sobald Sie ihn ausgeführt haben – unabhängig davon, wo Sie dies getan haben. Auf der Karte:

- **Zurück** führt zum vorherigen Schritt.
- **Schritt überspringen** fährt ohne diesen Schritt fort. Wenn spätere Schritte davon abhängen, steht dort **Für mich erledigen** und der Schritt wird ausgeführt.
- **Tutorial verlassen** schließt die Karte und speichert Ihren Fortschritt. Setzen Sie es über **Fortsetzen** auf dem Startbildschirm oder über **Tutorial fortsetzen** im Menü fort.

Nach Abschluss eines Tutorials wird das nächste angeboten. Das Übungsprojekt können Sie behalten; es befindet sich in Ihrem Benutzerordner in einem Ordner namens `Constructor tutorials`.

## Der Startbildschirm

Der Startbildschirm wird geöffnet, wenn kein Projekt geöffnet werden kann, sowie über **Startbildschirm…** im Mehr-Menü.

Beim ersten Mal werden Sie mit **Erstes Tutorial starten**, **Neues Projekt…** und **Ordner öffnen…** begrüßt; danach folgen die Tutorials und Vorlagen. Sobald Projekte vorhanden sind, erscheint zuerst **Zuletzt verwendete Projekte**, daneben die Vorlagen und Tutorials. Bei einem zuletzt verwendeten Projekt, dessen Ordner nicht mehr vorhanden ist, steht „Nicht gefunden“ und es wird **Entfernen** angeboten.

Die Vorlagen sind auf drei Registerkarten verteilt: **Startvorlagen** als Ausgangspunkt, **Layouts** und **Beispiele** fertiger Anwendungen. Jede Vorlage zeigt ein Bild ihres Fensters. Wählen Sie eine aus, um damit **Neues Projekt** zu öffnen, wie unter [Constructor öffnen](/experimental/constructor/#open-constructor) gezeigt.

### Tutorials ausblenden

Wenn Sie die Tutorials nicht möchten, klicken Sie neben ihrer Überschrift auf **Ausblenden**. Sie werden dauerhaft vom Startbildschirm entfernt. Solange die Seite geöffnet ist, können Sie sie mit **Rückgängig** zurückholen. Um sie später wieder anzuzeigen, aktivieren Sie in den Einstellungen **Tutorials auf dem Startbildschirm** oder wählen Sie im Menü **Tutorials…**. Auch wenn sie ausgeblendet sind, bleiben sie im Menü verfügbar.

### Ein verschobenes Projekt

Ein mit einer veröffentlichten `wails3` erstelltes Projekt bindet das FluidUI-Modul wie jede andere Go-Abhängigkeit ein und kann daher beliebig verschoben werden. Ein Projekt, das mit einer aus einem Wails-Arbeitsverzeichnis erstellten `wails3` angelegt wurde, wird stattdessen über eine `replace`-Zeile in seiner `go.mod` gegen dieses Arbeitsverzeichnis gebaut. Wenn Sie das Projekt oder das Arbeitsverzeichnis verschieben, verweist die Zeile ins Leere. Beim Öffnen des Projekts erscheint dann der Startbildschirm mit einem entsprechenden Hinweis. **Dieses Toolkit auswählen** schreibt die Zeile für das Arbeitsverzeichnis neu, aus dem Constructor stammt, und öffnet das Projekt. `wails3 edit
toolkit` bewirkt im Projektordner dasselbe.

## Neuigkeiten

Constructor zeigt beim ersten Start nach einer Aktualisierung die Neuerungen in FluidUI an. Um sie erneut zu lesen, wählen Sie im Menü „Mehr“ die Option **Neuigkeiten**.
