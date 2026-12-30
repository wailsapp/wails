---
title: "Movendo-se entre telas"
description: "Transições de cena no FluidUI: conforme as páginas mudam, um componente de uma página voa até seu equivalente na próxima; as transições são sugeridas automaticamente e ajustadas no Constructor"
slug: "experimental/fluidui/motion/scenes"
sourcePath: "experimental/fluidui/motion/scenes.md"
---

Quando alguém seleciona outro item em uma barra lateral, a tela muda. Uma transição de cena transforma essa mudança em um único movimento: o cartão da página inicial cresce até se tornar o cabeçalho da página que ele abre, o título se transforma no novo título sem sair do lugar, e tudo o que existe em apenas uma das páginas desaparece gradualmente ou desliza para fora do caminho. Nada muda no seu aplicativo, exceto a página exibida.

@image{src="/assets/guides/motion/scene.gif" alt="Um aplicativo com barra lateral: selecionar Projetos expande o cartão Projeto recente até ele se tornar o cabeçalho da página Projetos enquanto o título muda; selecionar Início o reduz novamente" expand}

## Adicionar uma transição

Atribua uma cena a `fluidui.Pages`. Os componentes que representam a mesma coisa em duas páginas voam de uma para a outra:

<!-- compile: scenes -->
```go
func scenes() fluidui.Element {
	nav := fluidui.NewNav("home")
	stat := func(id, caption, value string) fluidui.Element {
		return fluidui.Card(fluidui.Text(caption).ID(id+"-caption").Muted(), fluidui.Text(value).ID(id+"-value").FontSize(26).Weight(700)).ID(id).Grow(1)
	}
	home := fluidui.FlexColumn(
		fluidui.Text("Good morning").ID("home-title").FontSize(28).Weight(700),
		fluidui.FlexRow(stat("visits", "Visits", "1,204"), stat("signups", "Sign-ups", "87")).ID("home-stats").Gap(12),
		fluidui.Card(fluidui.Text("FluidUI redesign").ID("recent-name").Weight(600)).ID("recent").Width(fluidui.Px(280)).SceneKey("project"),
	).ID("home-body").Gap(16)
	projects := fluidui.FlexColumn(
		fluidui.Text("Projects").ID("projects-title").FontSize(28).Weight(700),
		fluidui.Card(fluidui.Text("FluidUI redesign").ID("open-name").FontSize(24).Weight(700)).ID("open").SceneKey("project"),
	).ID("projects-body").Gap(16)
	return fluidui.FlexRow(
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Items:  []fluidui.SidebarItem{{Value: "home", Text: "Home"}, {Value: "projects", Text: "Projects"}},
			Active: "home",
		}).ID("sidebar").BindValue(nav),
		fluidui.Pages(nav).ID("pages").
			Scene(fluidui.SceneTransition{Effect: fluidui.TransitionSlide, Angle: 90, Timing: fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut}}).
			Page("home", home).
			Page("projects", projects),
	).ID("scene-app").Fill()
}
```

Aqui, os dois cartões formam um par porque têm o mesmo `SceneKey`, e os títulos formam outro par por seus IDs. Remova o nome da página de `home-title` e `projects-title`, e ambos se tornam `-title`. As estatísticas aparecem apenas na página inicial e, por isso, saem com ela, deslizando conforme especificado por `Effect`.

## Como os pares são encontrados

Um par é formado por dois componentes, nunca por dois trechos de texto que por acaso dizem a mesma coisa:

1. O mesmo `SceneKey` em cada página.
2. Caso contrário, componentes do mesmo tipo cujos IDs coincidam após remover, como uma palavra, o nome de cada página: na página `home`, `home-title` corresponde a `projects-title` em `projects`, enquanto `card` não corresponde a nada.

Um componente dentro de outro que voa acompanha esse componente e não forma um par próprio. Um componente que contém tudo o que existe na página, como uma coluna envolvendo todo o conteúdo, é a própria página; portanto, os elementos dentro dele é que formam pares. `UI.SuggestSceneLinks` lista o que foi encontrado, e `UI.SceneLinks` apresenta essa lista com suas alterações aplicadas.

As Views e o Constructor nomeiam os nós como `card_1` e `heading_2`, sem indicar em qual página eles estão; por isso, uma view sugere seus próprios pares. Consulte [Em views e no Constructor](#em-views-e-no-constructor).

## Como um par se move

As duas metades de um par são desenhadas sobre as páginas, dentro de um quadro que se move da posição em que uma estava até a posição em que a outra está. Cada metade se desenha enquanto o quadro se move: a versão antiga de um componente desaparece gradualmente até a metade da transição, e a nova surge logo atrás; já um título se transforma no novo título ao longo de toda a cena. A página que está sendo deixada permanece onde estava, fora do layout e sem receber entradas, até a cena terminar. A página que está entrando fica ativa imediatamente e recebe cliques à medida que chega.

`Fit` define como cada metade preenche o quadro em movimento:

| Ajuste | O que faz |
| --- | --- |
| `SceneFitAuto` | O texto mantém o tamanho e se move; uma forma que quase não muda é esticada; qualquer outro elemento é dimensionado para a largura do quadro |
| `SceneFitStretch` | Preenche o quadro exatamente |
| `SceneFitWidth` | É dimensionado para a largura do quadro e mantém sua forma |
| `SceneFitPosition` | Mantém o tamanho e apenas se move |

`Fade` define como as metades trocam de lugar. Com `SceneFadeThrough`, a antiga desaparece até a metade da transição e a nova surge logo atrás, de modo que o conteúdo antigo de um cartão nunca apareça sobre o novo. `SceneFadeAcross` faz uma transição uniforme entre elas durante toda a cena, de modo que uma se transforme na outra enquanto se movem. `SceneFadeAuto`, o padrão, faz uma transição com esmaecimento e transforma um texto em outro.

## Ajustar a transição

Todas as sugestões podem ser alteradas. `Links` desativa um par, adiciona outro ou atribui a ele ajuste, esmaecimento, atraso ou duração próprios. `Parts` atribui a um componente uma entrada própria, com atraso, para que vários possam entrar um após o outro:

<!-- compile: tuned -->
```go
func tuned() fluidui.Element {
	nav := fluidui.NewNav("list")
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Button("List").ID("show-list").OnClick(func() { nav.Set("list") }),
			fluidui.Button("Detail").ID("show-detail").OnClick(func() { nav.Set("detail") }),
		).ID("tuned-switch").Gap(8),
		fluidui.Pages(nav).ID("tuned").
			Scene(fluidui.SceneTransition{
				Effect: fluidui.TransitionFade,
				Links: []fluidui.SceneLink{
					{From: "list-title", To: "detail-title", Off: true},
					{From: "row-photo", To: "hero", Fit: fluidui.SceneFitStretch, Fade: fluidui.SceneFadeThrough},
				},
				Parts: []fluidui.ScenePart{
					{ID: "detail-text", Effect: fluidui.TransitionSlide, Delay: .1},
					{ID: "detail-actions", Effect: fluidui.TransitionSlide, Delay: .2},
				},
			}).
			Page("list", fluidui.FlexColumn(
				fluidui.Text("Photos").ID("list-title").FontSize(24),
				fluidui.Card(fluidui.Text("Harbour at dawn").ID("row-caption")).ID("row-photo").Size(160, 90),
			).ID("list-body").Gap(12)).
			Page("detail", fluidui.FlexColumn(
				fluidui.Text("Harbour at dawn").ID("detail-title").FontSize(24),
				fluidui.Card(fluidui.Text("Harbour at dawn").ID("hero-caption")).ID("hero").Height(fluidui.Px(240)),
				fluidui.Text("Taken on the first morning.").ID("detail-text"),
				fluidui.Button("Share").ID("detail-actions"),
			).ID("detail-body").Gap(12)),
	).ID("tuned-app").Gap(12)
}
```

Um link identifica seu par em qualquer ordem e funciona nas duas direções. Uma parte da página que está sendo deixada reproduz sua entrada ao contrário. `SceneBetween(a, b, scene)` atribui uma cena própria a duas páginas específicas, substituindo a de `Scene`.

`Angle` indica a direção de onde vem a nova página, sendo 0 a direita e 90 a parte inferior. Voltar a uma página anterior inverte essa direção; assim, os itens inferiores de uma barra lateral vêm de baixo, e os superiores, de cima.

## Durante a reprodução

Selecione outra página antes do fim de uma cena, e a próxima começará a partir do que estiver na tela. Voltar diretamente inverte a transição, sem nenhum salto. Com movimento reduzido, a página muda imediatamente. Quando a transição termina, nada continua em execução, e a janela entra em repouso.

`UI.ShowScene` faz o mesmo que `Pages` para qualquer contêiner cujos filhos sejam páginas, e `UI.SeekScene` mantém uma cena em um determinado instante, assim como a barra de navegação temporal do Constructor.

## Em views e no Constructor

Uma view tem o equivalente a um nó `pages`, cuja vinculação `value` identifica a página por seu ID ou nome e cujo `motion.scene` é esta cena. Os pares são sugeridos a partir do arquivo: primeiro o mesmo `sceneKey`, depois o mesmo componente do projeto e, por fim, o mesmo componente do catálogo na mesma posição entre os elementos de seu tipo em cada página, como o primeiro cabeçalho ou o segundo cartão de cada página. O arquivo armazena apenas o que altera essas sugestões. Consulte [Movimento em views](/experimental/fluidui/motion/views/#pages-and-scenes).

No Constructor, selecione o nó das páginas e abra **Movimento**. A seção **Cena** mostra os pares sugeridos entre duas páginas, enquanto **Reproduzir** e **Voltar** executam a cena na tela de desenho. A barra de navegação temporal mantém a cena em um determinado instante. Cada par tem um seletor, um ajuste, um esmaecimento e um atraso; você pode adicionar um par usando um componente de cada página e atribuir uma entrada própria a qualquer componente. Selecione um componente em uma página: a aba Movimento indicará até qual elemento ele voa e aceitará uma chave de cena.

Próximo: [Movimento de texto, partículas e vidro](/experimental/fluidui/motion/text-and-effects/).
