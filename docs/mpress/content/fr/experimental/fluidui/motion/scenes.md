---
title: "Passage d’un écran à l’autre"
description: "Transitions de scène dans FluidUI : lors du changement de page, un composant d’une page vole vers son homologue sur la suivante, selon les suggestions proposées et les réglages effectués dans Constructor"
slug: "experimental/fluidui/motion/scenes"
sourcePath: "experimental/fluidui/motion/scenes.md"
---

Lorsqu’une personne choisit un autre élément dans une barre latérale, l’écran change. Une transition de scène transforme ce changement en un seul mouvement : la carte de la page d’accueil s’agrandit pour devenir l’en-tête de la page qu’elle ouvre, le titre se transforme sur place en nouveau titre, et tout ce qui n’existe que sur une page disparaît en fondu ou glisse hors du passage. Rien ne change dans votre application, si ce n’est la page affichée.

@image{src="/assets/guides/motion/scene.gif" alt="Une application avec une barre latérale : choisir Projets agrandit la carte Projet récent pour en faire l’en-tête de la page Projets tandis que le titre change, et choisir Accueil la réduit à son état initial" expand}

## Ajouter une transition

Attribuez une scène à `fluidui.Pages`. Les composants qui représentent la même chose sur deux pages volent de l’un à l’autre :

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

Ici, les deux cartes forment une paire parce qu’elles ont le même `SceneKey`, tandis que les titres sont associés par leurs identifiants. Retirez le nom de la page de `home-title` et de `projects-title` : les deux deviennent `-title`. Les statistiques ne figurent que sur la page d’accueil ; elles partent donc avec elle, en glissant comme l’indique `Effect`.

## Détection des paires

Une paire se compose de deux composants, jamais de deux fragments de texte qui se trouvent exprimer la même chose :

1. Le même `SceneKey` sur chaque page.
2. Sinon, le même type de composant dont les identifiants correspondent après avoir retiré de chacun le nom de sa page en tant que mot : sur la page `home`, `home-title` correspond à `projects-title` sur `projects`, tandis que `card` ne correspond à rien.

Un composant placé à l’intérieur d’un composant qui vole l’accompagne et ne forme pas sa propre paire. Un composant qui contient à lui seul tout le contenu de sa page, comme une colonne entourant l’ensemble, représente la page ; ce sont donc ses composants internes qui sont associés. `UI.SuggestSceneLinks` répertorie les paires détectées, tandis que `UI.SceneLinks` les répertorie après application de vos modifications.

Dans les vues et Constructor, les nœuds sont nommés `card_1` et `heading_2`, sans indication de la page à laquelle ils appartiennent ; une vue suggère donc ses propres paires. Consultez [Dans les vues et Constructor](#dans-les-vues-et-constructor).

## Déplacement d’une paire

Les deux moitiés d’une paire sont dessinées au-dessus des pages, dans un cadre qui se déplace de l’emplacement de la première à celui de la seconde. Chacune se dessine pendant le déplacement du cadre : l’ancien état d’un composant disparaît en fondu avant la moitié du parcours, puis son nouvel état apparaît juste derrière ; un titre, lui, se transforme progressivement en nouveau titre pendant toute la scène. La page quittée reste à sa place, hors de la mise en page et sans accepter d’entrée, jusqu’à la fin de la scène. La page entrante est immédiatement active et accepte les clics dès son arrivée.

`Fit` indique comment chaque moitié remplit le cadre mobile :

| Ajustement | Effet |
| --- | --- |
| `SceneFitAuto` | Le texte conserve sa taille et se déplace ; une forme qui change à peine s’étire ; tout autre élément est mis à l’échelle selon la largeur du cadre |
| `SceneFitStretch` | Remplit exactement le cadre |
| `SceneFitWidth` | Est mis à l’échelle selon la largeur du cadre et conserve sa forme |
| `SceneFitPosition` | Conserve sa taille et se déplace uniquement |

`Fade` indique comment les deux moitiés se relaient. Avec `SceneFadeThrough`, l’ancienne a disparu à mi-parcours et la nouvelle apparaît juste derrière ; l’ancien contenu d’une carte ne se superpose donc jamais au nouveau. `SceneFadeAcross` effectue un fondu régulier entre les deux pendant toute la scène : l’une devient l’autre tout au long du déplacement. `SceneFadeAuto`, la valeur par défaut, effectue un fondu traversant et transforme progressivement les deux textes d’une paire.

## Régler la transition

Vous pouvez modifier chaque suggestion. `Links` désactive ou ajoute une paire, ou lui attribue ses propres ajustement, fondu, délai ou minutage. `Parts` attribue à un composant sa propre entrée, assortie d’un délai, afin que plusieurs composants puissent apparaître l’un après l’autre :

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

Un lien désigne sa paire dans un ordre ou dans l’autre et fonctionne dans les deux sens. Un élément de la page quittée joue son entrée à l’envers. `SceneBetween(a, b, scene)` attribue une scène propre à deux pages précises à la place de celle de `Scene`.

`Angle` désigne la direction d’où arrive la nouvelle page ; 0 correspond à la droite et 90 au bas. Le retour à une page antérieure inverse cette direction : les éléments inférieurs d’une barre latérale arrivent donc du bas et les éléments supérieurs, du haut.

## Pendant la lecture

Si vous choisissez une autre page avant la fin d’une scène, la suivante part de ce qui est affiché à l’écran. Un retour direct inverse la scène, sans aucun saut. Lorsque la réduction des animations est activée, la page change immédiatement. À la fin, plus rien ne s’exécute et la fenêtre se met en veille.

`UI.ShowScene` produit le même effet que `Pages` pour tout conteneur dont les enfants sont des pages, tandis que `UI.SeekScene` fige une scène à un instant donné, comme le fait la barre de défilement de Constructor.

## Dans les vues et Constructor

Une vue possède l’équivalent d’un nœud `pages`, dont la liaison `value` désigne la page par son identifiant ou son nom, et dont `motion.scene` correspond à cette scène. Les paires sont suggérées à partir du fichier : d’abord le même `sceneKey`, puis le même composant du projet, puis le même composant du catalogue placé à la même position parmi les composants de son type sur chaque page, par exemple le premier titre ou la deuxième carte de chaque page. Le fichier ne conserve que les éléments qui modifient ces paires. Consultez [Mouvement dans les vues](/experimental/fluidui/motion/views/#pages-and-scenes).

Dans Constructor, sélectionnez le nœud des pages et ouvrez **Mouvement**. Sa section **Scène** affiche les paires suggérées entre deux pages ; **Lire** et **Retour** exécutent la scène sur le canevas. La barre de défilement la fige à un instant donné. Chaque paire dispose d’un commutateur, d’un ajustement, d’un fondu et d’un délai. Vous pouvez ajouter une paire à partir d’un composant de chaque page et attribuer sa propre entrée à n’importe quel composant. Sélectionnez un composant sur une page : son onglet Mouvement indique vers quel élément il vole et accepte une clé de scène.

Ensuite : [Mouvement du texte, particules et verre](/experimental/fluidui/motion/text-and-effects/).
