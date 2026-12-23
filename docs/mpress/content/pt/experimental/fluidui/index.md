---
title: "FluidUI"
description: "Um kit de ferramentas Go para interfaces de usuário nativas, renderizadas pela GPU, sem HTML nem JavaScript, em computadores e celulares."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="Um painel de vendas renderizado pelo FluidUI: cartões de estatísticas, um gráfico de linhas, um gráfico de rosca, um gráfico de barras e uma tabela de pedidos recentes, no tema escuro" expand}

*O exemplo `demo-dashboard`, renderizado pela GPU.*

@note{type="caution" title="Experimental"}
O FluidUI é um recurso experimental que precisa ser habilitado explicitamente. Ele permanece desativado até você [ativá-lo](#ativar), e suas APIs e seus formatos de arquivo podem mudar entre versões.

@end

O FluidUI é um kit de ferramentas para criar interfaces de usuário em Go. Você descreve a janela com funções Go, e o FluidUI a renderiza pela GPU. Não há HTML, JavaScript nem web view.

Ele faz parte do Wails v3. Uma janela do FluidUI é uma janela do Wails, portanto menus, caixas de diálogo, a bandeja do sistema, eventos e serviços funcionam como em qualquer aplicação Wails. Use-o quando quiser escrever toda a aplicação em Go.

## Um pequeno programa

Esta é uma aplicação completa: uma janela com uma linha de texto e um botão.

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

`greeting` é uma `Property`: um valor que a janela acompanha. Pressione o botão, a propriedade será alterada e o texto mudará com ela.

## O que você recebe

- **Componentes:** botões, campos, tabelas, listas, gráficos, caixas de diálogo e muito mais. Consulte a [galeria de componentes](/experimental/fluidui/components/).
- **Temas:** dois estilos visuais, cada um com versões clara e escura, além das suas próprias cores.
- **Movimento:** entradas, saídas, transições e transformações em qualquer elemento.
- **Constructor:** um [editor visual](/experimental/constructor/) opcional para telas escritas como arquivos de visualização.
- **Agentes:** um agente de IA pode tirar uma captura da sua aplicação e usá-la enquanto você a desenvolve.

O FluidUI funciona no macOS, Windows e Linux, bem como no iOS e Android, cujo suporte é [mais recente que o das plataformas de desktop](/experimental/fluidui/mobile/).

## Ativar

[Instale](/experimental/fluidui/install/) o Go e `wails3`. Criar um projeto a partir de um modelo do FluidUI ativa o FluidUI nesse projeto, portanto não há mais nada para configurar. Consulte [Ativar o FluidUI](/experimental/fluidui/install/#turn-fluidui-on) para saber mais sobre a variável de ambiente.

## Criar uma aplicação

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

Na primeira vez, esse processo resolve os módulos Go e compila o kit de ferramentas, portanto leva um ou dois minutos. Em seguida, uma janela é aberta e pergunta quem é você. Digite um nome e pressione **Cumprimentar**.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="A aplicação inicial: um título que pergunta quem é você, um campo de nome e um botão Cumprimentar" expand}

O projeto contém estes arquivos:

| Arquivo | O que é |
| --- | --- |
| `main.go` | A aplicação completa |
| `AGENTS.md` | Instruções para agentes de IA que trabalham no projeto |
| `wails.yaml`, `build/` | Como a aplicação é compilada e empacotada, e as imagens que ela usa |

O projeto também contém um repositório Git e um primeiro commit. Adicione `--no-git` para omiti-los ou `--look australis` para começar com o outro estilo visual.

### Começar com um layout

Também há modelos com uma barra lateral, um painel de bandeja, um assistente e outras estruturas comuns. Consulte [Começar com um layout](/experimental/fluidui/reference/#start-from-a-layout).

## Por onde começar

Leia estes tópicos na ordem apresentada.

**Primeiros passos**

1. [Instalação](/experimental/fluidui/install/)
2. [Início rápido](/experimental/fluidui/first-app/)
3. [Tutorial: uma aplicação de anotações](/tutorials/05-notes-fluidui/)
4. [Como o FluidUI funciona](/experimental/fluidui/how-it-works/)

**Criar a interface**

- [Layout](/experimental/fluidui/layout/)
- [Estado e vinculação](/experimental/fluidui/state/)
- [Eventos e ações](/experimental/fluidui/events/)
- [Listas, formulários e dados](/experimental/fluidui/notes-app/)
- [Telas e navegação](/experimental/fluidui/screens/)
- [Seus próprios componentes](/experimental/fluidui/components-in-go/)
- [Janelas](/experimental/fluidui/windows/)

**Aparência e comportamento**

- [Temas e estilos](/experimental/fluidui/themes/)
- [Planos de fundo](/experimental/fluidui/backgrounds/)
- [Movimento](/experimental/fluidui/motion/)

**Testar e distribuir**

- [Capturas de tela e agentes de IA](/experimental/fluidui/agents/)
- [Tutorial: desenvolver com um agente de IA](/experimental/fluidui/agent-tutorial/)
- [Compilar e empacotar](/experimental/fluidui/build/)
- [Celulares e tablets](/experimental/fluidui/mobile/)

**Referência**

- [Galeria de componentes](/experimental/fluidui/components/)
- [Componentes](/experimental/fluidui/reference/components/)
- [Comandos](/experimental/fluidui/reference/)
- [Estado entre recompilações](/experimental/fluidui/rebuild-state/)
- [Limitações conhecidas](/experimental/fluidui/what-to-expect/)

## Conte-nos o que você descobrir

O FluidUI é experimental, por isso queremos saber como foi sua experiência. Publique na [categoria Experiments do GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Diga o que você tentou fazer, o que aconteceu e qual é a sua plataforma. Capturas de tela ajudam. Queremos especialmente saber em que ponto estas páginas deixaram de funcionar e o que você tentou criar, mas não conseguiu.

A seguir: [Instalação](/experimental/fluidui/install/).
