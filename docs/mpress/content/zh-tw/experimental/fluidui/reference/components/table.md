---
title: "表格"
description: "表格會將少量資料列（最多 1,000 列）排列在對齊的欄中。它會隨資料列增加而延伸；當欄的總寬度超出可用空間時，則可橫向捲動。當使用者需要排序、搜尋或分頁，或資料列數量更多時，請使用資料表。"
slug: "experimental/fluidui/reference/components/table"
sourcePath: "experimental/fluidui/reference/components/table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/table-dark.webp?theme=dark" alt="包含四張發票的表格，設有「發票」、「客戶」、「狀態」和「金額」欄，金額靠右對齊" width="805" height="283">
<img src="/assets/fluidui/reference/table-light.webp?theme=light" alt="包含四張發票的表格，設有「發票」、「客戶」、「狀態」和「金額」欄，金額靠右對齊" width="805" height="283">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，可放在視窗樹中任何接受此型別的位置。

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

NewTable 是純文字表格。Options.ID 會由 id 取代。使用 Into 可存取其\*Table。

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

TableOptions 是 Renderer.Table 對應的保留模式版本。表格會自然展開；當各欄的最小寬度總和超出檢視區時，可水平捲動。純文字表格最多支援1000列；DataTable 會對較大的資料集進行分頁。

### TableColumn

```go
type TableColumn struct {
	Label string
	Width float64
	Right bool
}
```

TableColumn 的寬度以邏輯像素指定。Table 可繪製在捲動區域的 CustomKind 小工具內，以支援水平及垂直捲動。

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


若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTable`，並指定上述任一名稱。
