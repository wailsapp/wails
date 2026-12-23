---
title: "Komponenten und Themes"
description: "Eigene Komponenten aus Views und eigene Themes erstellen."
slug: "experimental/constructor/components-themes"
sourcePath: "experimental/constructor/components-themes.md"
---

## Eigene Komponente erstellen

Eine Komponente ist eine Datei, die andere Komponenten kombiniert. Um in Constructor eine Komponente zu erstellen, öffnen Sie im Inspector die Registerkarte **Project** und wählen Sie **New component…**. Die Komponente wird neben dem Design geöffnet. Mit **Edit stat-tile** auf derselben Registerkarte können Sie sie später erneut öffnen. Alternativ im Terminal:

@image{light="/assets/constructor/component-wizard-light.webp" dark="/assets/constructor/component-wizard-dark.webp" alt="Der erste Schritt von „New component“: leer beginnen, eine vorhandene Komponente klonen oder einen Agenten mit der Erstellung beauftragen" expand}

```sh
wails3 edit new component stat-tile
```

### Komponentendatei erstellen

Ersetzen Sie den gesamten Inhalt von `views/components/stat-tile.component.json` durch Folgendes und speichern Sie die Datei:

```json
{
  "version": 1,
  "description": "A number with a caption",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "events": ["press"],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 3 } },
      { "id": "open", "type": "button", "props": { "label": "Open" }, "events": { "click": "{press}" } }
    ]
  }
}
```

### Komponente in einer View verwenden

Fügen Sie die Komponente wie jede andere Komponente zur Liste `children` Ihrer View hinzu. Sie können `value` direkt festlegen oder binden. Die Bindung erreicht jede innere Eigenschaft, die exakt `{value}` lautet:

```json
{
  "id": "taps",
  "type": "stat-tile",
  "props": { "caption": "Taps" },
  "bindings": { "value": { "source": "preferences.count", "mode": "oneWay" } }
}
```

Die Komponente erscheint direkt nach dem Speichern und wird in Constructors Library unter Project aufgenommen. Da sie ausschließlich Standard-Steuerelemente verwendet, funktioniert sie mit jedem Theme. Ein Knoten vom Typ `{ "type": "slot" }` kennzeichnet, wo untergeordnete Elemente eingefügt werden. Um die Komponente in einem anderen Projekt wiederzuverwenden, kopieren Sie die Datei.

### Komponentenereignisse

Die Ereignisse einer Komponente funktionieren, bevor Go-Code vorhanden ist. `events` deklariert `press`, und die Schaltfläche löst es mit `{press}` aus. Klicken Sie auf Open, damit `component event` in der Konsole erscheint. Wenn Sie so weit sind, verbinden Sie es mit `"events": { "press": "preferences.tap" }` mit einer Aktion. Um auf jede Komponente zu reagieren, fügen Sie stattdessen nach `LoadView` Folgendes zu `main.go` hinzu:

```go
page.OnComponentEvent(func(event view.ComponentEvent) {
	log.Printf("%s %q raised %s", event.Component, event.Node, event.Event)
})
```

### Komponente zur Laufzeit hinzufügen

Komponenten sind Daten. Daher kann eine Anwendung auch zur Laufzeit eine Komponente aus einer beliebigen Quelle entgegennehmen, etwa aus einer vom Benutzer ausgewählten Datei oder aus der Antwort eines Servers. Wenn `bindings` in `main.go` bereits vorhanden ist und `data` den Inhalt einer Komponentendatei als `[]byte` enthält:

```go
err := bindings.RegisterComponent("stat-tile", data)
```

Von diesem Zeitpunkt an ist sie eine Komponente wie jede andere, und geöffnete Views, die sie verwenden, werden neu dargestellt. Das funktioniert auch in gebauten Anwendungen. So können Plugins oder LLMs eine Anwendung um Komponenten erweitern.

## Eigenes Theme erstellen

### Integrierte Erscheinungsbilder vergleichen

Es gibt zwei integrierte Erscheinungsbilder: `borealis` und `australis`. Um sie zu vergleichen, wählen Sie eines unter **Look** auf der Registerkarte **Project** des Inspectors aus. Die Zeichenfläche ändert sich sofort, während die Bedienfelder von Constructor unverändert bleiben. Klicken Sie auf **Save all**, um die Auswahl in die View-Datei zu übernehmen. Die laufende Anwendung übernimmt sie ebenfalls. Manuell tragen Sie `theme.family` am Anfang Ihrer View ein. Der Übergang zwischen hellem und dunklem Modus erfolgt fließend: Probieren Sie in der laufenden Anwendung **Appearance** aus.

@image{light="/assets/constructor/project-tab-light.webp" dark="/assets/constructor/project-tab-dark.webp" alt="Die Registerkarte „Project“ des Inspectors: Erscheinungsbild, Primärfarbe und Eckenradius des Themes sowie neue Views, Komponenten und Themes" expand}

### Eigenes Theme erstellen

Um ein eigenes Theme zu erstellen, wählen Sie im Tab „Project“ **New theme…**. Dadurch wird die Datei neben dem Entwurf geöffnet. Alternativ können Sie eine Theme-Datei erstellen. In Go liest `skins.ParseTheme` dasselbe Format, und `window.Theme` übernimmt den Rückgabewert. So erstellen Sie die Datei im Terminal:

```sh
wails3 edit new theme brand
```

Ersetzen Sie den gesamten Inhalt von `views/themes/brand.theme.json` durch Folgendes:

```json
{
  "extends": "australis",
  "tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
  "dark": { "primary": "#a78bfa" },
  "metrics": { "buttonHeight": 40 }
}
```

### Theme anwenden

Wählen Sie unter Look die Option **Brand** aus oder legen Sie `"theme": { "family": "brand" }` in Ihrer View fest und speichern Sie. Alle Steuerelemente übernehmen das Theme, da ein Theme dieselben Widgets verändert, statt sie zu ersetzen. Bei einem falsch geschriebenen Token werden die verwendbaren Namen angezeigt.

Eine Anwendung kann das Theme auch zur Laufzeit ändern, beispielsweise über eine Einstellungsansicht, indem sie `page.SetFamily("brand")` auf der geladenen View verwendet. Die Steuerelemente behalten ihren Zustand.

Als Nächstes: [Mit einem KI-Agenten arbeiten](/experimental/constructor/agents/).
