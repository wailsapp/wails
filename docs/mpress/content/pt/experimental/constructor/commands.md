---
title: "Comandos do Constructor"
description: "Os comandos wails3 para o Constructor e as visualizações JSON que eles editam."
slug: "experimental/constructor/commands"
sourcePath: "experimental/constructor/commands.md"
---

Estes são os comandos do Constructor e as visualizações que eles editam. Os comandos usados por todos os projetos FluidUI, como `wails3 dev` e `wails3 build`, estão na [Referência de comandos](/experimental/fluidui/reference/).

## Abrir o Constructor

| Comando | O que ele faz |
| --- | --- |
| `wails3 constructor [path] [--start]` | Abre o projeto neste local ou a tela inicial para criar um. Com `--start`, o caminho indica onde a criação do novo projeto começa |
| `wails3 init -n <name> -t fluid-views` | Cria um projeto. Adicione `--look australis` para usar a outra aparência ou `--no-git` para não incluir o repositório |
| `wails3 edit` | Abre o Constructor. Adicione `--view <file>` para escolher uma visualização |

## Adicionar visualizações e propriedades

| Comando | O que ele faz |
| --- | --- |
| `wails3 edit sync` | Gera novamente os bindings após alterar o código Go, o que `wails3 dev` faz por você |
| `wails3 edit new view\|component\|theme <name>` | Adiciona um arquivo inicial |
| `wails3 edit add property <model>.<Name> <type>` | Adiciona uma propriedade ao código Go de uma visualização e sincroniza. `<type>` pode ser `string`, `bool`, `float64`, `[]string` ou uma struct como `Note` ou `[]Note`, que é gravada com um `ID` e um `Title` caso ainda não existam |
| `wails3 edit add action [--trigger <text>] [--takes <Struct>] <model>.<Name>` | Adiciona um método `func() error` e sincroniza. `--trigger` conclui o comentário do método. `--takes Note` o transforma em `func(row Note) error`, que a linha de uma lista chama com essa linha |

## Ler e alterar código Go

| Comando | O que ele faz |
| --- | --- |
| `wails3 edit code get <model>.<Name>` | Exibe como JSON o código Go de uma ação, com o hash exigido por `set` |
| `wails3 edit code set --hash <hash> <model>.<Name>` | Substitui o código Go de uma ação pela entrada padrão. A operação é recusada se o arquivo tiver sido alterado desde `get` |
| `wails3 edit code get-file <file.go\|model\|model.Name>` | Exibe um arquivo Go inteiro como JSON, mesmo que ele não possa ser analisado |
| `wails3 edit code set-file --hash <hash> <file.go\|model\|model.Name>` | Substitui um arquivo Go inteiro pela entrada padrão. O texto que não puder ser analisado será gravado, e o resultado indicará o problema |
| `wails3 edit code where <model>.<Name>` | Exibe onde uma propriedade ou ação está declarada |
| `wails3 edit code uses <name.view.json>` | Exibe se cada membro do modelo de uma visualização pode ser removido e, caso não possa, o motivo |
| `wails3 edit remove property [--type <type>] <model>.<Name>` | Remove uma propriedade que não é usada em nenhum lugar do projeto e sincroniza. A operação é recusada, com o motivo, se uma visualização ou qualquer código Go usar a propriedade ou se ela tiver um comentário |
| `wails3 edit remove action <model>.<Name>` | Remove uma ação que ainda corresponde ao stub criado por `add action` e sincroniza. Uma ação que contenha código é mantida |

## Trabalhar com objetos de dados

| Comando | O que ele faz |
| --- | --- |
| `wails3 edit data new [--fields <fields>] <object>` | Cria um objeto de dados e a struct gerada correspondente. Os campos usam `title!,body:text,done:bool`, em que `!` torna um campo obrigatório, e os tipos são `string`, `text`, `bool`, `int`, `float64`, `time` e `[]string`. Os resultados são fornecidos em JSON |
| `wails3 edit data list\|show` | Lista os objetos ou exibe um arquivo de dados |
| `wails3 edit data add-field [--required] <object> <name[:type]>` | Adiciona um campo ou restaura um campo removido |
| `wails3 edit data rename-field <object> <field> <name>` | Renomeia um campo, preserva seu ID e seus valores e altera as visualizações que o utilizam |
| `wails3 edit data remove-field [--force] <object> <field>` | Remove um campo. A operação é recusada se uma visualização o utilizar ou se houver registros que armazenem um valor para ele. A coluna permanece |
| `wails3 edit data scaffold [--view <name>] [--replace] <object>` | Cria uma visualização com uma lista, um formulário e as ações Novo, Salvar e Excluir |
| `wails3 edit data hook <object> <BeforeSave\|BeforeDelete>` | Adiciona um stub para um hook no código Go escrito manualmente |

## Verificar e visualizar um projeto

| Comando | O que ele faz |
| --- | --- |
| `wails3 edit toolkit` | Repara o vínculo do projeto com o FluidUI após o projeto ser movido |
| `wails3 edit eject [--view <file>]` | Grava uma visualização como código Go em `views/<name>_view.go`, de uma única forma |
| `wails3 edit check --json` | Valida visualizações, componentes e temas |
| `wails3 edit list --json` | Lista componentes, propriedades e tokens de tema |
| `wails3 edit shot --out <file>` | Renderiza uma visualização em um arquivo PNG. O texto vinculado exibe o nome da propriedade correspondente. `--view`, `--dark`, `--width` e `--height` são opcionais |

## Importar temas

| Comando | O que ele faz |
| --- | --- |
| `wails3 edit import theme <css> <name>` | Converte uma folha de estilos shadcn |
| `wails3 edit import shadcn <directory>` | Gera uma lista de tarefas para a conversão |
