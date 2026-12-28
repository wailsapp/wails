---
title: "Wechsel zwischen Seiten"
description: "Szenenübergänge in FluidUI: Beim Seitenwechsel fliegt eine Komponente auf einer Seite zu ihrem Gegenstück auf der nächsten Seite; Vorschläge werden automatisch erstellt und in Constructor angepasst"
slug: "experimental/fluidui/motion/scenes"
sourcePath: "experimental/fluidui/motion/scenes.md"
---

Wenn jemand in einer Seitenleiste ein anderes Element auswählt, wechselt die Ansicht. Ein Szenenübergang macht aus diesem Wechsel eine einzige Bewegung: Die Karte auf der Startseite wächst zum Kopfbereich der geöffneten Seite, der Titel verwandelt sich an Ort und Stelle in den neuen Titel, und alles, was nur auf einer Seite vorhanden ist, wird ausgeblendet oder gleitet aus dem Weg. In der Anwendung ändert sich nur, welche Seite angezeigt wird.

@image{src="/assets/guides/motion/scene.gif" alt="Eine Anwendung mit Seitenleiste: Beim Auswählen von „Projekte“ wächst die Karte „Letztes Projekt“ zum Kopfbereich der Projektseite, während sich der Titel ändert; beim Auswählen von „Startseite“ schrumpft sie wieder zurück" expand}

## Übergang hinzufügen

Weise `fluidui.Pages` eine Szene zu. Komponenten, die auf zwei Seiten dasselbe Element darstellen, fliegen von einer zur anderen:

<!-- compile: scenes -->
```go
func scenes() fluidui.Element {
	nav := fluidui.NewNav("home")
	stat := func(id, caption, value string) fluidui.Element {
		return fluidui.Card(fluidui.Text(caption).ID(id+"-caption").Muted(), fluidui.Text(value).ID(id+"-value").FontSize(26).Weight(700)).ID(id).Grow(1)
	}
	home := fluidui.FlexColumn(
		fluidui.Text("Good morning").ID("home-title").FontSize(28).Weight(700),
		fluidui.FlexRow(stat("visits", "Visits", "1,204"), stat("signups", "Sign-ups", "87")).ID("home-stats").Gap(12),
		fluidui.Card(fluidui.Text("FluidUI redesign").ID("recent-name").Weight(600)).ID("recent").Width(fluidui.Px(280)).SceneKey("project"),
	).ID("home-body").Gap(16)
	projects := fluidui.FlexColumn(
		fluidui.Text("Projects").ID("projects-title").FontSize(28).Weight(700),
		fluidui.Card(fluidui.Text("FluidUI redesign").ID("open-name").FontSize(24).Weight(700)).ID("open").SceneKey("project"),
	).ID("projects-body").Gap(16)
	return fluidui.FlexRow(
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Items:  []fluidui.SidebarItem{{Value: "home", Text: "Home"}, {Value: "projects", Text: "Projects"}},
			Active: "home",
		}).ID("sidebar").BindValue(nav),
		fluidui.Pages(nav).ID("pages").
			Scene(fluidui.SceneTransition{Effect: fluidui.TransitionSlide, Angle: 90, Timing: fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut}}).
			Page("home", home).
			Page("projects", projects),
	).ID("scene-app").Fill()
}
```

Hier bilden die beiden Karten ein Paar, weil sie denselben `SceneKey` haben. Die Titel werden anhand ihrer IDs zugeordnet. Entfernt man den Seitennamen aus `home-title` und `projects-title`, ergibt sich für beide `-title`. Die Statistiken gibt es nur auf der Startseite. Daher verschwinden sie zusammen mit ihr und gleiten gemäß `Effect` hinaus.

## So werden Paare gefunden

Ein Paar besteht aus zwei Komponenten, niemals aus zwei Textabschnitten, die zufällig denselben Inhalt haben:

1. Auf jeder Seite derselbe `SceneKey`.
2. Andernfalls dieselbe Art von Komponente, deren IDs übereinstimmen, nachdem der jeweilige Seitenname als eigenständiges Wort entfernt wurde: Auf der Seite `home` entspricht `home-title` dem Element `projects-title` auf `projects`; `card` hat kein Gegenstück.

Eine Komponente innerhalb einer fliegenden Komponente bewegt sich mit ihr und bildet kein eigenes Paar. Eine Komponente, die den gesamten Inhalt ihrer Seite umfasst, etwa eine Spalte um alle Elemente, gilt als die Seite. Stattdessen werden daher die enthaltenen Komponenten zugeordnet. `UI.SuggestSceneLinks` führt die gefundenen Paare auf, `UI.SceneLinks` dieselben Paare mit deinen Änderungen.

Views und Constructor benennen Knoten mit `card_1` und `heading_2`. Diese Namen sagen nichts über die jeweilige Seite aus, daher schlägt eine View eigene Paare vor. Siehe [In Views und Constructor](#in-views-und-constructor).

## So bewegt sich ein Paar

Die beiden Hälften eines Paars werden über den Seiten in einem Rahmen gezeichnet, der sich von der bisherigen Position der einen zur Position der anderen bewegt. Während sich der Rahmen bewegt, zeichnet sich jede Hälfte selbst: Die alte Darstellung einer Komponente wird bis zur Hälfte ausgeblendet, unmittelbar dahinter wird ihre neue Darstellung eingeblendet. Ein Titel geht während der gesamten Szene in den neuen Titel über. Die verlassene Seite bleibt bis zum Ende der Szene an ihrer bisherigen Position, ist aus dem Layout genommen und nimmt keine Eingaben entgegen. Die eintreffende Seite ist sofort aktiv und nimmt bereits während ihres Eintreffens Klicks entgegen.

`Fit` legt fest, wie jede Hälfte den bewegten Rahmen ausfüllt:

| Anpassung | Wirkung |
| --- | --- |
| `SceneFitAuto` | Text behält seine Größe und bewegt sich; eine Form, die sich kaum ändert, wird gestreckt; alles andere wird auf die Breite des Rahmens skaliert |
| `SceneFitStretch` | Füllt den Rahmen exakt aus |
| `SceneFitWidth` | Wird auf die Breite des Rahmens skaliert und behält seine Form |
| `SceneFitPosition` | Behält seine Größe und bewegt sich nur |

`Fade` legt fest, wie die Hälften ihre Plätze tauschen. Bei `SceneFadeThrough` ist die alte Hälfte bis zur Mitte verschwunden und die neue unmittelbar dahinter eingeblendet. Dadurch wird der alte Inhalt einer Karte nie über ihrem neuen Inhalt angezeigt. `SceneFadeAcross` überblendet beide gleichmäßig über die gesamte Szene, sodass die eine während der ganzen Bewegung zur anderen wird. `SceneFadeAuto` ist die Standardeinstellung: Sie blendet die Hälften nacheinander über und lässt die Texte eines Paars ineinander übergehen.

## Übergang anpassen

Jeder Vorschlag lässt sich ändern. Mit `Links` kannst du ein Paar deaktivieren oder hinzufügen und ihm eine eigene Anpassung, Überblendung, Verzögerung oder Zeitsteuerung geben. `Parts` gibt einer Komponente einen eigenen Eintritt mit Verzögerung, sodass mehrere Komponenten nacheinander eintreffen können:

<!-- compile: tuned -->
```go
func tuned() fluidui.Element {
	nav := fluidui.NewNav("list")
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Button("List").ID("show-list").OnClick(func() { nav.Set("list") }),
			fluidui.Button("Detail").ID("show-detail").OnClick(func() { nav.Set("detail") }),
		).ID("tuned-switch").Gap(8),
		fluidui.Pages(nav).ID("tuned").
			Scene(fluidui.SceneTransition{
				Effect: fluidui.TransitionFade,
				Links: []fluidui.SceneLink{
					{From: "list-title", To: "detail-title", Off: true},
					{From: "row-photo", To: "hero", Fit: fluidui.SceneFitStretch, Fade: fluidui.SceneFadeThrough},
				},
				Parts: []fluidui.ScenePart{
					{ID: "detail-text", Effect: fluidui.TransitionSlide, Delay: .1},
					{ID: "detail-actions", Effect: fluidui.TransitionSlide, Delay: .2},
				},
			}).
			Page("list", fluidui.FlexColumn(
				fluidui.Text("Photos").ID("list-title").FontSize(24),
				fluidui.Card(fluidui.Text("Harbour at dawn").ID("row-caption")).ID("row-photo").Size(160, 90),
			).ID("list-body").Gap(12)).
			Page("detail", fluidui.FlexColumn(
				fluidui.Text("Harbour at dawn").ID("detail-title").FontSize(24),
				fluidui.Card(fluidui.Text("Harbour at dawn").ID("hero-caption")).ID("hero").Height(fluidui.Px(240)),
				fluidui.Text("Taken on the first morning.").ID("detail-text"),
				fluidui.Button("Share").ID("detail-actions"),
			).ID("detail-body").Gap(12)),
	).ID("tuned-app").Gap(12)
}
```

Ein Link benennt sein Paar unabhängig von der Reihenfolge und gilt für beide Richtungen. Ein Teil auf der verlassenen Seite spielt seinen Eintritt rückwärts ab. `SceneBetween(a, b, scene)` weist zwei bestimmten Seiten eine eigene Szene anstelle der Szene von `Scene` zu.

`Angle` gibt die Richtung an, aus der die neue Seite kommt. Dabei steht 0 für rechts und 90 für unten. Beim Zurückkehren zu einer früheren Seite wird die Richtung umgekehrt. Dadurch kommen die unteren Elemente einer Seitenleiste von unten und die oberen von oben.

## Während der Wiedergabe

Wählst du vor dem Ende einer Szene eine andere Seite aus, beginnt die nächste Szene mit dem aktuellen Bildschirminhalt. Beim direkten Zurückkehren läuft sie rückwärts, ohne dass etwas springt. Bei reduzierter Bewegung wechselt die Seite sofort. Nach dem Ende läuft nichts weiter und das Fenster wechselt in den Ruhezustand.

`UI.ShowScene` erfüllt für jeden Container, dessen untergeordnete Elemente Seiten sind, dieselbe Funktion wie `Pages`. `UI.SeekScene` hält eine Szene an einem bestimmten Zeitpunkt an, wie der Abspielregler in Constructor.

## In Views und Constructor

Eine View enthält dasselbe Element wie ein `pages`-Knoten. Dessen `value`-Binding benennt die Seite anhand ihrer ID oder ihres Namens, und dessen `motion.scene` ist diese Szene. Paare werden anhand der Datei vorgeschlagen: zuerst derselbe `sceneKey`, dann dieselbe Projektkomponente und anschließend dieselbe Katalogkomponente an derselben Position unter den Komponenten ihrer Art auf jeder Seite, etwa die erste Überschrift oder die zweite Karte jeder Seite. Die Datei speichert nur die Änderungen an diesen Vorschlägen. Siehe [Bewegung in Views](/experimental/fluidui/motion/views/#pages-and-scenes).

Wähle in Constructor den Seitenknoten aus und öffne **Bewegung**. Der Abschnitt **Szene** zeigt die zwischen zwei Seiten vorgeschlagenen Paare. Mit **Wiedergabe** und **Zurück** führst du die Szene auf der Zeichenfläche aus. Der Abspielregler hält sie an einem bestimmten Zeitpunkt an. Jedes Paar hat einen Schalter sowie Einstellungen für Anpassung, Überblendung und Verzögerung. Du kannst ein Paar aus je einer Komponente auf beiden Seiten hinzufügen und jeder Komponente einen eigenen Eintritt geben. Wählst du eine Komponente auf einer Seite aus, zeigt ihr Tab „Bewegung“, wohin sie fliegt, und nimmt einen Szenenschlüssel entgegen.

Weiter: [Textbewegung, Partikel und Glas](/experimental/fluidui/motion/text-and-effects/).
