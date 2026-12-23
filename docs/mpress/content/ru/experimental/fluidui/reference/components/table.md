---
title: "Таблица"
description: "Таблица отображает небольшой набор строк, не более 1,000, в выровненных столбцах. Она увеличивается по высоте, чтобы вместить все строки, и прокручивается по горизонтали, если столбцы шире доступного пространства. Используйте таблицу данных, если пользователю нужны сортировка, поиск или постраничная навигация либо если строк больше."
slug: "experimental/fluidui/reference/components/table"
sourcePath: "experimental/fluidui/reference/components/table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/table-dark.webp?theme=dark" alt="Таблица из четырёх счетов со столбцами «Счёт», «Клиент», «Статус» и «Сумма»; суммы выровнены по правому краю" width="805" height="283">
<img src="/assets/fluidui/reference/table-light.webp?theme=light" alt="Таблица из четырёх счетов со столбцами «Счёт», «Клиент», «Статус» и «Сумма»; суммы выровнены по правому краю" width="805" height="283">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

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

NewTable — простая текстовая таблица. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к её \*Table.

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

TableOptions — сохраняемый аналог Renderer.Table. Таблица увеличивается естественным образом и прокручивается по горизонтали, когда суммарная минимальная ширина её столбцов превышает ширину области просмотра. Простые таблицы поддерживают до 1000 строк; DataTable разбивает более крупные наборы данных на страницы.

### TableColumn

```go
type TableColumn struct {
	Label string
	Width float64
	Right bool
}
```

Ширина столбцов TableColumn задаётся в логических пикселях. Для горизонтальной и вертикальной прокрутки Table можно отрисовать внутри виджета CustomKind области прокрутки.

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

#### Методы

```go
func (t *Table) Root() *Widget
```

```go
func (t *Table) SetRows(rows [][]string) error
```


Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTable`, указав любое из приведённых выше имён.
