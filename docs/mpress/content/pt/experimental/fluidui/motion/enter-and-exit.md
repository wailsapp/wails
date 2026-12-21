---
title: "Predefinições, entradas e saídas"
description: "Animações nomeadas, entradas, saídas, foco do ponteiro e pressionamento no FluidUI"
slug: "experimental/fluidui/motion/enter-and-exit"
sourcePath: "experimental/fluidui/motion/enter-and-exit.md"
---

Todos estes exemplos usam `MotionSpec`, que determina como um elemento se move. Ele altera o que é desenhado: o layout, o teste de acerto e a acessibilidade permanecem onde o layout posicionou o widget. Cada exemplo aqui é uma função que retorna um elemento, que você pode colocar no `content` de [configuração](/experimental/fluidui/motion/#the-windows-ui).

## Predefinições

Há 97 animações nomeadas, o conjunto 4.1.1 completo do Animate.css. Atribua uma delas a um elemento para reproduzi-la quando ele entrar:

<!-- compile: preset -->
```go
func preset() fluidui.Element {
	return tile("welcome", "Welcome").WithAnimationPreset("fadeInUp")
}
```

Para alterar a temporização, passe opções:

<!-- compile: presettiming -->
```go
func presettiming() fluidui.Element {
	return tile("slow", "Slow").WithAnimationPreset("bounceIn", fluidui.AnimationPresetOptions{Duration: 1.5, Delay: .2})
}
```

Para reproduzir uma delas em algo que já está na tela, use `UI.Animate`:

<!-- compile: animate -->
```go
func animate() fluidui.Element {
	return fluidui.FlexColumn(
		tile("target", "Press the button"),
		fluidui.Button("Shake").OnClick(func() {
			if spec, ok := fluidui.AnimationPreset("rubberBand"); ok {
				screen.Animate("target", spec)
			}
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/preset.gif" alt="Uma predefinição sendo reproduzida em um widget na tela" expand}

`fluidui.AnimationPresetNames()` lista todas elas para uso em um seletor, e um nome que não corresponda a uma predefinição causa um erro em `AddTree`. Como esperado, uma predefinição que faz algo desaparecer gradualmente o mantém invisível.

## Entrada

Para criar sua própria entrada, especifique o estado inicial do elemento. Ele é animado até a posição definida pelo layout, e as propriedades omitidas permanecem em repouso:

<!-- compile: enter -->
```go
func enter() fluidui.Element {
	return tile("card", "Hello").WithMotion(&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.TweenTransition(.35, animations.EaseOut),
	})
}
```

`animations.SpringTransition(animations.SpringGentle())` usa uma mola em vez de uma interpolação. `UI.ReplayMotion` reproduz uma entrada novamente.

Uma lista entra uma linha por vez quando cada linha recebe um atraso um pouco maior:

<!-- compile: stagger -->
```go
func stagger() fluidui.Element {
	rows := fluidui.FlexColumn().Gap(8)
	for i, name := range []string{"One", "Two", "Three"} {
		rows = rows.WithChildren(fluidui.Text(name).ID("row-"+name).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithX(-16),
			Animate:    animations.NewProps().WithOpacity(1),
			Transition: animations.TweenTransition(.3, animations.EaseOut),
			Delay:      float64(i) * .06,
		}))
	}
	return rows
}
```

## Saída

Um elemento só pode sair por meio de sua animação de saída se algo aguardar sua conclusão. Há duas maneiras de fazer isso.

`UI.RemoveAnimated` reproduz a saída e depois remove o elemento. Ele deixa de aceitar entradas imediatamente. Com `WithLayoutGroup` no elemento pai, o conteúdo restante desliza para ocupar o espaço vazio:

<!-- compile: remove -->
```go
func remove() fluidui.Element {
	chip := func(id string) fluidui.Element {
		return tile(id, id).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithY(24),
			Animate:    animations.NewProps().WithOpacity(1),
			Exit:       animations.NewProps().WithOpacity(0).WithScale(.6),
			Transition: animations.TweenTransition(.35, animations.EaseOut),
		})
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(chip("a"), chip("b")).ID("chips").Gap(8).
			WithLayoutGroup(fluidui.Transition{Duration: .25, Easing: fluidui.EaseInOut}),
		fluidui.Button("Remove").OnClick(func() { screen.RemoveAnimated("b") }),
		fluidui.Button("Add").OnClick(func() { screen.AddChildTree("chips", chip("c")) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/exit.gif" alt="Um chip saindo e os demais ocupando o espaço vazio" expand}

`BindVisible` faz o mesmo com base em uma propriedade e mantém o elemento para que ele possa retornar por meio de sua entrada. Se você mudar de ideia no meio do processo, a animação inverte o sentido a partir do ponto atual. Geralmente é isso que você quer, pois uma ação pode definir uma propriedade de qualquer lugar:

<!-- compile: visible -->
```go
func visible() fluidui.Element {
	shown := fluidui.NewProperty(true)
	spec := (&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithX(-60),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.SpringTransition(animations.SpringGentle()),
	}).ExitPreset("fadeOutDown", fluidui.AnimationPresetOptions{Duration: .4})
	return fluidui.FlexColumn(
		tile("panel", "Now you see me").WithMotion(spec).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/visible.gif" alt="Um bloco saindo por uma predefinição e retornando por uma mola" expand}

`Exit` é um conjunto de propriedades que define o destino da animação, e `ExitPreset` nomeia uma predefinição usada para a saída. A saída usa `Transition`, sem seu atraso nem repetição, a menos que você defina `ExitTransition`. Um elemento sem movimento é ocultado imediatamente.

Depois que sai, o elemento não ocupa mais espaço; portanto, o layout muda quando a saída termina. Se esse salto ficar visível, coloque `WithLayoutGroup` no elemento pai ou use uma [transição de componente](/experimental/fluidui/motion/transitions/), que preserva o espaço do elemento.

## Foco do ponteiro e pressionamento

`WhileHover`, `WhileTap`, `WhileFocus` e `WhileDrag` são sobrepostos a `Animate` enquanto se aplicam, e uma interrupção começa a partir do estado exibido na tela. Eles funcionam com qualquer elemento, inclusive um contêiner simples, e passar o ponteiro sobre um controle dentro de um cartão também conta como passar o ponteiro sobre o cartão:

<!-- compile: hover -->
```go
func hover() fluidui.Element {
	return tile("press", "Hover or press").WithMotion(&fluidui.MotionSpec{
		Animate:    animations.NewProps().WithScale(1),
		WhileHover: animations.NewProps().WithScale(1.08),
		WhileTap:   animations.NewProps().WithScale(.94),
		Transition: animations.TweenTransition(.14, animations.EaseOut),
	})
}
```

`WhileInView` se aplica enquanto o widget está visível na área de rolagem, e `InViewThreshold` determina quanto dele precisa estar visível para que isso conte.

## Variantes nomeadas

Variantes são conjuntos nomeados de propriedades. Vincule uma delas a uma propriedade, e o elemento será animado do estado atual até ela:

<!-- compile: variants -->
```go
func variants() fluidui.Element {
	mood := fluidui.NewProperty("")
	return fluidui.FlexColumn(
		tile("mood", "Mood").WithMotion(&fluidui.MotionSpec{
			Animate: animations.NewProps(),
			Variants: animations.Variants{
				"lifted": animations.NewProps().WithY(-8).WithScale(1.04),
				"faded":  animations.NewProps().WithOpacity(.4),
			},
			Transition: animations.TweenTransition(.25, animations.EaseOut),
		}).BindMotionVariant(mood),
		fluidui.Button("Lift").OnClick(func() { mood.Set("lifted") }),
		fluidui.Button("Fade").OnClick(func() { mood.Set("faded") }),
		fluidui.Button("Reset").OnClick(func() { mood.Set("") }),
	).Gap(8)
}
```

`UI.StaggerMotionVariants` altera várias de uma só vez, uma após a outra.

## Arrastar

`Drag` acompanha o ponteiro, e `SnapBack` retorna quando ele é solto. O deslocamento permanece dentro de `Constraints`, e `Elastic` permite que ele se estenda além desses limites:

<!-- compile: drag -->
```go
func drag() fluidui.Element {
	return tile("handle", "Drag me").WithMotion(&fluidui.MotionSpec{
		Animate:   animations.NewProps(),
		WhileDrag: animations.NewProps().WithScale(1.04),
		Drag: &fluidui.DragMotion{
			SnapBack: true, Elastic: .3,
			Constraints: &fluidui.DragConstraints{Left: -80, Right: 80, Top: -30, Bottom: 30},
			Transition:  animations.SpringTransition(animations.SpringGentle()),
		},
	})
}
```

## Linhas do tempo

Para coreografar várias coisas por conta própria, `animations.Timeline` posiciona interpolações em momentos e marcadores, com recursos de reprodução, pausa, busca e inversão. Ele funciona com valores e chama você de volta, portanto pode controlar qualquer coisa. Avance-o a partir de `OnFrame`:

<!-- compile: timeline -->
```go
func timeline() fluidui.Element {
	var x float64
	line := animations.NewTimeline()
	line.FromTo(0, func(p animations.Props) { x = p.Resolved().X },
		animations.NewProps().WithX(0), animations.NewProps().WithX(200),
		animations.TweenVars{Duration: 1.5, Ease: animations.CubicOut})
	line.Play()
	last := 0.0
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X + x, Y: b.Y, W: 40, H: 40}, 8, r.Theme.Primary)
	}).WithHeight(fluidui.Px(40)).OnFrame(func(seconds float64) bool {
		step := min(seconds-last, .05) // (it does not run while hidden, so this can be a long time)
		last = seconds
		return line.Advance(step)
	})
}
```

## Controles e layout

Os controles já têm movimento. O `MotionTheme` do tema visual, ativado por uma janela, abrange o foco do ponteiro e o pressionamento, a seleção em abas e interruptores, pop-ups e o layout. `UI.Motion` o substitui, e `fluidui.DefaultMotion()` é um ponto de partida. `WithLayoutGroup` anima mudanças de layout em toda uma subárvore, e `WithPresence` controla a temporização da abertura e do fechamento de uma sobreposição.

O tema visual altera a aparência e a velocidade desses recursos, não a forma como você os utiliza.

Próximo: [Transições e shaders](/experimental/fluidui/motion/transitions/).
