---
title: "Transformação entre estados"
description: "Altere o tamanho, a cor e a forma de um componente FluidUI, mova controles entre componentes pai e transforme controles em outros controles"
slug: "experimental/fluidui/motion/morphing"
sourcePath: "experimental/fluidui/motion/morphing.md"
---

Uma transformação altera o próprio componente. Layout, raio, cores, bordas, sombras e opacidade mudam juntos, os elementos ao redor acompanham a mudança e o componente permanece ativo durante todo o processo: um campo mantém o texto e o cursor de inserção, e um botão continua funcionando durante o movimento. Se houver uma interrupção, a transformação recomeça a partir do que está na tela.

## Estados de transformação

Dê nomes às aparências de um componente e vincule qual delas ele exibe. Um estado especifica o que difere do componente como você o criou; portanto, `nil` representa essa aparência:

<!-- compile: states -->
```go
func states() fluidui.Element {
	look := fluidui.NewProperty("small")
	return fluidui.FlexColumn(
		tile("morphing", "Morph me").WithMorphStates(fluidui.MorphStates{
			Initial: "small",
			Timing:  fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut},
			States: map[string]func(*fluidui.ComponentMorph){
				"small": nil,
				"large": func(m *fluidui.ComponentMorph) {
					part := m.Part("morphing")
					part.Flex.Width, part.Flex.Height = fluidui.Px(400), fluidui.Px(150)
					part.Surface.Radius = 48
					part.Surface.Shadows = fluidui.Elevation(3)
				},
			},
		}).BindMorphState(look),
		fluidui.Button("Large").ID("grow").OnClick(func() { look.Set("large") }),
		fluidui.Button("Small").ID("shrink").OnClick(func() { look.Set("small") }),
	).ID("states-page").Gap(12)
}
```

@image{src="/assets/guides/motion/morph.gif" alt="Um bloco se transformando para ter tamanho e raio maiores e outra cor" expand}

`Part` retorna a entrada de um widget na captura, seja para a raiz ou para qualquer elemento dentro dela. `Flex` é nil em um widget sem estilo flex, e `Surface` é nil em um widget sem superfície; portanto, atribua `WithSurface` a um widget se um estado alterar sua cor. `UI.MorphToState` faz o mesmo pelo código, e `OnChange` recebe cada alteração.

## Transformar uma vez

Para uma alteração determinada no momento da execução, capture o componente, edite a cópia e transforme-o nela. A captura contém cópias; portanto, nada se move até que você solicite:

<!-- compile: once -->
```go
func once() fluidui.Element {
	return fluidui.FlexColumn(
		tile("resize", "Wider"),
		fluidui.Button("Widen").ID("wider").OnClick(func() {
			target, err := screen.CaptureComponentMorph("resize")
			if err != nil {
				return
			}
			target.Part("resize").Flex.Width = fluidui.Px(360)
			screen.MorphComponent("resize", target, fluidui.Transition{Duration: .4, Easing: fluidui.EaseInOut})
		}),
	).ID("once-page").Gap(12)
}
```

`UI.ValidateComponentMorph` verifica uma captura salva sem alterar nada, como uma captura carregada de um arquivo.

## Elementos compartilhados

Defina `Parent` de uma parte para mover um controle para outro contêiner. Ele continua sendo o mesmo controle, com seu valor, foco, callbacks e histórico, e passa por cima dos outros painéis durante o trajeto. Nada é copiado, portanto você pode digitar em um campo enquanto ele se move. A raiz capturada precisa conter os dois contêineres:

<!-- compile: shared -->
```go
func shared() fluidui.Element {
	panel := func(id string, children ...fluidui.Element) fluidui.Element {
		return fluidui.FlexColumn(children...).ID(id).Width(fluidui.Px(240)).Height(fluidui.Px(120)).Padding(12).Gap(8)
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			panel("left", fluidui.Input().ID("traveller").Placeholder("Type, then move me")),
			panel("right", fluidui.Text("Inspector").ID("right-title").Muted()),
		).ID("shared-root").Gap(12),
		fluidui.Button("Move across").ID("move").OnClick(func() {
			target, err := screen.CaptureComponentMorph("shared-root")
			if err != nil {
				return
			}
			target.Part("traveller").Parent = "right"
			screen.MorphComponent("shared-root", target, fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut})
		}),
	).ID("shared-page").Gap(12)
}
```

@image{src="/assets/guides/motion/shared.gif" alt="Um campo se deslocando de um painel para outro" expand}

## Transformações estruturais

`MorphStructure` altera quais controles existem. Forneça a árvore que deverá existir ao final e indique quais controles se transformam em quais. `Transfer` define o que acontece com os valores deles, pois somente você sabe se os valores de dois controles deslizantes devem ser calculados pela média ou somados:

<!-- compile: structural -->
```go
func structural() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.FlexColumn(
			fluidui.Slider().ID("channel-left").Position(20).Fluid(),
			fluidui.Slider().ID("channel-right").Position(80).Fluid(),
		).ID("channels").Gap(12).Width(fluidui.Px(360)),
		fluidui.Button("Combine").ID("combine").OnClick(func() {
			link := fluidui.MorphLink{
				From: []string{"channel-left", "channel-right"}, To: []string{"master"},
				Transfer: func(from, to []fluidui.MorphValue) error {
					to[0].Value = (from[0].Value + from[1].Value) / 2
					return nil
				},
			}
			screen.MorphStructure("channels", fluidui.StructuralMorph{
				Tree:  fluidui.FlexColumn(fluidui.Slider().ID("master").Fluid()).ID("channels").Width(fluidui.Px(360)),
				Links: []fluidui.MorphLink{link},
			}, fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut})
		}),
	).ID("structural-page").Gap(12)
}
```

@image{src="/assets/guides/motion/structural.gif" alt="Dois controles deslizantes se combinando em um" expand}

Toda a alteração é verificada antes que qualquer elemento se mova, e uma falha mantém a estrutura original. `Retain` mantém um componente ativo durante a alteração. Coloque na nova árvore um espaço reservado com o ID desse componente. `UI.RegisterStructuralStates` e `UI.MorphStructuralState` também atribuem nomes a esses elementos, assim como `MorphStates` faz com as aparências.

## Qual devo usar?

| O que você está alterando | Use |
| --- | --- |
| A aparência de um componente, alternando entre aparências conhecidas | `WithMorphStates` |
| A aparência dele, determinada no momento da execução | `CaptureComponentMorph` e `MorphComponent` |
| A localização de um controle | `Part(id).Parent` |
| Quais controles existem | `MorphStructure` |

Com o movimento reduzido, cada uma dessas transformações vai diretamente para o estado final.

Próximo: [Navegação entre telas](/experimental/fluidui/motion/scenes/).
