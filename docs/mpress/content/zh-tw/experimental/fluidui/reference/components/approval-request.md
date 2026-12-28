---
title: "核准要求"
description: "核准要求會請使用者允許代理程式執行某項操作，例如執行命令、變更檔案或使用權限。它會顯示完整詳細資料與原因，並提供「拒絕」、「核准」，以及選單中的「此工作階段一律允許」。"
slug: "experimental/fluidui/reference/components/approval-request"
sourcePath: "experimental/fluidui/reference/components/approval-request.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/approval-request-dark.webp?theme=dark" alt="命令核准卡片，以等寬字型顯示 go test 命令與原因，並顯示含「拒絕」和「核准」按鈕及「更多」選單的「等待核准」列，下方另有狀態列" width="828" height="217">
<img src="/assets/fluidui/reference/approval-request-light.webp?theme=light" alt="命令核准卡片，以等寬字型顯示 go test 命令與原因，並顯示含「拒絕」和「核准」按鈕及「更多」選單的「等待核准」列，下方另有狀態列" width="828" height="217">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，可放在視窗樹狀結構中任何接受此項目的位置。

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

NewApprovalRequest 是代理程式時間軸中的卡片，用來請使用者允許某項操作。它會在 Detail 旁顯示該種類的圖示；Detail 會自動換行，超過限定高度後可捲動，也可選取及複製。接著顯示 App 和 Reason，以及寫著「等待核准」的狀態列，其中各個回覆會顯示為精簡按鈕。淡淡的警告色調可將它與周圍的工具呼叫區分開來。

使用指標、Enter 或 Space 選擇回覆後，要求會進入忙碌狀態，因此無法重複回覆，並會呼叫 OnDecide。代理程式收到回覆後，SetDecision 會將卡片設為已決定狀態：按鈕消失，狀態列顯示結果，例如「已核准」。若傳送回覆失敗，SetBusy(false) 可讓使用者重新選擇。使用 Into 存取其\*ApprovalRequest：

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

ApprovalRequestProps 用於設定 ApprovalRequest。Detail 是代理程式想執行的操作：命令、路徑或要求，會以等寬字型完整顯示，並使用 DetailLanguage 指定的語言醒目提示，例如命令可使用 syntax.Shell。App 指定提出要求的程式或工具，Reason 則是代理程式提供的說明；兩者都只會在有設定時顯示。Options 是可選回覆；若為 nil，則使用「拒絕」、「此工作階段一律允許」和「核准」。OnDecide 會收到使用者所選回覆的 Value。

### ApprovalKind

```go
type ApprovalKind string
```

ApprovalKind 表示代理程式要求哪一類權限。它會決定要求的圖示，以及輔助工具為其提供的名稱。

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

種類為空值時會使用 ApprovalPermission，表示一般要求。

### ApprovalOption

```go
type ApprovalOption struct {
	Value, Label string
	Primary      bool
	Warning      string
}
```

ApprovalOption 是 ApprovalRequest 的一個回覆選項。Value 是 OnDecide 會收到的值，Label 是使用者看到的文字；兩者皆為必填，且每個 Value 只能使用一次。Primary 會標示多數人會選擇的回覆，通常是「核准」：該選項會繪製為預設按鈕，而且最多只能有一個主要選項。Warning 用於說明風險，例如「允許所有命令，直到您結束程式為止」：該選項會顯示警告符號，並將這段文字用作工具提示與無障礙描述。

Value 為 "decline"、"deny"、"reject" 或 "cancel" 的選項屬於拒絕回覆。拒絕回覆和主要選項會顯示為要求狀態列上的按鈕；若選項超過兩個，其餘選項會列在「更多」之下。遭拒絕的要求會以叉號表示已決定。

### ApprovalRequest

```go
type ApprovalRequest struct {
	// contains filtered or unexported fields
}
```

ApprovalRequest 表示代理程式在其時間軸內嵌提出權限要求：包括它想執行的操作，以及使用者可選擇的回覆。

#### 方法

```go
func (a *ApprovalRequest) Busy() bool
```

Busy 會回報回覆是否正在傳送；傳送期間按鈕會停用。

```go
func (a *ApprovalRequest) Decision() string
```

Decision 會傳回要求最終決定所採用的值；等待期間則傳回 ""。

```go
func (a *ApprovalRequest) Kind() ApprovalKind
```

Kind 會傳回要求所請求的權限種類。

```go
func (a *ApprovalRequest) Root() *Widget
```

Root 會傳回要求的卡片。

```go
func (a *ApprovalRequest) SetBusy(busy bool)
```

SetBusy 會在回覆傳送期間停用各個回覆，並以旋轉指示器取代盾牌。使用者做出選擇後，要求會自行進入忙碌狀態；若傳送回覆失敗，SetBusy(false) 可讓使用者重新選擇。

```go
func (a *ApprovalRequest) SetDecision(value, label string)
```

SetDecision 會用回覆將要求設為已決定狀態：按鈕消失，狀態列會在勾號旁顯示 label；若為拒絕回覆，則顯示在叉號旁（請參閱 ApprovalOption）。對於預設回覆，空白 label 會分別顯示「已核准」、「已拒絕」或「已在此工作階段一律允許」；其他情況則顯示所選選項的標籤。要求不必在此處取得回覆：透過編輯器提供或從歷史記錄還原的回覆，也會以相同方式將它設為已決定狀態。SetDecision("", "") 會讓它回到等待狀態。若鍵盤焦點位於即將消失的按鈕上，焦點會移至詳細資料。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewApprovalRequest`。
