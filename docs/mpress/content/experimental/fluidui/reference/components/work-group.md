---
title: "Work group"
description: "A work group folds a run of tool calls into one line, such as Ran 2 commands and read 2 files, and opens to show them. While the work is running the line shimmers."
slug: "experimental/fluidui/reference/components/work-group"
sourcePath: "experimental/fluidui/reference/components/work-group.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/work-group-dark.webp?theme=dark" alt="A folded work group reading Ran 2 commands and read 2 files, above an open running group that shows a finished Read and a running go test" width="794" height="222">
<img src="/assets/fluidui/reference/work-group-light.webp?theme=light" alt="A folded work group reading Ran 2 commands and read 2 files, above an open running group that shows a finished Read and a running go test" width="794" height="222">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func workGroupExample() fluidui.Element {
	step := func(id, name, summary string) fluidui.Element {
		return fluidui.NewToolCall(id, fluidui.ToolCallProps{Name: name, Summary: summary, Status: fluidui.ToolCallSucceeded, Quiet: true})
	}
	return fluidui.NewFlex("work", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewWorkGroup("done", fluidui.WorkGroupProps{Summary: "Ran 2 commands and read 2 files"},
			step("d1", "Read", "config.go"), step("d2", "Read", "config_test.go"),
			step("d3", "Bash", "go test ./..."), step("d4", "Bash", "go vet ./...")),
		fluidui.NewWorkGroup("live", fluidui.WorkGroupProps{Summary: "Running go test ./...", Active: true, Open: true},
			step("l1", "Read", "main.go"),
			fluidui.NewToolCall("l2", fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning, Quiet: true})))
}
```

## API

### NewWorkGroup

```go
func NewWorkGroup(id string, props WorkGroupProps, entries ...Element) Element
```

NewWorkGroup folds entries, an agent's steps such as ToolCall rows, under a one-line summary and a chevron. Pointer, Enter and Space open it to list them. A group of one entry has nothing to fold, so it shows just that entry; the summary line appears once a second entry arrives. Append adds entries as the agent works. Use Into to reach its \*WorkGroup:

	var work *fluidui.WorkGroup
	fluidui.NewWorkGroup("work-1", fluidui.WorkGroupProps{Summary: "Running go test", Active: true}, read, test).Into(&work)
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

WorkGroupProps configures a WorkGroup. Summary is the line that stands for the folded entries, such as "Ran 3 commands and read 2 files" once they are done, or the step under way, such as "Running go test", while Active. Active sweeps a shimmer across the summary. Failed colours it as an error, for a group whose latest step failed. Open starts it open. OnOpenChange is called when the user opens or closes it.

### WorkGroup

```go
type WorkGroup struct {
	// contains filtered or unexported fields
}
```

WorkGroup folds an agent's consecutive steps, usually ToolCall rows, under one quiet line, so a long run reads as a few sentences.

#### Methods

```go
func (g *WorkGroup) Active() bool
```

Active reports whether the group shows work under way.

```go
func (g *WorkGroup) Append(entries ...Element) error
```

Append adds entries at the end of the group, as an agent takes more steps.

```go
func (g *WorkGroup) Len() int
```

Len reports how many entries the group holds.

```go
func (g *WorkGroup) Open() bool
```

Open reports whether the group lists its entries. A group of one entry always shows it.

```go
func (g *WorkGroup) Root() *Widget
```

Root returns the group's collapsible widget.

```go
func (g *WorkGroup) SetActive(active bool)
```

SetActive starts or stops the shimmer on the summary. A group that is not active asks for no frames.

```go
func (g *WorkGroup) SetFailed(failed bool)
```

SetFailed colours the summary as an error, or back again.

```go
func (g *WorkGroup) SetOpen(open bool)
```

SetOpen opens or closes the group, as the user would, so OnOpenChange is called.

```go
func (g *WorkGroup) SetSummary(summary string)
```

SetSummary replaces the summary line.

```go
func (g *WorkGroup) Summary() string
```

Summary returns the line that stands for the folded entries.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkGroup`, with any name above.
