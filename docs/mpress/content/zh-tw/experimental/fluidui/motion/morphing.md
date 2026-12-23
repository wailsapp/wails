---
title: "在狀態之間變形"
description: "變更 FluidUI 元件的大小、顏色和形狀，在父項之間移動控制項，以及將控制項轉換成其他控制項"
slug: "experimental/fluidui/motion/morphing"
sourcePath: "experimental/fluidui/motion/morphing.md"
---

變形會改變元件本身。版面配置、圓角半徑、顏色、邊框、陰影和不透明度會一起變化，周圍的內容也會隨之調整，而元件在整個過程中都保持可操作：欄位會保留文字和插入游標，按鈕在移動途中仍可使用。若變形中斷，會從畫面上當下顯示的狀態重新開始。

## 變形狀態

為元件的各種外觀命名，並繫結要顯示哪一種外觀。狀態會描述它與您所建置元件之間的差異，因此`nil`就是該外觀：

<!-- compile: states -->
```go
func states() fluidui.Element {
	look := fluidui.NewProperty("small")
	return fluidui.FlexColumn(
		tile("morphing", "Morph me").WithMorphStates(fluidui.MorphStates{
			Initial: "small",
			Timing:  fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut},
			States: map[string]func(*fluidui.ComponentMorph){
				"small": nil,
				"large": func(m *fluidui.ComponentMorph) {
					part := m.Part("morphing")
					part.Flex.Width, part.Flex.Height = fluidui.Px(400), fluidui.Px(150)
					part.Surface.Radius = 48
					part.Surface.Shadows = fluidui.Elevation(3)
				},
			},
		}).BindMorphState(look),
		fluidui.Button("Large").ID("grow").OnClick(func() { look.Set("large") }),
		fluidui.Button("Small").ID("shrink").OnClick(func() { look.Set("small") }),
	).ID("states-page").Gap(12)
}
```

@image{src="/assets/guides/motion/morph.gif" alt="圖塊變形成更大的尺寸、圓角半徑和不同顏色" expand}

`Part`會傳回擷取內容中某個小工具的項目，可用於根小工具或其內的任何小工具。沒有 flex 樣式的小工具，其`Flex`為 nil；沒有表面的小工具，其`Surface`為 nil。因此，如果某個狀態會變更小工具的顏色，請為該小工具提供`WithSurface`。`UI.MorphToState`可從程式碼執行相同操作，而`OnChange`會接收每次變更。

## 單次變形

對於執行時才決定的變更，請擷取元件、編輯其副本，再變形成該副本。擷取內容保存的是副本，因此在您提出要求之前不會移動任何內容：

<!-- compile: once -->
```go
func once() fluidui.Element {
	return fluidui.FlexColumn(
		tile("resize", "Wider"),
		fluidui.Button("Widen").ID("wider").OnClick(func() {
			target, err := screen.CaptureComponentMorph("resize")
			if err != nil {
				return
			}
			target.Part("resize").Flex.Width = fluidui.Px(360)
			screen.MorphComponent("resize", target, fluidui.Transition{Duration: .4, Easing: fluidui.EaseInOut})
		}),
	).ID("once-page").Gap(12)
}
```

`UI.ValidateComponentMorph`可在不變更任何內容的情況下檢查已儲存的擷取內容，例如從檔案載入的擷取內容。

## 共用元素

設定某個部分的`Parent`，即可將控制項移至另一個容器。它仍是同一個控制項，會保留其值、焦點、回呼和歷程記錄，並在移動途中飛越其他面板。系統不會複製任何內容，因此欄位移動時仍可輸入文字。您擷取的根元件必須包含這兩個容器：

<!-- compile: shared -->
```go
func shared() fluidui.Element {
	panel := func(id string, children ...fluidui.Element) fluidui.Element {
		return fluidui.FlexColumn(children...).ID(id).Width(fluidui.Px(240)).Height(fluidui.Px(120)).Padding(12).Gap(8)
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			panel("left", fluidui.Input().ID("traveller").Placeholder("Type, then move me")),
			panel("right", fluidui.Text("Inspector").ID("right-title").Muted()),
		).ID("shared-root").Gap(12),
		fluidui.Button("Move across").ID("move").OnClick(func() {
			target, err := screen.CaptureComponentMorph("shared-root")
			if err != nil {
				return
			}
			target.Part("traveller").Parent = "right"
			screen.MorphComponent("shared-root", target, fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut})
		}),
	).ID("shared-page").Gap(12)
}
```

@image{src="/assets/guides/motion/shared.gif" alt="欄位從一個面板飛到另一個面板" expand}

## 結構變形

`MorphStructure`會變更存在哪些控制項。請向它提供最終的樹狀結構，並指定各控制項要轉換成哪些控制項。`Transfer`會指定如何處理它們的值，因為只有您知道兩個滑桿的值應取平均還是相加：

<!-- compile: structural -->
```go
func structural() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.FlexColumn(
			fluidui.Slider().ID("channel-left").Position(20).Fluid(),
			fluidui.Slider().ID("channel-right").Position(80).Fluid(),
		).ID("channels").Gap(12).Width(fluidui.Px(360)),
		fluidui.Button("Combine").ID("combine").OnClick(func() {
			link := fluidui.MorphLink{
				From: []string{"channel-left", "channel-right"}, To: []string{"master"},
				Transfer: func(from, to []fluidui.MorphValue) error {
					to[0].Value = (from[0].Value + from[1].Value) / 2
					return nil
				},
			}
			screen.MorphStructure("channels", fluidui.StructuralMorph{
				Tree:  fluidui.FlexColumn(fluidui.Slider().ID("master").Fluid()).ID("channels").Width(fluidui.Px(360)),
				Links: []fluidui.MorphLink{link},
			}, fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut})
		}),
	).ID("structural-page").Gap(12)
}
```

@image{src="/assets/guides/motion/structural.gif" alt="兩個滑桿合併成一個" expand}

在任何內容開始移動前，系統會先檢查整項變更；如果失敗，則保留原始內容。`Retain`會讓元件在變更過程中保持存續。請在新樹狀結構中放入具有該元件 ID 的預留位置。`UI.RegisterStructuralStates`和`UI.MorphStructuralState`也會為這些項目命名，就像`MorphStates`為外觀命名一樣。

## 我該選哪一種？

| 您要變更的項目 | 使用 |
| --- | --- |
| 元件在已知外觀之間的外觀變化 | `WithMorphStates` |
| 執行時才決定的外觀 | `CaptureComponentMorph`和`MorphComponent` |
| 控制項所在的位置 | `Part(id).Parent` |
| 存在哪些控制項 | `MorphStructure` |

啟用減少動態效果時，這些變形都會直接跳到其最終狀態。

下一步：[在畫面之間移動](/experimental/fluidui/motion/scenes/)。
