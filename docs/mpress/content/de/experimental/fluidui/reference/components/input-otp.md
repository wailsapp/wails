---
title: "OTP-Eingabe"
description: "Eine OTP-Eingabe erfasst einen kurzen Code Zeichen für Zeichen in separaten Feldern, verschiebt den Fokus automatisch und unterstützt das Einfügen. Sie meldet, sobald der Code vollständig ist."
slug: "experimental/fluidui/reference/components/input-otp"
sourcePath: "experimental/fluidui/reference/components/input-otp.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-otp-dark.webp?theme=dark" alt="Sechs Codefelder in zwei Dreiergruppen, wobei die ersten drei 4, 2 und 8 enthalten, über der Zeile „Geben Sie den sechsstelligen Code ein“" width="415" height="147">
<img src="/assets/fluidui/reference/input-otp-light.webp?theme=light" alt="Sechs Codefelder in zwei Dreiergruppen, wobei die ersten drei 4, 2 und 8 enthalten, über der Zeile „Geben Sie den sechsstelligen Code ein“" width="415" height="147">
</figure>

## Beispiel

Dies ist der Code, der die obige Darstellung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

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

InputOTPOptions konfiguriert einen einzelnen bearbeitbaren Wert, der in festen Feldern angezeigt wird. MaxLength verwendet standardmäßig sechs Rune-Felder. Groups unterteilt diese Felder; bei nil wird eine einzige Gruppe verwendet. Gruppen werden durch ein Minuszeichen getrennt oder bei ausgeblendeter Trennung lediglich durch einen Abstand von 8px. Pattern verwendet die Go-RegExp-Syntax und prüft den gesamten vorgeschlagenen, nicht leeren Wert. Verankern Sie benutzerdefinierte Ausdrücke, wenn eine Übereinstimmung mit dem gesamten Wert erforderlich ist. Leere Werte bleiben immer gültig. Ein auf nil gesetztes oder leeres Pattern lässt beliebige Zeichen zu. PasteTransformer wird vor der Pattern-Validierung ausgeführt, beispielsweise um einen Bindestrich aus einem kopierten Bestätigungscode zu entfernen. Eingabe-, Zwischenablage- und Verlaufs­methoden verwenden direkt die ID des OTP-Widgets. Widget.Text enthält den Wert.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputOTP` mit einem beliebigen der oben genannten Namen aus.
