---
title: "Wails v3.2.0: FluidUI e Constructor"
description: "FluidUI, um kit de ferramentas de interface desenhada pela GPU para escrever todo o aplicativo em Go, e Constructor, um editor visual criado com ele. Além de suporte a celulares, wails3 mcp fora da fase experimental e 136 correções."
authors: ["leaanthony"]
tags: ["wails", "v3", "release", "fluidui", "constructor"]
date: "2026-12-23"
slug: "blog/wails-v3-2-released"
image: "/assets/blog-images/v3-2-share.jpg"
sourcePath: "blog/wails-v3-2-released.md"
---

@video{src="/assets/videos/fluidui-release-av1.mp4, /assets/videos/fluidui-release-h264.mp4" poster="/assets/videos/fluidui-release-poster.webp" title="Apresentando o FluidUI, um experimento do Wails" width="1280" height="720"}

Este é um momento maluco no mundo dos aplicativos para desktop. Parece que toda semana surge um novo framework ou uma nova linguagem com um framework de interface. Quando comecei a desenvolver o Wails, em 2018, a trindade HTML, JS e CSS era a melhor opção disponível para interfaces de desktop sofisticadas. Hoje, graças aos avanços em IA, é possível criar interfaces rápidas e bonitas sem precisar de tecnologias web.

O Wails sempre teve o compromisso de oferecer a melhor experiência para o desenvolvimento de aplicativos para desktop, e esta versão reafirma esse compromisso. Hoje lançamos o FluidUI, um framework de interface renderizada pela GPU para aplicativos Wails. Ele inclui mais de 100 componentes, mas sua API é flexível o bastante para migrar seus aplicativos Wails existentes. Fizemos isso com `wails3 setup`: pedimos ao Claude que o migrasse para o FluidUI, e os resultados foram incríveis. Junto com o FluidUI, também lançamos o Constructor, uma IDE que ajuda a criar aplicativos com o FluidUI. O Constructor é uma tentativa ambiciosa de introduzir formas melhores de criar seu aplicativo, oferecer mais informações sobre seu funcionamento e disponibilizar ferramentas familiares para desenvolvedores. Haverá muitas arestas a aparar enquanto eles estiverem na fase experimental, mas esperamos que você se divirta tanto quanto nós.

## Apresentando o FluidUI

O FluidUI é um kit de ferramentas para criar interfaces de usuário em Go. Você descreve a janela com funções Go, e o FluidUI a desenha na GPU. Não há HTML, JavaScript nem web view.

Ele faz parte do Wails; não o substitui. Uma janela do FluidUI é uma janela do Wails, portanto menus, caixas de diálogo, bandeja do sistema, eventos e serviços funcionam como hoje. Se você está satisfeito com seu frontend web, nada muda para você. Se alguma vez quis permanecer em Go no aplicativo inteiro, agora pode.

Veja um aplicativo completo: uma linha de texto e um botão.

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@columns
@column
@image{light="/assets/blog-images/v3-2-hello-light.webp" dark="/assets/blog-images/v3-2-hello-dark.webp" alt="A janela de apresentação ao ser aberta: Hello acima de um botão Greet largo" caption="Ao ser aberta."}
@end
@column
@image{light="/assets/blog-images/v3-2-hello-greeted-light.webp" dark="/assets/blog-images/v3-2-hello-greeted-dark.webp" alt="A janela de apresentação após pressionar Greet: Hello from Go acima do botão Greet" caption="Após pressionar Greet."}
@end
@end

`greeting` é uma `Property`, um valor que a janela acompanha. Pressione o botão, a propriedade muda e o texto muda junto. Esse é todo o modelo: seu estado fica em Go, e a janela se mantém atualizada.

### O que está incluído

- **Componentes.** Botões, campos, tabelas, grades de dados, árvores, gráficos, caixas de diálogo, painéis acopláveis, um visualizador de PDF, vídeo, mapas e muito mais, cada um com sua própria [página de referência](/experimental/fluidui/reference/).
- **Dois visuais, claro e escuro.** Borealis e Australis, cada um com temas claro e escuro, ou com suas próprias cores.
- **Movimento.** Entradas, saídas, transições e transformações em qualquer elemento, além de seus próprios shaders, escritos em Kage, para o restante.
- **Estado e ações.** Propriedades, vinculações, formulários e listas, além de `Job` para tarefas longas com progresso e cancelamento e `ReportError` para erros que ocorrem fora da thread da interface.
- **Todos os desktops e também celulares.** macOS, Windows e Linux, com o mesmo aplicativo em execução no iOS e no Android.
- **Criado para agentes.** `wails3 shot` desenha uma janela em um PNG sem precisar de uma tela e, durante o desenvolvimento, um agente de IA pode observar e usar seu aplicativo em execução.

@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="A galeria de componentes: uma barra lateral de seções com uma caixa de pesquisa acima e um painel com blocos de estatísticas, gráficos, um calendário e uma tabela de tarefas" expand}

*A galeria de componentes, de `wails3 init -t fluid-components`. Todas as seções são interativas, e o código Go correspondente está disponível para copiar.*

### O que a GPU torna possível

Como o FluidUI desenha cada pixel por conta própria, uma janela não precisa ser um retângulo imóvel. Este é o Forma, um pequeno estúdio de gradientes. Seu Inspetor se destaca em uma janela própria e depois se acopla novamente, com a transição desenhada por um shader:

@video{src="/assets/videos/forma-shaders-av1.mp4, /assets/videos/forma-shaders-h264.mp4" poster="/assets/videos/forma-shaders-poster.webp" title="Forma: um Inspetor que se destaca em uma janela própria e se acopla novamente, desenhado com shaders" width="1920" height="1202"}

E este aqui serve apenas para se exibir. Pressione o botão, e a janela inteira se transforma em uma bandeira ao vento. Os controles nela continuam funcionando: altere a cor, e o tecido muda com ela.

@video{src="/assets/videos/flag-demo-av1.mp4, /assets/videos/flag-demo-h264.mp4" poster="/assets/videos/flag-demo-poster.webp" title="Uma janela do FluidUI se transformando em uma bandeira ondulante, ainda clicável enquanto se move" width="1920" height="1202"}

### Criado com o FluidUI

O FluidUI não serve apenas para pequenas ferramentas. O Firebird é uma ferramenta para migrar jogos do Windows ou de Macs com Intel para Apple silicon, e foi criado com o FluidUI: sua biblioteca, pesquisa, downloads e progresso da conversão são todos desenhados na GPU.

@video{src="/assets/videos/firebird-demo-av1.mp4, /assets/videos/firebird-demo-h264.mp4" poster="/assets/videos/firebird-demo-poster.webp" title="Firebird, criado com o FluidUI, encontrando um jogo, baixando-o e migrando-o para Apple silicon" width="1920" height="1268"}

### Comece com um layout

`wails3 init` oferece modelos para os formatos mais comuns de aplicativos para desktop:

@carousel{label="Os modelos de layout, como são criados pelo wails3 init"}
@image{light="/assets/blog-images/v3-2-fluid-sidebar-light.webp" dark="/assets/blog-images/v3-2-fluid-sidebar-dark.webp" alt="Um novo projeto fluid-sidebar: uma barra lateral com o nome do projeto e as opções Home, Projects e Settings, ao lado da página Home"}

**`fluid-sidebar`.** Uma barra lateral de páginas ao lado da página escolhida.
---
@image{light="/assets/blog-images/v3-2-fluid-tray-light.webp" dark="/assets/blog-images/v3-2-fluid-tray-dark.webp" alt="O painel fluid-tray: o nome do projeto, há quanto tempo ele está em execução, seletores Running e Notifications e a opção Quit"}

**`fluid-tray`.** O pequeno painel aberto pelo ícone da bandeja.
---
@image{light="/assets/blog-images/v3-2-fluid-navbar-light.webp" dark="/assets/blog-images/v3-2-fluid-navbar-dark.webp" alt="Um novo projeto fluid-navbar: uma barra superior com pesquisa, Help e um avatar, acima de uma barra lateral de páginas e de uma visão geral com três números"}

**`fluid-navbar`.** Uma barra de navegação no topo, acima de uma barra lateral e da página.
---
@image{light="/assets/blog-images/v3-2-fluid-list-detail-light.webp" dark="/assets/blog-images/v3-2-fluid-list-detail-dark.webp" alt="Um novo projeto fluid-list-detail: uma lista de contatos à esquerda e os detalhes do contato escolhido à direita, com um divisor entre eles"}

**`fluid-list-detail`.** Uma lista ao lado do item escolhido, com um divisor que pode ser arrastado.
---
@image{light="/assets/blog-images/v3-2-fluid-wizard-light.webp" dark="/assets/blog-images/v3-2-fluid-wizard-dark.webp" alt="A primeira etapa de um novo projeto fluid-wizard: Step 1 of 4 com uma barra de progresso, uma página Welcome e botões Back e Next"}

**`fluid-wizard`.** Etapas com uma barra de progresso, Back e Next.
---
@image{light="/assets/blog-images/v3-2-fluid-launcher-light.webp" dark="/assets/blog-images/v3-2-fluid-launcher-dark.webp" alt="A janela fluid-launcher: um campo de pesquisa acima de uma lista de comandos e uma dica de que Ctrl+Shift+Space a traz de volta"}

**`fluid-launcher`.** Um inicializador de comandos que pode ser trazido de volta por um atalho global.
@end

### No seu celular

O mesmo aplicativo é executado no iPhone, iPad e Android. Em uma tela estreita, a barra lateral da galeria se transforma em um seletor, e cada seção ocupa toda a largura. Nenhuma parte do código é específica de uma plataforma.

@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="A galeria de componentes em dois celulares Android: um mostra o painel com blocos de estatísticas e um cartão de perfil; o outro mostra a seção de gráficos, ambos abaixo do logotipo do Wails e de um seletor de seções" expand}

## Apresentando o Constructor

O Constructor é um editor visual para o FluidUI e foi criado com o FluidUI. Você monta uma tela usando uma biblioteca de componentes, conecta-a ao seu código Go, executa o aplicativo e observa o que acontece internamente.

Ele acompanha um aplicativo do início ao fim:

- **Design.** Arraste componentes para a tela de desenho e defina suas propriedades, seu estilo e seus movimentos no Inspetor. Uma tela é um arquivo de visualização JSON simples que fica no seu projeto, ao lado do código Go.
- **Código.** Edite o código Go por trás da visualização, com preenchimento automático e diagnóstico de problemas fornecidos pelo gopls.
- **Teste.** Execute o aplicativo e acompanhe um clique pelas ações, alterações de propriedades e controles que ele acionou. Defina um ponto de interrupção e passe o cursor para ver o valor de uma variável.
- **Implante.** Compile, empacote e assine para macOS, Windows e Linux, além de iOS e Android.

@carousel{label="Etapas do Constructor"}
@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Design: a Biblioteca de componentes à esquerda, a tela no centro com a visualização e aquilo a que ela está conectada, e o Inspetor à direita"}

**Design.** A Biblioteca, a tela e o Inspetor.
---
@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Teste: a Linha do Tempo de um aplicativo em execução, com um clique em Salvar selecionado e a ação, a alteração de propriedade e o controle que ele acionou"}

**Teste.** A Linha do Tempo de um aplicativo em execução.
---
@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Implantação: a identidade do aplicativo e o que o Empacotamento produz à esquerda, com Compilar e Empacotar na parte inferior, e, à direita, o Pipeline, desde as visualizações, passando pela compilação, até cada pacote Linux"}

**Implantação.** O que o Empacotamento produz e o pipeline que faz isso.
@end

Na primeira vez que você o abre, a tela inicial apresenta seis tutoriais curtos, de dois a quatro minutos cada, desde sua primeira tela até o empacotamento para outra pessoa. O Constructor também pode entregar um componente a um agente de IA: descreva o que deseja, e o agente o constrói no Constructor enquanto você acompanha.

```sh
wails3 constructor
```

## Experimente

FluidUI e Constructor são **experimentais**. Suas APIs e seus formatos de arquivo podem mudar entre versões, e ainda há alguns pontos a aperfeiçoar, apresentados com transparência em [Limitações conhecidas](/experimental/fluidui/what-to-expect/). É exatamente por isso que queremos que você os experimente agora.

[Instale o Go e `wails3`](/experimental/fluidui/install/) e, em seguida:

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

Troque `fluid-starter` por `fluid-components` para obter a galeria completa. No macOS, você precisa das Xcode Command Line Tools; no Windows, não precisa de mais nada, nem mesmo de um compilador C. As compilações usam cgo no macOS e no Linux, como fazem os projetos web, e um projeto pode mudar para o backend somente em Go, que compila para macOS e Linux a partir de qualquer computador, sem um contêiner.

A partir daí:

- [Início rápido](/experimental/fluidui/first-app/), para seu primeiro aplicativo.
- [Notas em Go com FluidUI](/tutorials/05-notes-fluidui/), um tutorial que cria um aplicativo real passo a passo.
- [Constructor](/experimental/constructor/), para o editor visual.

## Também em v3.2.0

- **O suporte a celulares não é mais experimental.** A partir desta versão, iOS e Android são plataformas compatíveis. Os aplicativos iOS agora usam o ciclo de vida do UIScene, portanto são iniciados no iOS 27 [#6636](https://github.com/wailsapp/wails/pull/6636), e as páginas com `viewport-fit=cover` preenchem a tela [#6738](https://github.com/wailsapp/wails/pull/6738). Consulte o [guia para dispositivos móveis](/guides/mobile/).
- **`wails3 mcp` não é mais experimental.** Agora também oferece as ferramentas do FluidUI: um agente pode criar um projeto, adicionar componentes e capturar telas. Consulte [Controle por LLM](/guides/mcp-service/).
- **`wails3 update` atualiza a si próprio.** De forma autônoma, ele substitui a CLI em execução e permanece no seu canal, estável ou nightly [#6702](https://github.com/wailsapp/wails/pull/6702).
- **Uma chamada do frontend que causa panic não trava mais o aplicativo.** Em vez disso, ela retorna um erro [#6716](https://github.com/wailsapp/wails/pull/6716).

## Correções e melhorias desta versão

Desde v3.1.0, esta versão traz **136 correções, 25 novos recursos, seis melhorias de desempenho e duas alterações de reforço da segurança**. Alguns destaques:

- **Linux.** Uma bandeja com menu e sem ação de clique abre o menu com um clique esquerdo [#6687](https://github.com/wailsapp/wails/pull/6687), e os menus da bandeja são atualizados em `Menu.Update` [#6314](https://github.com/wailsapp/wails/pull/6314). Aplicativos sem barramento de sessão agora são executados em vez de encerrarem [#6281](https://github.com/wailsapp/wails/pull/6281), um sandbox do WebKit bloqueado é detectado e explicado por `wails3 doctor` [#6310](https://github.com/wailsapp/wails/pull/6310), e uma posição definida em uma janela GTK4 oculta é aplicada quando ela é exibida [#6736](https://github.com/wailsapp/wails/pull/6736).
- **Windows.** O WebView2 pode entrar com a conta do Windows [#6612](https://github.com/wailsapp/wails/pull/6612), `app.SetIcon` funciona [#6502](https://github.com/wailsapp/wails/pull/6502), os hooks de encerramento são executados quando a última janela é fechada [#6507](https://github.com/wailsapp/wails/pull/6507), e os menus de contexto abrem abaixo do cursor [#6335](https://github.com/wailsapp/wails/pull/6335).
- **macOS.** Escolha o material de um plano de fundo translúcido com `Mac.TranslucentMaterial` [#6648](https://github.com/wailsapp/wails/pull/6648). Além disso, a tecla Fn/Globo agora chega aos métodos de entrada, portanto manter pressionado para ditar funciona [#6035](https://github.com/wailsapp/wails/pull/6035).
- **Android.** Os bindings incluem seus serviços [#6642](https://github.com/wailsapp/wails/pull/6642), e as pastas de configuração e dados do usuário do Go funcionam.
- **Encerramento.** Sair destrói todas as janelas [#6615](https://github.com/wailsapp/wails/pull/6615) e, no modo servidor, os hooks de encerramento são executados quando um sinal interrompe o servidor [#6379](https://github.com/wailsapp/wails/pull/6379).
- **Recursos de compilação.** `wails3 update build-assets` preserva seus próprios arquivos plist [#6740](https://github.com/wailsapp/wails/pull/6740) e o nível de execução do manifesto do Windows [#6731](https://github.com/wailsapp/wails/pull/6731).
- **Segurança.** O atualizador descarta as credenciais quando um redirecionamento sai do HTTPS [#6715](https://github.com/wailsapp/wails/pull/6715), e as dependências foram atualizadas devido a alertas de segurança [#6684](https://github.com/wailsapp/wails/pull/6684).

O [changelog](/changelog/) contém todas as alterações.

## Atualização

Não há alterações incompatíveis na API nesta versão, mas alguns comportamentos mudaram:

- **Os projetos iOS precisam de novos recursos de compilação para serem iniciados no iOS 27.** Execute `wails3 update build-assets` para adicionar a entrada de cena a `Info.plist`.
- **O aplicativo do Simulador do iOS agora é `bin/<name>-ios.app`**, portanto não sobrescreve mais o aplicativo do macOS. Atualize qualquer script que espere `bin/<name>.app`.
- **`wails3 generate icons` grava `build/darwin/icons.icns`** por padrão, e não `icon.icns` [#6180](https://github.com/wailsapp/wails/pull/6180).
- **No Linux, clicar com o botão esquerdo em uma bandeja sem ação de clique abre seu menu**, e a tecla Backspace não aciona mais o item Excluir do menu Editar [#6735](https://github.com/wailsapp/wails/pull/6735).
- **Sem um barramento de sessão, um aplicativo de instância única é executado sem seu bloqueio**, portanto duas cópias podem ser executadas [#6281](https://github.com/wailsapp/wails/pull/6281).
- **Os hooks de encerramento são executados em casos nos quais antes eram ignorados** [#6507](https://github.com/wailsapp/wails/pull/6507), [#6379](https://github.com/wailsapp/wails/pull/6379). Verifique se os seus podem ser executados com segurança nesses casos.

## Agradecimentos

Muito obrigado a todos que contribuíram para esta versão: Damon Blais, Grant Martin, DangTAnh, Julian Storer, Aloneangel20, Anguel, Caleb Jasik, catinkayak, Cyril Tovena, GeiserX, gilad-ch, HypherionSA, Ivan Mercedes, John Maguire, lethusang, Melon, Stefan e Yuval Meshorer. Damon, dez pull requests em uma única versão é algo incrível. Obrigado!

Agradecemos também aos primeiros testadores, que experimentaram o FluidUI quando ele ainda estava incompleto e nos disseram onde estavam os problemas. E agradecemos aos patrocinadores, que nos dão tempo para criar coisas como esta.

## Palavras finais

O FluidUI é o projeto mais ambicioso que já criamos para o Wails. Experimente, crie algo, tente quebrá-lo e conte-nos o que achou. Venha nos dar um oi no [Discord](https://discord.gg/JDdSxwjhGf), nas [Discussões do GitHub](https://github.com/wailsapp/wails/discussions) ou no [subreddit](https://www.reddit.com/r/wails/).

Aproveite!

&dash;&nbsp;Lea

PS: se você ou sua empresa considera o Wails útil, considere [patrocinar o projeto](https://github.com/sponsors/leaanthony). Obrigada!
