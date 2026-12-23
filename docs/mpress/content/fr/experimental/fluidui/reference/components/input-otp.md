---
title: "Saisie de code à usage unique"
description: "Une saisie de code à usage unique recueille un code court, un caractère à la fois dans des cellules distinctes, avec déplacement automatique du focus et prise en charge du collage. Elle vous indique lorsque le code est complet."
slug: "experimental/fluidui/reference/components/input-otp"
sourcePath: "experimental/fluidui/reference/components/input-otp.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-otp-dark.webp?theme=dark" alt="Six cellules de code réparties en deux groupes de trois, les trois premières contenant 4, 2 et 8, au-dessus du texte Saisissez le code à six chiffres" width="415" height="147">
<img src="/assets/fluidui/reference/input-otp-light.webp?theme=light" alt="Six cellules de code réparties en deux groupes de trois, les trois premières contenant 4, 2 et 8, au-dessus du texte Saisissez le code à six chiffres" width="415" height="147">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func inputOTPExample() fluidui.Element {
	status := fluidui.NewText("Enter the six-digit code", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewInputOTP(fluidui.InputOTPProps{
			Value: "428",
			Options: fluidui.InputOTPOptions{
				Groups:     []int{3, 3},
				Pattern:    fluidui.OTPDigits,
				OnComplete: func(code string) { status.Widget.Text = "Code " + code + " entered" },
			},
		}),
		status)
}
```

## API

### NewInputOTP

```go
func NewInputOTP(props InputOTPProps) Element
```

### InputOTPProps

```go
type InputOTPProps struct {
	Value              string
	Options            InputOTPOptions
	Disabled, Invalid  bool
	OnChange, OnCommit func(string)
}
```

### InputOTPOptions

```go
type InputOTPOptions struct {
	MaxLength        int
	Groups           []int
	HideSeparators   bool
	Pattern          string
	PasteTransformer func(string) string
	OnComplete       func(string)
	// contains filtered or unexported fields
}
```

InputOTPOptions configure une valeur modifiable unique affichée dans des emplacements fixes. Par défaut, MaxLength correspond à six emplacements de rune. Groups répartit ces emplacements ; nil utilise un seul groupe. Les groupes sont séparés par un signe moins ou, lorsqu’il est masqué, par un simple espacement de 8 px. Pattern utilise la syntaxe des expressions régulières de Go et teste l’intégralité de la valeur proposée lorsqu’elle n’est pas vide ; ancrez les expressions personnalisées lorsqu’une correspondance avec la valeur entière est requise. Les valeurs vides restent toujours valides. Un Pattern nil ou vide autorise tous les caractères. PasteTransformer s’exécute avant la validation par le motif, par exemple pour supprimer un trait d’union d’un code de vérification copié. Les méthodes de saisie, de presse-papiers et d’historique utilisent directement l’identifiant du widget OTP. Widget.Text contient la valeur.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputOTP` avec l’un des noms ci-dessus.
