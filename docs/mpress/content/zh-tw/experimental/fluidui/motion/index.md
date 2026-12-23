---
title: "動態效果"
description: "為原生 Go 介面製作動畫：預設效果、進入與離開、轉場與著色器、形變、文字、粒子及玻璃效果"
slug: "experimental/fluidui/motion"
sourcePath: "experimental/fluidui/motion/index.md"
---

FluidUI 會以 GPU 繪製每個小工具，因此畫面上的任何項目都能移動：卡片可以使用具名預設效果進入；面板可以形變成較大的面板，同時保持其中的控制項正常運作；元件也可以透過漣漪效果或自訂著色器離開。這些全都使用 Go，適用於相同的小工具及每種外觀。不必為檢視畫面另學一套動畫系統，也不需要 CSS。

@image{src="/assets/guides/motion/glass.webp" alt="粒子波浪上方的毛玻璃窗格；波浪以 3D 旋轉，顏色從金色漸變為藍綠色，並在經過窗格後方時被窗格模糊" expand}

@note{type="caution" title="實驗性功能"}
FluidUI 是一項須選擇啟用的實驗性功能。請先[啟用它](/experimental/fluidui/#turn-it-on)，再依照本頁操作。

@end

## 先看看效果

最快查看所有效果的方法是使用導覽；它是一個可供閱讀及複製內容的`main.go`：

```sh
wails3 init -n tour -t fluid-motion
cd tour
wails3 dev
```

@image{src="/assets/guides/motion/tour.png" alt="動態效果導覽" expand}

## 選擇所需功能

| 需求 | 使用 | 版面配置 |
| --- | --- | --- |
| 具名動畫 | [預設效果](/experimental/fluidui/motion/enter-and-exit/#presets) | 保持不動 |
| 進入、離開，或回應游標停留與按下操作 | [`MotionSpec`](/experimental/fluidui/motion/enter-and-exit/) | 在結束前保持不動 |
| 自訂的擦除、光圈、溶解、漣漪或著色器效果 | [元件轉場](/experimental/fluidui/motion/transitions/) | 保持原位 |
| 同時變更大小、顏色與圓角半徑 | [形變狀態](/experimental/fluidui/motion/morphing/) | 隨之移動 |
| 將控制項移至另一個父項目 | [共用元素](/experimental/fluidui/motion/morphing/#shared-elements) | 隨之移動 |
| 將兩個控制項合而為一 | [結構形變](/experimental/fluidui/motion/morphing/#structural-morphs) | 隨之移動 |
| 在畫面之間移動，讓相符的項目飛越畫面 | [場景轉場](/experimental/fluidui/motion/scenes/) | 由新頁面取代 |
| 逐字移動文字 | [文字動態效果](/experimental/fluidui/motion/text-and-effects/#text) | 保持不動 |
| 粒子、玻璃、擦除及濾鏡效果 | [特效](/experimental/fluidui/motion/text-and-effects/) | 保持不動 |
| 不撰寫 Go 即可使用上述任何效果 | [檢視畫面中的動態效果](/experimental/fluidui/motion/views/) | |

最後一欄的差異很重要。大多數動態效果變更的是繪製內容，而不是項目所在的位置：以動畫進入的小工具其實已位於版面配置中的指定位置，也會在該處接受點擊。形變則會變更版面配置本身，周圍的小工具也會隨之移動。

## 視窗的 UI

宣告式動態效果只需要元素本身。若要依 ID 操作小工具，須透過視窗的`fluidui.UI`；視窗開啟時，`window.WithView`會將它提供給你：

<!-- compile: setup -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// screen is the window's UI. Use it from OnClick, which runs on the UI thread.
var screen *fluidui.UI

// tile is a coloured box, which the examples in this guide animate.
func tile(id, label string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(180), Height: fluidui.Px(96), Padding: fluidui.AllEdges(14), NoShrink: true},
		fluidui.Text(label).ID(id+"-label").Weight(600),
	).ID(id).WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}})
}

func content() fluidui.Element {
	return fluidui.FlexColumn(tile("first", "Hello").WithAnimationPreset("fadeInUp")).Padding(24)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 640, Height: 400,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

來自`Do`的動作會在 UI 執行緒以外執行，因此會透過`screen.Post(func() { ... })`呼叫這些項目。從任何位置設定`fluidui.Property`都是安全的，因此要從動作啟動某項操作時，使用`BindVisible`和`BindMorphState`通常更簡單。

## 減少動態效果

在系統設定中開啟**減少動態效果**的使用者，不應還要逐一向每個應用程式提出要求。視窗開啟時會讀取這項設定，若設定變更，也會將變更同步至`UI.ReducedMotion`。若要在自己的設定中提供此選項，請自行設定該欄位。系統設定下次變更時，會取代你設定的值。

啟用減少動態效果後，任何項目都不會移動，但最後仍會到達原本應有的結束狀態：

| 功能 | 啟用減少動態效果時 |
| --- | --- |
| 預設效果與`MotionSpec`進入效果 | 立即呈現結束狀態。循環動畫會保持不動 |
| `RemoveAnimated` | 立即移除 |
| 帶有離開效果的`BindVisible` | 立即隱藏 |
| 元件轉場 | 立即顯示或隱藏 |
| `MorphComponent`、形變狀態、共用元素、結構形變 | 立即呈現目的狀態 |
| 場景轉場 | 立即呈現新頁面 |
| 文字動態效果 | 一般文字 |
| 控制項轉場、分頁指示器、快顯視窗 | 立即呈現 |
| `OnFrame` | 停止呼叫，因此時鐘會停止，視窗也會進入休眠 |
| 使用`MotionSpec.Drag`拖曳 | 仍可運作，因為移動操作是由使用者執行 |

讀取時鐘的繪製函式必須自行檢查是否啟用了減少動態效果。`OnFrame`會替你處理這項檢查。若使用`Widget.OnStep`，請檢查`UI.ReducedMotion`；自訂元素可使用`CustomElementContext.ReducedMotion`進行檢查。

## 檢查成果

`wails3 shot`會在啟用減少動態效果的狀態下繪製，因此顯示的是動態效果的結束位置，而非移動過程。若要觀看動態效果，請使用位址執行應用程式並加以錄製：

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

`start_video`和`stop_video`工具會在畫面格繪製時進行錄製，而`input`會按下按鈕。請先啟用`show_input`，錄影就會顯示執行的操作：指標會依`move`事件的指示移動（搭配`duration_ms`時會平滑滑動）、其下方應用程式本身的游標停留與按下狀態、每次點擊時顯示的圓環，以及輸入的按鍵。本指南中的圖片就是由`v3/internal/fluidui/scripts/motion-gifs.py`使用真正的 GPU 以這種方式製作。

## 後續步驟

- [預設、進入與離開效果](/experimental/fluidui/motion/enter-and-exit/)
- [轉場與著色器](/experimental/fluidui/motion/transitions/)
- [在狀態之間形變](/experimental/fluidui/motion/morphing/)
- [在畫面之間移動](/experimental/fluidui/motion/scenes/)
- [文字動態效果、粒子與玻璃效果](/experimental/fluidui/motion/text-and-effects/)
- [檢視畫面中的動態效果](/experimental/fluidui/motion/views/)
