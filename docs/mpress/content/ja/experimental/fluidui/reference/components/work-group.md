---
title: "ワークグループ"
description: "ワークグループは、連続するツール呼び出しを「2 個のコマンドを実行し、2 個のファイルを読み取りました」のような1行にまとめ、開くとその内容を表示します。処理の実行中は、その行にきらめくアニメーションが表示されます。"
slug: "experimental/fluidui/reference/components/work-group"
sourcePath: "experimental/fluidui/reference/components/work-group.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/work-group-dark.webp?theme=dark" alt="「2 個のコマンドを実行し、2 個のファイルを読み取りました」と表示された折りたたみ状態のワークグループ。その下には、完了した Read と実行中の go test を表示する、開かれた実行中のグループがあります" width="794" height="222">
<img src="/assets/fluidui/reference/work-group-light.webp?theme=light" alt="「2 個のコマンドを実行し、2 個のファイルを読み取りました」と表示された折りたたみ状態のワークグループ。その下には、完了した Read と実行中の go test を表示する、開かれた実行中のグループがあります" width="794" height="222">
</figure>

## 例

上の図を描画したコードを示します。このコードは `Element` を返します。ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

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

NewWorkGroup は、ToolCall 行などのエージェントのステップであるエントリを、1行の概要とシェブロンの下に折りたたみます。ポインター、Enter、Space で開くと、エントリが一覧表示されます。エントリが1つだけのグループには折りたたむものがないため、そのエントリだけが表示されます。2つ目のエントリが追加されると、概要行が表示されます。Append は、エージェントが処理を進めるにつれてエントリを追加します。Into を使用すると、その \*WorkGroup にアクセスできます。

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

WorkGroupProps は WorkGroup を設定します。Summary は、完了後の「3 個のコマンドを実行し、2 個のファイルを読み取りました」のように、折りたたまれたエントリを表す行です。Active の間は、「go test を実行中」のように進行中のステップを表します。Active は、概要上にきらめくアニメーションを流します。Failed は、直近のステップが失敗したグループの概要をエラーとして色付けします。Open は、最初から開いた状態にします。OnOpenChange は、ユーザーがグループを開閉したときに呼び出されます。

### WorkGroup

```go
type WorkGroup struct {
	// contains filtered or unexported fields
}
```

WorkGroup は、通常は ToolCall 行であるエージェントの連続したステップを、目立たない1行の下に折りたたみます。これにより、長い処理の流れを数文程度で把握できます。

#### メソッド

```go
func (g *WorkGroup) Active() bool
```

Active は、グループが進行中の処理を表示しているかどうかを返します。

```go
func (g *WorkGroup) Append(entries ...Element) error
```

Append は、エージェントがさらにステップを進めるたびに、グループの末尾へエントリを追加します。

```go
func (g *WorkGroup) Len() int
```

Len は、グループが保持しているエントリ数を返します。

```go
func (g *WorkGroup) Open() bool
```

Open は、グループがエントリを一覧表示しているかどうかを返します。エントリが1つだけのグループでは、常にそのエントリが表示されます。

```go
func (g *WorkGroup) Root() *Widget
```

Root は、グループの折りたたみ可能なウィジェットを返します。

```go
func (g *WorkGroup) SetActive(active bool)
```

SetActive は、概要上のきらめくアニメーションを開始または停止します。アクティブでないグループは、フレームを要求しません。

```go
func (g *WorkGroup) SetFailed(failed bool)
```

SetFailed は、概要をエラーとして色付けするか、元の色に戻します。

```go
func (g *WorkGroup) SetOpen(open bool)
```

SetOpen は、ユーザーが操作した場合と同様にグループを開閉するため、OnOpenChange が呼び出されます。

```go
func (g *WorkGroup) SetSummary(summary string)
```

SetSummary は、概要行を置き換えます。

```go
func (g *WorkGroup) Summary() string
```

Summary は、折りたたまれたエントリを表す行を返します。

この API をターミナルで読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkGroup` を実行します。
