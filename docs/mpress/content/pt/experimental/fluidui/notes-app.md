---
title: "Listas, formulários e dados"
description: "Listas de registros, um formulário para editar um deles e armazenamento em disco ou em um banco de dados, demonstrados com um aplicativo de notas em um único arquivo Go."
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

Este guia mostra os elementos de que a maioria dos aplicativos precisa: uma lista de registros, um formulário para editar um deles e um local para armazená-los, em disco ou em um banco de dados. Ele apresenta um aplicativo completo — um aplicativo de notas em um único arquivo — e depois explica cada parte. Substitua todo o conteúdo de `main.go` por ele e salve.

Pressupõe-se que você já conheça [Estado e vinculação](/experimental/fluidui/state/) e
[Eventos e ações](/experimental/fluidui/events/). Se preferir criar um aplicativo semelhante passo a passo, com armazenamento SQLite, siga o tutorial [Notas em Go com FluidUI](/tutorials/05-notes-fluidui/).
Para criar um aplicativo de notas sem escrever código Go, consulte
[Um aplicativo de notas a partir de um arquivo de dados](/experimental/constructor/notes-app/).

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

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="O aplicativo de notas com três notas: Compras selecionada na lista, com o título e o texto da nota abertos para edição e os botões Salvar e Excluir" expand}

## Como o aplicativo de notas funciona

### Um tipo para tudo

`Note` desempenha quatro funções: é uma linha da lista, o valor do formulário, o argumento da operação de salvamento e o que é gravado em disco. Nenhum campo é copiado de uma estrutura para outra.

### Janela e estado

`notes` é a janela, e `window.Content` a recebe porque tudo de que uma janela precisa é uma função que retorne um `Element`. `rows` contém todas as notas. `current` contém a nota que está sendo editada, ou seja, um rascunho. Uma alteração nesse rascunho chega a `rows` quando `save` é executado.

### A lista

`fluidui.List` exibe `rows`, com um `Element` por linha. Somente as linhas visíveis existem, portanto dez mil notas custam o mesmo que o conteúdo de uma tela. `Key` define o que identifica uma linha. `Select` copia a linha selecionada para `current`, portanto pressionar uma linha preenche o formulário. Um valor cuja chave não pertence a nenhuma linha não seleciona nada. É assim que **Nova nota** inicia uma nota que ainda não está na lista, e excluir uma linha esvazia `current`.

### IDs

Somente aquilo que um teste pressiona, preenche ou lê tem um ID, e os IDs são constantes, portanto um erro de digitação impede a compilação. Nada mais precisa de um: uma janela identifica o restante pela posição, e as linhas de uma lista, pela posição na própria linha.

### Campos e valores derivados

`fluidui.FieldOf` apresenta um campo de `current` como algo ao qual um controle pode se vincular. Assim, digitar em **Título** altera `Title` e não afeta `Body`. `fluidui.Computed` deriva um valor e o mantém atualizado: neste caso, a contagem de notas e qual elemento exibir, o formulário ou a dica.

### O formulário e suas ações

`fluidui.FormOf` é um formulário baseado em `current`. `Required` é tudo de que ele precisa: pressione **Salvar** com o título vazio, e o campo explicará o motivo e receberá o foco. O último botão da variante padrão envia o formulário, assim como Enter em um campo de uma única linha, e `save` é executado com a nota no estado em que se encontrava naquele momento. As ações são executadas uma por vez, em ordem e fora da thread da interface, portanto `save` e `remove` podem ler e definir `rows` sem bloqueio. `DoWith` e `fluidui.With` dão o mesmo tratamento a **Excluir**.

### Salvamento em disco

`fluidui.Keep` chama `store` após cada alteração, fora da thread da interface, portanto a interface nunca espera pelo disco. Se novas alterações chegarem durante o salvamento, somente a mais recente será gravada. `store` grava um arquivo novo e o renomeia, portanto uma falha na gravação não causa perda alguma. Armazene o que você salvar em `os.UserConfigDir()`, não ao lado do aplicativo, que pode estar em um local onde não seja possível gravar.

### Erros

Quando uma ação ou um `Keep` retorna um erro, ele é exibido em uma notificação temporária, portanto `store` só precisa informar o que deu errado. O comportamento padrão pode ser substituído. `UI.OnActionError` recebe todas as falhas.

## Listas de registros

Uma lista de registros é um `fluidui.Property` de um slice, uma função que cria uma linha e `Key`. Substitua `main.go` por este código e execute-o. Ele contém duas notas com o mesmo título:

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

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="Dois registros com o mesmo título, o segundo selecionado e o campo abaixo mostrando seu conteúdo e qual nota foi aberta" expand}

### Por que as linhas precisam de chaves

Pressione a segunda linha, e **Farinha e manteiga** aparecerá, porque `Key` define que uma linha é identificada por seu `ID`, independentemente do que ela exiba. Isso permite salvar ou excluir com segurança a linha selecionada. As chaves devem ser únicas, não podem estar vazias nem mudar durante a edição de um registro; portanto, use um ID, nunca um título. `Select` exige `Key` e se recusa a iniciar sem ele.

### Seleção e abertura de linhas

`Select` mantém em `current` uma cópia da linha inteira, que é o que o formulário edita. `OnRow` é executado na fila de ações com a linha selecionada, portanto pode ser lento, e recebe a linha no estado em que ela se encontrava naquele momento.

### Altura da lista

Uma lista preenche o elemento pai, a menos que você defina uma altura para ela. Dentro de um elemento rolável, não há altura disponível para preencher, portanto ela fica tão alta quanto suas linhas, até a altura da janela, e controla por conta própria a rolagem do restante.

## Armazene em um banco de dados

### Defina a tabela

`pkg/data` armazena structs no SQLite usando Go puro, portanto não adiciona nenhuma biblioteca C à compilação. A struct é o esquema e não há SQL, de modo que o formulário, a linha e o registro são um único valor:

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
store, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := store.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### Vincule-o à interface

`all` se vincula como qualquer `Ref`, e `store.Put` e `store.Delete` são as funções que um formulário e uma ação recebem, sem nada entre eles. `fields` representa os campos do formulário, como no aplicativo completo acima:

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, store.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, store.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

Uma gravação é executada fora da thread da interface, como qualquer ação, e a lista já a refletiu quando a ação termina. Uma falha é o erro da ação. Atribua um ID ao rascunho quando criá-lo, para que salvá-lo duas vezes atualize um único registro.

### Dependências e renomeações

Execute `go mod tidy` após a primeira importação; isso adicionará o driver a `go.mod`. Um projeto que nunca importa `pkg/data` não inclui o SQLite. Para renomear um campo, preserve seu ID com uma tag que contenha o nome antigo, como em ``Heading string `data:"Title"` ``, e a coluna e seus valores serão mantidos. `go doc github.com/wailsapp/wails/v3/pkg/data` contém o restante.

A seguir: [Telas e navegação](/experimental/fluidui/screens/).
