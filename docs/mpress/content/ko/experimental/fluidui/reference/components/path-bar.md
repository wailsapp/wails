---
title: "경로 표시줄"
description: "경로 표시줄은 파일 관리자에 있는 것처럼 파일 경로나 기타 깊은 위치를 단계별로 보여 줍니다. 경로가 표시 공간보다 길어도 끝부분이 보이도록 유지하며, 각 단계를 선택할 수 있습니다."
slug: "experimental/fluidui/reference/components/path-bar"
sourcePath: "experimental/fluidui/reference/components/path-bar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/path-bar-dark.webp?theme=dark" alt="Home, Projects, website, assets, images의 다섯 단계가 펼침표로 구분되어 있고 마지막 단계가 강조된 경로 표시줄. 그 아래에는 폴더를 클릭하라는 문구가 있음" width="505" height="122">
<img src="/assets/fluidui/reference/path-bar-light.webp?theme=light" alt="Home, Projects, website, assets, images의 다섯 단계가 펼침표로 구분되어 있고 마지막 단계가 강조된 경로 표시줄. 그 아래에는 폴더를 클릭하라는 문구가 있음" width="505" height="122">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 넣을 수 있습니다.

```go
func pathBarExample() fluidui.Element {
	status := fluidui.NewText("Click a folder", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPathBar(&fluidui.PathBar{
			Items: []fluidui.PathStep{
				{ID: "home", Text: "Home"},
				{ID: "projects", Text: "Projects"},
				{ID: "website", Text: "website"},
				{ID: "assets", Text: "assets"},
				{ID: "images", Text: "images"},
			},
			Active:   "images",
			OnSelect: func(id string) { status.Widget.Text = "Open " + id },
		}),
		status)
}
```

## API

### NewPathBar

```go
func NewPathBar(b *PathBar) Element
```

NewPathBar는 Tab 정지점 하나를 제공합니다. 왼쪽/오른쪽 및 Home/End 키로 키보드 커서를 이동하고, Enter/Space 키로 OnSelect를 통해 활성화합니다. 또한 각 단계는 네이티브 접근성 포커스 및 활성화 동작을 제공합니다.

### PathBar

```go
type PathBar struct {
	Items    []PathStep
	Active   string
	OnSelect func(id string)
	// contains filtered or unexported fields
}
```

PathBar는 경로 표시줄의 상태입니다. 애플리케이션은 Items와 Active를 제자리에서 변경한 다음 호스트를 무효화합니다. 경로가 너비보다 길어도 끝부분이 보이도록 유지합니다. 키보드 포커스를 받으면 포커스된 단계가 표시됩니다.

### PathStep

```go
type PathStep struct{ ID, Text string }
```

PathStep은 이동 경로의 한 단계입니다. ID는 논리적 단계를 식별하며 경로 내에서 고유해야 합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPathBar`을 실행하세요.
