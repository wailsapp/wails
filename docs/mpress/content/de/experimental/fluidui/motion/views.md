---
title: "Bewegung in Ansichten"
description: "Eintritt, Austritt, Hover-Effekte, Voreinstellungen, Effekte und Morph-Zustände zu FluidUI-JSON-Ansichten hinzufügen"
slug: "experimental/fluidui/motion/views"
sourcePath: "experimental/fluidui/motion/views.md"
---

Eine Ansichtsdatei kann das meiste aus diesem Leitfaden ohne Go umsetzen. Jeder Knoten kann einen Schlüssel `motion` besitzen, der dieselben `MotionSpec`, Komponentenübergänge und Morph-Zustände wie in Go für dieselben Widgets bereitstellt. Wie der Rest der Datei wird er bei laufender Anwendung neu geladen.

## Eintritt und Austritt

`enter` gibt an, wie ein Knoten eingeblendet wird, und `exit`, wie er ausgeblendet wird. Beide benennen eine beliebige der 97-Animationen in `preset`, jeweils mit eigenen Werten für `duration` und `delay` in Sekunden:

<!-- view: title -->
```json
{
  "id": "title",
  "type": "heading",
  "props": { "text": "Welcome", "level": 2 },
  "motion": {
    "enter": { "preset": "fadeInUp", "duration": 0.3, "delay": 0.1 },
    "exit": { "preset": "fadeOutDown", "duration": 0.2 }
  }
}
```

`exit` wird abgespielt, wenn eine `visible`-Bindung den Knoten ausblendet. Beim erneuten Einblenden wird die Eintrittsanimation wieder abgespielt.

Wenn du eine Zeitangabe weglässt, liefert `transition` sie oder, falls dort ebenfalls keine angegeben ist, die Voreinstellung selbst. Auf einen Austritt wird nur gewartet, wenn `exit.delay` dies angibt.

Anstelle einer Voreinstellung kann `enter` den Ausgangszustand des Knotens und `exit` seinen Endzustand angeben. Die Animation verläuft zwischen diesem Zustand und der Anordnung des Knotens im Layout:

<!-- view: card -->
```json
{
  "id": "card",
  "type": "card",
  "motion": {
    "enter": { "opacity": 0, "y": 24 },
    "exit": { "opacity": 0, "scale": 0.9 },
    "hover": { "scale": 1.03 },
    "tap": { "scale": 0.97 },
    "transition": { "duration": 0.3, "ease": "easeOut" }
  },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

`hover`, `tap` und `focus` gelten, solange sie wahr sind.

Diese Eigenschaften können animiert werden: `opacity`, `x`, `y`, `xPercent`, `yPercent`, `scale`, `scaleX`, `scaleY`, `rotate`, `blur`, `brightness`, `saturation`, `contrast`, `grayscale` und `sepia`.

Eine Datei kann außerdem `"preset": "fadeInUp"` und `"exitPreset": "fadeOutDown"` neben `enter` und `exit` angeben. Dies ist die ältere Schreibweise für dasselbe Verhalten. Sie funktioniert weiterhin; bei der nächsten Bearbeitung in Constructor wird sie verschoben.

## Übergang

`transition` akzeptiert `duration` und `delay` in Sekunden, `ease` sowie `repeat`, wobei -1 unbegrenzt fortgesetzt wird. Damit wird die Dauer für alles festgelegt, was `enter` und `exit` auslassen, sowie für Hover-, Druck-, Effekt- und Zustandsanimationen. Verwende für eine Feder ausschließlich `spring`: `default`, `gentle`, `wobbly`, `stiff`, `slow`, `snappy` oder `molasses`.

`ease` ist entweder `linear`, `easeIn`, `easeOut`, `easeInOut`, `sineOut`, `sineInOut`, `cubicOut`, `cubicInOut`, `expoOut`, `circOut`, `backOut`, `elasticOut` oder `bounceOut`. Ein Effekt oder Zustand bewegt sich mit `linear`, `easeOut`, `easeInOut` oder einer Feder.

## Effekte

`effect` ist ein [Komponentenübergang](/experimental/fluidui/motion/transitions/). Er wird abgespielt, wenn sich eine `visible`-Bindung ändert, während der Knoten seinen Platz im Layout beibehält. Der Wert ist entweder `fade`, `slide`, `scale`, `blur`, `wipe`, `iris`, `dissolve`, `pixelate`, `ripple` oder `none`:

<!-- view: details -->
```json
{
  "id": "details",
  "type": "card",
  "motion": { "effect": "iris", "transition": { "duration": 0.6, "ease": "easeInOut" } },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

Ein benutzerdefinierter Shader ist nur über Go in `fluidui.TransitionShader` verfügbar. Er ist ein Programm, für dessen Kompilierung `wails3 edit check` keine GPU besitzt; außerdem kann eine Ansichtsdatei von allem geschrieben werden, das eine Datei schreiben kann.

## Zustände

`states` benennt die Darstellungen eines Knotens, und `state` gibt seinen Anfangszustand an. Eine `state`-Bindung wählt einen davon aus; der Wechsel ist ein [Morph](/experimental/fluidui/motion/morphing/). Das `style` eines Zustands enthält die Abweichungen von den eigenen Eigenschaften des Knotens und verwendet dieselben Stileigenschaften wie der Rest der Datei. `parts` übernimmt dieselbe Aufgabe für die darin enthaltenen Knoten:

<!-- view: panel -->
```json
{
  "id": "panel",
  "type": "card",
  "style": { "width": "220px", "height": "90px", "background": "#3b4cca", "border-radius": "10px" },
  "motion": {
    "state": "small",
    "states": {
      "small": {},
      "large": {
        "style": { "width": "460px", "height": "170px", "background": "#d64678", "border-radius": "40px" },
        "parts": { "panel-text": { "style": { "opacity": "0.6" } } }
      }
    },
    "transition": { "duration": 0.6, "ease": "easeInOut" }
  },
  "bindings": { "state": { "source": "home.look", "mode": "oneWay" } },
  "children": [
    { "id": "panel-text", "type": "text", "props": { "text": "A morph between view states" } }
  ]
}
```

@image{src="/assets/guides/motion/view-morph.gif" alt="Eine Ansicht beim Morphing zwischen zwei Zuständen" expand}

Füge dem Go-Typ hinter der Ansicht `Look fluidui.Property[string]` hinzu. Wenn du den Wert auf `large` setzt, wird der Morph ausgeführt. Ein leerer Wert bezeichnet den Anfangszustand. Innerhalb einer Komponentendatei kann ein Zustand nur den eigenen Wurzelknoten der Komponente neu gestalten, da die darin enthaltenen Knoten bei jeder Verwendung umbenannt werden.

## Seiten und Szenen

Ein `pages`-Knoten zeigt jeweils eines seiner untergeordneten Elemente als Bildschirm einer Anwendung an. Seine `value`-Bindung benennt die anzuzeigende Seite anhand ihrer ID oder ihres Namens. Dadurch kann eine Umschaltgruppe oder können die Einträge der obersten Ebene eines Navigationsmenüs zwischen den Seiten wechseln, wenn sie an dieselbe Eigenschaft gebunden sind. `motion.scene` ist ein [Szenenübergang](/experimental/fluidui/motion/scenes/): Er bestimmt, was die Seiten tun und wie übereinstimmende Knoten auf zwei Seiten von einer zur anderen fliegen:

<!-- view: screens -->
```json
{
  "id": "pages_1",
  "type": "pages",
  "bindings": { "value": { "source": "home.page", "mode": "oneWay" } },
  "motion": {
    "scene": {
      "effect": "slide",
      "angle": 90,
      "transition": { "duration": 0.5, "ease": "easeInOut" },
      "links": [ { "from": "text_1", "to": "text_2", "fade": "through" } ],
      "parts": [ { "id": "text_3", "effect": "slide", "delay": 0.15 } ]
    }
  },
  "children": [
    { "id": "column_1", "type": "column", "name": "Home", "children": [
      { "id": "heading_1", "type": "heading", "props": { "text": "Good morning" } },
      { "id": "card_1", "type": "card", "children": [ { "id": "text_1", "type": "text", "props": { "text": "Recent project" } } ] }
    ] },
    { "id": "column_2", "type": "column", "name": "Projects", "children": [
      { "id": "heading_2", "type": "heading", "props": { "text": "Projects" } },
      { "id": "card_2", "type": "card", "children": [ { "id": "text_2", "type": "text", "props": { "text": "Open project" } } ] },
      { "id": "text_3", "type": "text", "props": { "text": "Website · Mobile app · Brand" } }
    ] }
  ]
}
```

Die Paare werden ausschließlich anhand der Datei vorgeschlagen, niemals anhand der Angaben der Knoten: zuerst zwei Knoten mit demselben `motion.sceneKey`, dann zwei Instanzen derselben Projektkomponente und schließlich zwei Instanzen derselben Katalogkomponente, die auf jeder Seite unter gleichartigen Elementen an derselben Stelle stehen. Hier bilden die Überschriften ein Paar, weil sie jeweils die ersten ihrer Seite sind; dasselbe gilt für die Karten. Überschriften, Karten, Bilder, Avatare, Statistiken, Diagramme, Tabellen, Listen, Fortschrittsbalken, Badges und Symbole werden anhand ihrer Position zu Paaren verbunden; Layout-Elemente und Fließtext nicht. Ein Knoten innerhalb eines Paars bewegt sich mit diesem.

Die Datei speichert nur Angaben, die den Vorschlag ändern. Eine Verknüpfung mit `"off": true` schließt ein Paar aus; eine Verknüpfung zwischen zwei Knoten, die sonst kein Paar bilden würden, fügt es hinzu. Eine Verknüpfung kann außerdem `fit` (`stretch`, `width` oder `position`), `fade` (`through` oder `across` für einen Übergang über die gesamte Szene; Text geht standardmäßig über), `delay` und `transition` angeben. Ein Teil erhält eine eigene Eintrittsanimation: `effect`, `delay` und `transition`, mit `distance`, `angle`, `scale` und `blur` wie bei einem Effekt. `effect` für die Szene ist entweder `fade`, `slide`, `scale`, `blur` oder `none`; `noMorph` lässt die Vorschläge aus.

Wähle in Constructor den Seitenknoten aus und öffne **Bewegung**, um all diese Einstellungen anzuzeigen und zu ändern sowie die Animation auf der Arbeitsfläche abzuspielen.

## Überprüfen

`wails3 edit check` validiert Bewegungen wie den Rest der Datei und nennt den Fehler sowie die möglicherweise beabsichtigte Angabe:

```text
home.view.json node card property motion.enter.opcity: unknown property; did you mean opacity?
```

`wails3 edit list` gibt unter `motion` aus, was `motion` akzeptiert: seine Schlüssel, Eigenschaften und Voreinstellungen sowie die gängigen Eintritte, Austritte, Easing-Funktionen, Federn und Effekte. Das Werkzeug `wails_view_catalog` in `wails3 mcp` stellt Agenten dieselben Informationen bereit, und `wails_view_check` validiert sie.

Die Arbeitsfläche von Constructor zeigt einen ruhenden Knoten, damit Animationen die Bearbeitung nicht behindern, und behält beim Speichern den Schlüssel `motion` bei. Der Inspector enthält einen Tab „Motion“ mit „Enter“ und „Exit“. „Play“ zeigt beide Animationen auf der Arbeitsfläche, ohne die Datei zu ändern. `wails3 shot` und `wails_view_shot` zeigen, wo die Animation endet. Reduzierte Bewegung funktioniert wie [in Go](/experimental/fluidui/motion/#reduced-motion).

`wails3 edit eject` schreibt Bewegungen als Go-Code in Form von `WithMotion` und `WithAnimationPreset` sowie einen Seitenknoten als `fluidui.Pages`, wobei die Paare seiner Szene ausgeschrieben werden. Morph-Zustände benötigen Go-Code, der die Änderungen angibt. Daher hinterlässt es ein `TODO`, das sie benennt.

Views können Filter wie `blur` und `brightness` animieren und verfügen über den oben beschriebenen Effekt `wipe`. Einige Funktionen sind nur in Go verfügbar: Textanimationen, `WithWipe`, Varianten, Ziehen, Zeitleisten, Partikel, Glas und Shader. Ein `go-element`-Knoten kann jede davon in eine View einfügen. Weitere Informationen findest du im View-Leitfaden in `AGENTS.md` deines Projekts.

Als Nächstes: [Komponentengalerie](/experimental/fluidui/components/).
