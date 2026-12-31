---
title: "Um aplicativo de notas a partir de um arquivo de dados"
description: "Crie um aplicativo de notas com views e um arquivo de dados, sem escrever nenhum código Go."
slug: "experimental/constructor/notes-app"
sourcePath: "experimental/constructor/notes-app.md"
---

Até agora, tudo começou com Go. Desta vez, não. Quatro comandos criam um aplicativo de notas que
armazena o que você escreve:

@image{light="/assets/constructor/notes-design-light.webp" dark="/assets/constructor/notes-design-dark.webp" alt="O exemplo Notes no Constructor: a lista, o editor e a barra de status na tela, cada um conectado à sua propriedade ou ação" expand}

```sh
wails3 init -n notes -t views-blank
cd notes
wails3 edit data new note --fields 'title!,body:text,done:bool'
wails3 edit data scaffold note --view home --replace
wails3 dev
```

## O que você obtém

Você obtém uma lista de notas ao lado de um formulário, com New, Save e Delete. As notas ficam em `data.db`, na pasta do aplicativo, dentro de `os.UserConfigDir()`, e continuam lá na próxima inicialização.
O primeiro objeto executa `go mod tidy`, pois é isso que incorpora o banco de dados ao
projeto. Um projeto sem arquivo de dados não inclui SQLite.

## Crie o objeto de dados

`wails3 edit data new` gravou `views/data/note.data.json`, que é a fonte oficial dos dados de uma nota.
É JSON simples: um objeto em um arquivo, sempre na mesma ordem:

```json
{
  "version": 1,
  "name": "Note",
  "table": "note",
  "fields": [
    { "id": "id", "name": "ID", "type": "string", "key": true },
    { "id": "title", "name": "Title", "type": "string", "required": true },
    { "id": "body", "name": "Body", "type": "text" },
    { "id": "done", "name": "Done", "type": "bool" }
  ]
}
```

## Gere a struct Go

A partir disso, `wails3 edit sync` grava `views/note_gen.go`, uma struct como a que você mesmo
escreveria, e é essa struct que acompanha o aplicativo:

```go
type Note struct {
	ID    string `data:"id,key"`
	Title string `data:"title"`
	Body  string `data:"body"`
	Done  bool   `data:"done"`
}
```

## Gere a estrutura inicial da view

`wails3 edit data scaffold` gravou uma view comum; portanto, altere-a como faria com qualquer outra. Um nó
`data-source`, como o `TDataSource` do Delphi, é o que faz a conexão. Ele não desenha nada:

```json
{ "id": "data", "type": "data-source", "props": { "object": "note", "name": "notes" } }
```

### Nomes fornecidos pela fonte de dados

Uma lista e um formulário vinculam o que ela fornece, usando os nomes que um modelo criado por você teria:

| Nome | O que é |
| --- | --- |
| `notes.rows` | O `rows` de uma lista |
| `notes.current` | O `selected` de uma lista e a nota que um formulário edita |
| `notes.current.title` | Um de seus campos |
| `notes.new` | Inicia uma nova nota |
| `notes.save` | Salva `notes.current`. Atribua-o ao `submit` de um formulário ou ao `click` de um botão |
| `notes.delete` | Exclui `notes.current` |
| `notes.remove` | Exclui a linha em que é usado |

Adicione `"order": "-title"` para ordenar, separando os campos por vírgulas, e `"limit": 50` para obter os
primeiros cinquenta. Duas views com o mesmo nó compartilham as linhas.

## Altere o objeto durante a execução

Altere o objeto enquanto o aplicativo estiver em execução:

```sh
wails3 edit data add-field note mood
wails3 edit data scaffold note --view home --replace
```

O campo aparece na janela em execução em menos de um segundo, sem nenhuma compilação, enquanto
`wails3 dev` recompila o aplicativo em segundo plano. Até esse processo terminar, a janela usa um tipo criado a partir
do arquivo, e o log informa isso. Cada comando indica se um aplicativo em execução pode exibir
a alteração e explica o motivo por meio de `rebuild` e `why`. O primeiro objeto informa que precisa de uma compilação,
porque o aplicativo ainda não tinha banco de dados.

### Renomeie um campo

Para renomear um campo:

```sh
wails3 edit data rename-field note title heading
```

O ID permanece, portanto a coluna e seus valores também permanecem, e o arquivo de dados memoriza o nome antigo.
As views que o utilizam são atualizadas para corresponder ao novo nome, mas apenas onde mencionam o campo: o rótulo de um controle,
como **Title** acima da entrada, é um texto que você pode alterar como preferir. Uma view que também tenha listas de outro tipo de item além de
notas fica para você atualizar, pois `{row.title}` não informa a qual lista se refere, e o
comando avisa isso.

`wails3 edit sync` lê seu código Go para obter os nomes dos campos em `data.Where`, `data.OrderBy`,
`data.Condition` e `data.Query`; um nome antigo interrompe a compilação informando o nome atual.
Ele só pode ter certeza sobre uma consulta que consiga associar a um store: uma consulta criada em outro lugar
só é relatada se nenhuma struct tiver esse nome.

### Remova um campo

`wails3 edit data remove-field` se recusa a remover um campo usado por uma view ou no qual os registros contenham um valor.
Com `--force`, o campo sai da struct, mas sua coluna e seus valores permanecem no
banco de dados. `add-field` com o mesmo nome e tipo o restaura, com todos os valores.

## Adicione um hook

Para o que no-code não consegue fazer, adicione um hook. Ele é um método na struct gerada, em um arquivo
criado por você ao lado dela:

```sh
wails3 edit data hook note BeforeSave
```

```go
func (n *Note) BeforeSave() error {
	n.Mood = "checked by a hook"
	return nil
}
```

Um hook é código Go, portanto este caso exige uma compilação. `BeforeSave` pode alterar a nota ou retornar um
erro para impedir que ela seja salva, e `BeforeDelete` é seu equivalente para a exclusão. Um tipo criado a partir de um arquivo não tem
métodos; portanto, enquanto o arquivo estiver à frente da compilação, o hook não será executado, e tanto o log quanto o
comando informarão isso.

## Saia do no-code

Para abandonar completamente o no-code, escreva um modelo com os mesmos nomes. Um tipo `Notes` ao lado de
`note_gen.go`, com as propriedades `Rows` e `Current` e com `New`, `Save`, `Delete` e `Remove`,
assume a fonte de dados, e a view não muda. Uma única ação em Go substitui apenas
essa ação. `datasource.New` e `datasource.Bind` em `pkg/fluidui/view/datasource` fornecem um
`data-source` em Go puro, e `fluidui.List` e `fluidui.FormOf` recebem suas partes sem alterações.

## Quando uma compilação não corresponde aos arquivos

Uma compilação `production` sem um `note_gen.go` para um arquivo de dados não compila, porque
nada define o que as views usam. Uma compilação cujo `note_gen.go` seja mais antigo que o arquivo de dados
se recusa a iniciar e explica o motivo. `wails3 build` os gera primeiro; portanto, você só verá isso
com um `go build` executado diretamente que não tenha feito essa geração.
A sincronização recusa dois objetos com o mesmo nome, dois campos com o mesmo ID, uma struct que você também tenha escrito
manualmente e um campo que tenha saído de um arquivo de dados sem `remove-field`.

O mesmo aplicativo escrito em Go está em [Criar um aplicativo de notas](/experimental/fluidui/notes-app/), em um único arquivo, e em [Notas em Go com FluidUI](/tutorials/05-notes-fluidui/), com instruções passo a passo.

Próximo: [Componentes e temas](/experimental/constructor/components-themes/).
