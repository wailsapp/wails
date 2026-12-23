---
title: "Appel d’outil"
description: "Un appel d’outil correspond à une ligne du travail d’un agent : le nom de l’outil, un résumé sur une ligne et un état. Son ouverture affiche l’entrée et la sortie, avec une coloration adaptée au JSON, aux différences ou au code."
slug: "experimental/fluidui/reference/components/tool-call"
sourcePath: "experimental/fluidui/reference/components/tool-call.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tool-call-dark.webp?theme=dark" alt="Quatre lignes d’appels d’outils : une lecture terminée, une modification ouverte avec des différences colorées, une commande Bash en cours d’exécution et une commande Bash ayant échoué" width="828" height="488">
<img src="/assets/fluidui/reference/tool-call-light.webp?theme=light" alt="Quatre lignes d’appels d’outils : une lecture terminée, une modification ouverte avec des différences colorées, une commande Bash en cours d’exécution et une commande Bash ayant échoué" width="828" height="488">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func toolCallExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: fluidui.ToolCallSucceeded}),
		fluidui.NewToolCall(fluidui.ToolCallProps{
			Name: "Edit", Summary: "config.go, +2 -1", Status: fluidui.ToolCallSucceeded, Open: true,
			Output:         "@@ -10,3 +10,4 @@\n-\tcfg, err := load(path)\n+\tcfg := defaults()\n+\terr := load(path, &cfg)\n \treturn cfg, err",
			OutputLanguage: syntax.Diff,
		}).ID("edit"),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning}),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go vet ./...", Status: fluidui.ToolCallFailed}))
}
```

## API

### NewToolCall

```go
func NewToolCall(props ToolCallProps) Element
```

NewToolCall représente une ligne correspondant à un appel d’outil d’un agent. Lorsqu’elle est fermée, elle tient sur une seule ligne : une icône de chargement pendant l’exécution de l’appel, puis une coche ou une croix selon qu’il a réussi ou échoué, le nom de l’outil en chasse fixe, le résumé en couleur atténuée et un chevron. Un clic du pointeur, la touche Entrée ou la barre d’espace l’ouvre pour afficher l’entrée et la sortie dans des blocs en lecture seule et en chasse fixe, qui défilent au-delà d’une hauteur limitée. La sortie d’un appel ayant échoué est encadrée dans la couleur destructive. BindOpen ouvre et ferme la ligne, tandis que BindEnabled la désactive. Utilisez Into pour accéder à son \*ToolCall :

	var call *fluidui.ToolCall
	fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...",
		Input: `{"command": "go test ./..."}`, InputLanguage: syntax.JSON}).Into(&call)
	// when the result arrives
	call.SetOutput(result)
	call.SetStatus(fluidui.ToolCallSucceeded)

### ToolCallProps

```go
type ToolCallProps struct {
	Name, Summary                 string
	Status                        ToolCallStatus
	Input, Output                 string
	InputLanguage, OutputLanguage syntax.Language
	Open, Quiet                   bool
	OnOpenChange                  func(bool)
}
```

ToolCallProps configure un ToolCall. Name désigne l’outil, par exemple Bash ou Edit, et est obligatoire. Summary décrit cet appel sur une ligne, par exemple la commande ou le fichier, et est tronqué pour tenir dans l’espace disponible. Input et Output s’affichent lorsque la ligne est ouverte, uniquement s’ils contiennent du texte, avec une coloration définie par InputLanguage et OutputLanguage : syntax.JSON pour les arguments, syntax.Diff pour une modification. Open ouvre initialement la ligne. OnOpenChange est appelé lorsque l’utilisateur l’ouvre ou la ferme. Quiet retire la carte d’une ligne fermée, tout en conservant la ligne et son effet au survol, pour les chronologies comportant de nombreux appels ; une ligne ouverte reste encadrée dans les deux cas.

### ToolCallStatus

```go
type ToolCallStatus string
```

ToolCallStatus indique l’état d’avancement de l’appel d’outil d’un agent.

```go
const (
	ToolCallRunning   ToolCallStatus = "running"
	ToolCallSucceeded ToolCallStatus = "succeeded"
	ToolCallFailed    ToolCallStatus = "failed"
)
```

L’état vide correspond à ToolCallRunning : un appel est en cours d’exécution jusqu’à ce qu’il communique son état.

### ToolCall

```go
type ToolCall struct {
	// contains filtered or unexported fields
}
```

ToolCall représente un appel d’outil dans la chronologie d’un agent : une ligne compacte qui s’ouvre pour afficher les données d’entrée et le résultat produit.

#### Méthodes

```go
func (c *ToolCall) Open() bool
```

Open indique si la ligne est ouverte.

```go
func (c *ToolCall) Output() string
```

Output renvoie la sortie de l’appel.

```go
func (c *ToolCall) Root() *Widget
```

Root renvoie le widget repliable de la ligne.

```go
func (c *ToolCall) SetOpen(open bool)
```

SetOpen ouvre ou ferme la ligne comme le ferait l’utilisateur, ce qui entraîne l’appel de OnOpenChange.

```go
func (c *ToolCall) SetOutput(output string)
```

SetOutput remplace la sortie, qui apparaît dès qu’elle contient du texte, à mesure que le résultat est diffusé. La position de défilement du lecteur est conservée.

```go
func (c *ToolCall) SetStatus(status ToolCallStatus)
```

SetStatus modifie l’icône d’état et le nom accessible. Un état inconnu est ignoré.

```go
func (c *ToolCall) SetSummary(summary string)
```

SetSummary remplace le résumé sur une ligne, par exemple « 3 fichiers modifiés » une fois l’appel terminé.

```go
func (c *ToolCall) Status() ToolCallStatus
```

Status renvoie l’état d’avancement de l’appel.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToolCall` avec l’un des noms ci-dessus.
