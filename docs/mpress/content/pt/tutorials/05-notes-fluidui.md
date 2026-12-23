---
title: "Notas em Go com FluidUI"
description: "Crie manualmente um aplicativo de notas em um único arquivo Go, renderizado pela GPU e armazenado no SQLite, sem frontend web"
slug: "tutorials/05-notes-fluidui"
sourcePath: "tutorials/05-notes-fluidui.md"
---

Neste tutorial, você criará um aplicativo de notas em um único arquivo Go. Não há HTML, JavaScript nem web view: a GPU desenha cada widget, e seu código Go constitui toda a interface.

![O aplicativo de notas concluído](/assets/tutorials/notes-fluidui/finished.png)

@note{type="caution" title="Experimental"}
O FluidUI é um recurso experimental opcional. [Ative-o](/experimental/fluidui/#turn-it-on) antes de seguir este tutorial.

@end

@note{type="tip"}
Para ver um aplicativo semelhante criado em uma única etapa, que salva os dados em um arquivo JSON, consulte [Listas, formulários e dados](/experimental/fluidui/notes-app/). Para criar um sem escrever código Go, consulte [Um aplicativo de notas a partir de um arquivo de dados](/experimental/constructor/notes-app/).

@end

## O que você criará

- Uma lista de notas à esquerda e um formulário à direita para editar uma delas
- Criar, salvar e excluir
- Armazenamento no SQLite, sem SQL
- Um aplicativo empacotado que você pode entregar a alguém
- O mesmo aplicativo no iOS e no Android

## O que você aprenderá

- Por que uma única struct basta para a linha, o formulário e o registro armazenado
- Como as propriedades conectam o estado aos widgets
- Como as ações mantêm tarefas lentas longe da interface
- Como um aplicativo Wails é estruturado: `application.New`, janelas de `app.Window` e `app.Run`
- Como um único layout se adapta tanto a uma janela quanto a um telefone
- Como examinar seu aplicativo pelo terminal, como um agente faz

## Instale o FluidUI

Você precisa do [Go 1.26](https://go.dev/dl/) ou posterior e do Git, além dos requisitos do seu sistema. Instale o `wails3`. Criar o projeto a partir de um template do FluidUI na próxima etapa é o que ativa o FluidUI nele, conforme descrito em [Ative-o](/experimental/fluidui/#turn-it-on):

@tabs{sync-key="platform"}
[macOS]
Você também precisa das Xcode Command Line Tools, disponíveis em `xcode-select --install`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Windows]
No PowerShell:

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Linux]
Você também precisa de um compilador C e dos pacotes de desenvolvimento do GTK 4 e do WebKitGTK 6.0. No Ubuntu ou Debian: `sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

@end

Se `wails3` exibir algo inesperado, talvez um `wails3` mais antigo apareça antes do novo em seu `PATH`; `which -a wails3` (`where.exe wails3` no PowerShell) mostra todas as cópias na ordem em que são testadas.

@note{type="tip" title="Em uma máquina virtual sem GPU"}
No Windows ou Linux, execute `export WAILS_FLUIDUI_SOFTWARE=1` em todos os terminais que você usar; caso contrário, o aplicativo será interrompido e informará o motivo. No PowerShell, use `$env:WAILS_FLUIDUI_SOFTWARE = "1"`.

@end

## Crie o aplicativo

@steps
### Crie o projeto

Solicite o template Go pelo nome. Sem `-t`, `wails3 init` cria um frontend web.

```bash
wails3 init -n notes -t fluid-starter
cd notes
wails3 dev
```

Na primeira vez, isso prepara o renderizador e compila o toolkit, portanto leva um ou dois minutos. Em seguida, uma janela é aberta e pergunta quem você é. Digite um nome e pressione **Saudar**.

![O aplicativo inicial](/assets/tutorials/notes-fluidui/hello.png)

Mantenha `wails3 dev` em execução. Sempre que você salva um arquivo `.go`, ele recompila e reinicia o aplicativo. Se seu código não compilar, o erro aparecerá no terminal, e o aplicativo permanecerá aberto até você corrigi-lo.

Abra `main.go`. Esse único arquivo constitui todo o aplicativo.

### Exiba uma lista de notas

Substitua todo o conteúdo de `main.go` pelo seguinte e salve:

<!-- compile: list -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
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

![Três notas em uma lista](/assets/tutorials/notes-fluidui/list.png)

Comece por `main`, pois essa parte é igual em todos os aplicativos Wails. `application.New` cria o aplicativo, que contém tudo o que não faz parte do conteúdo de uma janela: nome, menus, caixas de diálogo, serviços e eventos. `app.Window` é a origem das janelas, e `NewFluidUIWindow` solicita uma delas, com título e tamanho. `app.Run` inicia o aplicativo e permanece em execução até que ele seja encerrado; no macOS, essa chamada não retorna. No macOS, um aplicativo continua em execução quando sua última janela é fechada, a menos que solicite o contrário, e a linha `Mac` faz essa solicitação. No Windows e no Linux, o aplicativo é encerrado automaticamente.

`window.Content` é o que a janela exibe. Ele recebe sua função, que é executada antes do primeiro quadro e retorna tudo o que aparece na janela.

Uma `fluidui.Property` representa estado e pode ser usada com segurança por qualquer goroutine. Cada widget é um `Element`: um construtor seguido de modificadores encadeados. O layout usa flexbox; portanto, `FlexRow` posiciona seus filhos lado a lado, e `Grow(1)` fornece à lista a altura restante.

`fluidui.List` desenha um `Element` para cada nota, e somente as linhas visíveis existem; portanto, dez mil notas têm o mesmo custo que as que cabem em uma tela. `Key` define o que identifica uma linha. Por isso, duas notas podem ter o mesmo título, "Compras", e continuar sendo duas notas distintas.

### Edite uma nota em um formulário

Substitua `main.go` novamente. Isso adiciona `current`, a nota que está sendo editada, e um formulário associado a ela:

<!-- compile: form -->
```go
package main

import (
	"log"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(fluidui.Button("Save")),
		).Grow(1).Padding(24),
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

Pressione a segunda linha "Compras". O formulário exibirá "Pão". Altere-o e pressione **Salvar**; a linha será atualizada. Apague o título e pressione **Salvar**; o campo informará por que isso não é possível.

![Uma nota aberta no formulário](/assets/tutorials/notes-fluidui/form.png)

`Select` copia a linha escolhida para `current`. `current` é um rascunho: o que você digita o altera, e a lista permanece intacta até `save` ser executado.

`fluidui.FieldOf` apresenta um campo de uma struct como algo ao qual um controle pode se vincular; assim, digitar em **Título** altera `Title` e não modifica `Body`. `BindValue` conecta o controle nos dois sentidos.

`fluidui.FormOf` é um formulário associado a `current`. `Required` é tudo o que a validação exige. O último botão padrão do formulário envia os dados, assim como Enter em um campo de linha única, e `save` recebe a nota como ela estava naquele momento.

### Adicione novas notas e exclua-as

Substitua `main.go` mais uma vez:

<!-- compile: actions -->
```go
package main

import (
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(slices.Clone(rows.Get()), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

Pressione **Nova nota**, preencha-a e salve-a. Depois, selecione-a e pressione **Excluir**.

![O aplicativo sem nenhum item selecionado](/assets/tutorials/notes-fluidui/actions.png)

`fluidui.Computed` deriva um valor e o mantém atualizado. Aqui, ele determina se você vê o formulário ou a dica. Uma nova nota recebe seu ID imediatamente, mas ainda não aparece na lista, pois um valor cuja chave não corresponde a nenhuma linha não seleciona nada. Excluir a linha selecionada esvazia `current`, fazendo a dica reaparecer.

As ações são executadas uma por vez, em ordem e fora da thread da interface. Por isso, `save` e `remove` podem ler `rows` e defini-lo sem usar lock, além de poderem levar o tempo que for necessário. `DoWith` e `fluidui.With` fornecem a **Excluir** a nota como ela estava quando você pressionou o botão.

Se uma ação retornar um erro, o aplicativo o exibirá em uma notificação toast.

### Armazene as notas em um banco de dados

Feche o aplicativo e suas notas desaparecerão. Corrija isso substituindo `main.go` pelo seguinte:

<!-- compile: data -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

`pkg/data` é uma nova importação; portanto, `go.mod` precisa do driver correspondente. Em um segundo terminal, na mesma pasta, execute isto uma vez:

```bash
go mod tidy
```

`wails3 dev` detecta a alteração em `go.mod` e recompila. Em um projeto criado com uma versão mais antiga de `wails3`, ele monitora apenas arquivos Go; portanto, salve `main.go` novamente. O aplicativo será iniciado com uma lista vazia. Adicione uma nota, feche a janela e execute-o novamente; a nota continuará lá.

Compare com a etapa anterior. `save` e `remove` desapareceram, assim como os dados de exemplo. A struct é o esquema: `data.Open` cria a tabela ou adiciona o que for novo, sem nenhum SQL. `store.Rows` é uma lista dinâmica vinculada como qualquer propriedade, portanto a lista acompanha cada gravação. `store.Put` e `store.Delete` têm o formato aceito por `FormOf` e `With`, portanto se encaixam diretamente.

`data.OpenApp("notes")` mantém um `data.db` na pasta de configuração do usuário, não ao lado do aplicativo, que pode estar em um local no qual ele não tenha permissão para gravar. Ele usa SQLite em Go puro, portanto não adiciona nenhuma biblioteca C à compilação, e um projeto que nunca importa `pkg/data` não o inclui.

### Mudar a aparência

Há um único conjunto de widgets. Uma skin altera a aparência e o movimento deles, mas nunca o que fazem. A aparência pertence ao conteúdo, não à janela, portanto é uma opção de `window.Content`. Adicione `"github.com/wailsapp/wails/v3/pkg/fluidui/skins"` às importações e substitua `main` por isto:

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Todos os controles acompanham a alteração, pois um tema modifica os mesmos widgets em vez de substituí-los. Se um token estiver escrito incorretamente, o erro será informado junto com os nomes que você pode usar. A janela acompanha a aparência clara ou escura do sistema.

### Abrir uma segunda janela

Uma segunda janela é uma segunda chamada. Esta mostra quantas notas existem, usando a mesma lista dinâmica, portanto acompanha cada salvamento. O banco de dados passa para `main` para que ambas as janelas possam compartilhá-lo, e `OnShutdown` o fecha. No macOS, `app.Run` não retorna quando o aplicativo é encerrado, portanto um `defer` em `main` talvez nunca seja executado. Os salvamentos em andamento já terminaram quando `OnShutdown` é executado. Substitua `main.go` por isto:

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func stats(rows fluidui.Ref[[]Note]) fluidui.Element {
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	return fluidui.Text("").BindText(count).FontSize(24).Weight(600).Padding(24)
}

func main() {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:       "Notes",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() { db.Close() },
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(func() fluidui.Element { return notes(store, rows) }),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Name: "stats", Title: "Stats", Width: 260, Height: 120,
		Content: window.Content(func() fluidui.Element { return stats(rows) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

As duas janelas são abertas no centro da tela, com a última criada por cima; portanto, mova Stats para o lado. Salve uma nota em uma janela e a contagem mudará na outra. Cada janela tem seus próprios widgets, e um valor vinculado em ambas continua sendo um único valor.

`NewFluidUIWindow` funciona a qualquer momento, portanto o `Do` de um botão também pode abrir uma janela. Em vez de `Width` e `Height`, uma janela pequena como esta pode definir `SizeToContent: true` e será aberta com o tamanho do conteúdo exibido. Um `Width` fornecido por você permanece fixo, e a altura é calculada; assim, o texto de `fluidui.Text` ou `fluidui.NewTypography` quebra linha nesse ponto, a menos que `.Truncate()` o mantenha em uma única linha. O valor retornado é uma janela do Wails, portanto `SetTitle`, `Close` e o restante da API de janelas estão disponíveis, e `app.Window.GetByName("stats")` a encontra. As opções têm os mesmos nomes usados em uma janela web, como `MinWidth`, `X`, `Frameless` e `Mac`, e uma janela web pode coexistir no mesmo aplicativo com essas janelas por meio de `app.Window.NewWithOptions`.

Este é um aplicativo Wails comum, portanto o restante do Wails também está disponível. Um menu é definido em `app.Menu.Set`, com `UseApplicationMenu: true` em uma janela que o exibe no Windows e no Linux. Um serviço é definido em `application.Options`, e os eventos passam por `app.Event`, da mesma forma que nos demais tutoriais.

### Ver pelo terminal

Interrompa `wails3 dev` com Ctrl+C. Um agente verifica o próprio trabalho desta forma, e você também pode fazer isso:

```bash
wails3 shot --out notes.png
wails3 shot --dark --width 800 --height 600 --out dark.png
```

`wails3 shot` compila e executa o projeto, renderiza a primeira janela em uma janela fora da área visível da tela e encerra. Um erro de compilação é retornado como texto. `go doc` é a referência e abrange todos os widgets:

```bash
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/data Store
```

O `AGENTS.md` do projeto ensina as mesmas coisas a um agente, portanto você pode pedir uma alteração, como "adicione uma contagem de palavras abaixo da nota". Para permitir que ele também controle o aplicativo em execução, inicie-o com um endereço:

@tabs{sync-key="platform"}
[macOS]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
No PowerShell:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

Isso disponibiliza o [MCP](https://modelcontextprotocol.io) em `http://127.0.0.1:8765/mcp`, com ferramentas para listar todos os widgets, clicar, digitar, capturar uma imagem da tela e ler o que aconteceu. Ele permanece desativado, a menos que você defina o endereço, e um aplicativo compilado não pode disponibilizá-lo de forma alguma.

### Execute-o em um telefone

O mesmo arquivo é executado no iOS e no Android. Duas coisas são diferentes em um celular: a tela é estreita, e o celular mostra apenas a primeira janela de um aplicativo; por isso, Stats não aparece.

A lista tem 280 pixels de largura e o formulário ocupa o espaço restante, o que, em um telefone, deixa o formulário quase sem espaço. Em vez disso, permita que a linha seja quebrada. `Basis` é a largura desejada por uma parte, `Grow` é a proporção dela no espaço restante e `Wrap` move para uma linha própria uma parte que não cabe. Em uma janela larga, a lista e o formulário continuam lado a lado como antes; em um telefone, a lista fica acima do formulário. Substitua a função `notes` por esta:

<!-- compile: phone -->
```go
func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Basis(fluidui.Px(280)).Grow(1).Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Basis(fluidui.Px(320)).Grow(2).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Basis(fluidui.Px(320)).Grow(2).Padding(24),
	).Wrap()
}
```

Quatro coisas mudaram: `.Width(fluidui.Px(280)).NoShrink()` na lista agora é `.Basis(fluidui.Px(280)).Grow(1)`, o texto e o formulário usam `.Basis(fluidui.Px(320)).Grow(2)` no lugar de `.Grow(1)`, e a linha termina com `.Wrap()`. Execute `wails3 dev` e estreite a janela; o formulário será movido para baixo da lista.

Para instalá-lo em um telefone, instale o que está listado em [Telefones e tablets](/experimental/fluidui/mobile/#what-you-need): o Xcode em um Mac para um iPhone e o Android SDK com o respectivo NDK para Android. Em seguida, no projeto:

```bash
# The iOS Simulator
wails3 run --target ios/arm64
# The Android Emulator on a Mac with Apple silicon, or an Android phone (not yet tried)
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

Cada comando compila o aplicativo, instala-o e o inicia. As notas ficam armazenadas no telefone, no armazenamento próprio do aplicativo.

O Android Emulator em um PC executa o Android x86_64, que interrompe um aplicativo quando ele faz algumas das chamadas de sistema antigas que o x86_64 manteve em vez das mais recentes; o SQLite usado por `data` faz essas chamadas. Até que isso seja corrigido no projeto upstream, aponte o projeto para uma cópia com a correção antes de executar `android/amd64`:

```bash
go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1
go mod tidy
```

Um telefone e o emulador em um Mac com Apple silicon executam o Android arm64 e não precisam de nada disso.

@video{src="/assets/videos/notes-phones-av1.mp4, /assets/videos/notes-phones-h264.mp4" poster="/assets/videos/notes-phones-poster.webp" title="O aplicativo de notas no Simulador do iOS e no Emulador do Android: duas notas são adicionadas e abertas, e uma delas é excluída" width="1248" height="1320"}

@image{light="/assets/tutorials/notes-fluidui/phones-light.webp" dark="/assets/tutorials/notes-fluidui/phones-dark.webp" alt="O aplicativo de notas no Simulador do iOS e no Emulador do Android, com duas notas na lista acima do formulário, que mostra a primeira delas"}

Em um iPhone, toque em uma área vazia da tela para ocultar o teclado; o teclado do Android tem uma tecla para isso. `wails3 shot` e o endereço MCP são para o desktop: uma compilação para telefone não inclui nenhum dos dois.

### Compilar e entregar

```bash
wails3 build
wails3 package
```

`wails3 build` coloca o aplicativo em `bin/`, sem precisar de nenhum outro arquivo. `wails3 package` adiciona o que você entrega a outra pessoa: um `.dmg` no macOS; um instalador no Windows, que não exige nenhuma outra instalação; e pacotes `.deb`, `.rpm`, Arch e AppImage no Linux, todos em `bin/`. Ele cria o que `wails.yaml` lista em `formats` e ignora, informando o motivo, qualquer item que não possa ser criado neste computador.

Abra o aplicativo empacotado pelo gerenciador de arquivos, adicione uma nota, feche-o e abra-o novamente.

@end

## Se algo der errado

| O que você vê | O que significa |
| --- | --- |
| `invalid remote git URL` de `wails3 init` | Seu `wails3` não reconhece `fluid-starter`, portanto é uma cópia mais antiga. Verifique `wails3 version` |
| `wails3` exibe a ajuda e não faz nada | É a mesma cópia mais antiga, que não reconhece o comando |
| `no required module provides package` ou `missing go.sum entry` para `pkg/data` | Execute `go mod tidy` no projeto. A linha `go get` sugerida pelo Go não é o que você precisa aqui |
| O aplicativo abre e fecha imediatamente no Emulador do Android, e o log exibe `hardware GPU required` | O emulador está renderizando por software. Inicie-o usando a GPU do seu computador: `emulator -avd <name> -gpu host` |
| `requires an Android NDK` de `wails3 run` | Instale o NDK, conforme mostrado em [Telefones e tablets](/experimental/fluidui/mobile/#android-tools), e defina `ANDROID_HOME` |
| O aplicativo se recusa a iniciar e menciona a renderização | Este computador não tem uma GPU que o toolkit possa usar. No Windows ou Linux, defina `WAILS_FLUIDUI_SOFTWARE=1` para executá-lo uma vez; o macOS requer uma GPU |

## Próximas etapas

- [Como o FluidUI funciona](/experimental/fluidui/how-it-works/) explica os conceitos usados neste tutorial, e os guias seguintes se aprofundam em cada um deles
- Execute `wails3 docs` para abrir o site da documentação no navegador
- O [guia do Windows](/experimental/fluidui/windows/) aborda menus, caixas de diálogo e a bandeja do sistema, que funcionam da mesma forma que em qualquer aplicativo Wails
- O Constructor, o editor visual, cria os mesmos widgets por meio de arrastar e soltar: execute `wails3 constructor`
- [Conte-nos o que você encontrou](https://github.com/wailsapp/wails/discussions/categories/experiments), inclusive qualquer ponto em que este tutorial tenha deixado você na dúvida
