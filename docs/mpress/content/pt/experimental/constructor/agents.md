---
title: "Trabalhe com um agente de IA"
description: "Permita que um agente de IA edite, verifique e examine visualizações, além de interagir com o que criou."
slug: "experimental/constructor/agents"
sourcePath: "experimental/constructor/agents.md"
---

Visualizações, componentes, temas e dados são arquivos comuns, portanto um agente também pode fazer tudo o que é apresentado neste guia, e cada projeto inclui
um `AGENTS.md` que explica como. Mantenha o aplicativo em execução para acompanhar o trabalho e experimente
pedir uma alteração, como "adicione uma seção de notificações usando um novo componente".
[Tutorial: desenvolva com um agente de IA](/experimental/fluidui/agent-tutorial/) apresenta o processo
passo a passo, incluindo um componente criado no Constructor enquanto você acompanha.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="Última etapa de um novo componente quando um agente o cria: o comando que adiciona o Constructor ao Claude Code, o servidor MCP para outro agente e o que solicitar" expand}

## Ferramentas que um agente pode usar

O agente usa as mesmas ferramentas que você:

```sh
wails3 edit list --json       # every component, property and theme token
wails3 edit check --json      # problems, naming the node and property at fault
wails3 edit shot --out a.png  # a picture of the view; add --height 900 for a long one
```

Agentes compatíveis com MCP podem fazer isso diretamente com `wails3 mcp`. O agente o inicia, e ele
funciona apenas dentro da pasta em que foi iniciado; portanto, adicione-o nessa pasta:

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Outro agente recebe `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
Quando executado manualmente em um terminal, `wails3 mcp` disponibiliza HTTP transmitível em uma porta livre e
exibe o endereço e o token. `--stdio` e `--http` fazem a seleção, `--port` define a porta e
`--root` define a pasta em que ele pode trabalhar.

Ele tem 34 ferramentas. Quatorze são destinadas a
visualizações: `wails_view_catalog`, `wails_view_files`, `wails_view_read`, `wails_view_write`,
`wails_view_check`, `wails_view_shot`, `wails_view_add_property`, `wails_view_add_action`,
`wails_view_method_read`, `wails_view_method_write`, `wails_view_file_read`,
`wails_view_file_write`, `wails_view_remove_property` e `wails_view_remove_action`. Oito são destinadas
a objetos de dados e não compilam nada: `wails_data_list`, `wails_data_read`,
`wails_data_new`, `wails_data_add_field`, `wails_data_rename_field`,
`wails_data_remove_field`, `wails_data_scaffold` e `wails_data_add_hook`. Doze criam e
executam projetos: `wails_project_templates`, `wails_project_init`, `wails_project_inspect`,
`wails_project_shot`, `wails_project_doctor`, `wails_project_task_list`,
`wails_project_task_run`, `wails_project_build`, `wails_project_dev_start`,
`wails_project_generate_bindings`, `wails_job_status` e `wails_job_stop`.
`wails_project_shot` renderiza o aplicativo inteiro com seus valores reais, enquanto
`wails_view_shot` renderiza uma visualização e mostra o nome de uma propriedade vinculada.

Cada gravação é feita em `views/`; assim, o aplicativo em execução é renderizado novamente e o trabalho já fica
salvo. `wails_view_write` grava um arquivo que não passa pela validação, pois um agente frequentemente precisa
passar por esse estado, e retorna `ok` e `problems`, assim como `wails_view_check`. As gravações exigem
o token da sessão, que `wails3 mcp` fornece ao agente em suas instruções. Defina
`WAILS_MCP_TOKEN` para escolher seu próprio token.

## Permita que um agente use o aplicativo em execução

Para permitir que um agente também veja e use o aplicativo em execução, inicie-o com um endereço de
loopback:

@tabs{sync-key="platform"}
[macOS]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
No PowerShell:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

Em seguida, o agente pode se conectar a `http://127.0.0.1:8765/mcp` para usar `inspect`, `screenshot`
e `input`, interagir com o que acabou de criar e observar a chegada do evento do componente. Isso também funciona
para uma janela criada em Go, como mostra
[Capturas de tela e agentes de IA](/experimental/fluidui/agents/).

### Quando a porta fica ativa

Um `wails3 dev` comum mantém esse recurso desativado, a menos que você defina esse endereço, pois qualquer programa no
seu computador poderia acessá-lo. A opção Run do Constructor o ativa durante essa execução, pois
Preview e a inspeção o utilizam: ele escuta em uma porta livre somente em `127.0.0.1`, e o
Console exibe o endereço. Um aplicativo compilado nunca inclui esse recurso.

## Um componente criado enquanto você acompanha

Um agente pode gravar um arquivo de componente com `wails_view_write`, da mesma forma que grava uma visualização. Para acompanhar
a criação de um componente e desfazer o que não lhe agradar, selecione **Novo componente…** na
Library e, em seguida, **Peça a um agente para criá-lo**. A última etapa fornece o comando que adiciona
o Constructor ao Claude Code, o mesmo servidor em formato JSON para outro agente e o que solicitar a ele.
**Peça a um agente…** no Component Editor recupera essa etapa para um componente que esteja
aberto.

### Ferramentas que o agente recebe

O Constructor passa a escutar em `http://127.0.0.1:8766/mcp`, ou em uma porta livre caso ela esteja ocupada,
somente neste computador, enquanto o assistente ou o componente estiver aberto. Ele exige o token incluído no
comando; esse token é armazenado, portanto o comando só é necessário uma vez. O agente recebe estas ferramentas,
mas não recebe acesso ao seu mouse, teclado nem botão de fechar:

| Ferramenta | O que faz |
| --- | --- |
| `component_get` | O componente aberto: nome, arquivo, se está salvo, propriedades, eventos, árvore, `ok` e `problems` |
| `component_create`, `component_open` | Inicia um novo componente, com `clone` para começar a partir de um tipo, ou abre um dos componentes do projeto |
| `component_catalog` | Mostra a partir do que um componente pode ser criado e, com `type`, as propriedades, opções e eventos desse item |
| `component_set_tree`, `component_set_node` | Substitui a árvore inteira ou altera `props`, `style` ou `children` de um nó |
| `component_set_props` | Seu rótulo, descrição, seção na Library, propriedades e eventos |
| `component_expose` | Permite que cada uso defina a propriedade de um nó com um nome próprio ou transforma o evento de um nó em um dos eventos do componente |
| `component_preview` | Uma imagem da tela de edição e de cada estado, nos modos claro e escuro |
| `component_save` | Grava `views/components/<name>.component.json`, recusando o que não seria carregado |
| `component_delete` | Exclui um componente; a exclusão é recusada enquanto algo o estiver usando, a menos que `inline_uses` seja verdadeiro |

Cada alteração corresponde a uma etapa de Desfazer, e nada chega ao projeto até `component_save`.

A seguir: [Planos de fundo, importação do shadcn, movimento, janelas e compilações](/experimental/constructor/more/).
