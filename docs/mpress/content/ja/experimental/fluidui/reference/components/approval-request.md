---
title: "承認リクエスト"
description: "承認リクエストは、コマンドの実行、ファイルの変更、権限の使用など、エージェントが行おうとしている操作を許可するようユーザーに求めます。詳細と理由をすべて表示し、「拒否」、「承認」、およびメニュー内の「このセッションでは常に許可」を選択肢として提示します。"
slug: "experimental/fluidui/reference/components/approval-request"
sourcePath: "experimental/fluidui/reference/components/approval-request.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/approval-request-dark.webp?theme=dark" alt="コマンド用の承認カード。等幅フォントで表示された go test コマンドと理由、「承認待ち」という行に「拒否」ボタン、「承認」ボタン、「その他」メニューがあり、その下にステータス行が表示されている" width="828" height="217">
<img src="/assets/fluidui/reference/approval-request-light.webp?theme=light" alt="コマンド用の承認カード。等幅フォントで表示された go test コマンドと理由、「承認待ち」という行に「拒否」ボタン、「承認」ボタン、「その他」メニューがあり、その下にステータス行が表示されている" width="828" height="217">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func approvalRequestExample() fluidui.Element {
	status := fluidui.NewText("Waiting for a decision", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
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
func NewApprovalRequest(props ApprovalRequestProps) Element
```

NewApprovalRequest は、エージェントのタイムライン内でユーザーに操作の許可を求めるカードです。Detail の横に種類を示すアイコンが表示されます。Detail は折り返され、上限のある高さを超えるとスクロールでき、選択してコピーすることもできます。その後に App と Reason が続き、回答をコンパクトなボタンとして配置した「承認待ち」というステータス行が表示されます。周囲のツール呼び出しと区別できるよう、薄い警告色が付いています。

ポインター、Enter、または Space で回答を選ぶと、リクエストは処理中になり、二重に回答できなくなって OnDecide が呼び出されます。エージェントが回答を受け取ったら、SetDecision がカードを確定します。ボタンが消え、ステータス行に「承認済み」などの結果が表示されます。回答の送信に失敗した場合は、SetBusy(false) によってユーザーが再度選択できるようになります。Into を使用すると、その \*ApprovalRequest にアクセスできます。

	var request *fluidui.ApprovalRequest
	fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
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

ApprovalRequestProps は ApprovalRequest を構成します。Detail はエージェントが行おうとしている操作、つまりコマンド、パス、またはリクエストです。等幅フォントで省略せずに表示され、コマンドに対する syntax.Shell など、DetailLanguage に従って強調表示されます。App は要求元のプログラムまたはツールの名前、Reason はエージェントによる説明です。どちらも設定されている場合にのみ表示されます。Options は回答です。nil の場合は、「拒否」、「このセッションでは常に許可」、「承認」になります。OnDecide は、ユーザーが選んだ回答の Value を受け取ります。

### ApprovalKind

```go
type ApprovalKind string
```

ApprovalKind は、エージェントが何に対する許可を求めるかを表します。リクエストのアイコンと、支援技術がリクエストに付ける名前を決定します。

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

空の種類は、汎用リクエストである ApprovalPermission です。

### ApprovalOption

```go
type ApprovalOption struct {
	Value, Label string
	Primary      bool
	Warning      string
}
```

ApprovalOption は、ApprovalRequest に対する回答の一つです。Value は OnDecide が受け取る値、Label はユーザーに表示されるテキストです。どちらも必須で、各 Value は一度だけ使用されます。Primary は、多くのユーザーが選ぶ回答（通常は「承認」）を示します。これはデフォルトボタンとして描画され、Primary にできる選択肢は最大一つです。Warning は、「終了するまですべてのコマンドを許可します」などのリスクを説明します。その選択肢には警告記号が表示され、テキストがツールチップおよびアクセシブルな説明として使用されます。

Value が "decline"、"deny"、"reject"、または "cancel" の選択肢は拒否です。拒否と Primary の選択肢は、リクエストのステータス行にボタンとして表示されます。選択肢が三つ以上ある場合、その他の選択肢は「その他」の下に一覧表示されます。拒否されたリクエストは、×印とともに確定します。

### ApprovalRequest

```go
type ApprovalRequest struct {
	// contains filtered or unexported fields
}
```

ApprovalRequest は、エージェントのタイムライン内にインラインで表示される許可要求であり、エージェントが行おうとしている操作と、ユーザーが選べる回答を示します。

#### メソッド

```go
func (a *ApprovalRequest) Busy() bool
```

Busy は、回答を送信中かどうかを報告します。送信中はボタンが無効になります。

```go
func (a *ApprovalRequest) Decision() string
```

Decision は、リクエストの確定に使用された値を返します。待機中は "" を返します。

```go
func (a *ApprovalRequest) Kind() ApprovalKind
```

Kind は、リクエストが何に対する許可を求めているかを返します。

```go
func (a *ApprovalRequest) Root() *Widget
```

Root は、リクエストのカードを返します。

```go
func (a *ApprovalRequest) SetBusy(busy bool)
```

SetBusy は、回答の送信中に選択肢を無効にし、盾の代わりにスピナーを表示します。選択すると、リクエスト自体が処理中になります。回答の送信に失敗した場合、SetBusy(false) によってユーザーが再度選択できるようになります。

```go
func (a *ApprovalRequest) SetDecision(value, label string)
```

SetDecision は、回答によってリクエストを確定します。ボタンが消え、ステータス行では、チェック印の横に label が表示されます。拒否の場合は×印の横に表示されます（ApprovalOption を参照）。label が空の場合、デフォルトの回答には「承認済み」、「拒否済み」、または「このセッションでは常に許可」が表示され、それ以外の場合は選択した選択肢のラベルが表示されます。リクエストに対してここで回答済みである必要はありません。入力欄で行った回答や履歴から復元した回答でも、同じようにリクエストが確定します。SetDecision("", "") はリクエストを待機状態に戻します。消えるボタンにキーボードフォーカスがある場合、フォーカスは詳細へ移動します。

ターミナルでこの API を読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewApprovalRequest` を実行します。
