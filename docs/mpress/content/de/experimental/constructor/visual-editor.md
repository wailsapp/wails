---
title: "Den Editor verwenden"
description: "Entwerfen, Programmieren, Testen und Bereitstellen: die Phasen von Constructor und die Timeline, die zeigt, was eine laufende Anwendung getan hat."
slug: "experimental/constructor/visual-editor"
sourcePath: "experimental/constructor/visual-editor.md"
---

Constructor hat am oberen Fensterrand vier Phasen. Jede zeigt die Bereiche für einen Teil der Arbeit. **Ausführen** ist in jeder Phase verfügbar, **Debuggen** in allen außer Bereitstellen.

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Entwerfen: links die Komponentenbibliothek, in der Mitte die Arbeitsfläche mit der Ansicht und ihren Verknüpfungen und rechts der Inspektor" expand}

**Entwerfen** ist die Arbeitsfläche. Ziehen Sie Komponenten aus der Bibliothek links in das Fenster, wählen Sie eine aus, um sie im Inspektor rechts zu ändern, und aktivieren Sie **Verbindungen**, um zu sehen, womit jedes Steuerelement in Ihrem Go-Code verknüpft ist.

@image{light="/assets/constructor/code-light.webp" dark="/assets/constructor/code-dark.webp" alt="Code: links die Dateien des Projekts und eine im Editor geöffnete Go-Datei" expand}

**Code** ist der Arbeitsbereich für Go: die Projektdateien, ein Editor mit Tabs und der Bereich „Probleme“ – eine Tabelle der Stellen, die sich nicht kompilieren lassen. Durch Klicken auf eine Zeile wird die entsprechende Codezeile geöffnet.

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Testen: die Timeline einer laufenden Anwendung mit einem ausgewählten Klick auf „Speichern“ sowie der daraus hervorgegangenen Aktion, Eigenschaftsänderung und dem zugehörigen Steuerelement" expand}

**Testen** enthält die Konsole und die Timeline der laufenden Anwendung: jeden Klick, jede Aktion und jede Eigenschaftsänderung auf einer Zeitachse sowie für den ausgewählten Eintrag dessen Inhalt, die Stelle im Code und die Kausalzusammenhänge. [Mit der Timeline debuggen](#mit-der-timeline-debuggen) erläutert dies.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Bereitstellen: links die Identität der Anwendung und die von „Paketieren“ erzeugten Ergebnisse, darunter „Erstellen“ und „Paketieren“; rechts die Pipeline von den Ansichten über die Kompilierung bis zu den einzelnen Linux-Paketen" expand}

**Bereitstellen** enthält Name, Kennung, Version und Symbol der Anwendung, die von „Paketieren“ erzeugten Ergebnisse sowie unten in diesem Bereich **Erstellen** und **Paketieren**. Die Pipeline verfolgt jeden Schritt während seiner Ausführung.

## Ansicht ändern

Constructor ist weiterhin mit Ihrer Ansicht geöffnet. Falls Sie ihn geschlossen haben, führen Sie im Projektordner Folgendes aus:

```sh
wails3 constructor
```

Ziehen Sie einen Trenner aus der Bibliothek in das Fenster, ändern Sie etwas im Inspektor und klicken Sie auf **Alles speichern**. Die laufende Anwendung übernimmt die Änderung. Constructor schreibt die Datei in einer eigenen einheitlichen Reihenfolge, sodass sie anders aussieht als Ihre Eingabe. Während Constructor geöffnet ist, übernimmt er außerdem Änderungen, die andere Werkzeuge vornehmen. Wenn Sie ihn mit ungespeicherten Änderungen schließen, fragt er vorher nach. Wurde die Datei außerhalb von Constructor geändert, können Sie mit „Alles speichern“ auswählen, welche Fassung erhalten bleiben soll.

@image{light="/assets/constructor/inspector-style-light.webp" dark="/assets/constructor/inspector-style-dark.webp" alt="Die auf der Arbeitsfläche ausgewählte Schaltfläche „Speichern“ und ihr Tab „Stil“ im Inspektor: Füllung, Größe, Innenabstand, Abstand und Rahmen" expand}

### Wann Änderungen gespeichert werden

Änderungen auf der Arbeitsfläche bleiben zunächst dort, bis Sie „Alles speichern“ verwenden: Eine Bindung oder eine Darstellung ändert den Entwurf; wenn Sie auf „Alles speichern“ klicken, folgen die Datei und die laufende Anwendung. „Ausführen“ und „Erstellen“ speichern zuerst. Das Hinzufügen einer neuen Eigenschaft oder Aktion über das Menü eines Steuerelements ist die Ausnahme: Da dabei Go-Code geschrieben wird, wird auch die Ansicht sofort gespeichert.

### Go-Code hinter einem Steuerelement bearbeiten

Um den Go-Code selbst zu bearbeiten, klicken Sie mit der rechten Maustaste auf ein Steuerelement oder die Seite und wählen Sie für eine Aktion **Code bearbeiten** oder für die gesamte Datei **Datei bearbeiten**. Sie wird im Arbeitsbereich **Code** geöffnet. „Alles speichern“ erstellt eine laufende Anwendung neu und kompiliert das gesamte Projekt einschließlich `main.go`. Daher wird gemeldet, wenn eine Änderung an anderer Stelle etwas beschädigt. Eine Datei mit Syntaxfehlern wird trotzdem gespeichert, sodass Sie die Korrektur später abschließen können. Für ungespeicherten Text erscheint einmal eine Warnung: Wählen Sie „Alles speichern“ oder klicken Sie erneut auf das zuvor verwendete Element, um den Text zu verwerfen. Beim Speichern bleibt Ihr Importblock wie eingegeben erhalten, sofern kein Import hinzugefügt oder entfernt werden muss.

### Ein Steuerelement ohne JSON verknüpfen

Wählen Sie die Schaltfläche „Speichern“ aus und öffnen Sie im Inspektor „Eigenschaften“. **Ereignisse** zeigt, dass `click` die Funktion `preferences.save` ausführt. **Bindungen** verbindet Eigenschaften mit dem Go-Zustand. So können Sie eine Benutzeroberfläche verknüpfen, ohne JSON zu bearbeiten.

## Mit der Timeline debuggen

„Ausführen“ zeichnet auf, was die Anwendung tut, und die Konsole meldet dies. Öffnen Sie daneben den Tab **Timeline** und verwenden Sie die Anwendung. Jeder Klick, jede Aktion und jede Eigenschaftsänderung erscheint auf einer Zeitachse in Zeilen für Ereignisse, Aktionen und Eigenschaften. Die Zeile „Ausführung“ markiert den Start der Anwendung; nach einer Neuerstellung wird eine zweite Ausführung hinter der ersten hinzugefügt. Beide Tabs befinden sich im Arbeitsbereich **Testen**.

### Timeline lesen

Zoomen Sie mit dem Mausrad, verschieben Sie die Ansicht durch Ziehen und klicken Sie auf **Einpassen**, um alles zu sehen. Eine Aktion wird als Balken dargestellt, dessen Länge ihrer Dauer entspricht. Ist sie fehlgeschlagen, ist der Balken rot; wird sie noch ausgeführt, erscheint nur seine Kontur. Klicken Sie auf einen Eintrag, ziehen Sie zum Durchlaufen am Lineal entlang oder verwenden Sie die Pfeiltasten sowie Pos1 und Ende. **Pausieren** hält neue Einträge zurück, bis Sie fortfahren. Filtern Sie nach Art oder nach dem Namen eines Steuerelements, einer Aktion oder einer Eigenschaft.

### Einen Eintrag untersuchen

Der ausgewählte Eintrag zeigt, was gesendet und zurückgegeben wurde, wie lange der Vorgang dauerte, gegebenenfalls den Fehler sowie Datei und Zeile einer Aktion. **Auf der Arbeitsfläche anzeigen** wählt das Steuerelement aus, und **Code öffnen** öffnet die Methode der Aktion. Daneben zeigt ein Diagramm, was zu dem Eintrag geführt hat und was daraus hervorging. Klicken Sie auf einen Knoten, um den entsprechenden Eintrag auszuwählen. Eine durchgezogene Linie kennzeichnet eine dem Toolkit bekannte Ursache. **Sicher** kennzeichnet ein Steuerelement, das eine Eigenschaft über eine bidirektionale Bindung schreibt. Eine mit **während** beschriftete gestrichelte Linie bedeutet lediglich, dass sich eine Eigenschaft während der Ausführung dieser Aktion geändert hat. Go kann nicht ermitteln, welche Goroutine sie geändert hat; daher kann dies Zufall sein. Mit **außerdem** beschriftete gepunktete Linien zeigen alle anderen gleichzeitig ausgeführten Vorgänge. Eine Änderung im **Hintergrund** hat keine Linie, weil zu diesem Zeitpunkt nichts ausgeführt wurde.

### Werte bei einem Eintrag

**Zustand** listet die Eigenschaftswerte beim ausgewählten Eintrag auf. Beim Durchlaufen sehen Sie daher, wie sie sich geändert haben. Die Werte stammen aus der Aufzeichnung. Eine Eigenschaft wird aufgeführt, sobald sie sich geändert hat; ihr vorheriger Wert stammt aus ihrer ersten Änderung. Werte mit mehr als 1 KiB werden abgeschnitten, und nur die neuesten 10,000 Einträge bleiben erhalten.

### Traces speichern und öffnen

**Trace speichern…** schreibt den Inhalt des Bereichs in eine Datei. **Trace öffnen…** zeigt eine solche Datei an, ohne dass etwas ausgeführt wird. So kann Ihnen jemand, der Ihre Anwendung testet, eine solche Datei senden. Ein gespeicherter Trace enthält echte Daten der Anwendung. Passwortfelder und alle daran gebundenen Elemente werden niemals aufgezeichnet und als geschwärzt angezeigt. Ein Produktions-Build kann keine Aufzeichnung erstellen, und die Timeline verfolgt nur, was über „Ausführen“ gestartet wurde.

### Was die Timeline nicht leistet

Die Timeline führt nichts erneut aus. Für eine tatsächliche Zeitreise müsste jede Aktion eine reine Funktion der aufgezeichneten Eingaben sein oder auch die von ihr berührte Außenwelt aufgezeichnet werden. Derzeit werden nur `fluidui.With` Argumente und zurückgegebene Fehler erfasst und bei 1 KiB abgeschnitten. Außerdem müssten der Widget-Baum für einen Eintrag wiederhergestellt und eine vollständige Aufzeichnung statt nur der neuesten 10,000 Einträge verfügbar sein.

Ein Agent erhält dieselben Einträge über das Werkzeug `view_trace`. Weitere Informationen finden Sie unter `AGENTS.md` des Projekts.

## Neuerstellungen in der Timeline

Beim Speichern von Go-Code wird die Anwendung neu erstellt und gestartet. Der bisher ausgeführte Build übergibt seinen Zustand an den Build, der ihn ersetzt.
[Zustand bei einer Neuerstellung beibehalten](/experimental/fluidui/rebuild-state/) beschreibt, was wiederhergestellt wird.
Jede Neuerstellung fügt der Ausführungsspur einen Eintrag **Neuerstellung** hinzu. Auch jeder Wert, der nicht wiederhergestellt werden konnte, erhält einen Eintrag mit dem Grund. **Ohne Zustand neu starten** neben „Stoppen“ startet die Anwendung erneut, ohne etwas beizubehalten.

## Der Bereich „Zustand“

Der Bereich **Zustand** neben der Konsole und der Timeline listet die benannten Eigenschaften der laufenden Anwendung mit ihrem jeweiligen Go-Typ und Wert auf. Um eine Eigenschaft während der Ausführung zu ändern, geben Sie einen neuen Wert ein und drücken Sie die Eingabetaste oder **Festlegen**. Der Wert wird als JSON geschrieben: `"Ada"` einschließlich Anführungszeichen für eine Zeichenfolge, `5` für eine Zahl und `true` für einen bool-Wert. Die Anwendung behandelt die Änderung so, als hätte ein Steuerelement den Wert geändert; alle daran gebundenen Elemente folgen. In der Timeline ist die Ursache der Änderung ein Eintrag **von außen festgelegt** in der Ereignisspur.

### Abgelehnte Werte und Geheimnisse

Ein Wert des falschen Typs wird abgelehnt; der Grund wird unter der entsprechenden Zeile angezeigt. Ein Geheimnis wird als geheim angezeigt und kann nicht geändert werden.

### Werte an einem Haltepunkt

An einem Haltepunkt kann die Anwendung nicht antworten. Daher zeigt das Panel die Werte von vor dem Anhalten an, und eine Änderung wartet – als ausstehend gekennzeichnet –, bis Sie die Ausführung fortsetzen oder einen Einzelschritt ausführen. Wenn Sie Go-Code speichern, während die Anwendung angehalten ist, wird sie zunächst mit deaktivierten Haltepunkten weiter ausgeführt, damit sie ihren Zustand übergeben kann. In der neu erstellten Anwendung sind die Haltepunkte wieder aktiviert.

Weiter: [Dateien anzeigen](/experimental/constructor/views/).
