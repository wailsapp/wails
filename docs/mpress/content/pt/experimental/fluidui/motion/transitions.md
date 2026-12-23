---
title: "Transições e shaders"
description: "Fade, varredura, íris, dissolução, ondulação e shaders de GPU personalizados em qualquer componente FluidUI"
slug: "experimental/fluidui/motion/transitions"
sourcePath: "experimental/fluidui/motion/transitions.md"
---

Uma transição de componente atua sobre os pixels de uma subárvore inteira. Ao contrário de `MotionSpec`, o componente mantém seu lugar no layout enquanto está oculto, portanto nada ao redor se move, e os widgets, o que foi digitado neles e seus históricos de desfazer permanecem. Ao se ocultar, ele fica inerte, portanto não recebe entradas e sai da árvore de acessibilidade.

## Adicionar uma transição

Atribua uma transição ao elemento e vincule a propriedade que controla sua exibição:

<!-- compile: transition -->
```go
func transition() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("details", "Details").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionIris,
			Timing: fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/iris.gif" alt="Uma íris se fechando sobre um bloco" expand}

## Efeitos

| Efeito | O que faz | Valores |
| --- | --- | --- |
| `TransitionFade` | Aplica fade | |
| `TransitionSlide` | Aplica fade e desliza | `Distance` em pixels, `Angle` em graus |
| `TransitionScale` | Aplica fade e redimensiona | `Scale`, o tamanho inicial |
| `TransitionBlur` | Aplica fade e desfoque | `Blur`, até 64 pixels |
| `TransitionWipe` | Uma borda reta o atravessa | `Angle`, `Softness` |
| `TransitionIris` | Um círculo se fecha sobre o centro | `Softness` |
| `TransitionDissolve` | Dispersa-se em pixels | `Distance` (sua intensidade, 20 se for zero), `Softness` |
| `TransitionPixelate` | Os blocos aumentam | `Distance` (sua intensidade, 20 se for zero), `Softness` |
| `TransitionRipple` | Ondula para fora | `Distance` (sua intensidade, 20 se for zero), `Softness` |
| `TransitionNone` | Imediato | |
| `TransitionCustom` | Seu shader | Veja abaixo |

@image{src="/assets/guides/motion/effects.gif" alt="Dissolução, pixelização e ondulação" expand}

Valores iguais a zero usam um padrão adequado. `Timing` pode ser um tween ou um `Spring`, e uma interrupção reverte a transição a partir do progresso atual.

`UI.ConfigureComponentTransition` altera o efeito de um componente ativo. `UI.SetComponentVisible` é o que `BindVisible` chama, `UI.ReplayComponentTransition` reproduz novamente a transição de entrada e `UI.ClearComponentTransition` a remove.

## Crie seu próprio shader

Um efeito personalizado é uma função em Kage, a linguagem de sombreamento do Ebitengine, que é compilada para Metal, HLSL ou GLSL de acordo com a plataforma. Ela é executada na GPU para cada pixel:

<!-- compile: shader -->
```go
const wave = `func Transition(uv vec2, progress float, params vec4, color vec4) vec4 {
	edge := uv.x + sin(uv.y*12.0)*params.x
	return color * (1.0 - smoothstep(progress-0.08, progress+0.08, edge))
}`

func shader() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("waved", "Wave").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionCustom,
			Timing: fluidui.Transition{Duration: .7, Easing: fluidui.EaseInOut},
			Shader: &fluidui.TransitionShader{Name: "Wave", Source: wave, Parameters: [4]float32{.06}},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/shader.gif" alt="Um shader personalizado aplicando uma varredura sobre um bloco" expand}

`uv` varia de 0 a 1 ao longo do componente, e `progress` varia de 0 quando oculto a 1 quando exibido. `color` é a cor pré-multiplicada do componente nesse ponto, e o valor retornado também deve ser pré-multiplicado. `params` contém os quatro `Parameters`, que podem mudar sem que nada seja compilado.

Um shader é compilado quando usado pela primeira vez, o que pode levar alguns instantes. Por isso, a primeira execução de um shader longo pode pular alguns quadros. Depois que a janela começa a ser renderizada, `ConfigureComponentTransition` o compila imediatamente e retorna um erro de compilação sem alterar o efeito ativo; portanto, chame-o por meio de um botão se preferir descobrir o erro com antecedência. Um shader definido enquanto a janela ainda está abrindo é verificado no primeiro quadro, e um widget cujo shader falha volta a usar um esmaecimento. O código-fonte é limitado a 64 KiB, e até 32 shaders compilados são mantidos por vez.

Um shader move pixels e nada mais. Os cliques são registrados onde o layout determina. `wails3 shot` renderiza com movimento reduzido e, portanto, mostra o componente no fim da transição.

Os shaders só estão disponíveis no Go. Um arquivo de view pode indicar um efeito integrado, mas não oferece uma forma de definir um shader. Consulte [Movimento em views](/experimental/fluidui/motion/views/).

Próximo: [Transformação entre estados](/experimental/fluidui/motion/morphing/).
