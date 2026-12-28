---
title: "会話"
description: "会話は、プレーンなターンデータからチャット履歴を表示します。誰が何を発言したかに加え、アバター、ステータス、アクション、アシスタントが実行したツール行を表示します。スクロールに対応し、メッセージが届いても位置を維持し、最新のメッセージに追従します。"
slug: "experimental/fluidui/reference/components/conversation"
sourcePath: "experimental/fluidui/reference/components/conversation.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/conversation-dark.webp?theme=dark" alt="ユーザーとアシスタントのチャット。2件のユーザーメッセージと1件のアシスタントの返信があり、完了と表示された Read config.go 行と、実行中と表示された Run go test 行が含まれています" width="783" height="439">
<img src="/assets/fluidui/reference/conversation-light.webp?theme=light" alt="ユーザーとアシスタントのチャット。2件のユーザーメッセージと1件のアシスタントの返信があり、完了と表示された Read config.go 行と、実行中と表示された Run go test 行が含まれています" width="783" height="439">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。これは、ウィンドウのツリーがその型を受け取る任意の場所に配置できます。

```go
func conversationExample() fluidui.Element {
	return fluidui.NewConversation(fluidui.ConversationOptions{
		Label:   "Support chat",
		Follow:  true,
		Padding: fluidui.AllEdges(12),
		Flex:    &fluidui.FlexStyle{Height: fluidui.Px(300)},
		Messages: []fluidui.ConversationMessage{
			{ID: "q1", Role: fluidui.MessageUser, Initials: "ME", Text: "Why does the config ignore my defaults?"},
			{ID: "a1", Role: fluidui.MessageAssistant, Initials: "AI", Text: "It reads the file before the defaults are applied, so an empty value wins. I'll check the loader.",
				// Activities are the tool rows an assistant turn shows under its text.
				Activities: []fluidui.ConversationActivity{
					{Label: "Read config.go", Detail: "pkg/config", Status: fluidui.ConversationActivityComplete},
					{Label: "Run go test", Detail: "./pkg/config/...", Status: fluidui.ConversationActivityRunning},
				}},
			{ID: "q2", Role: fluidui.MessageUser, Initials: "ME", Text: "Thanks, please fix it."},
		},
	})
}
```

## API

### NewConversation

```go
func NewConversation(options ConversationOptions) Element
```

NewConversation はメッセージ履歴です。各ターンには作成者、アバター、ステータス、アクティビティが含まれ、閲覧者が別の位置までスクロールしていない限り、新しいメッセージに追従します。何かを構築する前に、すべてのメッセージデータが検証されます。Options.ID は id に置き換えられます。Into を使用すると、その \*Conversation にアクセスできます。

### ConversationOptions

```go
type ConversationOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	Label         string
	Messages      []ConversationMessage
	OnChange      func(MessageScrollerState)
}
```

ConversationOptions は、縦方向の会話履歴を設定します。スクロール位置の保持、追従動作、アンカー処理には、ネイティブの MessageScroller を再利用します。Label が空の場合は「Conversation」を使用します。

### ConversationMessage

```go
type ConversationMessage struct {
	ID                   string
	Role                 MessageRole
	Text, Author, Status string
	Initials             string
	Avatar               *Bitmap
	Bubble               BubbleProps
	Actions              []MessageAction
	Activities           []ConversationActivity
}
```

ConversationMessage は、アプリケーションが所有するターンデータです。会話がマウントされたとき、またはメッセージが追加されたときに、保持型の NewMessage ウィジェットへ変換されます。このコンポーネント自体がトランスポート、履歴、実行モデルを所有することはありません。

生成されるウィジェット ID は次のとおりです。

  - ターン：Message.ID
  - ネイティブメッセージ：Message.ID + "::message"
  - 各アクティビティ行：ConversationActivity.ID、または Message.ID + "::activity:\<index>"

### ConversationActivity

```go
type ConversationActivity struct {
	ID, Label, Detail string
	Status            ConversationActivityStatus
}
```

ConversationActivity は、メッセージに関連付けられる任意のアクティビティ行またはツール行を1つ表します。Label は主要行、Detail は補足テキストです。ID は省略可能です。生成される行では "\<message-id>::activity:\<index>" を使用します。

### UI.AddConversation

```go
func (ui *UI) AddConversation(options ConversationOptions) (*Conversation, error)
```

AddConversation は、NewConversation および AddTree と同様に、会話を UI に追加します。

### Conversation

```go
type Conversation struct {
	// contains filtered or unexported fields
}
```

Conversation は、マウント済みの会話です。そのデータの所有権は引き続きアプリケーションにあり、呼び出し元は ConversationMessage 値を Append と Prepend に渡します。

#### メソッド

```go
func (c *Conversation) Append(messages ...ConversationMessage) error
```

Append は、アプリケーションメッセージを履歴の末尾に追加します。

```go
func (c *Conversation) JumpToLatest()
```

JumpToLatest は追従を有効にし、最新のメッセージへ移動します。

```go
func (c *Conversation) Prepend(messages ...ConversationMessage) error
```

Prepend は、アプリケーションメッセージを履歴の先頭に追加します。

```go
func (c *Conversation) Root() *Widget
```

Root は、保持型スクローラーのルートを返します。

```go
func (c *Conversation) ScrollToMessage(messageID string) error
```

ScrollToMessage は、メッセージのターンをビューポートの上端に揃えます。

```go
func (c *Conversation) SetFollow(enabled bool)
```

SetFollow は、新しいメッセージへの自動追従を有効または無効にします。

```go
func (c *Conversation) State() MessageScrollerState
```

State は、ネイティブスクローラーの現在の履歴と追従状態を報告します。

この API をターミナルで参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewConversation` を実行します。
