---
title: "Temas e skins"
description: "Mude a aparência de um aplicativo com uma skin, um tema próprio, modos claro e escuro e movimento."
slug: "experimental/fluidui/themes"
sourcePath: "experimental/fluidui/themes.md"
---

Há um único conjunto de widgets. Uma skin muda a aparência e o movimento deles, nunca o que fazem, e cada skin tem um tema claro e um escuro. Uma janela acompanha a aparência do sistema, inclusive quando ela muda enquanto a janela está aberta, e, no macOS, sua barra de título também acompanha. No Linux, isso requer um portal de desktop que informe a aparência, disponível nos ambientes de desktop. Uma visualização pode fixar uma opção com `"mode": "light"` ou `"dark"` em seu `theme`; novas visualizações usam `"system"`.

## Skins integradas

Há duas aparências integradas: `borealis`, a padrão, e `australis`. Experimente a outra adicionando uma opção a `window.Content` e importando `github.com/wailsapp/wails/v3/pkg/fluidui/skins`:

```go
Content: window.Content(notes, window.Skin(skins.Australis)),
```

## Crie seu próprio tema

Para criar o seu, descreva o que muda e use `window.Theme`. Substitua `main` no aplicativo de notas por isto:

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" },
		"metrics": { "buttonHeight": 40 }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/themed-light.webp" dark="/assets/fluidui/themed-dark.webp" alt="O aplicativo de notas com um tema próprio: botões violetas, cantos mais arredondados e controles mais altos" expand}

### Como um tema é aplicado

A aparência pertence ao conteúdo, não à janela, portanto é uma opção de `window.Content`, e duas janelas podem ter duas aparências. Todos os controles a acompanham, pois um tema altera os mesmos widgets em vez de substituí-los. Um token com erro de digitação é informado junto com os nomes que você pode usar. Esse é o mesmo formato dos arquivos de tema nas [visualizações JSON](/experimental/constructor/components-themes/#make-your-own-theme), portanto ele também pode ficar em um arquivo incorporado ao aplicativo.

## Peso do texto

O texto é renderizado da mesma forma em todas as plataformas, como os navegadores o renderizam no macOS com `-webkit-font-smoothing: antialiased`, a configuração usada pelo VS Code e por muitos aplicativos web. Para obter os traços mais espessos da suavização de fontes do próprio macOS, que é o padrão em aplicativos nativos para Mac, no Safari e no Chrome, adicione `window.FontSmoothing`:

```go
Content: window.Content(notes, window.FontSmoothing(fluidui.FontSmoothingMacOS)),
```

Ela engrossa mais o texto fino sobre fundo escuro e engrossa textos maiores um pouco mais do que os pequenos, como faz o macOS. Altera apenas o peso dos traços: a fonte, seu tamanho e a posição de cada glifo permanecem iguais, portanto o layout não se move. Ela é ajustada ao que o macOS renderiza com a fonte Inter incluída. A janela lê essa configuração uma vez, ao ser aberta.

## Adicione movimento

A animação faz parte de todos os elementos, em todos os temas visuais, e não requer configuração. A maneira mais rápida de ver tudo isso é fazer um tour que você pode ler e usar como referência, disponível em um único `main.go`. Ele aborda as predefinições de 97, entrada e saída, transições de componentes e shaders, morphing, texto, partículas e vidro:

```sh
wails3 init -n tour -t fluid-motion
```

### Um exemplo completo

Este é um programa completo. O bloco aparece gradualmente enquanto sobe; ao passar o cursor sobre ele, ele se eleva; e os botões o ocultam usando sua animação de saída e transformam seu tamanho:

<!-- compile: motion -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func content() fluidui.Element {
	shown, look := fluidui.NewProperty(true), fluidui.NewProperty("small")
	spec := &fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithScale(.8),
		WhileHover: animations.NewProps().WithScale(1.04),
		Transition: animations.TweenTransition(.3, animations.EaseOut),
	}
	fill := fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}
	return fluidui.FlexColumn(
		fluidui.Card(fluidui.Text("Hello").Weight(600)).ID("tile").
			WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fill}).Width(fluidui.Px(200)).
			WithMotion(spec).BindVisible(shown).
			WithMorphStates(fluidui.MorphStates{
				Initial: "small",
				States: map[string]func(*fluidui.ComponentMorph){
					"small": nil,
					"large": func(m *fluidui.ComponentMorph) {
						m.Part("tile").Flex.Width = fluidui.Px(360)
						m.Part("tile").Surface.Radius = 40
					},
				},
			}).BindMorphState(look),
		fluidui.Button("Show or hide").OnClick(func() { shown.Set(!shown.Get()) }),
		fluidui.Button("Morph").Variant(fluidui.Outline).OnClick(func() {
			look.Set(map[string]string{"small": "large", "large": "small"}[look.Get()])
		}),
	).Padding(24).Gap(12)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 480, Height: 340,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/motion-light.webp" dark="/assets/fluidui/motion-dark.webp" alt="O exemplo de movimento: um bloco, com Mostrar ou ocultar e Transformar" expand}

### O que o movimento altera

O movimento altera o que é pintado, portanto o layout e as áreas de clique permanecem no lugar até o fim de uma saída. Uma transformação altera o próprio componente, e seus controles continuam funcionando enquanto ele se move. Uma janela acompanha a configuração **reduzir movimento** do sistema e, quando ela está ativada, tudo vai diretamente para a posição final.

`wails3 shot` mostra onde o movimento termina. As visualizações JSON têm o mesmo movimento em uma [chave `motion`](/experimental/constructor/more/#make-it-move-in-a-view). Tudo está no [Guia de movimento](/experimental/fluidui/motion/), e o `AGENTS.md` de cada projeto informa a um agente como usá-lo.

Próximo: [Planos de fundo](/experimental/fluidui/backgrounds/).
