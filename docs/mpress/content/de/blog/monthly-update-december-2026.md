---
title: "Monatliches Update: Dezember 2026"
description: "Minor-Releases erscheinen künftig alle zwei Wochen, die GPU-gerenderte UI befindet sich in der Testphase, und Wails v2 geht in den Wartungsmodus über."
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
image: "/assets/blog-images/christmas-2026.webp"
sourcePath: "blog/monthly-update-december-2026.md"
---

@image{src="/assets/blog-images/christmas-2026.webp" alt="Das Wails-Logo mit Weihnachtsmütze zwischen einer verschneiten Winterhütte mit Schneemann und einem australischen Strand bei Sonnenuntergang mit Grill." expand}

Willkommen zum ersten monatlichen Wails-Update. Jeden Monat berichten wir, was sich daran geändert hat, wie wir Wails ausliefern, woran wir arbeiten und worauf Sie sich einstellen sollten.

## Minor-Releases erscheinen künftig alle zwei Wochen

Als wir v3.0.0 veröffentlicht haben, wollten wir jede Woche eine neue Minor-Version ausliefern. In der Praxis ist das nicht geschehen: v3.1.0 erschien am 1. November, und seitdem gab es kein weiteres Minor-Release.

Ein Monat ist eine lange Wartezeit auf ein Release außerhalb der Nightlies. Fixes und Features sind zwar in die Nightlies eingeflossen, aber wenn Sie auf stabile Releases festgelegt sind, haben Sie davon nichts bekommen.

Deshalb ändern wir den Rhythmus. **Minor-Releases erscheinen ab sofort alle zwei Wochen.** Einen zweiwöchentlichen Zeitplan können wir einhalten, und Änderungen erreichen Sie trotzdem deutlich früher als bisher.

Alles andere bleibt unverändert:

- **Nightlies** gibt es weiterhin wie bisher für alle, die die neuesten Änderungen erhalten möchten, sobald sie eingeflossen sind.
- **Hotfixes** erscheinen weiterhin als Patch-Releases, wenn etwas dringend behoben werden muss.
- **`@latest`** verweist weiterhin auf das neueste stabile Release, und wir empfehlen weiterhin, in der Produktion eine exakte Version festzulegen.

Wie Versionen, Tags und Kanäle funktionieren, erfahren Sie in der [Release-Richtlinie](/contributing/release-policy/).

## Die GPU-gerenderte UI befindet sich in der Testphase

Wir haben ein GPU-gerendertes UI-Toolkit für Wails entwickelt, und eine kleine Gruppe früher Tester probiert es gerade aus. Bisher sieht es gut aus.

Damit erstellen Sie eine native Desktop-Anwendung vollständig in Go, ohne Web-Frontend. Sie schreiben die Oberfläche in Go, und die GPU zeichnet sie in einem Wails-Fenster. Ihre Services, Events und der Rest von Wails funktionieren wie bisher.

Hier sehen Sie `wails3 setup`, neu umgesetzt mit dem Toolkit. Er hat dieselben Schritte, Texte und dasselbe Verhalten wie der Web-Assistent, nur nativ gezeichnet:

@image{light="/assets/screenshots/fluidui/setup-welcome-light.png" dark="/assets/screenshots/fluidui/setup-welcome-dark.png" alt="Der Willkommensschritt des wails3-Einrichtungsassistenten, gezeichnet vom FluidUI-Toolkit, mit dem Wails-Logo, einer Schaltfläche „Let's Start“ und einer Seitenleiste mit den sieben Einrichtungsphasen." expand}

*Die API ist so flexibel, dass Ihre GPU-Apps genau wie Ihre Web-Apps aussehen können.*

### Mit Go gebaut

- **Kein C-Compiler unter Windows oder Linux.** Anwendungen werden mit deaktiviertem CGO gebaut. Aufrufe der Grafik-APIs der Plattform laufen über purego, und das Text-Shaping erfolgt in Go.
- **Native Grafik auf jeder Plattform.** Metal unter macOS, Direct3D 11 unter Windows und OpenGL über GTK 4 unter Linux. Für ein GPU-Fenster wird keine Webview erstellt.
- **Go steuert die Oberfläche.** Layout, Eingabe und Animation laufen in Go. Die GPU zeichnet Formen, Schatten, Clipping und Transparenz, und nur die Bereiche eines Fensters, die sich ändern, werden neu gezeichnet.

### Was das Toolkit enthält

- **Komponenten.** Portierungen aller 64 Komponentenfamilien aus dem shadcn/ui-Katalog, von Buttons und Formularen bis zu Diagrammen, Datentabellen, Seitenleisten und Drawern. Helle und dunkle Themes sind standardmäßig enthalten.
- **Layout.** Flexbox- und Grid-Layout-Engines mit responsiven Formularen und Ausrichtung an der Textgrundlinie.
- **Umfangreiche Inhalte.** Textbearbeitung, Syntaxhervorhebung, 1,866 Lucide-Icons, Karten, Workflow-Canvases, Videowiedergabe und ein PDF-Viewer.
- **Bewegung.** Federanimationen, Keyframes, Timelines, gestengesteuerte Animationen und 97 fertige Animations-Presets.
- **Native Fenster.** Transluzente Seitenleisten verwenden Milchglas unter macOS und Mica unter Windows 11. Unter Linux werden sie vom Desktop weichgezeichnet, sofern der Compositor dies unterstützt.

### Die Werkzeuge drumherum

- **Vorlagen.** Sechs Anwendungslayouts als Ausgangspunkt: eine transluzente Seitenleiste, eine Tray-Anwendung, eine Navigationsleiste über einer Seitenleiste, eine Liste neben ihren Details, eine schrittweise Einrichtung und ein Befehls-Launcher.
- **Live-Inspektor.** Wählen Sie ein beliebiges Element in einer laufenden App aus, um sein Layout, die Stelle in Ihrem Code, an der es erstellt wurde, und häufige Barrierefreiheitsprobleme zu sehen, und bearbeiten Sie seine Eigenschaften live.
- **Zustand bleibt über Rebuilds hinweg erhalten.** Speichern Sie eine Go-Datei unter `wails3 dev`, und die neu gebaute App öffnet sich mit denselben Werten, demselben Tab, derselben Scrollposition und demselben Cursor.
- **Screenshots ohne Fenster.** `wails3 shot` zeichnet eine Anwendung direkt in ein Bild. Die Screenshots des Einrichtungsassistenten oben wurden auf dieselbe Weise erstellt.
- **Für KI-Agenten gebaut.** Agenten können ein Projekt erstellen, Komponenten hinzufügen, Screenshots aufnehmen und die App über MCP mit virtuellen Maus- und Tastatureingaben steuern.
- **Bestehende Apps portieren.** Ein Claude-Code-Skill portiert ein Web-Frontend für Wails v3 (React, Vue, Svelte oder reines JavaScript) in ein natives Fenster. Ihre Go-Services bleiben unverändert.

Es handelt sich noch um eine frühe Vorschau. Dateiformate können sich ändern, und die Unterstützung für Smartphones und Tablets befindet sich in einem frühen Stadium. Wir berichten mehr, sobald Sie es ausprobieren können.

## Wails v2 befindet sich im Wartungsmodus

Bei der Veröffentlichung von v3.0.0 haben wir gesagt, dass v2 nicht verschwindet und weiterhin kritische Updates erhält. Ab sofort bedeutet das konkret Folgendes:

- **Keine neuen Features.** Wir fügen v2 keine Features mehr hinzu, und Pull Requests für neue Features werden nicht angenommen. Neue Features gehören in v3. Feature-Pull-Requests, die vor dem Release von v3.0.0 am 26. Oktober 2026 eröffnet wurden, werden für v2 weiterhin geprüft.
- **Bugfixes bis zum 26. April 2027.** Wir beheben weiterhin Bugs und nehmen Bugfix-Pull-Requests für v2 an, und zwar sechs Monate lang nach dem Release von v3.0.0, bis zum 26. April 2027.
- **Sicherheitsupdates werden fortgesetzt.** Wir liefern weiterhin Sicherheitsfixes für v2 aus.

Wenn Sie noch v2 verwenden, ist jetzt ein guter Zeitpunkt, Ihren Umstieg zu planen. Der [v3-Migrationsleitfaden](/migration/v2-to-v3/) beschreibt die Änderungen, und Fragen können Sie auf [Discord](https://discord.gg/JDdSxwjhGf) oder in den [GitHub Discussions](https://github.com/wailsapp/wails/discussions) stellen.

Danke, dass Sie mit Wails entwickeln. Bis nächsten Monat!

Frohe Weihnachten allen, die es feiern!
