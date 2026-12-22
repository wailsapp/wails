---
title: "Tutorial: Mit einem KI-Agenten entwickeln"
description: "Verbinden Sie einen Coding-Agenten mit Wails, lassen Sie ihn eine Anwendung erstellen und Komponenten hinzufügen, und bedienen Sie anschließend das Ergebnis."
slug: "experimental/fluidui/agent-tutorial"
sourcePath: "experimental/fluidui/agent-tutorial.md"
---

In diesem Tutorial erledigt ein Coding-Agent die Arbeit, während Sie zusehen. Er erstellt eine Anwendung, prüft seine Darstellung, fügt eine Komponente hinzu, verwendet sie dreimal und betätigt anschließend die Schaltflächen in der laufenden Anwendung. In der zweiten Hälfte fügt er einem aus Views bestehenden Projekt eine Komponente hinzu: zuerst als Datei und dann in Constructor, während Sie zusehen.

@image{light="/assets/fluidui/agent-tutorial-light.webp" dark="/assets/fluidui/agent-tutorial-dark.webp" alt="Die in diesem Tutorial vom Agenten erstellte Anwendung: ein Begrüßungsformular über drei Kacheln, die aus einer einzigen Komponente bestehen" expand}

Das dauert etwa 20 Minuten. Sie benötigen:

- `wails3` mit aktiviertem FluidUI, wie unter [Aktivieren](/experimental/fluidui/#turn-it-on) beschrieben. `wails3 doctor` sollte erfolgreich ausgeführt werden.
- Einen Agenten, der [MCP](https://modelcontextprotocol.io) unterstützt. Die hier angegebenen Befehle gelten für [Claude Code](https://claude.com/claude-code); zusätzlich finden Sie die Entsprechungen für Codex und für jeden Agenten, der die übliche JSON-Konfiguration liest.

## Drei Server

Ein Agent greift über drei MCP-Server auf Wails zu. Sie lernen alle drei kennen:

| Server | Gestartet mit | Wofür der Agent ihn verwendet |
| --- | --- | --- |
| `wails3 mcp` | Der Agent startet ihn | Erstellt Projekte, stellt sie dar, bearbeitet Views, Komponenten und Datendateien und führt Builds aus |
| Die laufende Anwendung | `WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev` | Erkennt Widgets, klickt und tippt, erstellt Screenshots und liest aus, was geschehen ist |
| Constructor | **Neue Komponente**, dann **Einen Agenten mit ihrer Erstellung beauftragen** | Erstellt im Komponenten-Editor eine Komponente, während Sie zusehen – jeweils einen rückgängig zu machenden Schritt nach dem anderen |

Der Agent liest außerdem `AGENTS.md`, das in jedem neuen Projekt vorhanden ist. Es ist der Leitfaden für diese Projektart: wie sie ausgeführt wird, wie Widgets, Zustand und Komponenten funktionieren und wozu die einzelnen Werkzeuge dienen. Eine danebenliegende `CLAUDE.md` verweist Claude Code darauf.

Dies sind nicht die [LLM Control (MCP)](/guides/mcp-service/)-Server. Diese sind für Webanwendungen vorgesehen, die mit dem Tag `mcp` erstellt wurden.

## 1. `wails3 mcp` verbinden

### Server hinzufügen

Erstellen Sie einen Ordner, in dem der Agent arbeiten kann, und fügen Sie dort den Server hinzu:

```sh
mkdir agent-apps
cd agent-apps
claude mcp add wails -- wails3 mcp
```

### Andere Agenten

Für Codex: `codex mcp add wails -- wails3 mcp`. Jeder andere Agent verwendet diese Konfiguration:

```json
{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }
```

### Verbindung prüfen

Prüfen Sie, ob die Verbindung hergestellt wird:

```sh
claude mcp list
```

```text
wails: wails3 mcp - ✔ Connected
```

### Geltungsbereich und Token

Der Agent startet den Server in seinem Arbeitsordner, und der Server funktioniert nur innerhalb dieses Ordners. Die Anweisungen des Servers, die ein Agent beim Verbindungsaufbau liest, enthalten ein Token. Der Agent sendet es als `token` mit jedem Werkzeug, das etwas ändert oder einen Prozess startet. Werkzeuge, die nur lesen oder darstellen, benötigen keines. Sie müssen es nicht kopieren.

Mit `claude mcp add` gilt der Server nur für diesen Ordner. Mit `--scope project` wird stattdessen `.mcp.json` geschrieben, sodass er für alle verfügbar ist, die den Ordner öffnen. Claude Code führt ihn dann als „Genehmigung ausstehend“ auf, bis Sie dort `claude` starten und ihn genehmigen.

## 2. Eine Anwendung erstellen lassen

### Die Anwendung anfordern

Starten Sie den Agenten in `agent-apps` und bitten Sie ihn:

```text
Use the wails MCP server to make a native Wails application called pulse. It has a
greeting form, and under it two tiles: Visits 1,204 and Sign-ups 87. Show me a picture.
```

### Welche Aufrufe der Agent ausführt

Beobachten Sie seine Aufrufe:

1. `wails_project_templates` listet die Vorlagen auf. Die mit `native` gekennzeichneten Vorlagen werden ohne Web-Frontend auf der GPU dargestellt. `fluid-starter` ist eine leere Vorlage; die sechs Layouts, darunter `fluid-sidebar` und `fluid-tray`, enthalten bereits eine angelegte Anwendungsstruktur.
2. `wails_project_init` erstellt mit `name: pulse` und `template: fluid-starter` den Inhalt von `agent-apps/pulse` und gibt ihn zurück.
3. Er liest `pulse/AGENTS.md` und `main.go` und ändert `main.go` mit seinen eigenen Dateiwerkzeugen. Die gesamte Benutzeroberfläche befindet sich in dieser einen Datei.
4. `wails_project_shot` erstellt die Anwendung und stellt ihr erstes Fenster dar, ohne ein Fenster auf dem Bildschirm zu öffnen, und gibt das Bild zurück. Schlägt der Build fehl, werden stattdessen die Compilermeldungen zurückgegeben, jeweils mit Datei und Zeile. Der Agent korrigiert daraufhin den Code und versucht es erneut.

### Fenstergröße und Bilder

Das Fenster der Startvorlage ist 420 × 220 groß, und eine Aufnahme zeigt nur, was hineinpasst. Rechnen Sie damit, dass der Agent die Kacheln auf seinem ersten Bild abgeschnitten oder zusammengedrängt sieht und daraufhin gemäß `AGENTS.md` die Werte `Width` und `Height` in `FluidUIWindowOptions` erhöht. Für das Formular und eine Kachelzeile reichen 560 × 300. Ein Bild wird mit der Skalierung des Displays dargestellt: 1120 × 600 auf einem Retina-Mac und 560 × 300 auf einem Display mit 100 % Skalierung.

Falls er stattdessen eine Webanwendung erstellt, hat er die Standardvorlage gewählt. Fordern Sie `fluid-starter` ausdrücklich namentlich an.

## 3. Eine Komponente hinzufügen

### Die Änderung anfordern

Fordern Sie eine Änderung an, für die dasselbe Oberflächenelement mehrfach benötigt wird:

```text
Make the tile a component, and add a third one: Revenue £3,420.
```

### Die Komponente in Go

In Go ist eine Komponente eine Funktion, die ein `Element` zurückgibt. Da `AGENTS.md` die Vorgehensweise zeigt, schreibt der Agent eine solche Funktion:

```go
// statTile is a caption over a large number.
func statTile(id, caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).ID(id+"-caption").FontSize(12).Muted(),
		fluidui.Text("").ID(id+"-value").BindText(value).FontSize(28).Weight(700),
	).ID(id).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

```go
visits, signups, revenue := fluidui.NewProperty("1,204"), fluidui.NewProperty("87"), fluidui.NewProperty("£3,420")
fluidui.FlexRow(
	statTile("visits", "Visits", visits),
	statTile("signups", "Sign-ups", signups),
	statTile("revenue", "Revenue", revenue),
).ID("tiles").Gap(12)
```

### Was sie wiederverwendbar macht

Zwei Eigenschaften machen sie wiederverwendbar. Jede enthaltene ID beginnt mit der übergebenen ID, da IDs innerhalb eines Fensters eindeutig sein müssen. Deshalb lautet die ID für die Zahl der zweiten Kachel `signups-value`. Außerdem nimmt die Komponente ihren Wert als `fluidui.Ref` entgegen, sodass er durch eine Eigenschaft gesteuert wird. Setzen Sie `revenue` über eine Aktion, und die Kachel übernimmt die Änderung. Mit `Grow(1).Basis(fluidui.Px(0))` erhalten die drei Kacheln gleich große Anteile der Zeile.

`wails_project_shot` zeigt das Ergebnis – das Bild oben auf dieser Seite – in einem 560 breiten Fenster. In einem schmaleren Fenster wird „£3,420“ umgebrochen, woraufhin der Agent das Fenster wieder verbreitert.

## 4. Die laufende Anwendung verwenden lassen

Eine Aufnahme zeigt nur den ersten Frame. Um Schaltflächen zu betätigen, benötigt der Agent die laufende Anwendung und eine Loopback-Adresse, über die er sie erreichen kann. Öffnen Sie ein eigenes Terminal in `agent-apps/pulse`:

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

### Mit der laufenden Anwendung verbinden

Sobald das Fenster geöffnet ist, enthält das Protokoll `View automation: http://127.0.0.1:8765/mcp`. Fügen Sie diesen Server ausgehend von `agent-apps` zum Agenten hinzu:

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp
```

Für Codex: `codex mcp add app --url http://127.0.0.1:8765/mcp`. Starten Sie den Agenten neu, damit er den neuen Server erkennt, und bitten Sie ihn:

```text
In the running app, type Ada in the name field, press Greet, and show me the window.
```

### Was der Agent tut

Er ruft `inspect` auf, um ID und Position jedes Widgets zu ermitteln. Anschließend verwendet er `input`, um wie eine Person in das Feld zu klicken, Text einzugeben und auf **Begrüßen** zu klicken. `view_trace` zeigt die dadurch ausgelösten Vorgänge: die Änderung des Felds, die Aktion der Schaltfläche und den Wechsel der Begrüßung von „Wer bist du?“ zu „Hallo, Ada“. `screenshot` gibt das Fenster so zurück, wie es auf dem Bildschirm erscheint.

### Neuaufbau beim Speichern

Bei jedem Speichern von `main.go` wird die Anwendung unter derselben Adresse neu erstellt und gestartet; der eingegebene Text wird wiederhergestellt. Schlägt während des Neustarts ein Werkzeug fehl, versucht es der Agent erneut. Wenn Sie sehen möchten, was der Agent tut, bitten Sie ihn, zuerst `show_input` aufzurufen. Die Screenshots zeigen dann seinen Zeiger, seine Klicks und seine Eingaben.

Ohne `WAILS_FLUIDUI_MCP` lauscht nichts, und eine gebaute Anwendung kann den Server nicht bereitstellen.

## 5. Komponenten in einem Views-Projekt

Ein aus Views bestehendes Projekt beschreibt seine Benutzeroberfläche in JSON-Dateien, die Constructor bearbeitet und eine laufende Anwendung bei Änderungen neu zeichnet. Dort ist eine Komponente eine Datei in `views/components/` und wird in der Bibliothek von Constructor aufgeführt. Fordern Sie den Agenten auf:

```text
Make a views project called stats with a component stat-tile, a caption over a number.
Use it twice on the home view, for Visits 1,204 and Sign-ups 87, and show me.
```

### Komponentendatei schreiben

Der Agent ruft `wails_project_init` mit `template: views-blank` auf, liest die neue Datei `AGENTS.md`, die Komponentendateien beschreibt, und schreibt `views/components/stat-tile.component.json` mit `wails_view_write`:

```json
{
  "version": 1,
  "description": "A number with a caption",
  "category": "display",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 2 } }
    ]
  }
}
```

### Komponente in einem View verwenden

Der Dateiname ist der neue Typ, daher verwendet ihn der View als `"type": "stat-tile"`. Der Agent fügt dem `children` der Seite in `views/home.view.json` eine Zeile mit zwei Elementen hinzu. Diese befinden sich unter `windows[0].root.children`. `flex-grow` mit einem `flex-basis` von null teilt die Zeile gleichmäßig auf:

```json
{
  "id": "tiles",
  "type": "row",
  "style": { "gap": "12px" },
  "children": [
    { "id": "visits", "type": "stat-tile", "props": { "caption": "Visits", "value": "1,204" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } },
    { "id": "signups", "type": "stat-tile", "props": { "caption": "Sign-ups", "value": "87" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } }
  ]
}
```

### Ergebnis prüfen

`wails_view_catalog` listet jeden Typ auf, den ein View verwenden kann, einschließlich des neuen Typs. Jeder Schreibvorgang gibt `ok` und gegebenenfalls `problems` zurück, die die fehlerhafte Datei, den Knoten und die Eigenschaft benennen. Der Agent behebt die gemeldeten Fehler. `wails_view_shot` zeichnet einen einzelnen View und zeigt dabei den Namen einer gebundenen Eigenschaft. `wails_project_shot` zeichnet die gesamte Anwendung mit ihren tatsächlichen Werten. Ein erneuter Build ist nicht erforderlich. Sobald die Datei geschrieben wurde, steht die Komponente in einer laufenden Anwendung bereit.

## 6. Eine Komponente unter Ihrer Beobachtung in Constructor erstellen

Wenn Sie jede Änderung sofort sehen und unerwünschte Änderungen rückgängig machen möchten, lassen Sie den Agenten in Constructor arbeiten:

1. Öffnen Sie das Projekt: `wails3 constructor stats`.
2. Wählen Sie in der Bibliothek **Neue Komponente…**, dann **Von einem Agenten erstellen lassen** und anschließend **Weiter**.
3. Geben Sie einen Namen wie `trend-badge` ein und beschreiben Sie den Zweck: „Die positive oder negative Änderung einer Zahl als kleines Badge“. Wählen Sie **Weiter**.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="Letzter Schritt für eine neue, von einem Agenten erstellte Komponente: der Befehl zum Hinzufügen von Constructor zu Claude Code, der MCP-Server für einen anderen Agenten und die passende Aufforderung" expand}

### Agenten verbinden

Im letzten Schritt können Sie drei Elemente kopieren:

- **Der Befehl**, der Constructor in der von Ihrem System geöffneten Shell zu Claude Code hinzufügt. Er hat folgende Form:

  ```sh
  cd <project> && claude mcp add --transport http constructor http://127.0.0.1:8766/mcp --header "Authorization: Bearer <token>"
  ```

  Das Token bleibt auf diesem Computer gespeichert, sodass Sie den Server nur einmal hinzufügen müssen.
- **Der MCP-Server** als JSON für jeden anderen Agenten.
- **Die Aufforderung**: der Name und Zweck der Komponente sowie das Projekt, formuliert mit den Namen der Tools.

Führen Sie den Befehl aus, starten Sie den Agenten im Projekt und fügen Sie die Aufforderung ein. Sobald der Agent verbunden ist, wird der Punkt darunter grün und zeigt **Verbunden** an. Sie können jetzt **Editor öffnen** wählen oder den Editor durch die erste Änderung des Agenten öffnen lassen.

### Vom Agenten verwendete Tools

Der Agent erstellt die Komponente mit diesen Tools. Jede Änderung entspricht für Sie einem einzelnen Rückgängig-Schritt, und bis `component_save` gelangt nichts in das Projekt:

| Tool | Funktion |
| --- | --- |
| `component_get` | Die geöffnete Komponente: ihre Eigenschaften, Ereignisse, Baumstruktur und etwaige Probleme |
| `component_create`, `component_open` | Eine neue Komponente beginnen oder eine vorhandene Komponente des Projekts öffnen |
| `component_catalog` | Elemente, aus denen eine Komponente aufgebaut werden kann, und mit `type` die Eigenschaften des betreffenden Elements |
| `component_set_tree`, `component_set_node` | Den gesamten Baum ersetzen oder einen einzelnen Knoten ändern |
| `component_set_props` | Bezeichnung, Beschreibung, Bibliotheksabschnitt, Eigenschaften und Ereignisse der Komponente |
| `component_expose` | Ermöglicht jeder Verwendung, eine Eigenschaft eines internen Knotens festzulegen oder ein eigenes Ereignis auszulösen |
| `component_preview` | Eine Abbildung der Arbeitsfläche und jedes Zustands im hellen und dunklen Modus |
| `component_save`, `component_delete` | `views/components/<name>.component.json` schreiben oder eine Komponente löschen |

Für das Badge ordnet der Agent ein `badge` und ein dezent dargestelltes `text` in einer Zeile an. Er stellt den Text des Badges als `change`, dessen Variante als `tone` und den Text als `period` bereit. Jede Verwendung kann dann `{ "change": "-3%", "tone": "danger" }` angeben.

### Zugriffsbeschränkungen

Constructor lauscht nur auf diesem Computer und nur, solange der Assistent oder die Komponente geöffnet ist. Er stellt ausschließlich die Komponenten-Tools bereit. Der Agent erhält keinen Zugriff auf Ihre Maus, Ihre Tastatur oder Ihre Schaltfläche zum Schließen.

## Bei Problemen

- **Der Server meldet „Genehmigung ausstehend“.** Er wurde mit `--scope project` hinzugefügt. Starten Sie `claude` in diesem Ordner und genehmigen Sie ihn, oder fügen Sie ihn ohne `--scope` erneut hinzu.
- **„liegt außerhalb des zulässigen MCP-Stammverzeichnisses“.** `wails3 mcp` funktioniert nur innerhalb des Ordners, in dem der Agent gestartet wurde. Starten Sie den Agenten in dem Ordner, der die Projekte enthält.
- **Die Tools der Anwendung antworten nicht mehr.** Bei jedem Speichern wird die Anwendung neu gestartet. Warten Sie, bis `View automation` im Protokoll erscheint, und versuchen Sie es erneut.
- **Kein Bild in einer virtuellen Maschine.** `wails3 shot` benötigt keine GPU. Legen Sie für `wails3 dev` unter Windows oder Linux `WAILS_FLUIDUI_SOFTWARE=1` fest.
- **Der Befehl von Constructor verwendet einen anderen Port als 8766.** 8766 war bereits durch einen anderen Prozess belegt, daher hat Constructor einen freien Port gewählt. Führen Sie den angezeigten Befehl aus; er enthält den richtigen Port.

Alle Tools der ersten beiden Server sind unter [Screenshots und KI-Agenten](/experimental/fluidui/agents/) aufgeführt, die View-Tools unter [Mit einem KI-Agenten arbeiten](/experimental/constructor/agents/).

Weiter: [Erstellen und paketieren](/experimental/fluidui/build/).
