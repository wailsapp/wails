---
title: "Tabela"
description: "Uma tabela organiza um pequeno conjunto de linhas, no máximo 1,000, em colunas alinhadas. Ela aumenta de tamanho para acomodar as linhas e permite rolagem horizontal quando as colunas são mais largas que o espaço disponível. Use uma tabela de dados quando o usuário precisar ordenar, pesquisar ou paginar os dados, ou quando houver mais linhas."
slug: "experimental/fluidui/reference/components/table"
sourcePath: "experimental/fluidui/reference/components/table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/table-dark.webp?theme=dark" alt="Uma tabela com quatro faturas e as colunas Fatura, Cliente, Status e Valor, com os valores alinhados à direita" width="805" height="283">
<img src="/assets/fluidui/reference/table-light.webp?theme=light" alt="Uma tabela com quatro faturas e as colunas Fatura, Cliente, Status e Valor, com os valores alinhados à direita" width="805" height="283">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func tableExample() fluidui.Element {
	return fluidui.NewTable(fluidui.TableOptions{
		Columns: []fluidui.TableColumn{
			{Label: "Invoice", Width: 110},
			{Label: "Customer", Width: 190},
			{Label: "Status", Width: 100},
			{Label: "Amount", Width: 100, Right: true},
		},
		Rows: [][]string{
			{"INV-1041", "Northwind Traders", "Paid", "$1,250.00"},
			{"INV-1042", "Contoso Ltd", "Pending", "$480.00"},
			{"INV-1043", "Fabrikam", "Paid", "$3,900.00"},
			{"INV-1044", "Adventure Works", "Overdue", "$215.50"},
		},
	})
}
```

## API

### NewTable

```go
func NewTable(options TableOptions) Element
```

NewTable é uma tabela simples de texto. Options.ID é substituído por id. Use Into para acessar sua Table \*.

### TableOptions

```go
type TableOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Columns    []TableColumn
	Rows       [][]string
}
```

TableOptions é a contraparte em modo retido de Renderer.Table. A tabela cresce naturalmente e rola horizontalmente quando as larguras mínimas das colunas excedem a viewport. Tabelas simples comportam até 1000 linhas; DataTable pagina conjuntos de dados maiores.

### TableColumn

```go
type TableColumn struct {
	Label string
	Width float64
	Right bool
}
```

As larguras de TableColumn são fornecidas em pixels lógicos. Table pode ser desenhada dentro do widget CustomKind de uma área de rolagem para permitir rolagem horizontal e vertical.

### UI.AddTable

```go
func (ui *UI) AddTable(options TableOptions) (*Table, error)
```

### Table

```go
type Table struct {
	// contains filtered or unexported fields
}
```

#### Métodos

```go
func (t *Table) Root() *Widget
```

```go
func (t *Table) SetRows(rows [][]string) error
```


Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTable` com qualquer um dos nomes acima.
