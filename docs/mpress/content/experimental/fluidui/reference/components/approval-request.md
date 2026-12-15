---
title: "Approval request"
description: "An approval request asks the user to allow something an agent wants to do, such as run a command, change a file or use a permission. It shows the full detail and the reason, and offers Decline, Approve and, in a menu, Always allow this session."
slug: "experimental/fluidui/reference/components/approval-request"
sourcePath: "experimental/fluidui/reference/components/approval-request.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/approval-request-dark.webp?theme=dark" alt="An approval card for a command, showing the go test command in monospace, the reason, and a Waiting for approval line with Decline and Approve buttons and a More menu, with a status line below" width="828" height="217">
<img src="/assets/fluidui/reference/approval-request-light.webp?theme=light" alt="An approval card for a command, showing the go test command in monospace, the reason, and a Waiting for approval line with Decline and Approve buttons and a More menu, with a status line below" width="828" height="217">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func approvalRequestExample() fluidui.Element {
	status := fluidui.NewText("approval-status", "Waiting for a decision", fluidui.TextProps{})
	return fluidui.NewFlex("approval-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewApprovalRequest("approval", fluidui.ApprovalRequestProps{
			Kind:           fluidui.ApprovalCommand,
			Detail:         "go test ./pkg/config/... -run TestParseConfig -count=1",
			DetailLanguage: syntax.Shell,
			Reason:         "Run the config tests after the change",
			OnDecide:       func(value string) { status.Widget.Text = "Decision: " + value },
		}),
		status)
}
```

## API

### NewApprovalRequest

```go
func NewApprovalRequest(id string, props ApprovalRequestProps) Element
```

NewApprovalRequest is a card in an agent's timeline asking the user to allow something: the kind's icon beside the Detail, which wraps and scrolls beyond a bounded height and can be selected and copied, then the App and the Reason, and a status line reading "Waiting for approval" with the answers as compact buttons. A faint warning tint sets it apart from the tool calls around it.

Choosing an answer, with the pointer, Enter or Space, makes the request busy, so it cannot be answered twice, and calls OnDecide. Once the agent has the answer, SetDecision settles the card: the buttons go and the status line reads the outcome, such as "Approved". If sending the answer fails, SetBusy(false) lets the user choose again. Use Into to reach its \*ApprovalRequest:

	var request *fluidui.ApprovalRequest
	fluidui.NewApprovalRequest("approval-1", fluidui.ApprovalRequestProps{
		Kind: fluidui.ApprovalCommand, Detail: "rm -rf ./build", DetailLanguage: syntax.Shell,
		Reason: "Clean the build folder before rebuilding",
		OnDecide: func(value string) {
			go func() {
				err := agent.Respond(id, value)
				view.Post(func() { // back on the UI thread
					if err != nil {
						request.SetBusy(false)
						return
					}
					request.SetDecision(value, "")
				})
			}()
		},
	}).Into(&request)

### ApprovalRequestProps

```go
type ApprovalRequestProps struct {
	Kind           ApprovalKind
	Detail         string
	DetailLanguage syntax.Language
	App, Reason    string
	Options        []ApprovalOption
	OnDecide       func(value string)
}
```

ApprovalRequestProps configures an ApprovalRequest. Detail is what the agent wants to do: the command, the path or the request, shown in full in monospace, highlighted in DetailLanguage, such as syntax.Shell for a command. App names the program or tool asking and Reason is the agent's explanation; each shows only when set. Options are the answers, Decline, "Always allow this session" and Approve when nil. OnDecide receives the Value of the answer the user chooses.

### ApprovalKind

```go
type ApprovalKind string
```

ApprovalKind is what an agent asks permission for. It picks the request's icon and the name assistive tools give it.

```go
const (
	// ApprovalCommand asks to run a command. Its Detail is the command line.
	ApprovalCommand ApprovalKind = "command"
	// ApprovalFileChange asks to write a file. Its Detail is the path or a patch.
	ApprovalFileChange ApprovalKind = "file-change"
	// ApprovalFileRead asks to read a file. Its Detail is the path.
	ApprovalFileRead ApprovalKind = "file-read"
	// ApprovalPermission asks for anything else, such as access to a tool.
	ApprovalPermission ApprovalKind = "permission"
)
```

The empty kind is ApprovalPermission, a general request.

### ApprovalOption

```go
type ApprovalOption struct {
	Value, Label string
	Primary      bool
	Warning      string
}
```

ApprovalOption is one answer to an ApprovalRequest. Value is what OnDecide receives and Label is what the user reads; both are required, and each Value is used once. Primary marks the answer most people give, usually Approve: it is drawn as the default button, and at most one option may be primary. Warning explains a risk, such as "Allows every command until you quit": the option shows a warning sign and the text as its tooltip and accessible description.

An option whose Value is "decline", "deny", "reject" or "cancel" is a refusal. Refusals and the primary option are buttons on the request's status line; when there are more than two options the others are listed under More. A refused request settles with a cross.

### ApprovalRequest

```go
type ApprovalRequest struct {
	// contains filtered or unexported fields
}
```

ApprovalRequest is an agent asking permission inline in its timeline: what it wants to do, and the answers the user can give.

#### Methods

```go
func (a *ApprovalRequest) Busy() bool
```

Busy reports whether an answer is on its way, so the buttons are disabled.

```go
func (a *ApprovalRequest) Decision() string
```

Decision returns the value the request settled with, or "" while it waits.

```go
func (a *ApprovalRequest) Kind() ApprovalKind
```

Kind returns what the request asks permission for.

```go
func (a *ApprovalRequest) Root() *Widget
```

Root returns the request's card.

```go
func (a *ApprovalRequest) SetBusy(busy bool)
```

SetBusy disables the answers while one is on its way, and shows a spinner in place of the shield. A choice makes the request busy itself; SetBusy(false) lets the user choose again, after sending an answer failed.

```go
func (a *ApprovalRequest) SetDecision(value, label string)
```

SetDecision settles the request with an answer: the buttons go, and the status line reads label beside a check, or beside a cross for a refusal (see ApprovalOption). An empty label reads "Approved", "Declined" or "Always allowed this session" for the default answers, and otherwise the chosen option's label. The request need not have been answered here: an answer given in a composer, or restored from history, settles it the same way. SetDecision("", "") returns it to waiting. Keyboard focus on a button that goes moves to the detail.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewApprovalRequest`, with any name above.
