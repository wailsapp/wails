---
title: "轉場與著色器"
description: "在任何 FluidUI 元件上使用淡入淡出、擦除、光圈、溶解、漣漪及自訂 GPU 著色器"
slug: "experimental/fluidui/motion/transitions"
sourcePath: "experimental/fluidui/motion/transitions.md"
---

元件轉場會作用於整個子樹的像素。與`MotionSpec`不同，元件隱藏時仍會保留其在版面配置中的位置，因此周圍的內容不會移動，而其中的 Widget、輸入的內容及復原記錄也都會保留。元件在隱藏過程中會停止互動，因此不會接收任何輸入，並會從無障礙樹中移除。

## 新增轉場

為元素指定轉場，並繫結用來控制其顯示的值：

<!-- compile: transition -->
```go
func transition() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("details", "Details").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionIris,
			Timing: fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/iris.gif" alt="光圈在圖塊上收合" expand}

## 效果

| 效果 | 作用 | 參數值 |
| --- | --- | --- |
| `TransitionFade` | 淡入淡出 | |
| `TransitionSlide` | 淡入淡出並滑動 | `Distance`以像素為單位，`Angle`以度為單位 |
| `TransitionScale` | 淡入淡出並縮放 | `Scale`，起始大小 |
| `TransitionBlur` | 淡入淡出並模糊 | `Blur`，上限為64像素 |
| `TransitionWipe` | 一條直邊掃過元件 | `Angle`, `Softness` |
| `TransitionIris` | 圓形向中心收合 | `Softness` |
| `TransitionDissolve` | 散成像素 | `Distance`（其強度；若為零則使用20）、`Softness` |
| `TransitionPixelate` | 區塊逐漸擴大 | `Distance`（其強度；若為零則使用20）、`Softness` |
| `TransitionRipple` | 向外泛起漣漪 | `Distance`（其強度；若為零則使用20）、`Softness` |
| `TransitionNone` | 立即 | |
| `TransitionCustom` | 您的著色器 | 請參閱下文 |

@image{src="/assets/guides/motion/effects.gif" alt="溶解、像素化與漣漪" expand}

參數值為零時會使用合理的預設值。`Timing`可以是補間動畫或`Spring`；若轉場中斷，則會從目前進度反向播放。

`UI.ConfigureComponentTransition`會變更執行中元件的效果。`UI.SetComponentVisible`是`BindVisible`所呼叫的方法，`UI.ReplayComponentTransition`會再次播放顯示轉場，而`UI.ClearComponentTransition`會將元件隱藏。

## 撰寫自己的著色器

自訂效果是以 Ebitengine 的著色語言 Kage 撰寫的函式，會依平台編譯為 Metal、HLSL 或 GLSL。它會在 GPU 上針對每個像素執行：

<!-- compile: shader -->
```go
const wave = `func Transition(uv vec2, progress float, params vec4, color vec4) vec4 {
	edge := uv.x + sin(uv.y*12.0)*params.x
	return color * (1.0 - smoothstep(progress-0.08, progress+0.08, edge))
}`

func shader() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("waved", "Wave").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionCustom,
			Timing: fluidui.Transition{Duration: .7, Easing: fluidui.EaseInOut},
			Shader: &fluidui.TransitionShader{Name: "Wave", Source: wave, Parameters: [4]float32{.06}},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/shader.gif" alt="自訂著色器擦除圖塊" expand}

在元件範圍內，`uv`會從0變化至1；`progress`則會從隱藏時的0變化至顯示時的1。`color`是元件在該點的預乘色彩，傳回值也必須經過預乘。`params`包含四個`Parameters`，且可在不進行任何編譯的情況下變更。

著色器會在首次使用時編譯，這可能需要一點時間，因此較長的著色器首次播放時可能會略過幾個畫格。視窗開始繪製後，`ConfigureComponentTransition` 會立即編譯著色器；若發生編譯錯誤，則會傳回錯誤而不變更目前生效的效果，因此若想提早發現問題，可從按鈕呼叫它。若在視窗仍在開啟時設定著色器，系統會在第一個畫格檢查它；若小工具的著色器失敗，則會回退為淡入淡出效果。原始碼大小上限為 64 KiB，且同一時間最多保留 32 個已編譯的著色器。

著色器只會移動像素，不會改變其他任何內容。點擊位置仍以版面配置為準。`wails3 shot` 會以減少動態效果的方式繪製，因此會顯示元件完成轉場後的狀態。

著色器只能從 Go 使用。檢視檔案可以指定內建效果，但沒有用來指定著色器的形式。請參閱[檢視中的動態效果](/experimental/fluidui/motion/views/)。

下一篇：[在狀態之間進行形變](/experimental/fluidui/motion/morphing/)。
