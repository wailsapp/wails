---
title: "Conectar views ao Go"
description: "Vincule uma view a propriedades e ações do Go, com formulários, listas e dados carregados na inicialização, combine Go e views e deixe o JSON para trás."
slug: "experimental/constructor/go"
sourcePath: "experimental/constructor/go.md"
---

As views nunca contêm lógica. Elas dão nomes ao estado e às ações do Go, e o Wails faz a conexão.

@image{light="/assets/constructor/events-light.webp" dark="/assets/constructor/events-dark.webp" alt="As propriedades do botão Salvar: seu rótulo, sua variante e seus vínculos, além do evento de clique, que chama preferences.save" expand}

## Adicionar uma propriedade e uma ação

Adicione um contador a `views/preferences.go`. Há dois novos campos na struct e um novo método abaixo dela:

```go
type Preferences struct {
	Name       fluidui.Property[string]
	Updates    fluidui.Property[bool]
	Appearance fluidui.Property[string]
	Status     fluidui.Property[string]
	Count      fluidui.Property[string]
	taps       int
}

// Tap counts presses of the Tap button.
func (p *Preferences) Tap() error {
	p.taps++
	p.Count.Set(fmt.Sprintf("Tapped %d times", p.taps))
	return nil
}
```

Os campos exportados são aqueles aos quais uma view pode se vincular; os não exportados ficam a seu critério. O `Get()` de uma propriedade a lê, e o `Set()` a altera; a view acompanha a mudança. Salve, e a execução regenerará os vínculos, recompilará e reiniciará.

### Usar os novos nomes na view

Os novos nomes agora estão disponíveis, inclusive no Constructor. Adicione estes dois nós à lista `children` da página em sua view, após o botão Salvar:

```json
{
  "id": "tap",
  "type": "button",
  "props": { "label": "Tap" },
  "events": { "click": "preferences.tap" }
},
{
  "id": "count",
  "type": "text",
  "props": { "text": "" },
  "bindings": { "text": { "source": "preferences.count", "mode": "oneWay" } }
}
```

`preferences.tap` significa o método `Tap` do tipo `Preferences`, e `preferences.count` significa seu campo `Count`. A alteração no Go foi o que exigiu uma compilação. A alteração posterior na view não exigiu.

## Formulários, listas e dados

### Formulários

Um formulário precisa de uma ação. Coloque os campos e botões em um `form` e conecte seu evento `submit`:

```json
{
  "id": "note",
  "type": "form",
  "props": { "reset": true },
  "events": { "submit": "notes.save" },
  "children": [
    {
      "id": "title",
      "type": "input",
      "props": { "label": "Title", "required": true },
      "bindings": {
        "value": { "source": "notes.title", "mode": "twoWay" },
        "error": { "source": "notes.titleError", "mode": "oneWay" }
      }
    },
    { "id": "save", "type": "button", "props": { "label": "Save" } }
  ]
}
```

`submit` é disparado ao pressionar Enter em um campo de uma linha e pelo último botão primário do formulário. Regras como `required`, `pattern`, `minlength` e `inputType` são executadas quando o usuário sai de um campo e ao enviar: um campo inválido mostra o motivo, e a ação não é executada. Na ação, defina a propriedade vinculada a `error` para mostrar sua própria mensagem em um campo. `reset` limpa o formulário após um envio bem-sucedido. O `AGENTS.md` de cada projeto contém a lista completa.

### Listas

Uma lista de registros é o `fluidui.List` de [Listas de registros](/experimental/fluidui/notes-app/#lists-of-records), escrito como uma view. Crie uma no Constructor, em um projeto baseado no modelo **Em branco** ou em qualquer outro:

1. Adicione uma **Lista** pela Biblioteca, clique nela com o botão direito e escolha **Vincular linhas (registros)…**.
2. Digite um nome como `notes` e pressione Enter. `views/home.go` recebe uma propriedade de linhas e, se ainda não existir, uma struct para elas:

   ```go
   type Home struct {
   	Message fluidui.Property[string]
   	Notes   fluidui.Property[[]Note]
   }

   // Note is one record. ID identifies it, so keep it unique and unchanging: a list
   // follows its rows, and finds the chosen one, by this and never by what they say.
   type Note struct {
   	ID    string
   	Title string
   }
   ```

   O nome da struct deriva do nome da propriedade. Se o projeto já tiver uma, o popover também oferecerá **Novas linhas de** cada struct. A lista é conectada na mesma etapa: `id` se torna sua chave de linha, e uma Row com um Text que exibe `{row.title}` se torna a linha que ela repete. Um único Desfazer remove tudo, inclusive o Go, a menos que você já tenha alterado a struct. A tela e a Visualização mostram três linhas de exemplo, e a primeira é a que deve ser editada.
3. Clique na lista com o botão direito, escolha **Vincular selecionado (o registro escolhido)…** e pressione Enter. Isso adiciona `Selected fluidui.Property[Note]`, onde o valor da linha escolhida é armazenado.
4. Adicione um campo a `Note`, e ele será oferecido em todos os locais onde puder ser usado. Clique com o botão direito em um controle da linha e escolha **Mostrar um campo da linha…** para usar `{row.title}` sem digitá-lo, ou use **Campo da linha** no Inspetor. Clique com o botão direito em um Input em outro local, e **Vincular valor…** oferecerá `home.selected.title`, que edita esse campo do registro escolhido.
5. **Ao clicar…** na lista cria uma ação que recebe a linha: `func (h *Home)
   Opened(row Note) error`. O mesmo vale para um botão na linha, que é como se adiciona a opção Excluir a uma linha.

#### Escolher uma chave de linha

**Chave da linha** no Inspetor permite escolher um dos campos da struct. O Constructor escolhe `id`; depois, `uuid` ou `guid`; em seguida, o campo próprio da struct, como `noteID`; depois, um campo terminado em `ID`; e, por fim, `key` ou `slug`. Se nenhum desses existir, ele não selecionará nada e informará isso; também não usará um título, pois isso faria duas notas com o mesmo título se tornarem uma única linha.

#### A lista em um arquivo de view

A mesma lista em um arquivo de view:

```json
{
  "id": "notes",
  "type": "list",
  "props": { "rowKey": "id" },
  "bindings": {
    "rows": { "source": "home.notes", "mode": "oneWay" },
    "selected": { "source": "home.selected", "mode": "twoWay" }
  },
  "events": { "click": "home.opened" },
  "children": [
    {
      "id": "row",
      "type": "row",
      "children": [{ "id": "title", "type": "text", "props": { "text": "{row.title}" } }]
    }
  ]
}
```

- O único filho é a linha. Para incluir mais de um controle nela, use um `row` ou um `card`.
- `{row.title}` em qualquer um de seus textos é o `Title` da linha, e `ID` é `{row.id}`. Uma linha é construída a partir de seu valor, portanto tem esses elementos e não tem `bindings`. A aplicação identifica um campo que a struct não possui ao carregar a view. `wails3 edit check` não consegue ver a struct, por isso só emite um aviso quando nenhuma linha de exemplo contém o campo.
- Uma linha escolhe sua aparência da mesma maneira: `"variant": "{row.tone}"` em um badge ou `"background": "{row.colour}"` em seu `style`. Um valor que o componente não aceita faz com que ele exiba o padrão, e o problema é relatado uma vez. Fora de uma linha, vincule `variant` ou `style.background` a uma propriedade de string.
- `rows` é unidirecional, e `selected` precisa de `rowKey`. Um campo de `selected` que seja um `string`, `bool`, `float64` ou `[]string` pode ser vinculado pelo nome, como `home.selected.title`.
- Uma ação que recebe uma struct recebe a linha, seja pelo `click` da lista, seja por um controle na linha. Em qualquer outro lugar, indique de onde vem seu valor usando `"with": { "click": "home.selected" }`.

#### Uma lista de texto simples

Uma lista que contém apenas texto ainda pode ser uma `fluidui.Property[[]string]`, com `items` para as linhas, `value` para uma `fluidui.Property[string]` que armazena o item escolhido e **Selecionável** ativado. O Constructor ativa Selecionável quando você vincula `value`. Os `items` em `props` são linhas de exemplo para a tela; a aplicação exibe a propriedade em seu lugar:

```json
{
  "id": "tags",
  "type": "list",
  "props": { "selectable": true, "items": ["Home", "Work"] },
  "bindings": {
    "items": { "source": "home.tags", "mode": "oneWay" },
    "value": { "source": "home.tag", "mode": "twoWay" }
  }
}
```

Uma linha de texto é identificada apenas pelo que diz. Duas linhas com o mesmo texto são uma única opção: `value` armazena o texto, portanto nada consegue determinar qual delas foi pressionada, e ambas são marcadas para indicar a seleção. Não use esse formato para nada que uma pessoa possa salvar ou excluir. Se duas linhas forem iguais, `wails3 edit check` emitirá um aviso sobre as linhas de exemplo; quando as linhas vierem do Go, uma execução de desenvolvimento imprimirá um aviso no terminal e no Console.

Definir `value` pelo Go move a marcação, assim como definir `selected`; limpá-lo remove qualquer seleção.

### Carregar dados quando a aplicação é iniciada

Clique com o botão direito na página e escolha **Ao carregar…**. Isso adiciona um método vazio ao tipo da sua view:

```go
// Load is an action home.view.json can call.
func (h *Home) Load() error {
	return nil
}
```

Preencha-o com o que deve ser carregado, como
`h.Notes.Set([]Note{{ID: "1", Title: "First note"}})`.

Ele é executado uma vez, fora da thread da interface, quando a view é aberta pela primeira vez. Salvar e recarregar a view não o executa novamente, assim como fechar e reabrir uma janela também não. Você também pode fazer isso em `main.go` antes de `LoadView`, que é como Settings chama `preferences.Open()`.

Armazene o que você salvar em `os.UserConfigDir()`, não ao lado da aplicação, que pode estar em um local sem permissão de escrita. `views/preferences.go` em Settings faz isso.

## Combinar Go e views

### Colocar Go dentro de uma view

Uma view pode conter Go. Adicione ao tipo da view um método que retorne um `fluidui.Element`:

```go
// Stamp is Go inside the view.
func (h *Home) Stamp() fluidui.Element {
	return fluidui.Button("Drawn by Go").Do(func() error {
		h.Message.Set("Pressed in Go")
		return nil
	})
}
```

Adicione um **Elemento Go** pela Biblioteca e escolha `home.stamp` para o **Slot** no Inspetor. O Constructor não executa seu código Go, portanto a tela e a Visualização mostram um espaço reservado com o texto `Go element · home.stamp`, enquanto a aplicação em execução mostra o botão. Em um arquivo de view, isso corresponde a um único nó:

```json
{ "id": "stamp", "type": "go-element", "props": { "slot": "home.stamp" } }
```

`views.Register` conecta o método para você. Para uma função que não pertence ao tipo da view, chame `bindings.Slot("home.stamp", build)` antes de `LoadView`.

### Colocar uma view dentro do Go

O Go também pode conter uma view. `Element` coloca uma view carregada em uma árvore criada por você; nela, a view adota o tema dos elementos ao redor, e seus vínculos e ações funcionam como em uma janela:

```go
home := &views.Home{}
bindings := view.NewBindings()
views.Register(bindings, home)
page, err := view.LoadView(views.Files, "home.view.json", bindings)
if err != nil {
	log.Fatal(err)
}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 760, Height: 640,
	Content: window.Content(func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.Button("From Go").Do(func() error {
				home.Message.Set("Set by the Go around it")
				return nil
			}),
			page.Element("home"),
		).Gap(12).Padding(12)
	}),
})
```

## Converter uma view em Go (ejetar)

Quando uma tela ficar grande demais para a respectiva view, escreva-a em Go uma única vez:

```sh
wails3 edit eject --view home.view.json
```

Isso gera `views/home_view.go` com `func HomeView(home *Home) fluidui.Element`, usando os construtores que você teria digitado. Uma lista de linhas é gerada como um `fluidui.List` com seus `Key`, `Select` e `OnRow`. O arquivo é seu: ele não tem cabeçalho de código gerado e nada o lê de volta; portanto, a conversão é unidirecional, e o comando de ejeção se recusa a sobrescrevê-lo. Exiba-o a partir de `main.go`:

```go
home := &views.Home{}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 560, Height: 620,
	Content: window.Content(func() fluidui.Element { return views.HomeView(home) }),
})
```

### O que não é transferido

O comando de ejeção informa o que não foi transferido, e cada item aparece como um `TODO` no código. O caso mais comum é um texto vinculado: uma view exibe o próprio texto até que a propriedade tenha um valor, enquanto o código Go exibe a propriedade; portanto, defina-a em Go. O Constructor não tem um botão para isso; execute o comando em um terminal.

Próximo: [Um aplicativo de notas baseado em um arquivo de dados](/experimental/constructor/notes-app/).
