---
title: "表格"
description: "表格以对齐的列呈现少量数据行，最多为1,000行。它会随数据行增多而扩展；当各列的总宽度超过可用空间时，可以横向滚动。当用户需要排序、搜索或分页，或者数据行较多时，请使用数据表格。"
slug: "experimental/fluidui/reference/components/table"
sourcePath: "experimental/fluidui/reference/components/table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/table-dark.webp?theme=dark" alt="包含四张发票的表格，设有“发票”“客户”“状态”和“金额”列，金额右对齐" width="805" height="283">
<img src="/assets/fluidui/reference/table-light.webp?theme=light" alt="包含四张发票的表格，设有“发票”“客户”“状态”和“金额”列，金额右对齐" width="805" height="283">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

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

NewTable 是一个纯文本表格。Options.ID 会被 id 替换。使用 Into 访问其\*Table。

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

TableOptions 是 Renderer.Table 对应的保留模式实现。表格会自然增长；当各列的最小宽度之和超过视口时，可横向滚动。普通表格最多支持1000行；DataTable 会对更大的数据集进行分页。

### TableColumn

```go
type TableColumn struct {
	Label string
	Width float64
	Right bool
}
```

TableColumn 的宽度以逻辑像素为单位指定。可以在滚动区域的 CustomKind 控件内绘制 Table，以支持横向和纵向滚动。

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

#### 方法

```go
func (t *Table) Root() *Widget
```

```go
func (t *Table) SetRows(rows [][]string) error
```


要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTable`，并使用上面的任意名称。
