---
title: "테이블"
description: "테이블은 최대 1,000개의 소규모 행 집합을 정렬된 열에 배치합니다. 행 수에 맞게 커지며, 열 너비가 사용 가능한 공간보다 넓으면 가로로 스크롤됩니다. 사용자가 정렬, 검색 또는 페이지 이동을 해야 하거나 행이 더 많을 때는 데이터 테이블을 사용하세요."
slug: "experimental/fluidui/reference/components/table"
sourcePath: "experimental/fluidui/reference/components/table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/table-dark.webp?theme=dark" alt="Invoice, Customer, Status, Amount 열로 구성되고 금액이 오른쪽 정렬된 4개의 송장 테이블" width="805" height="283">
<img src="/assets/fluidui/reference/table-light.webp?theme=light" alt="Invoice, Customer, Status, Amount 열로 구성되고 금액이 오른쪽 정렬된 4개의 송장 테이블" width="805" height="283">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디든 넣을 수 있습니다.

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

NewTable은 일반 텍스트 테이블입니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*Table에 접근하세요.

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

TableOptions는 Renderer.Table에 대응하는 유지형 API입니다. 테이블은 자연스럽게 커지며, 열의 최소 너비 합계가 뷰포트를 초과하면 가로로 스크롤됩니다. 일반 테이블은 최대 1000개의 행을 지원하며, DataTable은 더 큰 데이터 세트를 페이지로 나눕니다.

### TableColumn

```go
type TableColumn struct {
	Label string
	Width float64
	Right bool
}
```

TableColumn의 너비는 논리 픽셀 단위로 지정합니다. 가로 및 세로 스크롤을 사용하려면 스크롤 영역의 CustomKind 위젯 내부에 Table을 그릴 수 있습니다.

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

#### 메서드

```go
func (t *Table) Root() *Widget
```

```go
func (t *Table) SetRows(rows [][]string) error
```


터미널에서 이 API를 확인하려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTable`을 실행하세요.
