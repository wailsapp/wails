---
title: "Movimento"
description: "Anime uma interface nativa em Go: predefinições, entradas e saídas, transições e shaders, transformação, texto, partículas e vidro"
slug: "experimental/fluidui/motion"
sourcePath: "experimental/fluidui/motion/index.md"
---

O FluidUI desenha todos os widgets na GPU, portanto tudo o que aparece na tela pode se mover: um cartão pode entrar com uma predefinição nomeada, um painel pode se transformar em outro maior e manter seus controles funcionando, e um componente pode sair por meio de uma ondulação ou de um shader criado por você. Tudo é feito em Go, nos mesmos widgets e em todos os temas. Não há um segundo sistema de animação para aprender para as views, nem CSS.

@image{src="/assets/guides/motion/glass.webp" alt="Um painel de vidro fosco sobre uma onda de partículas que gira em 3D e muda de dourado para verde-azulado; o painel desfoca a onda quando ela passa por trás" expand}

@note{type="caution" title="Experimental"}
O FluidUI é um recurso experimental opcional. [Ative-o](/experimental/fluidui/#turn-it-on) antes de seguir esta página.

@end

## Veja primeiro

A maneira mais rápida de ver tudo isso é pelo tour, que é um `main.go` que você pode consultar e copiar:

```sh
wails3 init -n tour -t fluid-motion
cd tour
wails3 dev
```

@image{src="/assets/guides/motion/tour.png" alt="O tour de movimento" expand}

## Escolha o que você precisa

| Você quer | Use | Layout |
| --- | --- | --- |
| Uma animação nomeada | [Predefinições](/experimental/fluidui/motion/enter-and-exit/#presets) | Permanece parado |
| Entrar, sair ou responder ao passar o ponteiro e pressionar | [`MotionSpec`](/experimental/fluidui/motion/enter-and-exit/) | Permanece parado até terminar |
| Um efeito de varredura, íris, dissolução, ondulação ou um shader criado por você | [Transições de componentes](/experimental/fluidui/motion/transitions/) | Mantém sua posição |
| Alterar tamanho, cor e raio juntos | [Estados de transformação](/experimental/fluidui/motion/morphing/) | Move-se junto |
| Mover um controle para outro elemento pai | [Elementos compartilhados](/experimental/fluidui/motion/morphing/#shared-elements) | Move-se junto |
| Transformar dois controles em um | [Transformações estruturais](/experimental/fluidui/motion/morphing/#structural-morphs) | Move-se junto |
| Alternar entre telas, fazendo os elementos correspondentes atravessarem a tela | [Transições de cena](/experimental/fluidui/motion/scenes/) | A nova página ocupa seu lugar |
| Mover o texto uma letra por vez | [Movimento de texto](/experimental/fluidui/motion/text-and-effects/#text) | Permanece parado |
| Partículas, vidro, varreduras e filtros | [Efeitos](/experimental/fluidui/motion/text-and-effects/) | Permanece parado |
| Qualquer um desses recursos sem escrever Go | [Movimento em views](/experimental/fluidui/motion/views/) | |

A diferença na última coluna é importante. A maioria dos movimentos altera o que é desenhado, não a posição dos elementos: um widget que está sendo animado para entrar já se encontra em seu lugar no layout e aceita cliques ali. Uma transformação altera o próprio layout, e os widgets ao redor acompanham a mudança.

## A UI da janela

O movimento declarativo não precisa de nada além do elemento. Tudo o que atua sobre um widget por meio de seu ID passa pelo `fluidui.UI` da janela, que `window.WithView` fornece quando a janela é aberta:

<!-- compile: setup -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// screen is the window's UI. Use it from OnClick, which runs on the UI thread.
var screen *fluidui.UI

// tile is a coloured box, which the examples in this guide animate.
func tile(id, label string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(180), Height: fluidui.Px(96), Padding: fluidui.AllEdges(14), NoShrink: true},
		fluidui.Text(label).ID(id+"-label").Weight(600),
	).ID(id).WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}})
}

func content() fluidui.Element {
	return fluidui.FlexColumn(tile("first", "Hello").WithAnimationPreset("fadeInUp")).Padding(24)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 640, Height: 400,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Uma ação de `Do` é executada fora da thread da UI, portanto acessa essas chamadas por meio de `screen.Post(func() { ... })`. Definir um `fluidui.Property` é seguro a partir de qualquer lugar, por isso `BindVisible` e `BindMorphState` costumam ser a maneira mais simples de iniciar algo a partir de uma ação.

## Movimento reduzido

Quem ativa **Reduzir movimento** nas configurações do sistema não deveria precisar fazer isso em cada aplicativo. Uma janela lê essa configuração ao ser aberta e, se ela mudar, acompanha a alteração em `UI.ReducedMotion`. Defina esse campo por conta própria para oferecer a opção nas configurações do seu aplicativo. A próxima alteração da configuração do sistema substituirá o valor definido por você.

Com o movimento reduzido ativado, nada se move, mas tudo ainda termina onde terminaria:

| Recurso | Com movimento reduzido |
| --- | --- |
| Predefinições e `MotionSpec` entradas | O estado final, imediatamente. As animações em loop permanecem paradas |
| `RemoveAnimated` | Remove imediatamente |
| `BindVisible` com uma saída | Oculta imediatamente |
| Transições de componentes | Mostra ou oculta imediatamente |
| `MorphComponent`, estados de transformação, elementos compartilhados e transformações estruturais | O destino, imediatamente |
| Transições de cena | A nova página, imediatamente |
| Movimento de texto | Texto comum |
| Transições de controles, indicadores de abas e pop-ups | Imediatamente |
| `OnFrame` | Deixa de ser chamado, portanto um relógio para e a janela entra em repouso |
| Arrastar com `MotionSpec.Drag` | Continua funcionando, pois é o usuário quem realiza o movimento |

Uma função de desenho que lê um relógio precisa verificar por conta própria se o movimento reduzido está ativado. `OnFrame` faz isso por você. Se você usar `Widget.OnStep`, verifique `UI.ReducedMotion`, como um elemento personalizado pode fazer com `CustomElementContext.ReducedMotion`.

## Verifique seu trabalho

`wails3 shot` desenha com o movimento reduzido ativado, portanto mostra onde o movimento termina, não o movimento em si. Para observar o movimento, execute o aplicativo com um endereço e grave-o:

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

As ferramentas `start_video` e `stop_video` gravam os quadros conforme são desenhados, e `input` pressiona botões. Primeiro, ative `show_input` para que a gravação mostre o que foi feito: um ponteiro que se move conforme indicam os eventos de `move` (com `duration_ms`, ele desliza), os próprios estados de foco do ponteiro e de pressionamento do aplicativo sob ele, um círculo para cada clique e as teclas digitadas. Foi assim que as imagens deste guia foram criadas, em uma GPU real, por `v3/internal/fluidui/scripts/motion-gifs.py`.

## Próximas etapas

- [Predefinições, entradas e saídas](/experimental/fluidui/motion/enter-and-exit/)
- [Transições e shaders](/experimental/fluidui/motion/transitions/)
- [Transformação entre estados](/experimental/fluidui/motion/morphing/)
- [Movimento entre telas](/experimental/fluidui/motion/scenes/)
- [Movimento de texto, partículas e vidro](/experimental/fluidui/motion/text-and-effects/)
- [Movimento em views](/experimental/fluidui/motion/views/)
