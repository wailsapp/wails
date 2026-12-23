---
title: "Das Constructor-Fenster"
description: "Eine Übersicht über das Constructor-Fenster: die obere Leiste, die vier Phasen und ihre Bereiche, das Andocken und Ausblenden von Bereichen sowie alle Tastenkürzel."
slug: "experimental/constructor/window"
sourcePath: "experimental/constructor/window.md"
---

Diese Seite bietet eine Übersicht über das Constructor-Fenster, in der Sie nachschlagen können, wo sich etwas befindet. [Den Editor verwenden](/experimental/constructor/visual-editor/) führt Sie bei geöffnetem Projekt durch das Fenster.

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Entwurf: links die Bibliothek mit Komponenten, in der Mitte die Arbeitsfläche mit der Ansicht und deren Verknüpfungen und rechts der Inspektor" expand}

## Die obere Leiste

Die obere Leiste ist zugleich die Titelleiste des Fensters. Ziehen Sie an einer freien Stelle, um das Fenster zu verschieben.

- **Das Menü.** Unter Windows und Linux öffnet die Schaltfläche am linken Ende das Anwendungsmenü mit Datei, Bearbeiten, Ansicht und Hilfe. Unter macOS befinden sich diese Einträge in der Menüleiste des Systems.
- **Die Phasen** in der Mitte: Entwurf, Code, Test und Bereitstellung. Ein farbiger Punkt an einer Phase zeigt Folgendes an:
  - Entwurf: nicht gespeicherte Änderungen.
  - Code: Rot, wenn das Projekt nicht kompiliert wird; Gelb, wenn Code nicht gespeichert ist.
  - Test: Grün, während die Anwendung ausgeführt wird.
  - Bereitstellung: Gelb, während ein Build- oder Paketvorgang läuft.

  Eine fünfte Phase, **Komponente**, wird angezeigt, solange eine Komponente geöffnet ist. Ein Projekt, das nur ein `constructor.json` ohne Go ist, hat lediglich die Phase Entwurf.
- **Die Fensterauswahl** neben der Marke, wenn das Projekt mehr als ein Fenster enthält.
- **Rechts**, von links nach rechts:
  - **Ausführen**; während die Anwendung ausgeführt wird, wird daraus **Beenden**.
  - **Debuggen**, solange nichts ausgeführt wird, außer in „Bereitstellen“.
  - **Neu starten**, während die Anwendung ausgeführt wird, außer in „Bereitstellen“. Dort wird sie beendet und mit zurückgesetztem Zustand erneut gestartet.
  - In der Phase Test: **Anwendung anzeigen**. Dadurch wird das Fenster der laufenden Anwendung in den Vordergrund gebracht.
  - **Alles speichern**; ist abgeblendet, wenn nichts zu speichern ist.
  - **Darstellung**: System, Hell oder Dunkel.
  - **Mehr** (**⋯**): Projekt…, Einstellungen…, Startbildschirm…, Layout zurücksetzen, die Tutorials und Neuigkeiten.

Beim Wechsel zu einer Phase wird ein Hinweis angezeigt, etwa „Ziehen Sie Komponenten in Ihr Fenster · Doppelklicken Sie auf Text, um ihn zu ändern · Klicken Sie mit der rechten Maustaste für weitere Optionen“ in der Phase Entwurf.

## Die Phasen und ihre Bereiche

| Phase | Bereiche | Zweck |
| --- | --- | --- |
| **Entwurf** | Bibliothek, Arbeitsfläche, Inspektor | Ansichten anordnen. Ziehen Sie Elemente aus der Bibliothek, wählen Sie sie auf der Arbeitsfläche aus und ändern Sie sie im Inspektor |
| **Code** | Dateien, Editor, Probleme | Go. Beim Debuggen werden die Bereiche des Debuggers und die Konsole dem Bereich Probleme hinzugefügt |
| **Test** | Konsole, Zeitleiste, Zustand | Die laufende Anwendung: ihre Ausgabe, ihre ausgeführten Aktionen und ihre aktuellen Eigenschaften |
| **Bereitstellung** | Bereitstellung, Pipeline, Konsole; bei geöffnetem Bereich Ziele anstelle der letzten beiden | Anwendung benennen, erstellen, paketieren und signieren |
| **Komponente** | Bibliothek, Arbeitsfläche, Komponente, Inspektor | Eine einzelne Komponente |

### Inhalt der einzelnen Bereiche

Die einzelnen Bereiche enthalten Folgendes:

- **Bibliothek**: die Komponenten, die Sie auf die Arbeitsfläche ziehen können, sowie ein Suchfeld und **Neue Komponente…**. Über das Dropdown-Menü wechseln Sie zu **Ebenen**, der Baumstruktur der Seite.
- **Arbeitsfläche**: die Ansicht mit Rückgängig, Wiederholen, Zoom und **Vorschau**, in der Sie die Bedienoberfläche so ausprobieren können, wie sie später funktioniert. **Verbindungen** zeigt, womit jedes Steuerelement in Go verknüpft ist. Klicken Sie mit der rechten Maustaste auf ein Steuerelement, um Ausschneiden, Kopieren, Einfügen, Duplizieren, Nach vorn verschieben, Nach hinten verschieben, Löschen oder **Komponente erstellen…** auszuwählen.
- **Inspektor**: **Eigenschaften**, **Stil** und **Bewegung** des ausgewählten Steuerelements, die Registerkarte **Projekt** für Erscheinungsbild und Design sowie **Verlauf**.
- **Dateien**: die Dateien des Projekts. Doppelklicken Sie auf eine Datei, um sie im Editor zu öffnen. Über das Dropdown-Menü wechseln Sie zu **Projekt**.
- **Editor**: Go-Dateien in Registerkarten, mit Vervollständigung und Suche.
- **Probleme**: eine Tabelle der Kompilierungsfehler mit der jeweiligen Datei und Zeile. Klicken Sie auf eine Zeile, um die entsprechende Stelle zu öffnen.
- **Konsole**: die Ausgabe von Ausführen, Erstellen und Paketieren, mit **Leeren** und **Kopieren**. Harmlose Warnungen von GTK und GLib werden hinter einer Schaltfläche eingeklappt.
- **Zeitleiste** und **Zustand**: siehe [Testen und Debuggen](/experimental/constructor/test/).
- **Threads und Variablen**, **Goroutinen** und **Haltepunkte**: die Bereiche des Debuggers, ebenfalls beschrieben unter [Testen und Debuggen](/experimental/constructor/test/).
- **Bereitstellung**, **Pipeline** und **Ziele**: siehe [Erstellen, paketieren und signieren](/experimental/constructor/deploy/).

## Bereiche anordnen

Jede Phase behält ihre eigene Anordnung bei. Ein Projekt wird in der Phase geöffnet, in der Sie es verlassen haben.

- Ziehen Sie eine Registerkarte in eine andere Gruppe, um sie dorthin zu verschieben, oder an den Rand einer Gruppe, um diese zu teilen.
- Mit **×** schließen Sie eine Registerkarte. Die Schaltfläche für die Registerkartenliste der Gruppe, **Registerkarte erneut öffnen…**, führt die geöffneten Registerkarten auf und stellt geschlossene wieder her.
- Über das Menü einer Gruppe kannst du sie schwebend anzeigen, maximieren (Ctrl+Shift+Enter, ⌘⇧Enter unter macOS) oder auf **Automatisch ausblenden** setzen, sodass sie zu einer Leiste eingeklappt wird, bis du sie benötigst. Mit Escape blendest du eine ausgeklappte Leiste wieder aus und beendest die maximierte Ansicht einer Gruppe.
- **Layout zurücksetzen** im Menü Mehr setzt die aktuelle Phase auf ihr ursprüngliches Layout zurück.

## Wo Constructor Daten speichert

Daten, die Ihnen und nicht einem Projekt gehören, speichert Constructor in einem eigenen Ordner. Darin gilt:

- `settings.json` enthält Ihre Einstellungen.
- `panels.json` enthält das Layout jeder Phase.
- `recent-projects.json` enthält die Liste des Startbildschirms.
- `tour.json` speichert Ihren Fortschritt in den Tutorials.
- `agent-token` speichert den Schlüssel, mit dem ein Coding-Agent auf Constructor zugreift und den nur Sie lesen können.

### Ordnerpfade

@tabs{sync-key="platform"}
[macOS]
`~/Library/Application Support/FluidUI/Constructor`

[Windows]
`%AppData%\FluidUI\Constructor`

[Linux]
`~/.config/FluidUI/Constructor` oder unter `$XDG_CONFIG_HOME`, falls festgelegt.

@end

### Anderen Ordner verwenden

Legen Sie `WAILS_CONSTRUCTOR_STATE` auf einen eigenen Ordner fest, um stattdessen diesen zu verwenden, beispielsweise um etwas auszuprobieren, ohne Ihren Startbildschirm zu verändern.

## Tastenkombinationen

@tabs{sync-key="platform"}
[macOS]
| Tasten | Funktion |
| --- | --- |
| ⌘1, ⌘2, ⌘3, ⌘4 | Design, Code, Test, Deploy. ⌘5 öffnet Component, solange eine Komponente geöffnet ist |
| ⌘S | Alles speichern |
| ⌘O | Projekt… |
| ⌘, | Einstellungen… |
| ⌘Z, ⌘⇧Z | Rückgängig, wiederholen. In einem Textfeld die feldinternen Befehle |
| ⌘C, ⌘X, ⌘V | Komponenten auf der Zeichenfläche oder in Layers kopieren, ausschneiden und einfügen |
| ⌘D | Ausgewählte Komponente duplizieren |
| Delete | Ausgewählte Komponente löschen |
| ⌥↑, ⌥↓ | Ausgewählte Komponente nach vorn oder hinten verschieben |
| Pfeiltasten | Entlang der Richtung des übergeordneten Elements verschieben: in einer Zeile nach links und rechts, in einer Spalte nach oben und unten |
| Leertaste gedrückt halten | Zeichenfläche verschieben |
| ⌘0, ⌘⇧0 | Passend zoomen, Originalgröße |
| ⌘=, ⌘- | Vergrößern, verkleinern |
| ⌘F | In der geöffneten Datei suchen. Mit ⌘G und ⌘⇧G zum nächsten bzw. vorherigen Treffer wechseln |
| Control-Space | Vervollständigungsvorschläge im Editor anfordern |
| F5 | Debuggen oder nach einer Unterbrechung fortsetzen |
| ⇧F5 | Debuggen beenden |
| F6 | Unterbrechen |
| F9 | In Code einen Haltepunkt in der Zeile des Cursors setzen |
| F10, F11, ⇧F11 | Prozedurschritt, Einzelschritt, Rücksprung |
| ⌘⌃F | Vollbild |
| Escape | Ziehen, Größenänderung, Bearbeitung oder Vervollständigungsliste abbrechen |

[Windows]
| Tasten | Funktion |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | Design, Code, Test, Deploy. Ctrl+5 öffnet Component, solange eine Komponente geöffnet ist |
| Ctrl+S | Alles speichern |
| Ctrl+O | Projekt… |
| Ctrl+, | Einstellungen… |
| Ctrl+Z, Ctrl+Shift+Z oder Ctrl+Y | Rückgängig, wiederholen. In einem Textfeld die feldinternen Befehle |
| Ctrl+C, Ctrl+X, Ctrl+V | Komponenten auf der Zeichenfläche oder in Layers kopieren, ausschneiden und einfügen |
| Ctrl+D | Ausgewählte Komponente duplizieren |
| Delete oder Backspace | Ausgewählte Komponente löschen |
| Alt+Up, Alt+Down | Ausgewählte Komponente nach vorn oder hinten verschieben |
| Pfeiltasten | Entlang der Richtung des übergeordneten Elements verschieben: in einer Zeile nach links und rechts, in einer Spalte nach oben und unten |
| Leertaste gedrückt halten | Zeichenfläche verschieben |
| Ctrl+0, Ctrl+Shift+0 | Passend zoomen, Originalgröße |
| Ctrl+=, Ctrl+- | Vergrößern, verkleinern |
| Ctrl+F | In der geöffneten Datei suchen. Mit Ctrl+G und Ctrl+Shift+G zum nächsten bzw. vorherigen Treffer wechseln |
| Ctrl+Space | Vervollständigungsvorschläge im Editor anfordern |
| F5 | Debuggen oder nach einer Unterbrechung fortsetzen |
| Shift+F5 | Debuggen beenden |
| F6 | Unterbrechen |
| F9 | In Code einen Haltepunkt in der Zeile des Cursors setzen |
| F10, F11, Shift+F11 | Prozedurschritt, Einzelschritt, Rücksprung. Wenn die Ausführung nicht unterbrochen ist, aktiviert F11 den Vollbildmodus |
| Ctrl+Q | Beenden |
| Escape | Ziehen, Größenänderung, Bearbeitung oder Vervollständigungsliste abbrechen |

[Linux]
| Tasten | Funktion |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | Design, Code, Test, Deploy. Ctrl+5 öffnet Component, solange eine Komponente geöffnet ist |
| Ctrl+S | Alles speichern |
| Ctrl+O | Projekt… |
| Ctrl+, | Einstellungen… |
| Ctrl+Z, Ctrl+Shift+Z oder Ctrl+Y | Rückgängig, wiederholen. In einem Textfeld die feldinternen Befehle |
| Ctrl+C, Ctrl+X, Ctrl+V | Komponenten auf der Zeichenfläche oder in „Ebenen“ kopieren, ausschneiden und einfügen |
| Ctrl+D | Ausgewählte Komponente duplizieren |
| Delete oder Backspace | Ausgewählte Komponente löschen |
| Alt+Up, Alt+Down | Ausgewählte Komponente nach vorn oder hinten verschieben |
| Pfeiltasten | Komponente entlang der Richtung ihres übergeordneten Elements verschieben: in einer Zeile nach links und rechts, in einer Spalte nach oben und unten |
| Space gedrückt halten | Zeichenfläche verschieben |
| Ctrl+0, Ctrl+Shift+0 | Ansicht einpassen, Originalgröße |
| Ctrl+=, Ctrl+- | Vergrößern, verkleinern |
| Ctrl+F | In der geöffneten Datei suchen. Mit Ctrl+G und Ctrl+Shift+G zum nächsten bzw. vorherigen Treffer wechseln |
| Ctrl+Space | Vervollständigungsvorschläge im Editor anfordern |
| F5 | Debugging starten oder nach einer Unterbrechung fortsetzen |
| Shift+F5 | Debugging beenden |
| F6 | Unterbrechen |
| F9 | Im Code einen Haltepunkt in der Zeile des Cursors setzen |
| F10, F11, Shift+F11 | Überspringen, hineinspringen, herausspringen. Wenn die Ausführung nicht unterbrochen ist, aktiviert F11 den Vollbildmodus |
| Ctrl+Q | Beenden |
| Escape | Ziehen, Größenänderung, Bearbeitung oder Vervollständigungsliste abbrechen |

@end

Als Nächstes: [Testen und debuggen](/experimental/constructor/test/).
