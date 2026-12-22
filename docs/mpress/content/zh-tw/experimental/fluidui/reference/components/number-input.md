---
title: "數字輸入欄位"
description: "數字輸入欄位可透過鍵盤、方向鍵或在欄位上拖曳來編輯數值。它可以包含單位、auto 等關鍵字、步進值及限制。"
slug: "experimental/fluidui/reference/components/number-input"
sourcePath: "experimental/fluidui/reference/components/number-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/number-input-dark.webp?theme=dark" alt="兩個數字輸入欄位：第一個顯示 240，並有 px 單位下拉式選單；第二個顯示 0.3，並帶有 s 後綴。下方一行顯示「寬度：240px」" width="392" height="214">
<img src="/assets/fluidui/reference/number-input-light.webp?theme=light" alt="兩個數字輸入欄位：第一個顯示 240，並有 px 單位下拉式選單；第二個顯示 0.3，並帶有 s 後綴。下方一行顯示「寬度：240px」" width="392" height="214">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回 `Element`，可放在視窗樹中任何接受該項目的位置。

```go
func numberInputExample() fluidui.Element {
	status := fluidui.NewText("Width: 240px", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(240)},
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label: "Width",
			Value: fluidui.NumberValue{Number: 240, Unit: "px"},
			Units: []fluidui.NumberUnit{
				{Value: "px", Precision: 0, Factor: 1},
				{Value: "%", Precision: 1},
				{Value: "rem", Step: 0.1, Precision: 2, Factor: 16},
			},
			Keywords: []string{"auto"},
			Min:      fluidui.NumberLimit(0),
			OnCommit: func(v fluidui.NumberValue) { status.Widget.Text = "Width: " + v.String() },
		}),
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label:  "Duration",
			Value:  fluidui.NumberValue{Number: 0.3},
			Suffix: "s",
			Step:   0.05,
			Min:    fluidui.NumberLimit(0),
		}),
		status)
}
```

## API

### NewNumberInput

```go
func NewNumberInput(options NumberInputOptions) Element
```

NewNumberInput 用於編輯數字，通常會搭配單位。Options.ID 會由 id 取代。使用 Into 可取得其 \*NumberInput。

### NumberInputOptions

```go
type NumberInputOptions struct {
	ID, Parent  string
	Value       NumberValue
	Units       []NumberUnit
	Suffix      string
	Keywords    []string
	Min, Max    *float64
	Step        float64
	Precision   int
	AllowEmpty  bool
	Default     float64
	Placeholder string
	Label       string
	Description string
	Tooltip     string
	Disabled    bool
	Invalid     bool
	OnChange    func(NumberValue)
	OnCommit    func(NumberValue)
	OnText      func(string) bool
	Flex        *FlexStyle
}
```

NumberInputOptions 用於設定數字欄位，旁邊可有選用的單位，兩者結合為單一控制項。Units 提供下拉式選單；若只有一個固定單位，則改用 Suffix。Keywords 是不含數字的值，例如 auto；它們會加入下拉式選單，選取其中一個後，數字會停用，直到再次選取單位為止。

Step 預設為 1。Precision 是值所保留的小數位數上限，且不會少於其 Step 所需的位數。Min 或 Max 為 nil 時，對應的一端不設限。Value 會在輸入或拖曳時限制於範圍內，而不會在指定時限制，因此檔案中超出範圍的值仍會顯示。

OnChange 會針對手勢經過的每個值觸發，OnCommit 則只在手勢結束時觸發一次，因此一次 OnCommit 就是一個復原步驟。拖曳、一次輸入編輯、按一次方向鍵，以及滾輪的每一格，各自算一個手勢。拖曳期間按 Escape 會還原值，並由 OnChange 回報，再由 OnCommit 結束，與其他手勢相同。僅輸入文字不會觸發任何事件，直到按下 Enter 或離開欄位。

AllowEmpty 允許使用者清空欄位，產生 Empty 值；Default 則是在欄位為空時開始步進的起始值。OnText 會接收已輸入但不構成值的文字，例如 calc(100% - 8px)；傳回 true 即接受該文字，否則欄位會標示為無效，並保留文字以供修正。

### NumberValue

```go
type NumberValue struct {
	Number  float64
	Unit    string
	Keyword string
	Empty   bool
}
```

NumberValue 是 NumberInput 所保存的內容：數字及其單位、不含數字的關鍵字（例如 auto），或在啟用 AllowEmpty 時不包含任何內容。設定 Keyword 或 Empty 為 true 時，Number 和 Unit 沒有意義。

### NumberUnit

```go
type NumberUnit struct {
	Value, Label string
	Step         float64
	Precision    int
	Factor       float64
}
```

NumberUnit 是 NumberInput 單位下拉式選單中的一個選項。Value 是 NumberValue 所攜帶的內容，也是使用者在數字後輸入的文字；Label 預設為該值。Step 和 Precision 會針對此單位取代欄位的對應設定：rem 的每次步進幅度會小於 px。Factor 表示該單位在清單共用之任意基準中的大小，例如 px 為 1，rem 為 16。兩個具有 Factor 的單位可在彼此之間換算，包括選取單位時，以及輸入 1rem+4px 之類的數學運算式時。未設定 Factor 的單位會保持數字不變。

### NumberLimit

```go
func NumberLimit(value float64) *float64
```

NumberLimit 用於建立 NumberInputOptions 的 Min 或 Max。

### UI.AddNumberInput

```go
func (ui *UI) AddNumberInput(options NumberInputOptions) (*NumberInput, error)
```

AddNumberInput 會掛載數字輸入欄位，並傳回其控制器。

若要在終端機中閱讀此 API，請執行 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNumberInput`，並指定上述任一名稱。
