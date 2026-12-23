---
title: "Moving between screens"
description: "Scene transitions in FluidUI: a component on one page flies to its counterpart on the next as the pages change, suggested for you and tuned in Constructor"
slug: "experimental/fluidui/motion/scenes"
sourcePath: "experimental/fluidui/motion/scenes.md"
---

When someone picks another item in a sidebar, the screen changes. A scene transition makes that change one movement: the card on the home page grows into the header of the page it opens, the title turns into the new title in place, and whatever is only on one page fades or slides out of the way. Nothing in your application changes but which page shows.

@image{src="/assets/guides/motion/scene.gif" alt="A sidebar app: picking Projects grows the Recent project card into the Projects page's header while the title changes, and picking Home shrinks it back" expand}

## Add one

Give `fluidui.Pages` a scene. Components that are the same thing on two pages fly from one to the other:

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

Here the two cards pair because they have the same `SceneKey`, and the titles pair by their IDs. Take the page's name out of `home-title` and `projects-title` and both are `-title`. The stats are only on the home page, so they leave with it, sliding as `Effect` says.

## How pairs are found

A pair is two components, never two pieces of text that happen to say the same thing:

1. The same `SceneKey` on each page.
2. Otherwise, the same kind of component whose IDs match once each page's name is taken out of them, as a word: on the page `home`, `home-title` matches `projects-title` on `projects`, and `card` matches nothing.

A component inside one that flies goes with it, and is not a pair of its own. A component that is all its page holds, such as a column around everything, is the page, so what is inside it pairs instead. `UI.SuggestSceneLinks` lists what it finds, and `UI.SceneLinks` lists it with your changes applied.

Views and Constructor name nodes `card_1` and `heading_2`, which say nothing about the page they are on, so a view suggests its own pairs. See [In views and Constructor](#in-views-and-constructor).

## How a pair moves

The two halves of a pair are drawn above the pages, in a frame that moves from where the one was to where the other is. Each draws itself while the frame moves: a component's old self fades out by halfway and its new self comes in just behind, and a title crosses into the new title for the whole scene. The page being left stays where it was, out of the layout and taking no input, until the scene ends; the page coming in is live at once, and takes clicks as it arrives.

`Fit` says how each half fills the moving frame:

| Fit | What it does |
| --- | --- |
| `SceneFitAuto` | Text keeps its size and moves; a shape that barely changes stretches; anything else scales to the frame's width |
| `SceneFitStretch` | Fills the frame exactly |
| `SceneFitWidth` | Scales to the frame's width and keeps its shape |
| `SceneFitPosition` | Keeps its size and only moves |

`Fade` says how the halves trade places. `SceneFadeThrough` has the old one gone by halfway and the new one in just behind it, so a card's old contents never show over its new ones. `SceneFadeAcross` crosses them evenly over the whole scene, so one becomes the other for as long as it moves. `SceneFadeAuto`, the default, fades through, and crosses a pair of text.

## Tune it

Every suggestion can be changed. `Links` switches a pair off, adds one, or gives it a fit, fade, delay or timing of its own. `Parts` gives a component an entrance of its own, with a delay, so a few can come in one after another:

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

A link names its pair either way round, and serves both directions. A part on the page being left plays its entrance backwards. `SceneBetween(a, b, scene)` gives two particular pages a scene of their own, in place of `Scene`'s.

`Angle` is the direction the new page comes from, where 0 is the right and 90 below; going back to an earlier page reverses it, so a sidebar's lower items come from below and its upper ones from above.

## While it plays

Pick another page before a scene ends and the next one starts from what is on screen. Going straight back reverses it, and nothing jumps. With reduced motion, the page changes at once. When it ends, nothing is left running, and the window sleeps.

`UI.ShowScene` does what `Pages` does for any container whose children are pages, and `UI.SeekScene` holds a scene at a moment, as Constructor's scrub bar does.

## In views and Constructor

A view has the same thing as a `pages` node, whose `value` binding names the page by its ID or its name, and whose `motion.scene` is this scene. Pairs are suggested from the file: the same `sceneKey`, then the same project component, then the same catalogue component in the same place among its kind on each page, such as each page's first heading or second card. The file keeps only what changes them. See [Motion in views](/experimental/fluidui/motion/views/#pages-and-scenes).

In Constructor, select the pages node and open **Motion**. Its **Scene** section shows the pairs it suggests between two pages, and **Play** and **Back** run the scene on the canvas. The scrub bar holds it at a moment. Each pair has a switch, a fit, a fade and a delay, a pair can be added from a component on each page, and any component can be given an entrance of its own. Select a component on a page and its Motion tab says what it flies to, and takes a scene key.

Next: [Text motion, particles and glass](/experimental/fluidui/motion/text-and-effects/).
