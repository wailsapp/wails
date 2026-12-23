---
title: "Point d’état"
description: "Un point d’état est un petit point coloré qui indique si un élément est en cours d’exécution, opérationnel, en échec ou hors ligne. Son libellé (Label) nomme l’état pour les lecteurs d’écran et s’affiche sous forme d’infobulle, car la couleur seule ne suffit pas."
slug: "experimental/fluidui/reference/components/status-dot"
sourcePath: "experimental/fluidui/reference/components/status-dot.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/status-dot-dark.webp?theme=dark" alt="Quatre lignes, chacune composée d’un point coloré et d’un libellé : un point orange pour « Build en cours », vert pour « Tests réussis », rouge pour « Déploiement échoué » et gris pour « Agent hors ligne »" width="191" height="191">
<img src="/assets/fluidui/reference/status-dot-light.webp?theme=light" alt="Quatre lignes, chacune composée d’un point coloré et d’un libellé : un point orange pour « Build en cours », vert pour « Tests réussis », rouge pour « Déploiement échoué » et gris pour « Agent hors ligne »" width="191" height="191">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func statusDotExample() fluidui.Element {
	dot := func(id string, props fluidui.StatusDotProps, label string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewStatusDot(props).ID(id), fluidui.NewText(label, fluidui.TextProps{}).ID(id+"-label")).ID(id + "-row")
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10},
		dot("running", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}, "Build running"),
		dot("passed", fluidui.StatusDotProps{Tone: fluidui.ToneSuccess, Label: "Passed"}, "Tests passed"),
		dot("failed", fluidui.StatusDotProps{Tone: fluidui.ToneDestructive, Label: "Failed"}, "Deploy failed"),
		dot("offline", fluidui.StatusDotProps{Tone: fluidui.ToneMuted, Label: "Offline"}, "Agent offline"))
}
```

## API

### NewStatusDot

```go
func NewStatusDot(props StatusDotProps) Element
```

NewStatusDot est un indicateur rond de 8 px dont la couleur est définie par props.Tone. Il se centre dans une ligne, à côté du texte qu’il qualifie. Utilisez Into pour accéder à son \*StatusDot.

	var agent *fluidui.StatusDot
	fluidui.FlexRow(
		fluidui.NewStatusDot(fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}).Into(&agent),
		fluidui.Text("Claude Code"),
	).Gap(8)
	// when it finishes
	agent.SetPulse(false)
	agent.SetTone(fluidui.ToneSuccess)

### StatusDotProps

```go
type StatusDotProps struct {
	Tone Tone
	// Pulse fades the dot in and out, for something in progress. With
	// reduced motion the dot stays solid.
	Pulse bool
	Label string
}
```

StatusDotProps configure un StatusDot. Tone définit sa couleur : ToneWarning avec Pulse pour un agent en cours d’exécution, ToneSuccess pour un agent inactif, ToneDestructive pour une erreur et ToneMuted pour un agent hors ligne. ToneNone est également atténué. Label décrit la signification du point, que le point lui-même n’affiche pas : il sert de nom accessible et d’infobulle. Un point sans Label est décoratif.

### Tone

```go
type Tone string
```

Tone est une couleur nommée pour un composant, indépendante de sa Variant : un badge Success, une alerte Warning, un bouton bascule Purple ou du texte Muted. Chaque ton possède une valeur claire et une valeur sombre, sélectionnées dans le thème actif. Utilisez Element.Color pour définir votre propre couleur.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive est la couleur destructive du thème, celle d’un bouton Destructive, pour chaque apparence, claire ou sombre : elle sert à représenter un état d’erreur, comme le StatusDot d’une tâche ayant échoué. Tones ne la répertorie pas, car la Variant Destructive donne déjà cette apparence à un contrôle.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted est la couleur de texte plus discrète du thème, pour chaque apparence, claire ou sombre. Elle est destinée au texte et à la typographie et n’apporte aucune couleur d’accentuation à un contrôle.

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewStatusDot` avec l’un des noms ci-dessus.
