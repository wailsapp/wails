---
title: "键盘按键"
description: "Kbd 用于绘制键帽，让帮助文本和菜单能以用户实际按下的按键形式显示快捷键。每个按键使用一个 Kbd。"
slug: "experimental/fluidui/reference/components/kbd"
sourcePath: "experimental/fluidui/reference/components/kbd.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/kbd-dark.webp?theme=dark" alt="两行文本，每行后面都有键帽：使用 Ctrl 和 S 保存，以及使用 Command、Shift 和 P 打开命令面板" width="308" height="118">
<img src="/assets/fluidui/reference/kbd-light.webp?theme=light" alt="两行文本，每行后面都有键帽：使用 Ctrl 和 S 保存，以及使用 Command、Shift 和 P 打开命令面板" width="308" height="118">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func kbdExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Save", fluidui.TextProps{}),
			fluidui.NewKbd("Ctrl"), fluidui.NewKbd("S")).ID("save"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Command palette", fluidui.TextProps{}),
			fluidui.NewKbd("⌘").ID("cmd"), fluidui.NewKbd("⇧"), fluidui.NewKbd("P")))
}
```

## API

### NewKbd

```go
func NewKbd(text string) Element
```

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewKbd`。
