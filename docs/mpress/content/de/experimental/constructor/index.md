---
title: "Constructor"
description: "Erstellen Sie Ansichten visuell mit Constructor, verbinden Sie sie mit Go und bauen und paketieren Sie die Anwendung auf Basis des FluidUI-Toolkits."
slug: "experimental/constructor"
sourcePath: "experimental/constructor/index.md"
---

@note{type="caution" title="Experimentell"}
Constructor ist ein optionales Experiment. [Aktivieren Sie es](/experimental/fluidui/#turn-it-on) zuerst und rechnen Sie damit, dass sich die Dateiformate zwischen Releases ändern.

@end

Constructor ist der visuelle Editor für Views: in einfachen JSON-Dateien beschriebene Ansichten, die aus denselben Widgets bestehen wie in Go geschriebene [FluidUI](/experimental/fluidui/)-Anwendungen.
Constructor läuft unter macOS, Windows und Linux, da es Go, gopls und einen Debugger auf dem Computer verwendet. Die damit erstellten Anwendungen können auch auf [Smartphones und Tablets](/experimental/fluidui/mobile/) ausgeführt werden.

Bevor Sie beginnen, folgen Sie auf der FluidUI-Seite der Anleitung [Aktivieren](/experimental/fluidui/#turn-it-on). Diese Seite setzt voraus, dass das Projekt `hello` aus [Eine Anwendung erstellen](/experimental/fluidui/#create-an-application) bereitliegt. Die dort beschriebenen [Befehle](/experimental/constructor/commands/) und [Erwartungen](/experimental/fluidui/what-to-expect/) gelten auch hier.

## Constructor öffnen

Constructor ist ein visueller Editor für Ansichten, also die unter [Ansichtsdateien](/experimental/constructor/views/) beschriebenen JSON-Dateien. Damit können Sie schnell einen Bildschirm mit demselben Toolkit und denselben Widgets wie in Ihrem Go-Code gestalten. In Go erstellte Benutzeroberflächen bearbeitet Constructor nicht. Daher kann er in `hello` nichts öffnen und weist darauf hin.

### Voraussetzungen für die Kompilierung

Constructor ist eine Wails-Anwendung, die beim ersten Start auf Ihrem Rechner kompiliert wird. Fehlt eine Voraussetzung, weist Constructor darauf hin.

@tabs{sync-key="platform"}
[macOS]
Erforderlich sind die Xcode Command Line Tools:

```sh
xcode-select --install
```

[Windows]
Weitere Komponenten oder ein Compiler sind nicht erforderlich.

[Linux]
Ein Compiler ist nicht erforderlich, sondern nur GTK 4, nicht WebKitGTK.

@end

### Constructor starten

Wechseln Sie aus `hello` heraus und starten Sie Constructor:

```sh
cd ..
wails3 constructor
```

Wenn `wails3` stattdessen seine Befehlsliste ausgibt, steht ein älteres `wails3` in Ihrem `PATH` weiter vorn. `wails3 version` zeigt, welches ausgeführt wird, und `which -a wails3` (in PowerShell `where.exe wails3`) listet alle Kopien auf.

### Der Startbildschirm

Beim ersten Mal wird Constructor kompiliert, was etwa eine Minute dauert. Anschließend öffnet sich der Startbildschirm. Beim ersten Start zeigt er die Tutorials und darunter die Vorlagen, jeweils mit einer Abbildung ihres Fensters. Sobald Sie Projekte haben, werden diese zuerst angezeigt und die Vorlagen daneben.

@image{light="/assets/constructor/start-light.webp" dark="/assets/constructor/start-dark.webp" alt="Der Startbildschirm beim ersten Start: eine Begrüßung, die sechs Tutorials und die Vorlagen als Abbildungen ihrer Fenster" expand}

Die Vorlagen sind auf drei Registerkarten verteilt: **Starter** als Ausgangspunkt, **Layouts** und **Beispiele**.

@image{light="/assets/constructor/start-examples-light.webp" dark="/assets/constructor/start-examples-dark.webp" alt="Der Startbildschirm mit geöffneter Registerkarte „Beispiele“ und einer Abbildung des Fensters jedes Beispiels" expand}

### Ein Projekt erstellen

Wählen Sie **Einstellungen**, nennen Sie das Projekt `prefs` und klicken Sie auf **Projekt erstellen**. Bevor Sie sich festlegen, sehen Sie den vorgesehenen Pfad und können ein Erscheinungsbild auswählen: Der Dialog zeigt die Vorlage im gewählten Erscheinungsbild. Das Projekt wird mit einem Git-Repository und einem ersten Commit erstellt und sofort in Constructor geöffnet.

@image{light="/assets/constructor/new-project-light.webp" dark="/assets/constructor/new-project-dark.webp" alt="Der Dialog „Neues Projekt“: eine Abbildung der Vorlage im gewählten Erscheinungsbild neben einem Namen, dem Zielordner, der Vorlage, dem Erscheinungsbild und einem Git-Repository" expand}

### Die Anwendung ausführen

Zum Ausführen benötigen Sie kein Terminal. Klicken Sie in der Symbolleiste von Constructor auf **Ausführen**.

Ein Fenster mit dem Namen „Preferences“ wird hinter Constructor geöffnet, sodass Sie an Ihrer aktuellen Stelle weiterarbeiten können.
Wechseln Sie zu **Test** und klicken Sie auf **Show app**, um es in den Vordergrund zu holen. Der erste Build dauert etwas länger. Lassen Sie die Anwendung für den Rest des Tutorials geöffnet. Wenn Ihr Code nicht kompiliert, wird der Fehler in der Konsole zusammen mit einer Schaltfläche angezeigt, die die Datei in Constructors Code-Arbeitsbereich an der betreffenden Zeile öffnet. Die Anwendung bleibt geöffnet und wird neu gebaut, sobald Sie den Fehler beheben. Wenn Sie das Fenster schließen, wird die Ausführung beendet.

### Fensterposition und -größe

Bei jedem Ausführen nach dem ersten Mal sowie bei `wails3 dev` im Terminal wird das Fenster an der zuletzt verwendeten Position und in derselben Größe wiederhergestellt. Ein Neubau verhält sich ebenso; das Fenster erhält den Fokus nur, wenn es ihn zuvor hatte. Das erste `wails3 dev` in einem Terminal öffnet sich wie jede Anwendung im Vordergrund. Ändern Sie auf der Registerkarte „Projekt“ die **Breite** oder **Höhe** eines Fensters, hat diese Größe Vorrang, sobald sie in der Anwendung vorhanden ist: Im gespeicherten Zustand bleiben nur per Ziehen vorgenommene Änderungen erhalten.

### Funktionen von Constructor

Constructor bietet Ihnen folgende Funktionen:

| In Constructor | Funktion |
| --- | --- |
| **Ausführen** und **Stoppen** | Speichert alles und startet dann die Anwendung mit Live-Neuladen oder stoppt sie. Entspricht `wails3 dev`. Bei einem Neubau bleibt erhalten, was die Anwendung gespeichert hatte. Siehe [Zustand über einen Neubau hinweg erhalten](/experimental/fluidui/rebuild-state/) |
| **Neu starten** | Stoppt die laufende Anwendung und startet sie erneut, ohne etwas beizubehalten |
| **Bauen** | Erstellt die Anwendung in `bin/`. Entspricht `wails3 build` |
| **Paketieren** | Erstellt das weiterzugebende Paket und führt jedes Artefakt mit **Öffnen** und **Anzeigen** auf. Entspricht `wails3 package` |
| **App anzeigen** | Bringt das Fenster der laufenden Anwendung nach vorn. Verweigert Windows dies, wird es im Status gemeldet und die Schaltfläche in der Taskleiste blinkt |
| **Code** | Die Arbeitsumgebung für Go: ein Editor und eine Liste mit Zugriff auf jede Go-Datei im Projekt, einschließlich `main.go` |
| **Konsole** | Die Ausgabe und Protokolle der laufenden Anwendung sowie Kompilierungsfehler. **Gebaute App öffnen** führt das von „Bauen“ oder „Paketieren“ erstellte Ergebnis aus; **Anzeigen** wählt es in einem Dateimanager aus |
| **Zeitleiste** | Zeigt auf einer Zeitachse, was die laufende Anwendung getan hat und warum: Ereignisse, Aktionen und Eigenschaftsänderungen. Siehe [Mit der Zeitleiste debuggen](/experimental/constructor/visual-editor/#debug-with-the-timeline) |
| **Zustand** | Die benannten Eigenschaften der laufenden Anwendung und ihre Werte. Geben Sie einen neuen Wert ein und drücken Sie die Eingabetaste, um eine Eigenschaft während der Ausführung zu ändern. Siehe [Der Bereich „Zustand“](/experimental/constructor/visual-editor/#the-state-panel) |
| **Vorschau** | Probieren Sie die Benutzeroberfläche auf der Zeichenfläche aus, statt sie zu bearbeiten. Ihr Go-Code wird erst nach **Ausführen** ausgeführt |
| **Bereitstellen** | Name, Version, Kennung und Symbol der Anwendung, die Ausgabe von „Paketieren“ sowie eine **Pipeline**, die „Bauen“ und „Paketieren“ Schritt für Schritt durchläuft. Klicken Sie auf einen abgeschlossenen Schritt, um sein Ergebnis anzuzeigen, oder auf einen fehlgeschlagenen Schritt, um die Konsole zu öffnen. Zoomen Sie per Zwei-Finger-Geste oder Strg+Scrollen |
| Die Registerkarte **Projekt** im Inspektor | Das Erscheinungsbild, der Fenstertitel und die Fenstergröße sowie neue Ansichten, Komponenten und Themes. Ist ein Projekt-Theme als Erscheinungsbild ausgewählt, bearbeiten Sie hier dessen Primärfarbe, Hintergrund und Eckenradius. Die Änderungen werden in die Theme-Datei geschrieben und während der Bearbeitung auf der Zeichenfläche angezeigt |
| Klicken Sie in der Bibliothek mit der rechten Maustaste auf eine Projektkomponente | Die Komponente **bearbeiten**, **klonen…** oder **löschen…**. Vor dem Löschen wird angezeigt, was geschieht; mit „Rückgängig“ in Design stellst du die Komponente wieder her. Die Info-Schaltfläche in einer Zeile zeigt ihre Vorschau, die ebenfalls Optionen zum Bearbeiten und Löschen enthält |
| Klicke auf der Arbeitsfläche oder in Ebenen mit der rechten Maustaste auf ein Steuerelement | Verbinde es, ohne JSON zu bearbeiten: Mit **Beim Klicken…** wählst oder erstellst du eine Aktion, mit **Text binden…** eine Eigenschaft. Dasselbe Menü enthält **Code bearbeiten**, **Zur Definition wechseln** und **Komponente erstellen…**. Letzteres setzt eine neue Komponente an die Stelle des Steuerelements, übernimmt dessen Text als Eigenschaften und behält die Verbindungen seiner Ereignisse und Bindungen bei. Mit „Rückgängig“ stellst du das Steuerelement wieder her; die Komponente bleibt in der Bibliothek erhalten |
| **Code bearbeiten** | Öffne den Go-Code einer Aktion im Arbeitsbereich **Code**. Er wird in `views/` gespeichert und du erfährst, ob er kompiliert werden kann |

Verwende entweder „Ausführen“ oder `wails3 dev`, aber nicht beides, da ein Projekt nur einmal ausgeführt werden kann. Wird es bereits von `wails3 dev` ausgeführt, weist „Ausführen“ darauf hin und bietet an, den laufenden Prozess zu beenden; ein zweiter Aufruf von `wails3 dev` verweigert den Start. Beim Schließen von Constructor wird nach Bestätigung beendet, was Constructor gestartet hat.

### Dasselbe im Terminal

Alles, was Constructor kann, ist auch über die Befehlszeile möglich. Im Hintergrund hat der Startbildschirm Folgendes ausgeführt:

```sh
wails3 init -n prefs -d . -t fluid-views -mod prefs -productname prefs --look borealis
```

Wenn du möchtest, kannst du diesen Befehl selbst oder in einem Skript verwenden. `wails3 init -l` listet die Vorlagen auf: `fluid-views` steht für Einstellungen, `views-blank` für eine Seite mit einer Go-Eigenschaft und einer Aktion und `fluid-starter` für Leeres Go-Projekt. In einem Ordner, der ein Projekt enthält, öffnet `wails3 constructor` das Projekt ebenso wie `wails3 edit`. Füge stattdessen `--start` hinzu, um den Startbildschirm zu öffnen, und übergib einen Pfad, um dort mit „Neues Projekt“ zu beginnen.

### Beispielprojekte

Die Registerkarte **Beispiele** auf dem Startbildschirm enthält sechs kleine, fertige Anwendungen. Jede umfasst Beispieldaten und eine README-Datei mit Hinweisen dazu, was du dir ansehen solltest. Im Terminal sind sie Vorlagen wie alle anderen:

| Vorlage | Beschreibung | Gezeigte Funktionen |
| --- | --- | --- |
| `demo-notes` | Notizen mit Suche, Editor und Speichern | Listen, Text, eine benutzerdefinierte Komponente und Speichern auf dem Datenträger |
| `demo-tasks` | Eine Aufgabentafel mit drei Spalten | Drag-and-drop, Neuanordnung, ein Dialog mit einem Formular und Go-Code innerhalb einer Ansicht |
| `demo-dashboard` | Ein Vertriebs-Dashboard mit Live-Zahlen | An Go gebundene Diagramme, eine Goroutine, die Eigenschaften mit Daten versorgt, und ein benutzerdefiniertes Element |
| `demo-chat` | Ein Chat, der anhand eines mitgelieferten Vogelführers antwortet | Eine Ansicht, die einer wachsenden Unterhaltung folgt, Text-Streaming und Bewegung |
| `demo-gallery` | Eine Bildergalerie mit Favoriten | Bilder, ein virtuelles Raster, ein Detailbereich und ein Dialog in voller Größe |
| `demo-settings` | Einstellungen mit Live-Designs, hellem und dunklem Modus sowie Akzentfarben | Validierte Formulare, Theme-Dateien und Speichern auf dem Datenträger |

### Leeres Go-Projekt und Layouts

**Leeres Go-Projekt** unter **Startvorlagen** ist das Projekt aus [Anwendung erstellen](/experimental/fluidui/#create-an-application). Constructor erstellt es, bleibt dann aber auf dem Startbildschirm und zeigt dir, wie es weitergeht, da das Projekt keine darstellbaren Ansichten enthält.

Die Registerkarte **Layouts** enthält sechs weitere in Go geschriebene Projekte. Jedes stellt eine bereits angelegte, gängige Anwendungsstruktur bereit: eine durchscheinende Seitenleiste, eine Tray-Anwendung, eine Navigationsleiste über einer Seitenleiste, eine Liste neben der zugehörigen Detailansicht, eine schrittweise Einrichtung und einen Befehlsstarter. Wähle eines aus; Constructor erstellt es genauso wie ein leeres Go-Projekt. Unter [Mit einem Layout beginnen](/experimental/fluidui/#start-from-a-layout) findest du eine Beschreibung der einzelnen Layouts.

## Neuerungen

Wenn du Constructor nach einer Aktualisierung zum ersten Mal startest, listet das Fenster **Neuerungen in FluidUI** die Änderungen auf. Es wird für jeden Satz von Versionshinweisen einmal angezeigt. Um es erneut zu öffnen, wähle **Hilfe** und dann **Neuerungen in FluidUI**.

## Als Nächstes

1. [Den Editor verwenden](/experimental/constructor/visual-editor/): die vier Phasen, das Ändern einer Ansicht bei laufender Anwendung und die Zeitleiste.
2. [Das Constructor-Fenster](/experimental/constructor/window/): alle Bereiche, die Speicherorte der Elemente und die Tastenkürzel.
3. [Ansichtsdateien](/experimental/constructor/views/): was eine Ansicht ist und wie du sie manuell bearbeitest.
4. [Ansichten mit Go verbinden](/experimental/constructor/go/): Eigenschaften, Aktionen, Formulare, Listen und Daten sowie die Kombination von Go und Ansichten.
5. [Eine Notizen-App aus einer Datendatei](/experimental/constructor/notes-app/).
6. [Eigene Komponenten und Themes](/experimental/constructor/components-themes/).
7. [Mit einem KI-Agenten arbeiten](/experimental/constructor/agents/).
8. [Testen und debuggen](/experimental/constructor/test/): Ausführen, die Konsole, Haltepunkte und schrittweise Ausführung.
9. [Erstellen, paketieren und signieren](/experimental/constructor/deploy/): die Identität der Anwendung, Pakete für jedes System, Signierung und die Pipeline.
10. [Hintergründe, shadcn-Import, Bewegung, Fenster und Builds](/experimental/constructor/more/): Hintergründe, shadcn/ui, Bewegung, weitere Fenster und das Erstellen von Builds.
11. [Einstellungen, Tutorials und der Startbildschirm](/experimental/constructor/settings/).

## Teile uns deine Erfahrungen mit

Constructor ist ein Experiment, deshalb möchten wir erfahren, wie es läuft. Veröffentliche einen Beitrag in der [Kategorie „Experiments“ in GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Beschreibe, was du ausprobiert hast, was geschehen ist und welche Plattform du verwendest. Screenshots sind hilfreich. Besonders interessiert uns, an welcher Stelle dieser Leitfaden nicht mehr funktioniert hat und was du erstellen wolltest, aber nicht konntest.
