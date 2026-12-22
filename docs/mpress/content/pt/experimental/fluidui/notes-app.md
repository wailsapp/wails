---
title: "Crie um aplicativo de notas"
description: "Um aplicativo de notas em um único arquivo Go: propriedades, ações e listas e, depois, registros em um banco de dados."
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

Este é um aplicativo completo em um único arquivo: uma lista de notas, um formulário para editar uma delas e JSON
no disco. Substitua todo o conteúdo de `main.go` por ele e salve.

Uma versão mais detalhada, passo a passo, cria o aplicativo um componente de cada vez e armazena os dados em um banco de dados.
Para acompanhá-la, leia [Notas em Go com FluidUI](/tutorials/05-notes-fluidui/). Para criar um
aplicativo de notas sem escrever código Go, consulte [Um aplicativo de notas a partir de um arquivo de dados](/experimental/constructor/notes-app/).

## O aplicativo completo

<!-- compile: notes -->
```go
// Command notes is a notes application in one file: a list of structs, a form on a
// struct, and JSON kept under the user's config directory.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func noteID(n Note) string { return n.ID }

// The IDs of what a test presses, types into and reads. Nothing else needs one: a
// window names the rest by their place.
const (
	newButton    = "new"
	noteList     = "notes"
	noteCount    = "count"
	hint         = "nothing"
	noteForm     = "note"
	titleField   = "title"
	titleInput   = "title-input"
	bodyInput    = "body-input"
	saveButton   = "save"
	deleteButton = "delete"
)

func load(file string) ([]Note, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []Note
	return notes, json.Unmarshal(data, &notes)
}

// store replaces the file in one step, so a failed write loses nothing.
func store(file string, notes []Note) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

// notes is the window. It reads the notes first, so a file it cannot read stops here.
func notes() fluidui.Element {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	file := filepath.Join(dir, "wails-notes", "notes.json")
	stored, err := load(file)
	if err != nil {
		log.Fatal(err)
	}
	rows := fluidui.NewProperty(stored)
	current := fluidui.NewProperty(Note{})
	fluidui.Keep(rows, func(all []Note) error { return store(file, all) })

	save := func(n Note) error {
		all := rows.Get()
		if i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID }); i >= 0 {
			all[i] = n
		} else {
			all = append(all, n)
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(rows.Get(), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}
	row := func(n Note) fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text(n.Title).Weight(600), fluidui.Text(n.Body).FontSize(12)).Gap(2)
	}
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").ID(newButton).OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, row).ID(noteList).Key(noteID).Select(current).Grow(1),
			fluidui.Text("").ID(noteCount).BindText(count).FontSize(12),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").ID(hint).BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().ID(titleInput).BindValue(title)).ID(titleField).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().ID(bodyInput).BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save").ID(saveButton),
				fluidui.Button("Delete").ID(deleteButton).Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).ID(noteForm).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="O aplicativo de notas com três notas: Groceries selecionada na lista e seu título e texto abertos para edição, com Save e Delete" expand}

## Como o aplicativo de notas funciona

### Um único tipo para tudo

`Note` desempenha quatro funções: é uma linha da lista, o valor do formulário, o argumento da
ação de salvar e o que é gravado no disco. Nenhum campo é copiado de uma estrutura para outra.

### Janela e estado

`notes` é a janela, e `window.Content` a recebe porque uma função que retorna um
`Element` é tudo de que uma janela precisa. `rows` contém todas as notas. `current` contém a nota que está
sendo editada, ou seja, um rascunho. Uma alteração nela chega a `rows` quando `save` é executada.

### A lista

`fluidui.List` exibe `rows`, um `Element` por linha. Somente as linhas visíveis existem, portanto, dez
mil notas consomem os mesmos recursos que as que cabem em uma tela. `Key` informa o que identifica uma linha. `Select`
copia a linha selecionada para `current`; assim, pressionar uma linha preenche o formulário. Um valor cuja chave
não pertence a nenhuma linha não seleciona nada. É assim que **Nova nota** inicia uma nota que ainda não está na
lista; excluir uma linha esvazia `current`.

### IDs

Somente aquilo que um teste pressiona, aquilo em que digita ou aquilo que lê tem um ID. Como os IDs são constantes, um
erro de digitação impede a compilação. Nada mais precisa de um: uma janela identifica os demais elementos por sua posição
e as linhas de uma lista pela posição delas na linha.

### Campos e valores derivados

`fluidui.FieldOf` apresenta um campo de `current` como algo ao qual um controle pode se vincular; assim, digitar
em **Título** altera `Title` e não afeta `Body`. `fluidui.Computed` deriva um valor e
o mantém atualizado: neste caso, a contagem de notas e qual elemento exibir, o formulário ou a dica.

### O formulário e suas ações

`fluidui.FormOf` é um formulário baseado em `current`. `Required` é tudo de que ele precisa: pressione **Salvar** com o
título vazio para que o campo explique o motivo e receba o foco. O último botão da variante padrão
envia o formulário, assim como Enter em um campo de uma só linha, e `save` é executada com a nota no estado
em que estava naquele momento. As ações são executadas uma por vez, em ordem e fora da thread da interface; portanto,
`save` e `remove` podem ler e definir `rows` sem usar bloqueios. `DoWith` e `fluidui.With` aplicam
o mesmo tratamento a **Excluir**.

### Salvamento no disco

`fluidui.Keep` chama `store` após cada alteração, fora da thread da interface, para que a interface nunca
espere pelo disco. Se outras alterações chegarem durante o salvamento, somente a mais recente será gravada.
`store` grava um arquivo novo e o renomeia; assim, uma falha na gravação não causa nenhuma perda. Mantenha o que você
salva em `os.UserConfigDir()`, não ao lado do aplicativo, pois ele pode estar em um local
sem permissão de gravação.

### Erros

Uma ação ou um `Keep` que retorna um erro o exibe em uma notificação temporária; portanto, `store` só precisa
informar o que deu errado. O comportamento padrão pode ser substituído. `UI.OnActionError` recebe todas as falhas.

## Listas de registros

Uma lista de registros é um `fluidui.Property` de uma fatia, uma função que cria uma linha e `Key`.
Substitua `main.go` por este código e execute-o. Ele contém duas notas com o mesmo título:

<!-- compile: rows -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type Note struct {
	ID, Title, Body string
}

func main() {
	notes := fluidui.NewProperty([]Note{
		{"1", "Shopping list", "Milk and eggs"},
		{"2", "Shopping list", "Flour and butter"},
	})
	current, opened := fluidui.NewProperty(Note{}), fluidui.NewProperty("Nothing opened yet")
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	records := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.List(notes, func(n Note) fluidui.Element { return fluidui.Text(n.Title) }).
				Key(func(n Note) string { return n.ID }).
				Select(current).
				OnRow(func(n Note) error {
					opened.Set("Opened note " + n.ID)
					return nil
				}).Height(fluidui.Px(120)),
			fluidui.Input().BindValue(body).Fluid(),
			fluidui.Text("").BindText(opened).Muted(),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "Records",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Records", Width: 420, Height: 300,
		Content: window.Content(records),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="Dois registros com o mesmo título, o segundo selecionado e o campo abaixo exibindo seu conteúdo e indicando qual nota foi aberta" expand}

### Por que as linhas precisam de chaves

Pressione a segunda linha para exibir **Farinha e manteiga**, pois `Key` informa que uma linha é
seu `ID`, independentemente do que ela exiba. Isso permite salvar ou excluir a linha selecionada com segurança.
As chaves devem ser únicas, não podem estar vazias nem mudar durante a edição de um registro; portanto, use
um ID, nunca um título. `Select` precisa de `Key` e se recusa a iniciar sem ele.

### Seleção e abertura de linhas

`Select` mantém em `current` uma cópia da linha inteira, que é o que o formulário edita. `OnRow`
é executada na fila de ações com a linha selecionada, portanto pode ser lenta, e recebe
a linha no estado em que estava naquele momento.

### Altura da lista

Uma lista preenche seu elemento pai, a menos que você defina uma altura para ela. Dentro de algo com rolagem,
não há uma altura para preencher; portanto, ela fica tão alta quanto suas linhas, até a altura da janela, e
ela própria aplica rolagem ao restante.

## Voltar ao topo

Uma área de rolagem mantém seu deslocamento quando o conteúdo muda; portanto, uma página que exibe outro item
começa no ponto em que o anterior foi deixado. Quando o usuário navegar, chame `UI.ScrollTo` com
`0, 0` para indicar o topo. `ui` é o `*fluidui.UI` da janela, ou seja, o campo `UI` de seu `window.View`:

```go
const pageArea = "page" // the ID given to the page's fluidui.ScrollArea

nav := fluidui.NewNav("notes") // the name of the page to start on, not an ID
nav.Watch(func(string) {
	ui.Post(func() { _ = ui.ScrollTo(pageArea, 0, 0) })
})
```

`ScrollToSmooth` recebe os mesmos argumentos, mas faz uma transição suave até o destino. Ambos limitam o deslocamento ao
conteúdo e retornam um erro quando o ID não corresponde a uma área de rolagem.

## Armazene em um banco de dados

### Defina a tabela

`pkg/data` armazena structs no SQLite usando apenas Go, portanto não adiciona nenhuma biblioteca C à compilação. A
struct é o esquema e não há SQL; assim, o formulário, a linha e o registro são um único valor:

```go
type Note struct {
	ID    string
	Title string
	Body  string
}

db, err := data.OpenApp("notes") // data.db in the user's config folder
if err != nil {
	log.Fatal(err)
}
notes, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := notes.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### Vincule à interface

`all` se vincula como qualquer `Ref`, e `notes.Put` e `notes.Delete` são as funções que um formulário
e uma ação recebem, sem nada entre eles:

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, notes.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, notes.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

Uma gravação é executada fora da thread da interface, como qualquer ação, e a lista já a acompanha quando
a ação termina. Uma falha se torna o erro da ação. Atribua um ID ao rascunho ao criá-lo,
para que salvá-lo duas vezes atualize um único registro.

### Dependências e renomeações

Execute `go mod tidy` após a primeira importação; isso adiciona o driver a `go.mod`. Um projeto que
nunca importa `pkg/data` não contém SQLite. Para renomear um campo, preserve seu ID com uma tag
que contenha o nome antigo, como em ``Heading string `data:"Title"` ``; assim, a coluna e seus valores
permanecem. `go doc github.com/wailsapp/wails/v3/pkg/data` contém o restante.

Próximo: [Janelas](/experimental/fluidui/windows/).
