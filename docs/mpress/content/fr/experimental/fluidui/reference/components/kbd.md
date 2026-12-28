---
title: "Touche de clavier"
description: "Kbd affiche une touche de clavier afin que les textes d’aide et les menus puissent représenter un raccourci sous la forme des touches sur lesquelles l’utilisateur appuie. Utilisez un composant Kbd pour chaque touche."
slug: "experimental/fluidui/reference/components/kbd"
sourcePath: "experimental/fluidui/reference/components/kbd.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/kbd-dark.webp?theme=dark" alt="Deux lignes de texte, chacune suivie de touches de clavier : Enregistrer avec Ctrl et S, puis Palette de commandes avec les touches Commande, Maj et P" width="308" height="118">
<img src="/assets/fluidui/reference/kbd-light.webp?theme=light" alt="Deux lignes de texte, chacune suivie de touches de clavier : Enregistrer avec Ctrl et S, puis Palette de commandes avec les touches Commande, Maj et P" width="308" height="118">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func kbdExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Save", fluidui.TextProps{}),
			fluidui.NewKbd("Ctrl"), fluidui.NewKbd("S")).ID("save"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Command palette", fluidui.TextProps{}),
			fluidui.NewKbd("⌘").ID("cmd"), fluidui.NewKbd("⇧"), fluidui.NewKbd("P")))
}
```

## API

### NewKbd

```go
func NewKbd(text string) Element
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewKbd` avec l’un des noms ci-dessus.
