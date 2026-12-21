---
title: "Gaveta"
description: "Uma gaveta é um painel que sobe a partir da borda inferior e se encaixa em diferentes tamanhos. O usuário arrasta sua alça ou usa as teclas de seta nela para aumentar ou diminuir sua altura."
slug: "experimental/fluidui/reference/components/drawer"
sourcePath: "experimental/fluidui/reference/components/drawer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/drawer-dark.webp?theme=dark" alt="Uma gaveta aberta na parte inferior da janela, com uma alça de arraste, o título Meta diária de movimento, uma descrição, um controle deslizante e um botão Concluído, sobre uma janela escurecida, com uma pequena dica acima da alça" width="840" height="380">
<img src="/assets/fluidui/reference/drawer-light.webp?theme=light" alt="Uma gaveta aberta na parte inferior da janela, com uma alça de arraste, o título Meta diária de movimento, uma descrição, um controle deslizante e um botão Concluído, sobre uma janela escurecida, com uma pequena dica acima da alça" width="840" height="380">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo de valor.

```go
func drawerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Set daily goal", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "goal"}).ID("open"),
		// A drawer rises from the bottom and snaps to the sizes in SnapPoints; drag its handle or use the arrow keys.
		fluidui.NewDrawer(fluidui.DrawerOptions{
			Title:       "Daily move goal",
			Description: "Set how many calories you want to burn each day.",
			SnapPoints:  []float64{.6, .9},
			Content: []fluidui.Element{
				fluidui.NewSlider(fluidui.SliderProps{Value: 350, Min: 100, Max: 800}),
			},
			Footer: []fluidui.Element{fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "goal"})},
		}).ID("goal"))
}
```

## API

### NewDrawer

```go
func NewDrawer(options DrawerOptions) Element
```

NewDrawer é um painel que se encaixa em diferentes tamanhos e pode ser arrastado por sua alça. Options.ID é substituído por id. Use Into para acessar seu Drawer \*.

### DrawerOptions

```go
type DrawerOptions struct {
	ID, Parent, Title, Description string
	Side                           SheetSide
	SnapPoints                     []float64
	InitialSnap                    int
	Open                           bool
	Content, Footer                []Element
	AnimationDuration              time.Duration
	OnEvent                        func(Event)
	OnOpenChange                   func(bool)
	OnSnapChange                   func(DrawerSnap)
}
```

DrawerOptions compõe uma Sheet modal com uma alça de arraste acessível por teclado, Content com rolagem independente e um Footer fixo. O valor padrão de Side é bottom. SnapPoints são frações crescentes do eixo relevante da viewport no intervalo (0,1]; quando omitidos, os pontos assumem 50% e 85% como valores padrão. InitialSnap é um índice de base zero. AnimationDuration opcionalmente suaviza a transição entre os pontos de encaixe usando o relógio de UI.Update; zero aplica as alterações imediatamente. A abertura e o fechamento usam o ciclo de vida modal existente.

### Drawer

```go
type Drawer struct {
	HandleID, ContentID, BodyID, FooterID string
	// contains filtered or unexported fields
}
```

Drawer é um controlador de Sheet retido. Root pode ser o Trigger ou CloseTarget de um botão comum. O arraste é restrito a HandleID, portanto a rolagem e a edição do conteúdo nunca iniciam um gesto da gaveta.

### UI.AddDrawer

```go
func (ui *UI) AddDrawer(options DrawerOptions) (*Drawer, error)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay exibe uma caixa de diálogo ou um popover, emite OpenChange e move o foco para seu primeiro elemento filho habilitado. Ao fechar, restaura o foco anterior. As caixas de diálogo mantêm o foco do teclado restrito a elas.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDrawer` com qualquer um dos nomes acima.
