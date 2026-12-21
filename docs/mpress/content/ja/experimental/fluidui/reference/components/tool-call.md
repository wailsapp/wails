---
title: "ツール呼び出し"
description: "ツール呼び出しは、エージェントの作業を表す1行です。ツール名、1行の概要、ステータスで構成されます。開くと入力と出力が表示され、JSON、diff、コードに応じて色分けされます。"
slug: "experimental/fluidui/reference/components/tool-call"
sourcePath: "experimental/fluidui/reference/components/tool-call.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tool-call-dark.webp?theme=dark" alt="4つのツール呼び出し行：完了した Read、色分けされた diff を表示して開いている Edit、実行中の Bash 行、失敗した Bash 行" width="828" height="488">
<img src="/assets/fluidui/reference/tool-call-light.webp?theme=light" alt="4つのツール呼び出し行：完了した Read、色分けされた diff を表示して開いている Edit、実行中の Bash 行、失敗した Bash 行" width="828" height="488">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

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

NewToolCall は、エージェントによる1回のツール呼び出しを表す行です。閉じているときは1行で表示されます。呼び出しの実行中はスピナーが表示され、成功または失敗するとチェックマークまたはバツ印に変わります。その後に、等幅フォントのツール名、控えめな表示の概要、シェブロンが続きます。ポインター、Enter、Space で開くと、Input と Output が読み取り専用の等幅フォントのブロックに表示され、制限された高さを超えるとスクロールできます。失敗した呼び出しの出力は、破壊的操作を示す色の枠で囲まれます。BindOpen は行を開閉し、BindEnabled は行を無効にします。Into を使用すると、その \*ToolCall にアクセスできます。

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

ToolCallProps は ToolCall を設定します。Name は Bash や Edit などのツール名で、必須です。Summary はコマンドやファイルなど、この呼び出しに関する1行の説明で、収まる長さに切り詰められます。Input と Output は行が開いているときに表示され、それぞれテキストがある場合にのみ、InputLanguage と OutputLanguage に従って強調表示されます。たとえば、引数には syntax.JSON、編集内容には syntax.Diff を使用します。Open を指定すると、行は開いた状態で開始します。ユーザーが行を開閉すると OnOpenChange が呼び出されます。Quiet は、呼び出しが多数あるタイムライン向けに、閉じた行からカードを取り除き、行とそのホバー表示だけを残します。開いた行は、どちらの場合も枠で囲まれます。

### ToolCallStatus

```go
type ToolCallStatus string
```

ToolCallStatus は、エージェントのツール呼び出しがどの段階にあるかを表します。

```go
const (
	ToolCallRunning   ToolCallStatus = "running"
	ToolCallSucceeded ToolCallStatus = "succeeded"
	ToolCallFailed    ToolCallStatus = "failed"
)
```

空のステータスは ToolCallRunning です。呼び出しは結果を報告するまで実行中と見なされます。

### ToolCall

```go
type ToolCall struct {
	// contains filtered or unexported fields
}
```

ToolCall は、エージェントのタイムラインに含まれる1回のツール呼び出しです。コンパクトな行として表示され、開くと入力内容と出力内容を確認できます。

#### メソッド

```go
func (c *ToolCall) Open() bool
```

Open は、行が開いているかどうかを返します。

```go
func (c *ToolCall) Output() string
```

Output は、呼び出しの出力を返します。

```go
func (c *ToolCall) Root() *Widget
```

Root は、行の折りたたみ可能なウィジェットを返します。

```go
func (c *ToolCall) SetOpen(open bool)
```

SetOpen は、ユーザーが操作した場合と同様に行を開閉するため、OnOpenChange が呼び出されます。

```go
func (c *ToolCall) SetOutput(output string)
```

SetOutput は、結果のストリーミング受信に伴って出力を置き換えます。出力はテキストが入ると表示されます。閲覧者のスクロール位置は維持されます。

```go
func (c *ToolCall) SetStatus(status ToolCallStatus)
```

SetStatus は、ステータスアイコンとアクセシブル名を変更します。不明なステータスは無視されます。

```go
func (c *ToolCall) SetSummary(summary string)
```

SetSummary は、呼び出しの完了後に表示する「3 files changed」のような1行の概要を置き換えます。

```go
func (c *ToolCall) Status() ToolCallStatus
```

Status は、呼び出しがどの段階にあるかを返します。

ターミナルでこの API を読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToolCall` を実行します。
