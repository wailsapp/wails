---
title: "卡片堆疊"
description: "卡片堆疊會將一張卡片顯示在最前方，並讓後續卡片從其後方露出一部分；使用者可透過按鈕、鍵盤或滑動手勢切換卡片。它適合呈現簡短流程，例如設定步驟。"
slug: "experimental/fluidui/reference/components/card-stack"
sourcePath: "experimental/fluidui/reference/components/card-stack.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/card-stack-dark.webp?theme=dark" alt="一張標題為「建立帳號」的卡片，顯示第 1 步（共 3 步），後方露出另外兩張卡片的邊緣，右下角有 1 / 3 計數器及上一張與下一張箭頭" width="833" height="345">
<img src="/assets/fluidui/reference/card-stack-light.webp?theme=light" alt="一張標題為「建立帳號」的卡片，顯示第 1 步（共 3 步），後方露出另外兩張卡片的邊緣，右下角有 1 / 3 計數器及上一張與下一張箭頭" width="833" height="345">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個 `Element`，您可以將其放在視窗樹中任何可接受此類值的位置。

```go
func cardStackExample() fluidui.Element {
	return fluidui.NewCardStack(fluidui.CardStackProps{Label: "Setup steps", Height: 200},
		fluidui.CardStackCard{Title: "Create an account", Description: "Step 1 of 3",
			Content: []fluidui.Element{fluidui.NewText("Choose a name and a password.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Verify your email", Description: "Step 2 of 3",
			Content: []fluidui.Element{fluidui.NewText("Follow the link we sent you.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Invite your team", Description: "Step 3 of 3",
			Content: []fluidui.Element{fluidui.NewText("Add colleagues by email address.", fluidui.TextProps{})}})
}
```

## API

### NewCardStack

```go
func NewCardStack(props CardStackProps, cards ...CardStackCard) Element
```

NewCardStack 會以保留模式的彈性配置卡片組成具有可聚焦根節點的堆疊。根節點會以群組形式公開目前位置及標籤。每張可見卡片都是帶有標籤的群組；其標題與說明文字不會出現在無障礙樹中，以免重複標籤。

鍵盤：Left/Up 和 Right/Down 可在卡片間移動，Home/End 可跳至任一端。指標：水平拖曳目前卡片可切換卡片；按下位於目前卡片後方的卡片會將其移至最前方。產生的上一張與下一張控制項支援一般按鈕啟動方式，包括無障礙操作。產生的 ID 為「\<id>::card:\<index>」、「\<id>::previous」、「\<id>::next」、「\<id>::position」、「\<id>::controls」和「\<id>::focus-ring」。使用 Into 取得其 \*CardStack。

### CardStackProps

```go
type CardStackProps struct {
	Label         string
	Active        int
	Depth         int
	Height        float64
	Loop          bool
	HideControls  bool
	ReducedMotion bool
	Motion        *Transition
	OnChange      func(CardStackState)
}
```

CardStackProps 用於設定一組有順序的卡片。只有目前卡片可供互動；其相鄰卡片仍會顯示在後方，以提供情境資訊。

Depth 是顯示在目前卡片後方的卡片數量。零會使用預設值 3；負值則只顯示目前卡片。卡片數量會限制在可用數量內。Height 預設為 240 個邏輯像素。

啟用 Loop 時，導覽會從一端循環至另一端。未啟用時，Next 和 Previous 會在兩端停止。動畫預設使用時長 220ms 的緩出轉換；ReducedMotion 則會立即切換。即使隱藏控制項，仍可使用鍵盤和滑動手勢導覽。

### CardStackCard

```go
type CardStackCard struct {
	ID, Title, Description string
	Content                []Element
}
```

CardStackCard 是一張保留模式卡片。ID 可省略；空白 ID 會變成「\<stack-id>::card:\<index>」。Title 和 Description 會繪製在 Content 上方，並分別構成卡片的無障礙標籤與說明。

### CardStackState

```go
type CardStackState struct {
	Index, Count         int
	ActiveID, Title      string
	CanPrevious, CanNext bool
}
```

CardStackState 描述目前位置及導覽可用性。

### CardStack

```go
type CardStack struct {
	// contains filtered or unexported fields
}
```

#### 方法

```go
func (s *CardStack) Active() int
```

Active 會傳回以零為起始值的目前卡片索引。

```go
func (s *CardStack) Next() bool
```

Next 會選取下一張卡片，並回報位置是否已變更。

```go
func (s *CardStack) Previous() bool
```

Previous 會選取上一張卡片，並回報位置是否已變更。

```go
func (s *CardStack) SetActive(index int) bool
```

SetActive 會選取一張卡片，並回報目前位置是否已變更。未啟用 Loop 時，索引會限制在可用範圍內。

```go
func (s *CardStack) State() CardStackState
```

State 會傳回目前位置及導覽可用性。

若要在終端機中閱讀此 API，請使用上述任一名稱執行 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCardStack`。
