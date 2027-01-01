---
title: "Experimentelle Funktionen"
description: "Ein Ort für laufende Experimente in Wails v3 – was sie sind, warum es sie gibt und wie du Feedback geben kannst."
slug: "experimental"
sourcePath: "experimental/index.md"
---

@note{type="caution" title="Hier gibt es Experimente"}
Alles in diesem Abschnitt ist per Definition ein Experiment. Die meisten dieser Funktionen müssen ausdrücklich aktiviert werden und sind standardmäßig deaktiviert. Sie alle können zwischen Releases ihre Form ändern, umbenannt oder vollständig entfernt werden. Baue nichts Tragendes darauf auf, wenn du nicht auf häufige Änderungen vorbereitet bist.

@end

## Was „experimentell“ bedeutet

Wails entwickelt Experimente öffentlich. Ein Experiment ist eine Idee, die wir für vielversprechend genug halten, um sie dir frühzeitig zur Verfügung zu stellen – auf die wir uns aber noch nicht endgültig festgelegt haben. Wir veröffentlichen sie, *weil* wir aus dem praktischen Einsatz lernen möchten, bevor wir entscheiden, ob sie zu einem dauerhaften, unterstützten Bestandteil von Wails wird.

Daraus ergeben sich für alles in diesem Abschnitt einige Gemeinsamkeiten:

- **Es muss ausdrücklich aktiviert werden.** Experimente ändern niemals das Standardverhalten von `wails3`. Du aktivierst sie bewusst – üblicherweise mit einer Umgebungsvariablen oder einem Build-Flag. Solange sie deaktiviert sind, ändert sich an deinem bestehenden Arbeitsablauf nichts. FluidUI wird aktiviert, indem du ein Projekt aus einer FluidUI-Vorlage erstellst oder `WAILS_EXP_FLUIDUI=1` verwendest. Constructor ist die Ausnahme: `wails3 constructor` funktioniert ohne beides; bereits die Ausführung aktiviert das Experiment. Siehe [Aktivieren](/experimental/fluidui/#turn-it-on).
- **Möglicherweise bleibt es nicht erhalten.** Einige Experimente werden zu stabilen Funktionen. Andere werden bis zur Unkenntlichkeit überarbeitet oder verworfen. Wir probieren Dinge lieber öffentlich aus und lernen schnell daraus, als nur das zu veröffentlichen, bei dem wir uns bereits sicher sind.
- **Die API ist noch nicht festgeschrieben.** Namen, Flags, Standardwerte und Verhalten können sich zwischen Releases ändern, während ein Experiment Gestalt annimmt. Die Release Notes weisen auf Änderungen hin; erwarte jedoch nicht dieselben Stabilitätsgarantien wie bei stabilen Funktionen.

## Wir möchten dein Feedback

Das ist der entscheidende Punkt. Ob Experimente weitergeführt werden, hängt davon ab, welche Rückmeldungen wir von den Menschen erhalten, die sie tatsächlich verwenden. Wenn du eines davon ausprobierst, möchten wir wirklich Folgendes wissen:

- Hat es für dein Projekt funktioniert? Wo ist es gescheitert?
- War es schneller, verständlicher oder angenehmer – oder den Wechsel nicht wert?
- Welche Voraussetzungen müssten erfüllt sein, damit du es standardmäßig verwendest?

Am hilfreichsten ist konkretes Feedback: was du ausgeführt hast, was du erwartet hast und was tatsächlich passiert ist. Jedes Experiment hat einen eigenen Thread in der Kategorie **Experimente** der GitHub Discussions.

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="Diskussionen zu Experimenten" href="https://github.com/wailsapp/wails/discussions/categories/experiments" description="Suche den Thread zu dem Experiment, das du verwendest, und berichte uns, wie es funktioniert hat, was nicht funktioniert oder was fehlt."}
@end

## Aktuelle Experimente

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="FluidUI" href="/experimental/fluidui/" description="Erstelle eine native Desktopanwendung in Go ganz ohne Web-Frontend. Die Benutzeroberfläche besteht aus einer einzelnen Go-Datei, wird von der GPU gezeichnet und kann von einem KI-Agenten erfasst und bedient werden."}
@linkcard{title="Constructor" href="/experimental/constructor/" description="Ordne Ansichten visuell an, verbinde sie mit Go und erstelle und paketier die Anwendung auf Grundlage des FluidUI-Toolkits."}
@linkcard{title="Wake" href="/experimental/wake/" description="Probiere das native YAML-Build-System aus: Erstelle und konfiguriere ein Projekt in einem einzigen Assistenten, baue und paketiere es oder prüfe eine unidirektionale Migration von Taskfiles."}
@linkcard{title="Builds ohne CGO" href="/experimental/purego/" description="Erstelle macOS- und Linux-Apps mit CGO_ENABLED=0: keine C-Toolchain, Cross-Kompilierung ohne Docker. Aktivierung mit WAILS_PUREGO=1 oder dem Build-Tag purego."}
@end
