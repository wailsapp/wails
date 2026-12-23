---
title: "视图中的动效"
description: "为 FluidUI JSON 视图添加进入、退出、悬停、预设、效果和变形状态"
slug: "experimental/fluidui/motion/views"
sourcePath: "experimental/fluidui/motion/views.md"
---

无需编写 Go 代码，视图文件就能实现本指南中的大多数功能。任何节点都可以有一个 `motion` 键，它会在相同的微件上提供与 Go 相同的 `MotionSpec`、组件转场和变形状态。与文件的其余部分一样，它会在应用程序运行时重新加载。

## 进入和退出

`enter` 指定节点如何进入视图，`exit` 指定节点如何离开视图。两者都可以指定 `preset` 中任意一种 97 动画，并分别以秒为单位设置自己的 `duration` 和 `delay`：

<!-- view: title -->
```json
{
  "id": "title",
  "type": "heading",
  "props": { "text": "Welcome", "level": 2 },
  "motion": {
    "enter": { "preset": "fadeInUp", "duration": 0.3, "delay": 0.1 },
    "exit": { "preset": "fadeOutDown", "duration": 0.2 }
  }
}
```

当 `visible` 绑定隐藏节点时，会播放 `exit`；再次显示节点时，会重新播放进入动画。

如果省略时间，则由 `transition` 提供；如果它也未指定，则使用预设自身的时间。只有 `exit.delay` 要求等待时，退出才会等待。

除了使用预设，还可以通过 `enter` 指定节点的起始状态，通过 `exit` 指定其结束状态。动画会在该状态与节点的布局状态之间进行：

<!-- view: card -->
```json
{
  "id": "card",
  "type": "card",
  "motion": {
    "enter": { "opacity": 0, "y": 24 },
    "exit": { "opacity": 0, "scale": 0.9 },
    "hover": { "scale": 1.03 },
    "tap": { "scale": 0.97 },
    "transition": { "duration": 0.3, "ease": "easeOut" }
  },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

当 `hover`、`tap` 和 `focus` 为 true 时，它们会生效。

以下属性可以制作动画：`opacity`、`x`、`y`、`xPercent`、`yPercent`、`scale`、`scaleX`、`scaleY`、`rotate`、`blur`、`brightness`、`saturation`、`contrast`、`grayscale` 和 `sepia`。

文件也可以在 `enter` 和 `exit` 旁边指定 `"preset": "fadeInUp"` 和 `"exitPreset": "fadeOutDown"`。这是表达相同内容的旧写法，仍然有效；下次在 Constructor 中编辑时会将其移入新位置。

## 过渡

`transition` 接受以秒为单位的 `duration` 和 `delay`、`ease` 以及 `repeat`，其中 -1 表示永远持续。它会为 `enter` 和 `exit` 未指定的部分以及悬停、按下、效果和状态设置时序。对于弹簧，只需使用 `spring`：`default`、`gentle`、`wobbly`、`stiff`、`slow`、`snappy` 或 `molasses`。

`ease` 可以是 `linear`、`easeIn`、`easeOut`、`easeInOut`、`sineOut`、`sineInOut`、`cubicOut`、`cubicInOut`、`expoOut`、`circOut`、`backOut`、`elasticOut` 或 `bounceOut`。效果或状态可通过 `linear`、`easeOut`、`easeInOut` 或弹簧进行变化。

## 效果

`effect` 是一种 [组件转场](/experimental/fluidui/motion/transitions/)，它会在 `visible` 绑定发生变化时播放，而节点会保留其在布局中的位置。它可以是 `fade`、`slide`、`scale`、`blur`、`wipe`、`iris`、`dissolve`、`pixelate`、`ripple` 或 `none`：

<!-- view: details -->
```json
{
  "id": "details",
  "type": "card",
  "motion": { "effect": "iris", "transition": { "duration": 0.6, "ease": "easeInOut" } },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

自定义着色器只能通过 Go 中的 `fluidui.TransitionShader` 使用。它是一段程序，而 `wails3 edit check` 没有可用于编译它的 GPU；此外，任何能够写入文件的程序都可以编写视图文件。

## 状态

`states` 定义节点的各种外观，`state` 指定节点的初始状态。`state` 绑定会选择其中一种状态，其变化是一种 [变形](/experimental/fluidui/motion/morphing/)。状态的 `style` 只包含与节点自身不同的部分，使用与文件其余部分相同的样式属性；`parts` 对其内部节点执行相同操作：

<!-- view: panel -->
```json
{
  "id": "panel",
  "type": "card",
  "style": { "width": "220px", "height": "90px", "background": "#3b4cca", "border-radius": "10px" },
  "motion": {
    "state": "small",
    "states": {
      "small": {},
      "large": {
        "style": { "width": "460px", "height": "170px", "background": "#d64678", "border-radius": "40px" },
        "parts": { "panel-text": { "style": { "opacity": "0.6" } } }
      }
    },
    "transition": { "duration": 0.6, "ease": "easeInOut" }
  },
  "bindings": { "state": { "source": "home.look", "mode": "oneWay" } },
  "children": [
    { "id": "panel-text", "type": "text", "props": { "text": "A morph between view states" } }
  ]
}
```

@image{src="/assets/guides/motion/view-morph.gif" alt="在两种状态之间变形的视图" expand}

将 `Look fluidui.Property[string]` 添加到视图背后的 Go 类型，然后将其设为 `large` 即可运行变形。空值表示初始状态。在组件文件中，状态只能重新设置组件自身根节点的样式，因为组件每次使用时，其内部节点都会被重命名。

## 页面和场景

`pages` 节点每次只显示一个子节点，将它们作为应用程序的各个屏幕。它的 `value` 绑定通过页面 ID 或名称指定要显示的页面，因此绑定到同一属性的切换组或导航菜单的顶层项目可以在页面之间切换。`motion.scene` 是一种 [场景转场](/experimental/fluidui/motion/scenes/)：它指定页面如何变化，以及两个页面上相匹配的节点如何从一个页面飞向另一个页面：

<!-- view: screens -->
```json
{
  "id": "pages_1",
  "type": "pages",
  "bindings": { "value": { "source": "home.page", "mode": "oneWay" } },
  "motion": {
    "scene": {
      "effect": "slide",
      "angle": 90,
      "transition": { "duration": 0.5, "ease": "easeInOut" },
      "links": [ { "from": "text_1", "to": "text_2", "fade": "through" } ],
      "parts": [ { "id": "text_3", "effect": "slide", "delay": 0.15 } ]
    }
  },
  "children": [
    { "id": "column_1", "type": "column", "name": "Home", "children": [
      { "id": "heading_1", "type": "heading", "props": { "text": "Good morning" } },
      { "id": "card_1", "type": "card", "children": [ { "id": "text_1", "type": "text", "props": { "text": "Recent project" } } ] }
    ] },
    { "id": "column_2", "type": "column", "name": "Projects", "children": [
      { "id": "heading_2", "type": "heading", "props": { "text": "Projects" } },
      { "id": "card_2", "type": "card", "children": [ { "id": "text_2", "type": "text", "props": { "text": "Open project" } } ] },
      { "id": "text_3", "type": "text", "props": { "text": "Website · Mobile app · Brand" } }
    ] }
  ]
}
```

配对始终由文件推断，而不是由节点自身声明：先配对具有相同 `motion.sceneKey` 的两个节点，再配对同一项目组件的两个实例，最后配对两个页面中在同类组件里处于相同位置的同一目录组件。此处，每个页面的第一个标题会相互配对，卡片也是如此。标题、卡片、图像、头像、统计数据、图表、表格、列表、进度条、徽章和图标会按位置配对；布局和连续文本则不会。配对节点内部的节点会随该配对一起移动。

文件只保留会改变推断结果的内容。带有 `"off": true` 的链接会排除一个配对，而在两个原本不会配对的节点之间添加链接则会建立配对。链接还可以指定 `fit`（`stretch`、`width` 或 `position`）、`fade`（`through`，或使用 `across` 跨越整个场景；文本默认跨越）、`delay` 和 `transition`。部件可让节点拥有自己的进入动画：`effect`、`delay` 和 `transition`，并可像效果一样设置 `distance`、`angle`、`scale` 和 `blur`。场景上的 `effect` 可以是 `fade`、`slide`、`scale`、`blur` 或 `none`，`noMorph` 会排除推断出的配对。

在 Constructor 中，选择页面节点并打开 **动效**，即可查看和更改所有这些设置，并在画布上播放。

## 检查

`wails3 edit check` 会像验证文件其余部分一样验证动效，并指出错误及你可能想表达的内容：

```text
home.view.json node card property motion.enter.opcity: unknown property; did you mean opacity?
```

`wails3 edit list` 会在 `motion` 下输出 `motion` 接受的内容：它的键、属性、预设、常用进入和退出动画、缓动、弹簧及效果。`wails3 mcp` 中的 `wails_view_catalog` 工具会向代理提供相同的信息，而 `wails_view_check` 会对其进行验证。

Constructor 的画布会显示处于静止状态的节点，因此动效不会妨碍编辑，并且保存时会保留 `motion` 键。它的 Inspector 中有一个 Motion 选项卡，其中包含 Enter 和 Exit；使用 Play 可以在画布上同时预览两者，而不会更改文件。`wails3 shot` 和 `wails_view_shot` 用于显示动效的结束位置。减少动态效果的行为与[在 Go 中](/experimental/fluidui/motion/#reduced-motion)相同。

`wails3 edit eject` 会将动效编写为 Go 代码，即 `WithMotion` 和 `WithAnimationPreset`；页面节点则编写为 `fluidui.Pages`，并明确写出其场景中的配对。变形状态需要用 Go 代码说明发生了哪些变化，因此它会留下一个列出这些状态名称的 `TODO`。

视图可以为 `blur` 和 `brightness` 等滤镜添加动画，并支持上文所述的 `wipe` 效果。有些功能仅在 Go 中提供：文本动效、`WithWipe`、变体、拖动、时间线、粒子、玻璃和着色器。`go-element` 节点可以将其中任何一种功能放入视图中：请参阅项目 `AGENTS.md` 中的视图指南。

下一步：[屏幕截图与 AI 智能体](/experimental/fluidui/agents/)。
