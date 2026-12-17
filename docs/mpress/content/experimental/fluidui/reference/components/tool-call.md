---
title: "Tool call"
description: "A tool call is one row of an agent's work: the tool's name, a one-line summary and a status. Opening it shows the input and the output, coloured for JSON, a diff or code."
slug: "experimental/fluidui/reference/components/tool-call"
sourcePath: "experimental/fluidui/reference/components/tool-call.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tool-call-dark.webp?theme=dark" alt="Four tool call rows: a finished Read, an open Edit with a coloured diff, a running Bash row and a failed Bash row" width="828" height="488">
<img src="/assets/fluidui/reference/tool-call-light.webp?theme=light" alt="Four tool call rows: a finished Read, an open Edit with a coloured diff, a running Bash row and a failed Bash row" width="828" height="488">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func toolCallExample() fluidui.Element {
	return fluidui.NewFlex("tools", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewToolCall("read", fluidui.ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: fluidui.ToolCallSucceeded}),
		fluidui.NewToolCall("edit", fluidui.ToolCallProps{
			Name: "Edit", Summary: "config.go, +2 -1", Status: fluidui.ToolCallSucceeded, Open: true,
			Output:         "@@ -10,3 +10,4 @@\n-\tcfg, err := load(path)\n+\tcfg := defaults()\n+\terr := load(path, &cfg)\n \treturn cfg, err",
			OutputLanguage: syntax.Diff,
		}),
		fluidui.NewToolCall("test", fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning}),
		fluidui.NewToolCall("vet", fluidui.ToolCallProps{Name: "Bash", Summary: "go vet ./...", Status: fluidui.ToolCallFailed}))
}
```

## API

### NewToolCall

```go
func NewToolCall(id string, props ToolCallProps) Element
```

NewToolCall is a row for one tool call of an agent. Closed, it is one line: a spinner while the call runs and a check or a cross once it has succeeded or failed, the tool's name in monospace, the summary, muted, and a chevron. Pointer, Enter and Space open it, to show Input and Output in read-only monospace blocks that scroll beyond a bounded height. A failed call's output is framed in the destructive colour. BindOpen opens and closes it, and BindEnabled disables its row. Use Into to reach its \*ToolCall:

	var call *fluidui.ToolCall
	fluidui.NewToolCall("call-1", fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...",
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

ToolCallProps configures a ToolCall. Name is the tool, such as Bash or Edit, and is required. Summary is one line about this call, such as the command or the file, cut short to fit. Input and Output are shown when the row is open, each only when it has text, highlighted in InputLanguage and OutputLanguage: syntax.JSON for arguments, syntax.Diff for an edit. Open starts the row open. OnOpenChange is called when the user opens or closes it. Quiet drops the card from a closed row, leaving the line and its hover, for timelines with many calls; an open row is framed either way.

### ToolCallStatus

```go
type ToolCallStatus string
```

ToolCallStatus is where an agent's tool call has got to.

```go
const (
	ToolCallRunning   ToolCallStatus = "running"
	ToolCallSucceeded ToolCallStatus = "succeeded"
	ToolCallFailed    ToolCallStatus = "failed"
)
```

The empty status is ToolCallRunning: a call is running until it reports.

### ToolCall

```go
type ToolCall struct {
	// contains filtered or unexported fields
}
```

ToolCall is one tool call in an agent's timeline: a compact row that opens to show what went in and what came out.

#### Methods

```go
func (c *ToolCall) Open() bool
```

Open reports whether the row is open.

```go
func (c *ToolCall) Output() string
```

Output returns the call's output.

```go
func (c *ToolCall) Root() *Widget
```

Root returns the row's collapsible widget.

```go
func (c *ToolCall) SetOpen(open bool)
```

SetOpen opens or closes the row, as the user would, so OnOpenChange is called.

```go
func (c *ToolCall) SetOutput(output string)
```

SetOutput replaces the output, which appears once it has text, as a result streams in. It keeps the reader's scroll position.

```go
func (c *ToolCall) SetStatus(status ToolCallStatus)
```

SetStatus changes the status icon and the accessible name. An unknown status is ignored.

```go
func (c *ToolCall) SetSummary(summary string)
```

SetSummary replaces the one-line summary, such as "3 files changed" once a call is done.

```go
func (c *ToolCall) Status() ToolCallStatus
```

Status returns where the call has got to.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToolCall`, with any name above.
