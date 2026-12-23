---
title: "Entrada de OTP"
description: "Uma entrada de OTP coleta um código curto, um caractere por vez, em células separadas, com avanço automático do foco e suporte para colagem. Ela informa quando o código está completo."
slug: "experimental/fluidui/reference/components/input-otp"
sourcePath: "experimental/fluidui/reference/components/input-otp.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-otp-dark.webp?theme=dark" alt="Seis células de código em dois grupos de três, com 4, 2 e 8 nas três primeiras, acima da frase Insira o código de seis dígitos" width="415" height="147">
<img src="/assets/fluidui/reference/input-otp-light.webp?theme=light" alt="Seis células de código em dois grupos de três, com 4, 2 e 8 nas três primeiras, acima da frase Insira o código de seis dígitos" width="415" height="147">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite um.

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

InputOTPOptions configura um único valor editável exibido em posições fixas. Por padrão, MaxLength corresponde a seis posições de runas. Groups divide essas posições; nil usa um único grupo. Os grupos são separados por um sinal de menos ou, quando ele está oculto, apenas por um espaço de 8px. Pattern usa a sintaxe de expressões regulares do Go e testa todo o valor não vazio proposto; use âncoras em expressões personalizadas quando for necessário corresponder ao valor inteiro. Valores vazios sempre permanecem válidos. Pattern nil ou vazio permite quaisquer caracteres. PasteTransformer é executado antes da validação do padrão, por exemplo, para remover um hífen de um código de verificação copiado. Os métodos de entrada, área de transferência e histórico usam diretamente o ID do widget de OTP. Widget.Text é o valor.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputOTP` usando qualquer nome acima.
