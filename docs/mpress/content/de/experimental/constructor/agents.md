---
title: "Mit einem KI-Agenten arbeiten"
description: "Lass einen KI-Agenten Ansichten bearbeiten, prüfen und betrachten sowie das von ihm Erstellte bedienen."
slug: "experimental/constructor/agents"
sourcePath: "experimental/constructor/agents.md"
---

Ansichten, Komponenten, Themes und Daten sind einfache Dateien. Daher kann ein Agent ebenfalls alles in diesem Leitfaden erledigen, und jedes Projekt enthält eine
`AGENTS.md`, die erklärt, wie das geht. Lass die Anwendung laufen, damit du zusehen kannst, und bitte beispielsweise um eine Änderung wie „Füge mithilfe einer neuen Komponente einen Benachrichtigungsbereich hinzu“.
[Tutorial: Mit einem KI-Agenten entwickeln](/experimental/fluidui/agent-tutorial/) führt dich Schritt für Schritt durch den Vorgang, einschließlich einer Komponente, die in Constructor entsteht, während du zusiehst.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="Letzter Schritt für eine neue Komponente, wenn ein Agent sie erstellt: der Befehl, der Constructor zu Claude Code hinzufügt, der MCP-Server für einen anderen Agenten und die passende Aufgabenstellung" expand}

## Werkzeuge, die ein Agent verwenden kann

Der Agent verwendet dieselben Werkzeuge wie du:

```sh
wails3 edit list --json       # every component, property and theme token
wails3 edit check --json      # problems, naming the node and property at fault
wails3 edit shot --out a.png  # a picture of the view; add --height 900 for a long one
```

Agenten, die MCP unterstützen, können dies direkt mit `wails3 mcp` erledigen. Der Agent startet es, und es funktioniert
nur innerhalb des Ordners, in dem es gestartet wurde. Füge es daher dort hinzu:

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Ein anderer Agent verwendet `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
Wenn du `wails3 mcp` manuell in einem Terminal ausführst, stellt es stattdessen Streamable HTTP auf einem freien Port bereit und
gibt Adresse und Token aus. `--stdio` und `--http` legen die Auswahl fest, `--port` den Port und
`--root` den Ordner, in dem es arbeiten darf.

Es verfügt über 34 Werkzeuge. Vierzehn davon sind für
Ansichten vorgesehen: `wails_view_catalog`, `wails_view_files`, `wails_view_read`, `wails_view_write`,
`wails_view_check`, `wails_view_shot`, `wails_view_add_property`, `wails_view_add_action`,
`wails_view_method_read`, `wails_view_method_write`, `wails_view_file_read`,
`wails_view_file_write`, `wails_view_remove_property` und `wails_view_remove_action`. Acht sind für
Datenobjekte vorgesehen und kompilieren nichts: `wails_data_list`, `wails_data_read`,
`wails_data_new`, `wails_data_add_field`, `wails_data_rename_field`,
`wails_data_remove_field`, `wails_data_scaffold` und `wails_data_add_hook`. Zwölf erstellen
und starten Projekte: `wails_project_templates`, `wails_project_init`, `wails_project_inspect`,
`wails_project_shot`, `wails_project_doctor`, `wails_project_task_list`,
`wails_project_task_run`, `wails_project_build`, `wails_project_dev_start`,
`wails_project_generate_bindings`, `wails_job_status` und `wails_job_stop`.
`wails_project_shot` zeichnet die gesamte Anwendung mit ihren tatsächlichen Werten, während
`wails_view_shot` eine einzelne Ansicht zeichnet und den Namen einer gebundenen Eigenschaft anzeigt.

Jeder Schreibvorgang landet in `views/`. Dadurch wird die laufende Anwendung neu gezeichnet, und die Arbeit ist bereits
gespeichert. `wails_view_write` schreibt eine Datei, die die Validierung nicht besteht, da ein Agent einen solchen Zwischenstand häufig
durchläuft, und gibt wie `wails_view_check` auch `ok` und `problems` zurück. Schreibvorgänge benötigen
das Sitzungstoken, das `wails3 mcp` dem Agenten in seinen Anweisungen übermittelt. Lege mit
`WAILS_MCP_TOKEN` ein eigenes fest.

## Einem Agenten die laufende Anwendung zugänglich machen

Damit ein Agent die laufende Anwendung ebenfalls sehen und bedienen kann, starte sie mit einer Loopback-Adresse:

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

Der Agent kann sich anschließend für `inspect`, `screenshot`
und `input` mit `http://127.0.0.1:8765/mcp` verbinden, das soeben Erstellte bedienen und beobachten, wie das Komponentenereignis eintrifft. Dies funktioniert
auch für ein Fenster aus Go, wie
[Screenshots und KI-Agenten](/experimental/fluidui/agents/) zeigt.

### Wann der Port aktiviert ist

Ein einfaches `wails3 dev` lässt dies deaktiviert, sofern du diese Adresse nicht festlegst, da sonst alles auf
deinem Computer darauf zugreifen könnte. „Run“ in Constructor aktiviert es für diesen Durchlauf, da
Vorschau und Inspektion es verwenden: Es lauscht ausschließlich auf einem freien Port unter `127.0.0.1`, und die
Konsole gibt die Adresse aus. In einer gebauten Anwendung ist es nie vorhanden.

## Eine Komponente entsteht, während du zusiehst

Ein Agent kann mit `wails_view_write` eine Komponentendatei schreiben, ebenso wie eine Ansicht. Wenn du stattdessen zusehen möchtest,
wie er eine Komponente erstellt, und Unerwünschtes rückgängig machen willst, wähle in der
Bibliothek **Neue Komponente…** und anschließend **Einen Agenten mit der Erstellung beauftragen**. Im letzten Schritt erhältst du den Befehl, der
Constructor zu Claude Code hinzufügt, denselben Server als JSON für einen anderen Agenten sowie die passende Aufgabenstellung.
Mit **Agenten beauftragen…** im Komponenteneditor öffnest du diesen Schritt erneut für eine bereits
geöffnete Komponente.

### Werkzeuge, die der Agent erhält

Constructor lauscht dann nur auf diesem Computer unter `http://127.0.0.1:8766/mcp` oder, falls dieser Port belegt ist, auf einem freien Port,
solange der Assistent oder die Komponente geöffnet ist. Es benötigt das im Befehl enthaltene Token. Dieses wird gespeichert, sodass der Befehl nur einmal erforderlich ist. Der Agent erhält die folgenden Werkzeuge,
jedoch keinen Zugriff auf deine Maus, deine Tastatur oder deine Schließen-Schaltfläche:

| Werkzeug | Funktion |
| --- | --- |
| `component_get` | Die geöffnete Komponente: Name, Datei, Speicherstatus, Eigenschaften, Ereignisse, Baum, `ok` und `problems` |
| `component_create`, `component_open` | Eine neue Komponente beginnen, mit `clone` von einem Typ ausgehend, oder eine Komponente des Projekts öffnen |
| `component_catalog` | Woraus eine Komponente erstellt werden kann und, mit `type`, Eigenschaften, Optionen und Ereignisse des betreffenden Elements |
| `component_set_tree`, `component_set_node` | Den gesamten Baum ersetzen oder `props`, `style` oder `children` eines einzelnen Knotens ändern |
| `component_set_props` | Bezeichnung, Beschreibung, Bibliotheksbereich, Eigenschaften und Ereignisse der Komponente |
| `component_expose` | Ermöglicht jeder Verwendung, die Eigenschaft eines Knotens unter einem eigenen Namen festzulegen, oder macht das Ereignis eines Knotens zu einem Ereignis der Komponente |
| `component_preview` | Ein Bild der Arbeitsfläche und jedes Zustands, jeweils im hellen und dunklen Modus |
| `component_save` | Schreibt `views/components/<name>.component.json` und weist Inhalte zurück, die nicht geladen werden könnten |
| `component_delete` | Löscht eine Komponente; solange sie verwendet wird, wird dies abgelehnt, sofern `inline_uses` nicht wahr ist |

Jede Änderung entspricht einem Rückgängig-Schritt, und nichts gelangt in das Projekt, bevor `component_save` ausgeführt wird.

Als Nächstes: [Hintergründe, shadcn-Import, Animationen, Fenster und Builds](/experimental/constructor/more/).
