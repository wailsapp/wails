---
title: "Movimento de texto, partículas e vidro"
description: "Movimento de texto por letra, revelações, filtros, campos de partículas na GPU e vidro líquido no FluidUI"
slug: "experimental/fluidui/motion/text-and-effects"
sourcePath: "experimental/fluidui/motion/text-and-effects.md"
---

Esses efeitos são executados na GPU. `wails3 shot` renderiza com movimento reduzido; portanto, o texto animado é exibido como texto comum, e o vidro continua sendo renderizado. O vidro é uma superfície opaca quando `GlassOptions.ReducedTransparency` está definido ou quando o renderizador não consegue renderizar um plano de fundo.

## Texto

`TextMotion` move, uma de cada vez, as letras do texto do próprio widget, ou então suas palavras ou linhas. A GPU move os glifos armazenados em cache, mantendo-os nítidos e preservando juntos os emojis combinados e os sinais diacríticos combinantes, sem custar mais do que o texto comum:

<!-- compile: text -->
```go
func text() fluidui.Element {
	return fluidui.Text("Motion, natively.").FontSize(40).Weight(700).WithMotion(&fluidui.MotionSpec{
		Animate: animations.NewProps(),
		Text: &fluidui.TextMotion{
			Split:      animations.SplitGraphemes,
			From:       animations.NewProps().WithOpacity(0).WithY(30).WithRotate(-8),
			To:         animations.NewProps(),
			Transition: animations.TweenTransition(.5, animations.EaseOut),
			Stagger:    .04,
		},
	})
}
```

@image{src="/assets/guides/motion/text.gif" alt="Texto entrando uma letra de cada vez" expand}

`animations.SplitWords` e `animations.SplitLines` movem partes maiores, `Reverse` começa pelo fim e `UI.ReplayMotion` reproduz o movimento novamente.

## Revelações e filtros

Um `MotionSpec` pode revelar um elemento por meio de uma transição de revelação e animar desfoque, brilho, saturação, contraste, escala de cinza e sépia. Esses efeitos se aplicam ao widget e a todos os seus elementos filhos:

<!-- compile: wipe -->
```go
func wipe() fluidui.Element {
	reveal := func(progress float64) animations.Props {
		return animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeCircle, OriginX: .5, OriginY: .5, Progress: progress})
	}
	return fluidui.FlexRow(
		tile("wiped", "Wipe").WithMotion(&fluidui.MotionSpec{
			Initial: reveal(0), Animate: reveal(1),
			Transition: animations.TweenTransition(.7, animations.EaseInOut),
		}),
		tile("filtered", "Filter").WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithBlur(10).WithSaturation(0),
			Animate:    animations.NewProps().WithBlur(0).WithSaturation(1),
			Transition: animations.TweenTransition(.9, animations.EaseOut),
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/wipe.gif" alt="Uma revelação circular e um filtro sendo animados" expand}

`WipeRect` move uma borda reta ao longo de `Angle`, `WipeCircle` cresce a partir de uma origem e `WipeClock` faz uma varredura circular.

## Partículas

`Renderer.MotionField` desenha um campo de partículas: `helix`, `orbit`, `wave` ou `wails`, com o logotipo como uma bandeira ao vento. Desenhe-o em um elemento personalizado e use `OnFrame` para controlar o relógio, que para quando a redução de movimento está ativada e enquanto o elemento está oculto:

<!-- compile: particles -->
```go
func particles() fluidui.Element {
	var now float64
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.MotionField(b, fluidui.MotionField{Shape: "helix", Count: 1800, Time: now, Trails: true, Grid: true})
	}).WithHeight(fluidui.Px(320)).OnFrame(func(seconds float64) bool {
		now = seconds
		return true
	})
}
```

@image{src="/assets/guides/motion/particles.gif" alt="Uma hélice de partículas girando, com rastros" expand}

`Time` se repete a cada 20 segundos. `Spread` e `Twist` definem a forma do campo, `Rotation` e `Tilt` movem a câmera, e `Count` pode chegar a 4,096, ou a 16,384 para `wails`.

## Vidro líquido

`WithGlass` transforma qualquer contêiner em um painel que refrata o que é desenhado atrás dele. Os elementos filhos permanecem nítidos por cima:

<!-- compile: glass -->
```go
func glass() fluidui.Element {
	var now float64
	return fluidui.FlexRow(
		fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.MotionField(b, fluidui.MotionField{Shape: "wave", Count: 1200, Time: now, Grid: true})
		}).WithFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0), Right: fluidui.Px(0), Bottom: fluidui.Px(0)}).
			OnFrame(func(seconds float64) bool {
				now = seconds
				return true
			}),
		fluidui.FlexColumn(fluidui.Text("Liquid glass").FontSize(20).Weight(700)).
			Width(fluidui.Px(260)).Height(fluidui.Px(120)).Padding(18).WithGlass(fluidui.GlassOptions{Radius: 22}),
	).Height(fluidui.Px(320)).Padding(32)
}
```

@image{src="/assets/guides/motion/glass.webp" alt="Um painel de vidro sobre um campo em movimento" expand}

`fluidui.GlassClear` é a variante mais transparente, enquanto `Thickness`, `BevelRadius`, `Saturation` e `Tint` alteram o material. `ReducedTransparency` desenha uma superfície opaca, assim como um renderizador sem suporte a plano de fundo.

Próximo: [Movimento em visualizações](/experimental/fluidui/motion/views/).
