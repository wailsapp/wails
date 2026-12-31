---
title: "工具呼叫"
description: "工具呼叫是代理程式工作中的一列，包含工具名稱、單行摘要和狀態。展開後會顯示輸入與輸出，並依 JSON、差異或程式碼套用色彩標示。"
slug: "experimental/fluidui/reference/components/tool-call"
sourcePath: "experimental/fluidui/reference/components/tool-call.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tool-call-dark.webp?theme=dark" alt="四個工具呼叫列：已完成的 Read、已展開且顯示彩色差異的 Edit、執行中的 Bash 列，以及失敗的 Bash 列" width="828" height="488">
<img src="/assets/fluidui/reference/tool-call-light.webp?theme=light" alt="四個工具呼叫列：已完成的 Read、已展開且顯示彩色差異的 Edit、執行中的 Bash 列，以及失敗的 Bash 列" width="828" height="488">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹狀結構中任何接受該項目的位置。

```go
func toolCallExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: fluidui.ToolCallSucceeded}),
		fluidui.NewToolCall(fluidui.ToolCallProps{
			Name: "Edit", Summary: "config.go, +2 -1", Status: fluidui.ToolCallSucceeded, Open: true,
			Output:         "@@ -10,3 +10,4 @@\n-\tcfg, err := load(path)\n+\tcfg := defaults()\n+\terr := load(path, &cfg)\n \treturn cfg, err",
			OutputLanguage: syntax.Diff,
		}).ID("edit"),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning}),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go vet ./...", Status: fluidui.ToolCallFailed}))
}
```

## API

### NewToolCall

```go
func NewToolCall(props ToolCallProps) Element
```

NewToolCall 是代理程式單次工具呼叫的一列。收合時只顯示一行：呼叫執行期間顯示旋轉圖示，成功或失敗後顯示勾號或叉號，接著以等寬字型顯示工具名稱、以弱化樣式顯示摘要，最後顯示 V 形符號。使用指標、Enter 或 Space 可將其展開，以唯讀等寬字型區塊顯示 Input 和 Output；內容超過限定高度時可捲動。失敗呼叫的輸出會以破壞性操作色彩加框。BindOpen 可將其展開或收合，BindEnabled 可停用該列。使用 Into 可存取其\*ToolCall：

	var call *fluidui.ToolCall
	fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...",
		Input: `{"command": "go test ./..."}`, InputLanguage: syntax.JSON}).Into(&call)
	// when the result arrives
	call.SetOutput(result)
	call.SetStatus(fluidui.ToolCallSucceeded)

### ToolCallProps

```go
type ToolCallProps struct {
	Name, Summary                 string
	Status                        ToolCallStatus
	Input, Output                 string
	InputLanguage, OutputLanguage syntax.Language
	Open, Quiet                   bool
	OnOpenChange                  func(bool)
}
```

ToolCallProps 用於設定 ToolCall。Name 是工具名稱（例如 Bash 或 Edit），且為必填。Summary 是此呼叫的單行說明，例如命令或檔案，過長時會截短以符合可用空間。展開該列時會顯示 Input 和 Output，兩者都只會在有文字時顯示，並分別依 InputLanguage 和 OutputLanguage 套用語法醒目提示：引數使用 syntax.JSON，編輯內容使用 syntax.Diff。Open 會讓該列在初始時展開。使用者展開或收合該列時，會呼叫 OnOpenChange。Quiet 會移除收合列的卡片，只保留該行及其游標停留效果，適用於包含許多呼叫的時間軸；無論是否設定 Quiet，展開的列都會加框。

### ToolCallStatus

```go
type ToolCallStatus string
```

ToolCallStatus 表示代理程式工具呼叫目前進行到哪個狀態。

```go
const (
	ToolCallRunning   ToolCallStatus = "running"
	ToolCallSucceeded ToolCallStatus = "succeeded"
	ToolCallFailed    ToolCallStatus = "failed"
)
```

空白狀態為 ToolCallRunning：呼叫在回報結果之前都處於執行中。

### ToolCall

```go
type ToolCall struct {
	// contains filtered or unexported fields
}
```

ToolCall 代表代理程式時間軸中的一次工具呼叫：這是一個精簡列，展開後會顯示輸入與輸出內容。

#### 方法

```go
func (c *ToolCall) Open() bool
```

Open 回報該列是否已展開。

```go
func (c *ToolCall) Output() string
```

Output 傳回呼叫的輸出。

```go
func (c *ToolCall) Root() *Widget
```

Root 傳回該列的可收合小工具。

```go
func (c *ToolCall) SetOpen(open bool)
```

SetOpen 會像使用者操作一樣展開或收合該列，因此會呼叫 OnOpenChange。

```go
func (c *ToolCall) SetOutput(output string)
```

SetOutput 會在結果串流傳入時取代輸出；輸出有文字後便會顯示。此方法會保留讀者的捲動位置。

```go
func (c *ToolCall) SetStatus(status ToolCallStatus)
```

SetStatus 會變更狀態圖示和無障礙名稱。未知的狀態會被忽略。

```go
func (c *ToolCall) SetSummary(summary string)
```

SetSummary 會取代單行摘要，例如呼叫完成後顯示「已變更3個檔案」。

```go
func (c *ToolCall) Status() ToolCallStatus
```

Status 傳回呼叫目前進行到哪個狀態。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToolCall`，並使用上述任一名稱。
