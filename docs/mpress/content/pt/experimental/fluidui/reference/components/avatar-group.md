---
title: "Grupo de avatares"
description: "Um grupo de avatares exibe várias pessoas ao mesmo tempo, sobrepostas em uma pilha ou lado a lado. Quando há mais membros do que o valor de Max, ele exibe Max círculos, sendo o último um +N que representa os demais."
slug: "experimental/fluidui/reference/components/avatar-group"
sourcePath: "experimental/fluidui/reference/components/avatar-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-group-dark.webp?theme=dark" alt="Uma pilha sobreposta de quatro círculos, três com iniciais e um quarto exibindo +3, acima de uma fileira de três avatares maiores separados" width="237" height="190">
<img src="/assets/fluidui/reference/avatar-group-light.webp?theme=light" alt="Uma pilha sobreposta de quatro círculos, três com iniciais e um quarto exibindo +3, acima de uma fileira de três avatares maiores separados" width="237" height="190">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func avatarGroupExample() fluidui.Element {
	people := []fluidui.AvatarMember{
		{Name: "Maya Kim", Fallback: "MK"}, {Name: "Alex Lee", Fallback: "AL"},
		{Name: "Jon Reyes", Fallback: "JR"}, {Name: "Sam Ortiz", Fallback: "SO"},
		{Name: "Priya Nair", Fallback: "PN"}, {Name: "Tom Berg", Fallback: "TB"},
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// Max counts the overflow circle, so six people with Max 4 show three and "+3".
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Design team", Max: 4, Size: 40}, people...),
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Reviewers", Layout: fluidui.AvatarGroupRow, Size: 40}, people[:3]...))
}
```

## API

### NewAvatarGroup

```go
func NewAvatarGroup(props AvatarGroupProps, members ...AvatarMember) Element
```

NewAvatarGroup compõe widgets NewAvatar retidos em uma linha flexível e adiciona um botão de excedentes focalizável quando o número de membros ultrapassa Max. O grupo expõe um nó de grupo rotulado, cada avatar renderizado expõe o nome do respectivo membro e o botão de excedentes pode ser operado pelo teclado, com um rótulo acessível e uma dica de ferramenta que listam os membros ocultos e a quantidade deles.

Os IDs filhos gerados são "\<id>::avatar:\<index>" e "\<id>::overflow".

### AvatarGroupProps

```go
type AvatarGroupProps struct {
	Label      string
	Size       float64
	Max        int
	Layout     AvatarGroupLayout
	Overlap    float64
	Gap        float64
	Align      FlexAlign
	Ring       *color.NRGBA
	OnOverflow func()
}
```

AvatarGroupProps configura um grupo horizontal de avatares. O valor padrão de Size é 32 pixels lógicos e seu valor é limitado ao intervalo \[16, 96]. O valor padrão de Align é AlignCenter.

No modo AvatarGroupStack, Overlap é a fração do diâmetro de um membro que fica oculta pelo membro seguinte; zero usa 0.25 (oito pixels no tamanho padrão), e o resultado é limitado ao intervalo \[0, 0.9]. AvatarGroupRow usa Gap em vez disso, com valor padrão de quatro pixels.

Max é o número máximo de círculos renderizados, incluindo o indicador de excedentes. O valor zero renderiza todos os membros. Por exemplo, oito membros com Max 4 renderizam três avatares e um indicador "+5".

Label é usado como prefixo do nome acessível do grupo; a quantidade de membros é acrescentada automaticamente. Ring fornece a cor do separador atrás dos membros sobrepostos; nil usa o plano de fundo do tema ativo.

### AvatarMember

```go
type AvatarMember struct {
	Name     string
	Fallback string
	Image    *Bitmap
	Fit      ImageFit
}
```

AvatarMember representa uma pessoa em um AvatarGroup. Name é usado na semântica de acessibilidade e na dica de ferramenta do indicador de excedentes; quando está vazio, Fallback é usado. Image e Fit são encaminhados para NewAvatar.

### AvatarGroupLayout

```go
type AvatarGroupLayout uint8
```

AvatarGroupLayout seleciona como os membros são organizados.

```go
const (
	// AvatarGroupStack overlaps members from left to right. This is the default.
	AvatarGroupStack AvatarGroupLayout = iota
	// AvatarGroupRow places members side by side with AvatarGroupProps.Gap.
	AvatarGroupRow
)
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatarGroup` com qualquer um dos nomes acima.
