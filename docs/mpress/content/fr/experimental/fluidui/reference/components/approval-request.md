---
title: "Demande d’autorisation"
description: "Une demande d’autorisation invite l’utilisateur à autoriser une action qu’un agent souhaite effectuer, par exemple exécuter une commande, modifier un fichier ou utiliser une permission. Elle affiche tous les détails et la raison, et propose Refuser, Approuver et, dans un menu, Toujours autoriser pendant cette session."
slug: "experimental/fluidui/reference/components/approval-request"
sourcePath: "experimental/fluidui/reference/components/approval-request.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/approval-request-dark.webp?theme=dark" alt="Carte de demande d’autorisation pour une commande, affichant la commande go test en chasse fixe, la raison et une ligne « En attente d’autorisation » avec les boutons Refuser et Approuver ainsi qu’un menu Plus, suivie d’une ligne d’état" width="828" height="217">
<img src="/assets/fluidui/reference/approval-request-light.webp?theme=light" alt="Carte de demande d’autorisation pour une commande, affichant la commande go test en chasse fixe, la raison et une ligne « En attente d’autorisation » avec les boutons Refuser et Approuver ainsi qu’un menu Plus, suivie d’une ligne d’état" width="828" height="217">
</figure>

## Exemple

Voici le code qui a produit l’illustration ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func approvalRequestExample() fluidui.Element {
	status := fluidui.NewText("Waiting for a decision", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
			Kind:           fluidui.ApprovalCommand,
			Detail:         "go test ./pkg/config/... -run TestParseConfig -count=1",
			DetailLanguage: syntax.Shell,
			Reason:         "Run the config tests after the change",
			OnDecide:       func(value string) { status.Widget.Text = "Decision: " + value },
		}),
		status)
}
```

## API

### NewApprovalRequest

```go
func NewApprovalRequest(props ApprovalRequestProps) Element
```

NewApprovalRequest est une carte placée dans la chronologie d’un agent pour demander à l’utilisateur d’autoriser une action : l’icône correspondant au type apparaît à côté de Detail, dont le contenu passe à la ligne, devient défilable au-delà d’une hauteur limitée et peut être sélectionné et copié ; viennent ensuite App et Reason, puis une ligne d’état indiquant « En attente d’autorisation », avec les réponses sous forme de boutons compacts. Une légère teinte d’avertissement la distingue des appels d’outils qui l’entourent.

Le choix d’une réponse, à l’aide du pointeur, de la touche Entrée ou de la barre d’espace, place la demande dans l’état occupé afin d’empêcher une seconde réponse, puis appelle OnDecide. Une fois que l’agent a reçu la réponse, SetDecision finalise la carte : les boutons disparaissent et la ligne d’état affiche le résultat, par exemple « Approuvé ». Si l’envoi de la réponse échoue, SetBusy(false) permet à l’utilisateur de choisir de nouveau. Utilisez Into pour accéder à son \*ApprovalRequest :

	var request *fluidui.ApprovalRequest
	fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
		Kind: fluidui.ApprovalCommand, Detail: "rm -rf ./build", DetailLanguage: syntax.Shell,
		Reason: "Clean the build folder before rebuilding",
		OnDecide: func(value string) {
			go func() {
				err := agent.Respond(id, value)
				view.Post(func() { // back on the UI thread
					if err != nil {
						request.SetBusy(false)
						return
					}
					request.SetDecision(value, "")
				})
			}()
		},
	}).Into(&request)

### ApprovalRequestProps

```go
type ApprovalRequestProps struct {
	Kind           ApprovalKind
	Detail         string
	DetailLanguage syntax.Language
	App, Reason    string
	Options        []ApprovalOption
	OnDecide       func(value string)
}
```

ApprovalRequestProps configure un ApprovalRequest. Detail décrit ce que l’agent souhaite faire : la commande, le chemin ou la requête, affichés intégralement en chasse fixe et avec la coloration définie par DetailLanguage, par exemple syntax.Shell pour une commande. App nomme le programme ou l’outil à l’origine de la demande, tandis que Reason contient l’explication de l’agent ; chacun ne s’affiche que s’il est défini. Options contient les réponses ; si sa valeur est nil, les réponses sont Refuser, « Toujours autoriser pendant cette session » et Approuver. OnDecide reçoit la Value de la réponse choisie par l’utilisateur.

### ApprovalKind

```go
type ApprovalKind string
```

ApprovalKind indique ce pour quoi un agent demande une autorisation. Il détermine l’icône de la demande et le nom que lui donnent les technologies d’assistance.

```go
const (
	// ApprovalCommand asks to run a command. Its Detail is the command line.
	ApprovalCommand ApprovalKind = "command"
	// ApprovalFileChange asks to write a file. Its Detail is the path or a patch.
	ApprovalFileChange ApprovalKind = "file-change"
	// ApprovalFileRead asks to read a file. Its Detail is the path.
	ApprovalFileRead ApprovalKind = "file-read"
	// ApprovalPermission asks for anything else, such as access to a tool.
	ApprovalPermission ApprovalKind = "permission"
)
```

Le type vide correspond à ApprovalPermission, une demande générale.

### ApprovalOption

```go
type ApprovalOption struct {
	Value, Label string
	Primary      bool
	Warning      string
}
```

ApprovalOption représente une réponse possible à un ApprovalRequest. Value est la valeur reçue par OnDecide et Label est le texte affiché à l’utilisateur ; les deux sont obligatoires, et chaque Value n’est utilisée qu’une fois. Primary désigne la réponse choisie par la plupart des utilisateurs, généralement Approuver : elle est affichée comme bouton par défaut, et une seule option au maximum peut être principale. Warning explique un risque, par exemple « Autorise toutes les commandes jusqu’à ce que vous quittiez l’application » : l’option affiche un symbole d’avertissement et utilise ce texte comme infobulle et description accessible.

Une option dont la Value est « decline », « deny », « reject » ou « cancel » constitue un refus. Les refus et l’option principale apparaissent sous forme de boutons sur la ligne d’état de la demande ; lorsqu’il existe plus de deux options, les autres sont répertoriées sous Plus. Une demande refusée est finalisée avec une croix.

### ApprovalRequest

```go
type ApprovalRequest struct {
	// contains filtered or unexported fields
}
```

ApprovalRequest représente, directement dans la chronologie d’un agent, sa demande d’autorisation : l’action qu’il souhaite effectuer et les réponses que l’utilisateur peut donner.

#### Méthodes

```go
func (a *ApprovalRequest) Busy() bool
```

Busy indique si une réponse est en cours d’envoi, auquel cas les boutons sont désactivés.

```go
func (a *ApprovalRequest) Decision() string
```

Decision renvoie la valeur avec laquelle la demande a été finalisée, ou « » tant qu’elle est en attente.

```go
func (a *ApprovalRequest) Kind() ApprovalKind
```

Kind renvoie ce pour quoi la demande sollicite une autorisation.

```go
func (a *ApprovalRequest) Root() *Widget
```

Root renvoie la carte de la demande.

```go
func (a *ApprovalRequest) SetBusy(busy bool)
```

SetBusy désactive les réponses pendant l’envoi de l’une d’elles et remplace le bouclier par un indicateur d’activité. La sélection d’une réponse place automatiquement la demande dans l’état occupé ; si son envoi échoue, SetBusy(false) permet à l’utilisateur de choisir de nouveau.

```go
func (a *ApprovalRequest) SetDecision(value, label string)
```

SetDecision finalise la demande avec une réponse : les boutons disparaissent et la ligne d’état affiche label à côté d’une coche, ou d’une croix en cas de refus (voir ApprovalOption). Pour les réponses par défaut, un label vide affiche « Approuvé », « Refusé » ou « Toujours autorisé pendant cette session » ; dans les autres cas, il affiche le libellé de l’option choisie. Il n’est pas nécessaire d’avoir répondu à la demande ici : une réponse donnée dans un éditeur de message ou restaurée depuis l’historique la finalise de la même manière. SetDecision("", "") la remet en attente. Si un bouton qui disparaît avait le focus clavier, celui-ci est transféré vers les détails.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewApprovalRequest` en utilisant l’un des noms ci-dessus.
