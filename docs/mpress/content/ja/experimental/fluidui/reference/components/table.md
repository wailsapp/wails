---
title: "テーブル"
description: "テーブルは、最大 1,000 の少数の行を、整列した列に配置します。行数に合わせて高さが増し、列の幅が表示領域を超える場合は横方向にスクロールします。ユーザーが並べ替え、検索、ページ切り替えを行う必要がある場合や、行数が多い場合は、データテーブルを使用してください。"
slug: "experimental/fluidui/reference/components/table"
sourcePath: "experimental/fluidui/reference/components/table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/table-dark.webp?theme=dark" alt="請求書、顧客、ステータス、金額の各列を持ち、金額が右揃えで表示された4件の請求書のテーブル" width="805" height="283">
<img src="/assets/fluidui/reference/table-light.webp?theme=light" alt="請求書、顧客、ステータス、金額の各列を持ち、金額が右揃えで表示された4件の請求書のテーブル" width="805" height="283">
</figure>

## 例

上の図を描画したコードを示します。このコードは `Element` を返すため、ウィンドウのツリーがこれを受け取れる任意の場所に配置できます。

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

NewTable はプレーンテキストのテーブルです。Options.ID は id に置き換えられます。対応する \*Table にアクセスするには、Into を使用します。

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

TableOptions は Renderer.Table に対応する保持型の API です。テーブルは内容に応じて自然に拡張され、各列の最小幅の合計がビューポートを超えると横方向にスクロールします。プレーンテーブルは最大 1000 行をサポートし、それより大きなデータセットは DataTable でページ分割されます。

### TableColumn

```go
type TableColumn struct {
	Label string
	Width float64
	Right bool
}
```

TableColumn の幅は論理ピクセル単位で指定します。Table は、横方向と縦方向にスクロールできるよう、スクロール領域の CustomKind ウィジェット内に描画できます。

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

#### メソッド

```go
func (t *Table) Root() *Widget
```

```go
func (t *Table) SetRows(rows [][]string) error
```


ターミナルでこの API を読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTable` を実行します。
