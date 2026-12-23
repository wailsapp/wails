---
title: "Screenshots und KI-Agenten"
description: "Ein KI-Agent kann eine laufende Anwendung untersuchen, Screenshots von ihr aufnehmen und sie steuern sowie ein Fenster ohne Bildschirm rendern."
slug: "experimental/fluidui/agents"
sourcePath: "experimental/fluidui/agents.md"
---

Bisher besteht alles aus einer einzigen Go-Datei. Daher kann auch ein Agent damit arbeiten. Jedes Projekt enthält eine
`AGENTS.md`, die erklärt, wie das geht: wie die Anwendung ausgeführt und ein Widget gefunden wird und wie Elemente und
Bindungen funktionieren. Fordern Sie beispielsweise eine Änderung wie „Füge unter der Notiz eine Wortanzahl hinzu“ an.
[Tutorial: Mit einem KI-Agenten entwickeln](/experimental/fluidui/agent-tutorial/) führt Sie durch das
Verbinden eines Agenten – vom Erstellen einer Anwendung über das Hinzufügen von Komponenten bis zum Bedienen des erstellten Ergebnisses.

@image{light="/assets/fluidui/agent-light.webp" dark="/assets/fluidui/agent-dark.webp" alt="Ein Agent bei der Arbeit mit aktiviertem show_input: Sein Zeiger befindet sich im Namensfeld, und die von ihm eingegebenen Buchstaben werden unter dem Fenster angezeigt" expand}

## Screenshot aufnehmen

Der Agent betrachtet seine Arbeit auf dieselbe Weise wie Sie:

```sh
wails3 shot                  # draw the first window to shot.png
wails3 shot --dark           # the same in dark mode
wails3 shot --width 800 --height 900 --out tall.png
```

@image{light="/assets/fluidui/wails3-shot-light.webp" dark="/assets/fluidui/wails3-shot-dark.webp" alt="Die von wails3 shot gerenderte Starter-Anwendung, ohne sichtbares Fenster auf dem Bildschirm" expand}

`wails3 shot` erstellt das Projekt, führt es ohne sichtbares Fenster aus, rendert das erste Fenster
und beendet sich. Daher funktioniert es in einem Terminal und in einer virtuellen Maschine. Ein echtes Fenster außerhalb des sichtbaren Bildschirmbereichs
nimmt das Bild mit der Anzeigeskalierung auf dem jeweils vorhandenen Grafikgerät auf, einschließlich eines softwarebasierten Geräts. Ein Build-Fehler wird als Text zurückgegeben. Angezeigt wird der erste Frame: Die Eigenschaften
enthalten die von `main` zugewiesenen Werte, und es wurde noch keine Schaltfläche betätigt. Legen Sie vor
`app.Run` eine Eigenschaft fest, um einen bestimmten Zustand anzuzeigen.

## Agenten verbinden

`wails3 mcp` ist ein MCP-Server, den der Agent selbst startet, um an Projekten zu arbeiten. Er erstellt
sie aus einer Vorlage, rendert sie und bearbeitet Ansichten sowie Datendateien. Fügen Sie ihn in dem Ordner hinzu, in dem
der Agent arbeiten soll, da er ausschließlich innerhalb dieses Ordners arbeitet:

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Ein anderer Agent verwendet `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
Der Server übermittelt dem Agenten sein Token selbst. Seine Werkzeuge für ein Go-Projekt sind
`wails_project_templates` zum Auflisten der Vorlagen, `wails_project_init` zum Erstellen eines
Projekts aus einer Vorlage und `wails_project_shot`, das `wails3 shot` zusammen mit dem zurückgegebenen Bild ausführt.
Die übrigen Werkzeuge werden unter [Mit einem KI-Agenten arbeiten](/experimental/constructor/agents/) beschrieben.

## Laufende Anwendung verwenden

Um auch die laufende Anwendung zu verwenden, benötigt ein Agent eine Loopback-Adresse, über die er sie erreichen kann.
Dies gilt für die Desktop-Anwendung: Eine iOS-App stellt keine solche Adresse bereit.

@tabs{sync-key="platform"}
[macOS]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
In PowerShell:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

### Anwendungsserver hinzufügen

Sobald das Fenster geöffnet ist, stellt dies [MCP](https://modelcontextprotocol.io) unter `http://127.0.0.1:8765/mcp` bereit;
das Protokoll bestätigt dies. Fügen Sie den Server dem Agenten hinzu:

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp   # Claude Code
codex mcp add app --url http://127.0.0.1:8765/mcp               # Codex
```

### Werkzeuge für die laufende Anwendung

Der Server stellt dem Agenten folgende Werkzeuge bereit:

| Werkzeug | Funktion |
| --- | --- |
| `inspect` | Alle Widgets: die zugewiesene ID, der Typ, der Text, die Position auf dem Bildschirm und ob das Widget fokussiert, ausgeblendet oder deaktiviert ist. Für einen Scrollbereich werden außerdem `scroll_x`, `scroll_y` und `scrolling` angegeben; `settled` zeigt an, ob noch ein sanfter Bildlauf läuft |
| `input` | Klicks, Bildläufe, Tasten und Text in derselben Reihenfolge, in der eine Person sie eingeben würde. Die Antwort ist kompakt; siehe unten |
| `screenshot` | Der vom Grafikprozessor gerenderte Fensterinhalt |
| `view_trace` | Das Ergebnis: das Ereignis, die Aktion und jede geänderte Eigenschaft |
| `show_input` | Rendert den Zeiger des Agenten, seine Klicks und die von ihm in das Fenster eingegebenen Tasten, damit sie wie in der obigen Abbildung in Screenshots und Aufzeichnungen erscheinen |
| `logs` | Die von der Anwendung protokollierten Daten in der Darstellung einer Browserkonsole. Siehe unten |
| `frame_timing` | Wie flüssig das Fenster gerendert wurde. Siehe unten |
| `start_video`, `stop_video` | Eine Aufzeichnung des Fensters |
| `list_properties`, `get_property`, `set_property` | Die benannten Eigenschaften, gelesen und geändert. Siehe unten |
| `windows`, `select_window`, `raise_window` | Die geöffneten Fenster, das Fenster, auf das die anderen Werkzeuge einwirken, und die Anforderung, es in den Vordergrund zu bringen. Siehe unten |
| `close_window` | Fordert das Fenster wie dessen Schließen-Schaltfläche zum Schließen auf |
| `add_components`, `replace_components` | Ändert die Widgets für ein Experiment ausschließlich im Arbeitsspeicher, sodass die Änderungen bei einem Neustart verloren gehen |

### Antworten auf Eingaben

`input` antwortet mit `ok`, `focused` (der ID des fokussierten Widgets), `viewport` und `settled`,
nicht mit dem gesamten Baum, der pro Klick etwa 58 KB groß war. Legen Sie `"inspect": "changed"` fest, um zusätzlich
die Widgets zu erhalten, deren Zustand oder Begrenzungen von der letzten Antwort von `inspect` oder `changed`/`full`
abweichen. Nicht mehr vorhandene IDs werden dabei als `removed` zurückgegeben; mit `"inspect": "full"` werden alle Widgets zurückgegeben.
`add_components` und `replace_components` akzeptieren dieselbe Option, deren Standardwert `changed` ist.
Sanfter Bildlauf wird über mehrere Frames animiert. Ein scrollender `input`-Batch wartet vor der Antwort
bis zu 3 Sekunden darauf, dass der Bildlauf endet. Dadurch geben `bounds` die aktuellen Positionen der Widgets an,
und `settled` zeigt an, ob der Bildlauf beendet wurde.

### Ausgeblendete Fenster

Ein verdecktes oder minimiertes Fenster wird möglicherweise nicht mehr gerendert, weil ein Wayland-Compositor – darunter der von GNOME –
einem ausgeblendeten Fenster keine Frames sendet und ein Fenster nur beim Rendern aktualisiert wird.
Nach etwa 2 Sekunden ohne Frame antworten `inspect`, `list_properties`, `get_property` und
`frame_timing` anhand des zuletzt gerenderten Frames mit `"stale": true` und
`last_frame_age_ms`. Werkzeuge, die einen Frame benötigen, beispielsweise `input` und `screenshot`, schlagen
sofort mit „the window isn't drawing“ fehl, statt 30 Sekunden zu warten. Decken Sie das Fenster wieder auf, damit
sie erneut funktionieren. `raise_window` fordert das Fenstersystem lediglich auf, das Fenster anzuheben und zu fokussieren;
der Compositor kann dies ablehnen. GNOME unter Wayland ignoriert die Fokusanforderung eines Programms, obwohl
das Werkzeug bestätigt, dass es sie gestellt hat. Falls das Fenster nicht in den Vordergrund kommt, bringen Sie es selbst dorthin.

Unter Linux hat ein ausgeblendetes Fenster, beispielsweise eines, das über ein Taskleistensymbol angezeigt wird, erst Inhalt, nachdem es erstmals eingeblendet wurde. Daher führt `windows` es vorher nicht auf.

### Adresse bereits belegt

Wenn ein anderer Durchlauf die Adresse noch belegt, meldet das Protokoll dies sofort, und das Fenster wartet bis zu
30 Sekunden auf dessen Beendigung. Dies wird von `wails3 dev` benötigt, wenn es den neuen Build startet, bevor der
alte beendet wurde.

### Zwischenablage

Unter `WAILS_FLUIDUI_MCP` besitzt jedes Fenster eine private Zwischenablage für die Sitzung des Agenten,
sodass ein Test Ihre Daten nicht berührt. Kopieren und Einfügen innerhalb der Anwendung funktionieren, aber
das Einfügen von Text, der in einem anderen Programm kopiert wurde, bewirkt nichts. Legen Sie
`WAILS_FLUIDUI_MCP_CLIPBOARD=system` fest, um stattdessen die Zwischenablage des Systems zu verwenden.

### Neuerstellungen

Bei jedem Speichern unter `wails3 dev` wird die Anwendung unter derselben Adresse neu gestartet. Ihre
Eigenschaften und eingegebenen Inhalte werden dabei wiederhergestellt.

### Eigenschaften

`list_properties` listet die benannten Eigenschaften der Anwendung jeweils mit ihrem Go-Typ und
Wert auf; `get_property` liest eine davon. Dies sind die Namen, die bei einer Neuerstellung erhalten bleiben, beispielsweise
`name.value` für eine an das Feld `name` gebundene Eigenschaft. Siehe
[Zustand über eine Neuerstellung hinweg beibehalten](/experimental/fluidui/rebuild-state/). `set_property` ändert
eine Eigenschaft während der Ausführung der Anwendung so, wie es ein Steuerelement tun würde. Gebundene Elemente folgen dieser Änderung. Der
Wert ist JSON des Eigenschaftstyps, beispielsweise `"Ada"` oder `5`; ein Wert des falschen Typs
wird abgelehnt. Ein `fluidui.Nav` akzeptiert eine Position wie `"settings"` oder einen vollständigen Verlauf,
`{"entries": ["home", "settings"], "at": 1}`. Eine geheime Eigenschaft wird ohne Wert aufgeführt und kann weder
gelesen noch geändert werden. `view_trace` zeigt jede Änderung als `set from outside` an.

### Protokolle

`logs` gibt zurück, was die Anwendung seit dem Öffnen ihres ersten Fensters mit dem Go-Paket `log`
geschrieben hat. Dies umfasst den Standard-Logger von slog und die eigenen Meldungen des Toolkits in der Darstellung
einer Browserkonsole. Übergeben Sie den `next` der letzten Antwort als `since`, um nur neue Einträge
zu lesen. Direkt in stderr geschriebene Daten oder Logger mit eigenem Handler, beispielsweise der Anwendungs-Logger von Wails,
werden nicht erfasst. Damit diese ebenfalls gelesen werden, protokollieren Sie über
`slog.Default()`. Die letzten 2000 Zeilen werden aufbewahrt.

### Frame-Timing

`frame_timing` misst, wie flüssig das Fenster zeichnet. Rufe es mit `"reset": true` auf, führe den zu messenden Vorgang aus (durch eine lange Liste scrollen, eine Seite öffnen) und rufe es dann erneut auf. Für jeden Frame, der das Bild geändert hat, meldet es die seit dem vorherigen Frame vergangene Zeit und die dafür benötigte CPU-Zeit als p50, p95, p99 und Höchstwert in Millisekunden sowie den Anteil dieser Frames, die langsamer waren als eine Bildwiederholung mit 60, 120 beziehungsweise 144 Hz. Während ein Agent verbunden ist, zeichnet das Fenster außerdem mit konstanter, höchstens der Bildwiederholrate des Displays entsprechender Rate Frames, die nichts ändern. Diese zählen zu den Frames pro Sekunde, aber nicht zu den Zeitmessungen. Die Eingaben des Agenten werden beim nächsten dieser Frames verarbeitet, sodass die erste Änderung nach einem Klick auf einen solchen Frame wartet. Miss daher Scrollvorgänge und Animationen, die fortlaufend Frames zeichnen, statt einzelner Klicks. Die eigene Verarbeitungszeit der GPU wird nicht gemessen.

### Zugriff

Bei einem einfachen `wails3 dev` bleibt dies deaktiviert, da alles auf deinem Computer die Adresse erreichen könnte und eine fertig gebaute Anwendung den Dienst überhaupt nicht bereitstellen kann.

Weiter: [Tutorial: Mit einem KI-Agenten bauen](/experimental/fluidui/agent-tutorial/).
