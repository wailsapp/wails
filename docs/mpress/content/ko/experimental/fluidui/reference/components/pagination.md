---
title: "페이지 매김"
description: "페이지 매김을 사용하면 번호가 지정된 페이지를 통해 긴 목록을 한 번에 한 페이지씩 탐색할 수 있습니다. 페이지 번호는 1부터 시작합니다."
slug: "experimental/fluidui/reference/components/pagination"
sourcePath: "experimental/fluidui/reference/components/pagination.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pagination-dark.webp?theme=dark" alt="1부터 12까지의 페이지 번호가 한 줄로 표시되고, 4페이지는 현재 페이지임을 나타내는 테두리로 강조되어 있으며, 그 아래에는 전체 12페이지 중 4페이지라는 문구가 표시됨" width="704" height="147">
<img src="/assets/fluidui/reference/pagination-light.webp?theme=light" alt="1부터 12까지의 페이지 번호가 한 줄로 표시되고, 4페이지는 현재 페이지임을 나타내는 테두리로 강조되어 있으며, 그 아래에는 전체 12페이지 중 4페이지라는 문구가 표시됨" width="704" height="147">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면
어디든 넣을 수 있습니다.

```go
func paginationExample() fluidui.Element {
	status := fluidui.NewText("Page 4 of 12", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewPagination(fluidui.PaginationProps{
			Pages: 12,
			Page:  4,
			OnChange: func(page int) {
				status.Widget.Text = fmt.Sprintf("Page %d of 12", page)
			},
		}),
		status)
}
```

## API

### NewPagination

```go
func NewPagination(props PaginationProps) Element
```

### PaginationProps

```go
type PaginationProps struct {
	Pages, Page int
	OnChange    func(int)
}
```

PaginationProps는 1부터 시작하는 페이지 번호를 사용합니다. Page가 0이면 1페이지를 선택합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPagination`을 실행하세요.
