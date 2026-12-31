---
title: "Hintergründe, shadcn-Import, Animationen, Fenster und Builds"
description: "Hintergründe, Konvertierung eines shadcn/ui-Frontends, Animationen, weitere Fenster und das Erstellen eines Projekts mit Views."
slug: "experimental/constructor/more"
sourcePath: "experimental/constructor/more.md"
---

## Hintergründe in einer View

`background` unterstützt dieselben Möglichkeiten wie CSS: Farben, `linear-gradient(...)`, `radial-gradient(...)`,
`url(file)` und Ebenen daraus sowie `background-size`, `background-repeat` und
`background-position`. Die `var(--w-accent)`-Token dienen als Farbstopps und folgen einem
Theme-Wechsel:

<!-- view: background -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px", "border-radius": "16px",
  "background": "#102030 url(photo.jpg)",
  "background-size": "cover", "background-repeat": "no-repeat", "background-position": "center"
} }
```

Die Datei eines Bildes wird wie das `src` einer `image`-Komponente gefunden, gebündelt und nachverfolgt. Fehlt sie, wird dies unter `background` gemeldet. Ein Bild verhält sich wie in CSS: Ohne
`background-size` wird es in seiner natürlichen Größe wiederholt. Ein Steuerelement füllt sich selbst aus; lege einen Verlauf oder ein Bild daher auf einen umgebenden Container und gib dies in einer View an. Bei `card` oder `dialog` ersetzt
`background` nur die Füllung. Rahmen, Schatten und Ecken des Skins bleiben erhalten.
`"overflow": "hidden"` hält untergeordnete Elemente innerhalb des abgerundeten Rahmens.

## Ein shadcn/ui-Frontend konvertieren

FluidUI entstand als Portierung von [shadcn/ui](https://ui.shadcn.com), daher lässt sich ein shadcn-Frontend weitgehend direkt konvertieren. Wenn du bereits eines hast, erledigen zwei Befehle den mechanischen Teil. Sie verwenden ein Projekt in `../my-app`; passe den Pfad an dein Projekt an:

```sh
# Colours and radius, including oklch values, for light and dark
wails3 edit import theme ../my-app/src/index.css my-app

# A JSON work list: every component, icon, Tailwind class and hook, and what each becomes
wails3 edit import shadcn ../my-app/src > conversion.json
```

Übergib anschließend `conversion.json` zusammen mit `AGENTS.md` an einen Agenten. Für alles, was unter
`missing` aufgeführt ist, gibt es noch keine Entsprechung. Außerdem müssen `useState`, `useEffect` und Handler in Go umgesetzt werden.

## Bewegung in eine View bringen

Jeder Knoten kann einen `motion`-Schlüssel besitzen. Damit stehen für dieselben Widgets dieselben Animationen wie in Go zur Verfügung:

@image{light="/assets/constructor/motion-tab-light.webp" dark="/assets/constructor/motion-tab-dark.webp" alt="Die Registerkarte „Motion“ des Inspectors für die Schaltfläche „Save“: wie sie ein- und ausgeblendet wird, wie sie auf Hover und Drücken reagiert und ihr Timing" expand}

```json
{
  "id": "card", "type": "card",
  "motion": {
    "preset": "fadeInUp",
    "exit": { "opacity": 0 },
    "hover": { "scale": 1.03 },
    "transition": { "duration": 0.4, "ease": "easeOut" }
  }
}
```

Unterstützt werden außerdem `enter`, `tap`, `focus`, `exitPreset`, `effect` wie `iris` sowie `states` mit einem `state`-Binding, um zwischen Darstellungen zu morphen. `wails3 edit check` validiert die Angaben, und
`wails3 edit list` gibt unter `motion` aus, welche Angaben akzeptiert werden. Benutzerdefinierte Shader sind nur in Go verfügbar.

### Zwischen Bildschirmen wechseln

Ein **Pages**-Knoten aus der Layout-Gruppe der Library zeigt jeweils eine seiner Seiten an. Binde seinen Wert an dieselbe Eigenschaft wie ein Navigationsmenü oder eine Umschaltgruppe; durch Auswahl eines Elements wird dann die Seite gewechselt. Wähle den Pages-Knoten unter Layers aus und öffne **Motion**. Der Abschnitt **Scene** spielt den Übergang auf der Zeichenfläche ab. Dabei fliegen übereinstimmende Elemente der beiden Seiten von einer Seite zur anderen.

@image{light="/assets/constructor/scene-section-light.webp" dark="/assets/constructor/scene-section-dark.webp" alt="Der Abschnitt „Scene“ für einen Pages-Knoten: der Übergang von „Home“ zu „Projects“, „Play“ und „Back“, eine Scrub-Leiste, die von unten hereingleitenden Seiten sowie die beiden vorgeschlagenen Paare aus Überschriften und Karten" expand}

Anhand des Komponententyps und der Position werden Paare vorgeschlagen; geschrieben wird erst etwas, wenn du eine Änderung vornimmst. Deaktiviere ein Paar, weise ihm eine Anpassung, eine Überblendung oder eine Verzögerung zu, füge ein Paar aus je einer Komponente beider Seiten hinzu oder gib einer beliebigen Komponente einen eigenen Eintritt. Ziehe die Scrub-Leiste, um die Szene an einem bestimmten Zeitpunkt anzuhalten. Wähle eine Komponente auf einer Seite aus. Ihre Registerkarte „Motion“ zeigt, wohin sie fliegt, und akzeptiert einen Scene-Schlüssel, um sie anhand ihres Namens zuzuordnen. Siehe
[Zwischen Bildschirmen wechseln](/experimental/fluidui/motion/scenes/).

## Ein weiteres Fenster hinzufügen

Jede View ist ein Fenster. Wähle auf der Registerkarte „Project“ von Constructor **New view…** oder führe
`wails3 edit new view billing` aus. Beide Varianten erstellen `views/billing.view.json` und
`views/billing.go`; `main.go` muss nicht geändert werden. Der neue Typ wird kompiliert, daher wird eine laufende Anwendung neu erstellt.

Um sie anzuzeigen, verbinde eine Schaltfläche mit der integrierten Aktion `open:billing`. Unter **On click…** bietet eine Schaltfläche jede andere View an. Alternativ kannst du dies in die Datei schreiben:

```json
{ "id": "billing", "type": "button", "props": { "label": "Billing" },
  "events": { "click": "open:billing" } }
```

Die View wird in einem eigenen Fenster geöffnet. Wird sie bereits angezeigt, tritt ihr Fenster in den Vordergrund. Rufe aus Go
`OpenView("billing")` für eine View auf, die sich in einem Fenster befindet. `main.go` zeigt die erste View wie jedes andere Fenster an, wobei `Content: view.Content(page)` in `app.Window.NewFluidUIWindow` festgelegt ist. Ein dort ausgelassener Titel oder eine ausgelassene Größe wird aus der View-Datei übernommen.

`wails3 edit --view billing.view.json` öffnet die View in Constructor.

## Ein Projekt mit Views erstellen

„Build“ und „Package“ am unteren Rand des Deploy-Bereichs entsprechen `wails3 build` und `wails3 package`. Deine Views, Komponenten und Themes werden in die Anwendung eingebettet. Sie benötigt daher keine weiteren Dateien und überwacht keine Änderungen. Die Pipeline auf der Deploy-Seite stellt die Schritte aus dem Plan von
[Wake](/experimental/wake/) dar, dem von `wails.yaml` konfigurierten Build-System, und verfolgt sie während der Ausführung. Klicke auf einen abgeschlossenen Schritt, um seine Ausgaben anzuzeigen, oder auf einen fehlgeschlagenen Schritt, um die Ursache zu lesen.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Die Deploy-Seite: die Ausgaben von „Package“, „Build“ und „Package“ am unteren Rand des Bereichs sowie die Pipeline" expand}

Nach Abschluss eines Vorgangs bietet die Konsole **Erstellte App öffnen** an, um sie auszuführen. Die Statuszeile zeigt an, um welche Datei es sich handelt: nach Package unter Linux das AppImage, unter macOS die `.app` und unter Windows die `.exe`. Verwendet diese Sitzung Software-Rendering, übernimmt die Anwendung diese Einstellung, sodass ein Computer, von dem bereits bekannt ist, dass er keine GPU besitzt, nicht erneut nachfragt. Andernfalls wird sie wie die Kopie eines Kunden ausgeführt. **Anzeigen** wählt sie in einem Dateimanager aus. Package listet außerdem alle erstellten Dateien auf, jeweils mit **Öffnen** und **Anzeigen**. Bei einer `.deb` oder `.rpm` übergibt Öffnen die Datei an das Programm, das solche Dateien installiert. Die von Run erstellten Dateien verbleiben in `.wails/` und erscheinen nicht in der Liste. Es wird jeweils nur ein Befehl ausgeführt. Solange die Anwendung läuft, bieten Build und Package daher an, sie zuerst zu beenden.

Als Nächstes: [Constructor-Befehle](/experimental/constructor/commands/).
