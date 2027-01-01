---
title: "對話"
description: "對話會以純回合資料顯示聊天記錄，包括發言者與內容，以及頭像、狀態、動作和助理執行的工具列。它可以捲動、在訊息送達時保持目前位置，並跟隨最新訊息。"
slug: "experimental/fluidui/reference/components/conversation"
sourcePath: "experimental/fluidui/reference/components/conversation.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/conversation-dark.webp?theme=dark" alt="使用者與助理之間的聊天：兩則使用者訊息，以及一則助理回覆，其中包含標記為已完成的 Read config.go 列和標記為執行中的 Run go test 列" width="783" height="439">
<img src="/assets/fluidui/reference/conversation-light.webp?theme=light" alt="使用者與助理之間的聊天：兩則使用者訊息，以及一則助理回覆，其中包含標記為已完成的 Read config.go 列和標記為執行中的 Run go test 列" width="783" height="439">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何可接受該值的位置。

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

NewConversation 是訊息記錄，由包含作者、頭像、狀態和活動的回合組成。除非讀者已捲離目前位置，否則它會跟隨新訊息。在建構任何內容之前，會先檢查所有訊息資料。Options.ID 會由 id 取代。使用 Into 可取得其\*Conversation。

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

ConversationOptions 用於設定垂直對話記錄。它會重複使用原生 MessageScroller，以提供保留式捲動、跟隨行為和錨定功能。Label 為空時會使用「Conversation」。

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

ConversationMessage 是由應用程式擁有的回合資料。對話掛載或附加內容時，它會轉換為保留式 NewMessage 小工具；此元件絕不擁有傳輸、記錄或執行模型。

產生的小工具 ID 如下：

  - 回合：Message.ID
  - 原生訊息：Message.ID + "::message"
  - 每個活動列：ConversationActivity.ID，或 Message.ID + "::activity:\<index>"

### ConversationActivity

```go
type ConversationActivity struct {
	ID, Label, Detail string
	Status            ConversationActivityStatus
}
```

ConversationActivity 是附加至訊息的一個選用活動列或工具列。Label 是主要文字行，Detail 是次要文字。ID 為選用；產生的列會使用 "\<message-id>::activity:\<index>"。

### UI.AddConversation

```go
func (ui *UI) AddConversation(options ConversationOptions) (*Conversation, error)
```

AddConversation 會將對話新增至 UI，方式與 NewConversation 和 AddTree 相同。

### Conversation

```go
type Conversation struct {
	// contains filtered or unexported fields
}
```

Conversation 是已掛載的對話。其資料仍由應用程式擁有；呼叫端會將 ConversationMessage 值傳給 Append 和 Prepend。

#### 方法

```go
func (c *Conversation) Append(messages ...ConversationMessage) error
```

Append 會在記錄末端新增應用程式訊息。

```go
func (c *Conversation) JumpToLatest()
```

JumpToLatest 會啟用跟隨功能，並移至最新訊息。

```go
func (c *Conversation) Prepend(messages ...ConversationMessage) error
```

Prepend 會在記錄開頭新增應用程式訊息。

```go
func (c *Conversation) Root() *Widget
```

Root 會傳回保留式捲動器的根節點。

```go
func (c *Conversation) ScrollToMessage(messageID string) error
```

ScrollToMessage 會將訊息回合對齊檢視區頂端。

```go
func (c *Conversation) SetFollow(enabled bool)
```

SetFollow 會啟用或停用自動跟隨新訊息。

```go
func (c *Conversation) State() MessageScrollerState
```

State 會回報原生捲動器目前的記錄與跟隨狀態。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewConversation`。
