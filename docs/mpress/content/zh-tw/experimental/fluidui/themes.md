---
title: "佈景主題與外觀樣式"
description: "使用外觀樣式、自訂佈景主題、明暗模式與動態效果，變更應用程式的外觀。"
slug: "experimental/fluidui/themes"
sourcePath: "experimental/fluidui/themes.md"
---

只有一套小工具。外觀樣式會變更它們的外觀與動態效果，但絕不會改變其功能；每種外觀樣式都有淺色與深色佈景主題。視窗會跟隨系統外觀，包括在開啟期間系統外觀發生變更時；在 macOS 上，視窗標題列也會與其一致。在 Linux 上，這需要能回報外觀的桌面入口網站，而各桌面環境均有提供。檢視可以在其`theme`中使用`"mode": "light"`或`"dark"`固定選用其中一種；新檢視則指定`"system"`。

## 內建外觀樣式

有兩種內建外觀：預設的`borealis`和`australis`。若要試用另一種，請為`window.Content`新增一個選項，並匯入`github.com/wailsapp/wails/v3/pkg/fluidui/skins`：

```go
Content: window.Content(notes, window.Skin(skins.Australis)),
```

## 建立自己的佈景主題

若要建立自己的佈景主題，請描述要變更的內容並使用`window.Theme`。將筆記應用程式中的`main`替換為以下內容：

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" },
		"metrics": { "buttonHeight": 40 }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/themed-light.webp" dark="/assets/fluidui/themed-dark.webp" alt="套用自訂佈景主題的筆記應用程式：紫色按鈕、更圓的圓角與更高的控制項" expand}

### 佈景主題的套用方式

外觀屬於內容而非視窗，因此它是`window.Content`的一個選項，而且兩個視窗可以採用不同的外觀。所有控制項都會跟隨變更，因為佈景主題會變更同一套小工具，而不是將其替換。若權杖拼寫錯誤，系統會回報可用的名稱。這與[JSON 檢視](/experimental/constructor/components-themes/#make-your-own-theme)中的佈景主題檔案格式相同，因此也可以放在您嵌入的檔案中。

## 文字粗細

文字在所有平台上的繪製方式都相同，就像瀏覽器在 macOS 上使用`-webkit-font-smoothing: antialiased`繪製文字一樣；VS Code 和許多 Web 應用程式也使用此設定。若要採用 macOS 自有字型平滑處理所產生的較粗筆畫（這是原生 Mac 應用程式、Safari 和 Chrome 的預設值），請新增`window.FontSmoothing`：

```go
Content: window.Content(notes, window.FontSmoothing(fluidui.FontSmoothingMacOS)),
```

如同 macOS 的處理方式，它對深色背景上的細體文字增粗效果最明顯，對大字的增粗也比小字稍多。它只會變更筆畫粗細；字型、字級及每個字符的位置都維持不變，因此版面配置不會移動。此效果是依照 macOS 使用隨附的 Inter 字型所繪製的結果進行調校。視窗開啟時只會讀取一次此設定。

## 加入動態效果

每種外觀樣式的每個元素都內建動畫，無須設定。要查看所有動畫，最快的方法是參閱一個可閱讀並複製內容的導覽；它就是單一的`main.go`：

```sh
wails3 init -n tour -t fluid-motion
```

### 完整範例

它涵蓋97預設效果、進入與退出、元件轉場與著色器、形變、文字、粒子及玻璃效果。以下是完整程式。圖塊會以預設效果進入，游標停留時向上浮起；按鈕則可使用退出效果將其隱藏，並將其形變為另一種尺寸：

<!-- compile: motion -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func content() fluidui.Element {
	shown, look := fluidui.NewProperty(true), fluidui.NewProperty("small")
	spec := &fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithScale(.8),
		WhileHover: animations.NewProps().WithScale(1.04),
		Transition: animations.TweenTransition(.3, animations.EaseOut),
	}
	fill := fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}
	return fluidui.FlexColumn(
		fluidui.Card(fluidui.Text("Hello").Weight(600)).ID("tile").
			WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fill}).Width(fluidui.Px(200)).
			WithMotion(spec).BindVisible(shown).
			WithMorphStates(fluidui.MorphStates{
				Initial: "small",
				States: map[string]func(*fluidui.ComponentMorph){
					"small": nil,
					"large": func(m *fluidui.ComponentMorph) {
						m.Part("tile").Flex.Width = fluidui.Px(360)
						m.Part("tile").Surface.Radius = 40
					},
				},
			}).BindMorphState(look),
		fluidui.Button("Show or hide").OnClick(func() { shown.Set(!shown.Get()) }),
		fluidui.Button("Morph").Variant(fluidui.Outline).OnClick(func() {
			look.Set(map[string]string{"small": "large", "large": "small"}[look.Get()])
		}),
	).Padding(24).Gap(12)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 480, Height: 340,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/motion-light.webp" dark="/assets/fluidui/motion-dark.webp" alt="動態效果範例：一個圖塊，以及「顯示或隱藏」與「形變」" expand}

### 動態效果會變更什麼

動態效果會變更繪製的內容，因此在退出效果結束前，版面配置和點擊位置都保持不變。形變會變更元件本身，其控制項在移動時仍可繼續運作。視窗會跟隨系統的**減少動態效果**設定；啟用後，所有內容都會直接跳至其結束位置。

`wails3 shot`會顯示動態效果的結束位置。JSON 檢視在[`motion`鍵](/experimental/constructor/more/#make-it-move-in-a-view)中提供相同的動態效果。完整說明位於[動態效果指南](/experimental/fluidui/motion/)，而每個專案的`AGENTS.md`會告訴代理程式如何使用它。

下一篇：[螢幕擷取畫面與 AI 代理程式](/experimental/fluidui/agents/)。
