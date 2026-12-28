---
title: "工作群組"
description: "工作群組會將一連串工具呼叫收合成一行，例如「已執行 2 個命令並讀取 2 個檔案」，展開後即可查看這些呼叫。工作執行期間，該行會顯示流光效果。"
slug: "experimental/fluidui/reference/components/work-group"
sourcePath: "experimental/fluidui/reference/components/work-group.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/work-group-dark.webp?theme=dark" alt="一個已收合的工作群組，顯示「已執行 2 個命令並讀取 2 個檔案」；下方是一個已展開且正在執行的群組，其中顯示已完成的 Read 和執行中的 go test" width="794" height="222">
<img src="/assets/fluidui/reference/work-group-light.webp?theme=light" alt="一個已收合的工作群組，顯示「已執行 2 個命令並讀取 2 個檔案」；下方是一個已展開且正在執行的群組，其中顯示已完成的 Read 和執行中的 go test" width="794" height="222">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受此類項目的位置。

```go
func workGroupExample() fluidui.Element {
	step := func(id, name, summary string) fluidui.Element {
		return fluidui.NewToolCall(fluidui.ToolCallProps{Name: name, Summary: summary, Status: fluidui.ToolCallSucceeded, Quiet: true}).ID(id)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Ran 2 commands and read 2 files"},
			step("d1", "Read", "config.go"), step("d2", "Read", "config_test.go"),
			step("d3", "Bash", "go test ./..."), step("d4", "Bash", "go vet ./...")),
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test ./...", Active: true, Open: true},
			step("l1", "Read", "main.go"),
			fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning, Quiet: true})))
}
```

## API

### NewWorkGroup

```go
func NewWorkGroup(props WorkGroupProps, entries ...Element) Element
```

NewWorkGroup 會將項目（例如 ToolCall 列等代理程式步驟）收合在單行摘要與 V 形圖示之下。使用指標、Enter 或 Space 即可展開並列出這些項目。只有一個項目的群組沒有內容可供收合，因此只會顯示該項目；第二個項目加入後，摘要行才會出現。代理程式工作時，Append 會加入項目。使用 Into 取得其\*WorkGroup：

	var work *fluidui.WorkGroup
	fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test", Active: true}, read, test).Into(&work)
	// when the run ends
	work.SetActive(false)
	work.SetSummary("Ran 1 command and read 1 file")

### WorkGroupProps

```go
type WorkGroupProps struct {
	Summary              string
	Active, Failed, Open bool
	OnOpenChange         func(bool)
}
```

WorkGroupProps 用於設定 WorkGroup。Summary 是代表已收合項目的文字行，例如完成後顯示「已執行 3 個命令並讀取 2 個檔案」；若為 Active，則顯示正在執行的步驟，例如「正在執行 go test」。Active 會讓流光效果掃過摘要。若群組最新的步驟失敗，Failed 會將摘要顯示為錯誤色彩。Open 會讓群組初始保持展開。使用者展開或收合群組時，會呼叫 OnOpenChange。

### WorkGroup

```go
type WorkGroup struct {
	// contains filtered or unexported fields
}
```

WorkGroup 會將代理程式的連續步驟（通常是 ToolCall 列）收合在一行低調的摘要之下，讓一長串作業讀起來就像幾個句子。

#### 方法

```go
func (g *WorkGroup) Active() bool
```

Active 回報群組是否顯示正在執行的工作。

```go
func (g *WorkGroup) Append(entries ...Element) error
```

代理程式執行更多步驟時，Append 會在群組末尾加入項目。

```go
func (g *WorkGroup) Len() int
```

Len 回報群組包含的項目數量。

```go
func (g *WorkGroup) Open() bool
```

Open 回報群組是否列出其項目。只有一個項目的群組一律會顯示該項目。

```go
func (g *WorkGroup) Root() *Widget
```

Root 傳回群組的可收合小工具。

```go
func (g *WorkGroup) SetActive(active bool)
```

SetActive 會啟動或停止摘要上的流光效果。非作用中的群組不會要求任何畫面格。

```go
func (g *WorkGroup) SetFailed(failed bool)
```

SetFailed 會將摘要顯示為錯誤色彩，或恢復原本的色彩。

```go
func (g *WorkGroup) SetOpen(open bool)
```

SetOpen 會像使用者操作一樣展開或收合群組，因此會呼叫 OnOpenChange。

```go
func (g *WorkGroup) SetSummary(summary string)
```

SetSummary 會取代摘要行。

```go
func (g *WorkGroup) Summary() string
```

Summary 傳回代表已收合項目的文字行。

若要在終端機中閱讀此 API，請以以上任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkGroup`。
