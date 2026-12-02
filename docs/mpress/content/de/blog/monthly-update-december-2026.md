---
title: "Monatliches Update: Dezember 2026"
description: "Minor-Releases erscheinen künftig alle zwei Wochen, die GPU-gerenderte UI wird getestet und Wails v2 geht in den Wartungsmodus."
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
sourcePath: "blog/monthly-update-december-2026.md"
---

Willkommen zum ersten monatlichen Wails-Update. Jeden Monat berichten wir, was sich an der Auslieferung von Wails geändert hat, woran wir arbeiten und worauf Sie sich einstellen sollten.

## Minor-Releases erscheinen künftig im Zweiwochentakt

Bei der Veröffentlichung von v3.0.0 hatten wir geplant, jede Woche eine neue Minor-Version auszuliefern. In der Praxis ist das nicht geschehen: v3.1.0 erschien am 1. November, und seitdem gab es kein weiteres Minor-Release.

Ein Monat ist eine lange Wartezeit auf ein Release, das kein Nightly ist. Fehlerbehebungen und Features sind zwar in die Nightlies eingeflossen, aber wenn Sie auf stabile Releases pinnen, haben Sie davon nichts bekommen.

Deshalb ändern wir den Rhythmus. **Minor-Releases erscheinen ab sofort alle zwei Wochen.** Einen zweiwöchentlichen Zeitplan können wir einhalten, und Änderungen erreichen Sie damit trotzdem deutlich früher als bisher.

Alles andere bleibt unverändert:

- **Nightlies** gibt es weiterhin wie bisher für alle, die die neuesten Änderungen sofort nach ihrer Integration erhalten möchten.
- **Hotfixes** werden weiterhin als Patch-Releases ausgeliefert, wenn etwas dringend behoben werden muss.
- **`@latest`** wird weiterhin zum neuesten stabilen Release aufgelöst, und wir empfehlen weiterhin, in der Produktion eine exakte Version zu pinnen.

Wie Versionen, Tags und Kanäle funktionieren, erfahren Sie in der [Release-Richtlinie](/contributing/release-policy/).

## GPU-gerenderte UI in der Testphase

Wir arbeiten an einer GPU-gerenderten UI für Wails, die jetzt getestet wird. Die ersten Ergebnisse sehen gut aus. Sobald Sie sie ausprobieren können, teilen wir weitere Details mit.

## Wails v2 befindet sich im Wartungsmodus

Bei der Veröffentlichung von v3.0.0 haben wir erklärt, dass v2 nicht verschwindet und weiterhin kritische Updates erhält. Ab jetzt bedeutet das konkret Folgendes:

- **Keine neuen Features.** Wir fügen v2 keine Features mehr hinzu, und Pull-Requests für neue Features werden nicht angenommen. Neue Features gehören in v3. Feature-Pull-Requests, die vor der Veröffentlichung von v3.0.0 am 26. Oktober 2026 eröffnet wurden, werden für v2 weiterhin geprüft.
- **Fehlerbehebungen bis zum 28. Februar 2027.** Bis Ende Februar 2027 beheben wir weiterhin Fehler in v2 und nehmen Pull-Requests mit Fehlerbehebungen dafür an.
- **Sicherheitsupdates werden fortgesetzt.** Wir liefern weiterhin Sicherheitskorrekturen für v2 aus.

Wenn Sie noch v2 verwenden, ist jetzt ein guter Zeitpunkt, Ihren Umstieg zu planen. Der [v3-Migrationsleitfaden](/migration/v2-to-v3/) beschreibt die Änderungen, und Fragen können Sie auf [Discord](https://discord.gg/JDdSxwjhGf) oder in den [GitHub Discussions](https://github.com/wailsapp/wails/discussions) stellen.

Danke, dass Sie mit Wails entwickeln. Bis nächsten Monat!
