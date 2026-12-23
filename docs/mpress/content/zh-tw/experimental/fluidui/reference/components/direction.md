---
title: "方向"
description: "方向容器會設定其中所有內容的閱讀方向。從右至左會鏡像反轉列、內距、對齊方式和文字，讓阿拉伯文或希伯來文介面從右側開始排列。"
slug: "experimental/fluidui/reference/components/direction"
sourcePath: "experimental/fluidui/reference/components/direction.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/direction-dark.webp?theme=dark" alt="從右至左的表單：右側是阿拉伯文的使用者名稱標籤，接著是含有阿拉伯文預留位置文字的文字欄位，以及從右側邊緣開始排列、以阿拉伯文顯示的「儲存」和「取消」兩個按鈕" width="807" height="200">
<img src="/assets/fluidui/reference/direction-light.webp?theme=light" alt="從右至左的表單：右側是阿拉伯文的使用者名稱標籤，接著是含有阿拉伯文預留位置文字的文字欄位，以及從右側邊緣開始排列、以阿拉伯文顯示的「儲存」和「取消」兩個按鈕" width="807" height="200">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹中任何接受此類值的位置。

```go
func directionExample() fluidui.Element {
	return fluidui.NewDirection(fluidui.RightToLeft,
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(8)},
			fluidui.NewText("اسم المستخدم", fluidui.TextProps{}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "اكتب اسمك"}),
			// A row runs from the right, and "start" is the right edge.
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("حفظ", fluidui.ButtonProps{}),
				fluidui.NewButton("إلغاء", fluidui.ButtonProps{Variant: fluidui.Outline}))))
}
```

## API

### NewDirection

```go
func NewDirection(direction Direction, children ...Element) Element
```

NewDirection 會設定繼承的視覺流向與邏輯對齊方式。它會保留呼叫端擁有的介面元件和樣式；有效樣式會在版面配置期間衍生。巢狀方向容器會覆寫其父容器的方向。

### Direction

```go
type Direction string
```

Direction 會為支援此功能的元件提供繼承的視覺流向。空值表示繼承；沒有覆寫設定的根容器會使用 LeftToRight。它也會設定文字方向，並鏡像反轉邏輯 Flex 插入距、內距、邊界、列流向和對齊方式。巢狀方向容器會覆寫其祖先容器的方向。

```go
const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDirection`。
