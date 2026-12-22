---
title: "版面配置"
description: "配置 FluidUI 視窗：列與欄、間距、尺寸、換行、格線、捲動及窄螢幕。"
slug: "experimental/fluidui/layout"
sourcePath: "experimental/fluidui/layout.md"
---

FluidUI 的版面配置採用與 CSS 相同的 flexbox，但不使用樣式表。您可以將元素放入列與欄中，再呼叫其方法來設定間距和尺寸。如果尚未建立視窗，請先參閱[快速入門](/experimental/fluidui/first-app/)。

## 列與欄

`fluidui.FlexRow`會將子元素由左至右排列，`fluidui.FlexColumn`則由上至下排列。兩者都可接受任意數量的元素，包括其他列與欄：

```go
fluidui.FlexColumn(
	fluidui.Text("Delete this file?"),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Delete").Variant(fluidui.Destructive),
	).Gap(8),
).Gap(12).Padding(24)
```

最外層元素會填滿視窗，除非您為其指定寬度或高度。

## 間隙與內距

`Gap`是子元素之間的空間。`Padding`是元素邊緣內側的空間，`Margin`則是其外側的空間。尺寸使用邏輯像素，因此在高密度螢幕上看起來也相同。

`Padding`和`Margin`可接受一個值來設定所有邊、兩個值依序設定上下及左右，或四個值依序設定上、右、下、左。其他數量的值都會被忽略。`GapXY(row, column)`可為列與欄設定不同的間隙。

## 鏈式方法與 FlexStyle

各指南採用鏈式方法。[元件頁面](/experimental/fluidui/reference/components/)則常改用帶有`fluidui.FlexStyle`的`fluidui.NewFlex`。兩者產生的結果相同：

```go
fluidui.FlexColumn(title).Gap(12).Padding(24).Align(fluidui.AlignCenter)

fluidui.NewFlex(fluidui.FlexStyle{
	Direction:  fluidui.Column,
	Gap:        12,
	Padding:    fluidui.AllEdges(24),
	AlignItems: fluidui.AlignCenter,
}, title)
```

| 方法 | `FlexStyle`欄位 |
| --- | --- |
| `FlexRow`, `FlexColumn` | `Direction: fluidui.Row`或`fluidui.Column` |
| `Gap(12)` | `Gap: 12` |
| `Padding(24)` | `Padding: fluidui.AllEdges(24)` |
| `Align(a)` | `AlignItems: a` |
| `AlignSelf(a)` | `AlignSelf: a` |
| `Justify(j)` | `Justify: j` |
| `Wrap()` | `Wrap: fluidui.Wrap` |
| `Grow(1)` | `Grow: 1` |
| `NoShrink()` | `NoShrink: true` |
| `Basis(l)`, `Width(l)`, `Height(l)` | `Basis: l`, `Width: l`, `Height: l` |

留空的`FlexStyle`表示列。`WithFlex(style)`會取代元素的完整版面配置樣式，因此未指定的欄位會被重設。若只要變更一項設定，請改用對應的方法。

## 尺寸

除非另有指定，元素的大小會以容納其內容所需為準。尺寸是`fluidui.Length`：

- `fluidui.Px(280)`是固定數量的邏輯像素。
- `fluidui.Percent(50)`是父元素的一半。請寫成`50`，而不是`0.5`。
- `fluidui.TextPx(32)`與`Px`類似，但會隨系統文字大小調整。請用它設定容納文字之控制項的高度。

將其中一種傳入`Width`、`Height`、`MinWidth`、`MaxWidth`、`MinHeight`或`MaxHeight`。此外也有簡便方法：

| 方法 | 作用 |
| --- | --- |
| `Size(48, 48)` | 以像素設定寬度和高度 |
| `Fluid()` | 寬度為100% |
| `Fill()` | 寬度和高度為100% |

## 放大與縮小

在列或欄中，`Grow`會分配剩餘空間。設定為`Grow(2)`的元素獲得的空間，是設定為`Grow(1)`之元素的兩倍。`Basis`是分配空間前，元素沿列或欄方向的起始尺寸。

若要讓各欄無論內容為何都具有相同寬度，請將每一欄的起始尺寸設為零：

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("One")).Grow(1).Basis(fluidui.Px(0)),
	fluidui.Card(fluidui.Text("A much longer second card")).Grow(1).Basis(fluidui.Px(0)),
).Gap(12)
```

空間不足時，元素會縮小，甚至可縮至完全消失。因此，請在有需要之處設定`MinWidth`或`MinHeight`，或呼叫`NoShrink`讓元素維持其尺寸：

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("Fixed")).Width(fluidui.Px(120)).NoShrink(),
	fluidui.Card(fluidui.Text("The rest")).Grow(1),
).Gap(12)
```

## 對齊

`Justify`會沿著列或欄排列子元素。`Align`則沿其交叉方向排列子元素。兩者都設定在父元素上。

- `Justify`：`JustifyStart`、`JustifyCenter`、`JustifyEnd`、`SpaceBetween`、`SpaceAround`及`SpaceEvenly`。
- `Align`：`AlignStretch`、`AlignStart`、`AlignCenter`、`AlignEnd`及`AlignBaseline`。如果都不設定，子元素會沿交叉方向延展。

每個名稱都位於`fluidui`套件中，例如`fluidui.SpaceBetween`。`AlignSelf`可讓單一子元素採用與其他子元素不同的設定，`Center()`則會在兩個方向上將子元素置中。

## 換行

當子元素無法容納時，`Wrap()`可讓列接續到新的一行。為每個子元素設定`Basis`作為其偏好的寬度，並設定`Grow(1)`來填滿所在行。

## 格線

若要讓各列與各欄彼此對齊，請使用`fluidui.NewGrid`。指定每一欄的寬度後，子元素會依序填入儲存格：

```go
fluidui.NewGrid(fluidui.GridStyle{
	Columns: []fluidui.GridTrack{fluidui.FixedTrack(120), fluidui.FractionTrack(1)},
},
	fluidui.Text("Name"),
	fluidui.Input().Fluid(),
	fluidui.Text("Email"),
	fluidui.Input().Fluid(),
	fluidui.Button("Save").InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1}),
).Gap(12)
```

`FixedTrack` 表示以像素為單位的寬度，`FractionTrack` 表示剩餘空間的占比，而
`ContentTrack` 的寬度與其內容相同。`InGrid` 會放置一個子項目。欄從 1 開始計數，
`ColumnSpan` 若為 `-1`，則會延伸至最後一欄。

## 捲動

視窗本身不會捲動。請將可能無法完整容納的內容放入`fluidui.ScrollArea`：

```go
fluidui.ScrollArea(
	fluidui.FlexColumn(rows...).Gap(8).Fluid(),
).Fill()
```

- 捲動區域的初始尺寸為300乘以200。請使用`Fill`、`Size`或`Height`為其設定尺寸。
- 在其中放入一個列或欄，再將其他所有內容附加到該列或欄。
- 內容只會維持其要求的寬度，因此請加入`Fluid()`以填滿區域。

若是很長的記錄清單，請使用`fluidui.List`。它會自行捲動，而且只建立可見範圍內的列：請參閱[筆記應用程式](/experimental/fluidui/notes-app/)。

## 窄視窗與手機

相同的版面配置會在桌面電腦與手機上執行，因此請允許其換行。這個程式包含一個側邊欄，旁邊排列數張卡片。在寬視窗中，兩者會並排顯示。空間不足以同時容納兩者時，內容會移到側邊欄下方：

<!-- compile: layout -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// bookCard is one book in the list.
func bookCard(title, author string) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(title).Weight(600),
		fluidui.Text(author).FontSize(12).Muted(),
	).Gap(4).Padding(16).Basis(fluidui.Px(180)).Grow(1)
}

func library() fluidui.Element {
	sidebar := fluidui.FlexColumn(
		fluidui.Text("Library").FontSize(20).Weight(700),
		fluidui.Button("All books").Variant(fluidui.Secondary),
		fluidui.Button("Reading now").Variant(fluidui.Ghost),
		fluidui.Button("Finished").Variant(fluidui.Ghost),
	).Gap(8).Padding(16).Basis(fluidui.Px(200)).Grow(1).
		Background(fluidui.Solid(fluidui.ColorMuted))

	content := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("All books").FontSize(24).Weight(600),
			fluidui.Button("Add book"),
		).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12),
		fluidui.FlexRow(
			bookCard("Middlemarch", "George Eliot"),
			bookCard("Kindred", "Octavia E. Butler"),
			bookCard("Stoner", "John Williams"),
			bookCard("Beloved", "Toni Morrison"),
			bookCard("Orlando", "Virginia Woolf"),
		).Wrap().Gap(12),
	).Gap(16).Padding(24).Basis(fluidui.Px(400)).Grow(4)

	return fluidui.ScrollArea(
		fluidui.FlexRow(sidebar, content).Wrap().Fluid().MinHeight(fluidui.Percent(100)),
	).Fill()
}

func main() {
	app := application.New(application.Options{
		Name: "Library",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Library", Width: 900, Height: 560,
		Content: window.Content(library),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- 側邊欄要求200像素，內容則要求400。當視窗寬度小於600時，`Wrap`會將兩者排成兩行。接著，`Grow`會讓兩者分別橫向延展以填滿視窗。
- 在寬視窗中，內容獲得的成長空間是側邊欄的四倍。
- 卡片也會以相同方式換行，每行顯示三張、兩張或一張。
- `MinHeight(fluidui.Percent(100))`會讓頁面高度至少與視窗相同。

若要在不調整視窗大小的情況下查看窄版配置，請擷取其圖片：

```sh
wails3 shot --width 390 --height 800
```

[手機與平板電腦](/experimental/fluidui/mobile/)說明如何在裝置上執行。

下一步：[狀態與繫結](/experimental/fluidui/state/)。
