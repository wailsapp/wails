---
title: "Juggler"
description: "Eine GUI für lokale und entfernte Coding-Agenten"
slug: "community/showcase/juggler"
sourcePath: "community/showcase/juggler.md"
---

![Screenshot von Juggler](/assets/showcase-images/juggler.webp)

[Juggler](https://juggler.studio) ist ein Coding-Agent mit Git, einem Terminal und Live-Vorschauen neben der Unterhaltung. Er läuft auf deinem Laptop oder auf einem Linux-Rechner ohne Bildschirm. Er ist mit Wails v3 für macOS, Windows und Linux gebaut und nutzt einen Großteil dessen, was Wails bietet:

- **Viele Fenster in einem Prozess.** Jedes Fenster ist eine rahmenlose Ansicht eines lokalen oder entfernten Agent-Servers. Juggler verwaltet ihre Geometrie über mehrere Bildschirme hinweg, dazu Zoom und die Übergabe an eine einzige laufende Instanz.
- **Native Integration.** Juggler nutzt Anwendungsmenüs und Tastenkürzel, Dateidialoge, natives Ablegen von Dateien, das sich zur Laufzeit ein- und ausschalten lässt, und den Selbst-Updater.
- **Eine Webview ohne Fenster.** Der Agent-Server ist eine fensterlose Hintergrund-App, und seine Werkzeuge laufen in einer versteckten Webview, die auch verborgen aktiv bleibt.
- **Tests in Wails-Webviews.** Die Browser-Testsuite läuft auf allen drei Plattformen in einem Pool von Wails-Webviews außerhalb des Bildschirms.

Funktionen, die Juggler brauchte und die Wails noch nicht hatte, werden upstream als Vorschläge und Pull Requests angeboten.

[Website](https://juggler.studio) | [Auf GitHub ansehen](https://github.com/juggler-ai/juggler)
