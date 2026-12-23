---
title: "Dateien anzeigen"
description: "Views sind in einfachen JSON-Dateien beschriebene Ansichten. Sie bestehen aus denselben Widgets wie FluidUI in Go und lassen sich bei laufender Anwendung ändern."
slug: "experimental/constructor/views"
sourcePath: "experimental/constructor/views.md"
---

Eine View ist eine einfache Datei, die eine Ansicht beschreibt. Sie wird in dieselben Widgets wie Ihr Go-Code kompiliert. Wenn Sie sie speichern, zeichnet die laufende Anwendung sie ohne Kompilierung neu. In diesem Abschnitt verwenden Sie das Projekt, das Sie mit Constructor erstellt haben.

@image{light="/assets/constructor/view-json-light.webp" dark="/assets/constructor/view-json-dark.webp" alt="preferences.view.json in der Code-Phase von Constructor geöffnet: der JSON-Inhalt der View, daneben die Dateien des Projekts" expand}

## Die Dateien in einem Projekt

Sehen Sie sich im Projekt um. Mit diesen Dateien werden Sie arbeiten:

| Datei | Beschreibung |
| --- | --- |
| `views/preferences.view.json` | Die Benutzeroberfläche |
| `views/preferences.go` | Der zugrunde liegende Zustand und die zugehörigen Aktionen |
| `main.go` | Startet die Anwendung und öffnet das Fenster |
| `AGENTS.md` | Anweisungen für KI-Agenten, die am Projekt arbeiten |

Alles andere in `views/` wird generiert.

## Bei laufender Anwendung ändern

Lassen Sie die Anwendung laufen. Öffnen Sie `views/preferences.view.json` in Ihrem Editor, suchen Sie die Überschrift und ändern Sie ihren Text:

```json
{ "id": "title", "type": "heading", "props": { "text": "Hello from a file", "level": 2 } }
```

Speichern Sie die Datei. Das Fenster wird sofort und ohne Kompilierung aktualisiert. Ihre Eingaben im Formular bleiben erhalten, weil der Zustand in Go gespeichert ist und nur die View neu gezeichnet wurde. Eine Änderung am Go-Code startet die Anwendung neu. Dabei wird der Großteil des zuvor gespeicherten Zustands wiederhergestellt, wie unter [Zustand über einen erneuten Build hinweg erhalten](/experimental/fluidui/rebuild-state/) beschrieben.

### Einen Fehler machen

Machen Sie nun einen Fehler: Ändern Sie `"heading"` in `"headng"` und speichern Sie die Datei. Das Fenster behält die letzte fehlerfreie Version bei und zeigt an, was schiefgegangen ist. Beheben Sie den Fehler und speichern Sie erneut.

Als Nächstes: [Views mit Go verbinden](/experimental/constructor/go/).
