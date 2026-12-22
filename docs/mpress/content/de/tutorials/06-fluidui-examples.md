---
title: "FluidUI-Beispiele"
description: "Sechs kleine native Anwendungen zum Lesen, Ausführen und Behalten: Notizen, ein Aufgabenboard, ein Dashboard, ein Chat, eine Galerie und Einstellungen mit verschiedenen Themes"
slug: "tutorials/06-fluidui-examples"
sourcePath: "tutorials/06-fluidui-examples.md"
---

Jedes Beispiel ist eine kleine, vollständige FluidUI-Anwendung mit eigenen Beispieldaten. Daher wirkt sie schon beim ersten Start lebendig – ohne Konto und ohne Netzwerkverbindung. Jedes Beispiel lässt sich in einer Sitzung vollständig lesen, und die Datei `README.md` des jeweiligen Projekts erklärt, worauf Sie achten sollten.

@note{type="caution" title="Experimentell"}
FluidUI ist ein optionales Experiment. [Aktivieren Sie es](/experimental/fluidui/#turn-it-on), bevor Sie dieser Seite folgen.

@end

## Ein Beispiel beziehen

Öffnen Sie in Constructor auf dem Startbildschirm den Tab **Beispiele**, wählen Sie ein Beispiel aus und geben Sie ihm einen Namen und einen Ordner. Im Terminal:

```bash
wails3 init -n tasks -t demo-tasks
cd tasks
wails3 dev
```

`wails3 init -l` listet sie alle auf, sobald FluidUI [aktiviert](/experimental/fluidui/#turn-it-on) ist, und `wails3 constructor` öffnet ein Projekt mit dem Verbindungsgraphen, der zeigt, was womit verbunden ist.

## Die Beispiele

| Vorlage | Beschreibung | Gezeigte Funktionen |
| --- | --- | --- |
| `demo-notes` | Notizen mit Suche, Editor und Speichern | Listen, Text, `{row.title}`-Zeilen, eine benutzerdefinierte Komponente ohne Kompilierung, eine Datei auf dem Datenträger |
| `demo-tasks` | Ein dreispaltiges Aufgabenboard | Drag-and-drop mit Maus oder Tastatur, Neuanordnung, ein Dialog mit Formular, Go innerhalb einer View, ein Test, der ohne Fenster Drag-and-drop ausführt |
| `demo-dashboard` | Ein Vertriebsdashboard mit Live-Zahlen | An Go gebundene Diagramme, eine Goroutine, die Properties mit Daten versorgt, eine Komponente mit gebundenen Werten, ein benutzerdefiniertes Element, das sich selbst zeichnet |
| `demo-chat` | Ein Chat, der anhand eines mitgelieferten Vogelführers antwortet | Ein Gespräch, dessen Ansicht beim Wachsen mitläuft, Wort für Wort eintreffende Antworten, ein Formular, Animationen |
| `demo-gallery` | Eine Bildergalerie mit Favoriten | Bilder, ein virtuelles Raster, ein Detailbereich, ein Dialog in voller Größe, Tastaturnavigation |
| `demo-settings` | Einstellungen mit dynamischen Skins, hellem und dunklem Modus sowie Akzentfarben | Formulare mit Validierung, Theme-Dateien ohne Kompilierung, `SetFamily` und `SetAppearance`, Speichern auf dem Datenträger |

Jedes Beispiel verwendet die öffentliche API in `pkg/fluidui` und besteht aus einer View-Datei sowie dem zugehörigen Go-Code. Kopieren Sie also alles, was Ihnen nützlich ist.
