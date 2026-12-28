---
title: "Exemplos do FluidUI"
description: "Seis pequenos aplicativos nativos para explorar, executar e guardar: notas, um quadro de tarefas, um painel, um chat, uma galeria e configurações com temas"
slug: "tutorials/06-fluidui-examples"
sourcePath: "tutorials/06-fluidui-examples.md"
---

Cada exemplo é um aplicativo FluidUI pequeno e completo, com seus próprios dados de exemplo, para que pareça ativo já na primeira execução, sem conta nem acesso à rede. Cada um é curto o bastante para ser lido de uma só vez, e o `README.md` de cada projeto indica o que observar.

@note{type="caution" title="Experimental"}
O FluidUI é um recurso experimental que precisa ser habilitado. [Ative-o](/experimental/fluidui/#turn-it-on) antes de seguir esta página.

@end

## Obter um exemplo

No Constructor, abra a guia **Exemplos** na tela inicial, escolha um exemplo e dê a ele um nome e uma pasta. Em um terminal:

```bash
wails3 init -n tasks -t demo-tasks
cd tasks
wails3 dev
```

`wails3 init -l` lista todos eles quando o FluidUI está [ativado](/experimental/fluidui/#turn-it-on), e `wails3 constructor` abre um projeto com o gráfico Connections, que mostra o que está conectado a quê.

## Os exemplos

| Modelo | O que é | O que demonstra |
| --- | --- | --- |
| `demo-notes` | Notas com pesquisa, um editor e a opção Salvar | Listas, texto, linhas de `{row.title}`, um componente personalizado sem compilação e um arquivo em disco |
| `demo-tasks` | Um quadro de tarefas com três colunas | Arrastar e soltar com o mouse ou o teclado, reordenação, uma caixa de diálogo com formulário, Go dentro de uma view e um teste que executa o arrasto sem abrir uma janela |
| `demo-dashboard` | Um painel de vendas com números atualizados em tempo real | Gráficos vinculados ao Go, uma goroutine que alimenta propriedades, um componente com valores vinculados e um elemento personalizado que desenha a si próprio |
| `demo-chat` | Um chat que responde com base em um guia de aves incluído no aplicativo | Uma conversa que acompanha o conteúdo conforme ele cresce, respostas que chegam uma palavra por vez, um formulário e movimento |
| `demo-gallery` | Uma galeria de imagens com favoritos | Imagens, uma grade virtual, um painel de detalhes, uma caixa de diálogo em tamanho completo e navegação pelo teclado |
| `demo-settings` | Configurações com aparências atualizadas em tempo real, modos claro e escuro e cores de destaque | Formulários com validação, arquivos de tema sem compilação, `SetFamily` e `SetAppearance` e salvamento em disco |

Cada exemplo usa a API pública em `pkg/fluidui`, com um arquivo de view e o código Go ao lado dele; copie o que for útil.
