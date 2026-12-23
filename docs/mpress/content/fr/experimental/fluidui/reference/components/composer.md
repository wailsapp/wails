---
title: "Zone de rédaction"
description: "Une zone de rédaction est le champ dans lequel l’utilisateur saisit un message. Entrée envoie le message, Maj+Entrée commence une nouvelle ligne, et la zone peut afficher une indication, un état occupé et un état désactivé. Elle ne conserve aucun historique et n’établit aucun transport."
slug: "experimental/fluidui/reference/components/composer"
sourcePath: "experimental/fluidui/reference/components/composer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/composer-dark.webp?theme=dark" alt="Une zone de message avec le texte indicatif Écrivez une réponse, une indication concernant Entrée et Maj+Entrée, ainsi qu’un bouton Envoyer, avec une ligne d’état en dessous" width="828" height="236">
<img src="/assets/fluidui/reference/composer-light.webp?theme=light" alt="Une zone de message avec le texte indicatif Écrivez une réponse, une indication concernant Entrée et Maj+Entrée, ainsi qu’un bouton Envoyer, avec une ligne d’état en dessous" width="828" height="236">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func composerExample() fluidui.Element {
	status := fluidui.NewText("Nothing sent yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewComposer(fluidui.ComposerProps{
			Placeholder: "Write a reply",
			Hint:        "Enter to send, Shift+Enter for a new line",
			SubmitLabel: "Send",
			OnSubmit:    func(text string) { status.Widget.Text = fmt.Sprintf("Sent %d characters", len(text)) },
		}),
		status)
}
```

## API

### NewComposer

```go
func NewComposer(props ComposerProps) Element
```

NewComposer crée une zone de rédaction. Les identifiants générés sont « \<id>::input », « \<id>::submit » et « \<id>::hint ». Utilisez Into pour accéder à son \*Composer.

### ComposerProps

```go
type ComposerProps struct {
	Value, Placeholder string
	Disabled, Busy     bool
	Label, Hint        string
	SubmitLabel        string
	BusyLabel          string
	OnChange, OnSubmit func(string)
	OnKey              func(Key, Modifiers) bool
}
```

ComposerProps configure une zone de rédaction de messages multiligne. Value correspond au brouillon initial. Disabled désactive la modification et l’envoi ; Busy laisse le brouillon modifiable, mais désactive l’envoi et marque l’action d’envoi comme occupée.

Entrée envoie le message, Maj+Entrée insère un saut de ligne et OnKey peut intercepter d’autres touches avant l’application de ces comportements par défaut. OnSubmit reçoit le brouillon sans les espaces qui l’entourent et n’est pas appelé si la zone de rédaction est vide ou indisponible. Le composant n’efface pas le brouillon et n’établit aucun transport.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewComposer` avec l’un des noms ci-dessus.
