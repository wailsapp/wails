---
title: "Notification"
description: "Une notification est une carte de message comportant un titre, une description et une commande de fermeture. Son niveau de gravité lui confère une couleur et un symbole propres, afin qu’elle ne repose pas uniquement sur la couleur."
slug: "experimental/fluidui/reference/components/notification"
sourcePath: "experimental/fluidui/reference/components/notification.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/notification-dark.webp?theme=dark" alt="Trois cartes de notification empilées : « Mise à jour prête » à titre d’information, « Téléversement terminé » pour indiquer une réussite et « Stockage presque plein » comme avertissement, chacune avec un symbole et un bouton de fermeture" width="644" height="390">
<img src="/assets/fluidui/reference/notification-light.webp?theme=light" alt="Trois cartes de notification empilées : « Mise à jour prête » à titre d’information, « Téléversement terminé » pour indiquer une réussite et « Stockage presque plein » comme avertissement, chacune avec un symbole et un bouton de fermeture" width="644" height="390">
</figure>

## Exemple

Voici le code qui a produit l’illustration ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func notificationExample() fluidui.Element {
	status := fluidui.NewText("Nothing dismissed yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Update ready", Description: "Restart to finish installing version 3.2.",
			Severity:  fluidui.ToneInfo,
			OnDismiss: func() { status.Widget.Text = "Dismissed" }}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Upload finished", Description: "12 photos were added to Holiday.", Severity: fluidui.ToneSuccess}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Storage almost full", Description: "You have used 95% of your space.", Severity: fluidui.ToneWarning}),
		status)
}
```

## API

### NewNotification

```go
func NewNotification(props NotificationProps) Element
```

NewNotification est un avis intégré qui indique le résultat d’une opération, avec un symbole représentant son niveau de gravité et un bouton permettant de le fermer. Contrairement à une Alert, qui reste affichée, cet avis peut être fermé. Dismiss le masque dans la mise en page et lors des tests de positionnement, puis appelle OnDismiss une seule fois par l’intermédiaire de l’activation normale du bouton.

### NotificationProps

```go
type NotificationProps struct {
	Title, Description string
	Severity           Tone
	OnDismiss          func()
}
```

NotificationProps définit le contenu d’une notification. Severity peut prendre les valeurs ToneInfo (la valeur zéro est également interprétée comme une information), ToneSuccess, ToneWarning ou ToneDestructive pour une erreur. Le niveau de gravité est représenté par une couleur et un symbole propres, afin de ne pas reposer uniquement sur la couleur.

### Tone

```go
type Tone string
```

Tone est une couleur nommée appliquée à un composant, indépendamment de sa Variant : un badge Success, une alerte Warning, un bouton bascule Purple ou du texte Muted. Chaque tonalité possède une valeur claire et une valeur sombre, choisies dans le thème actif. Utilisez Element.Color pour définir votre propre couleur.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive est la couleur destructive du thème, celle d’un bouton Destructive, dans chaque apparence, claire ou sombre. Elle sert à représenter un état d’erreur, par exemple le StatusDot d’une tâche ayant échoué. Tones ne la répertorie pas, car la Variant Destructive confère déjà cet aspect à un contrôle.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted est la couleur de texte plus discrète du thème, dans chaque apparence, claire ou sombre. Elle est destinée au texte et à la typographie et ne comporte aucune couleur d’accentuation à appliquer à un contrôle.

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

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNotification` avec l’un des noms ci-dessus.
