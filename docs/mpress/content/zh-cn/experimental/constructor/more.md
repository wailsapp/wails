---
title: "背景、shadcn 导入、动效、窗口和构建"
description: "背景、转换 shadcn/ui 前端、动效、更多窗口，以及构建包含视图的项目。"
slug: "experimental/constructor/more"
sourcePath: "experimental/constructor/more.md"
---

## 视图中的背景

`background` 支持 CSS 所支持的内容：颜色、`linear-gradient(...)`、`radial-gradient(...)`、`url(file)`及其多层叠加，并可配合使用`background-size`、`background-repeat`和`background-position`。`var(--w-accent)`标记用作色标，并会随主题变化：

<!-- view: background -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px", "border-radius": "16px",
  "background": "#102030 url(photo.jpg)",
  "background-size": "cover", "background-repeat": "no-repeat", "background-position": "center"
} }
```

系统会像处理`image`组件的`src`一样查找、打包并跟踪图像文件，缺失的图像则会在`background`中报告。图像的放置方式与 CSS 中相同，因此如果没有`background-size`，图像会以其原始尺寸重复平铺。控件会填充自身，因此渐变或图像应放在其外围容器上，视图也会对此作出说明。在`card`或`dialog`上，`background`只会替换填充。皮肤仍保留边框、阴影和圆角。`"overflow": "hidden"`会将子项限制在圆角框内。

## 转换 shadcn/ui 前端

FluidUI 最初是[shadcn/ui](https://ui.shadcn.com)的移植版本，因此可以较为直接地转换 shadcn 前端。如果你已有一个这样的前端，可用两条命令完成机械式转换。这些命令使用`../my-app`中的项目，因此请将它们指向你的项目：

```sh
# Colours and radius, including oklch values, for light and dark
wails3 edit import theme ../my-app/src/index.css my-app

# A JSON work list: every component, icon, Tailwind class and hook, and what each becomes
wails3 edit import shadcn ../my-app/src > conversion.json
```

然后将`conversion.json`连同`AGENTS.md`交给代理。它在`missing`下列出的内容目前都没有对应项，而`useState`、`useEffect`和处理程序必须改写为 Go。

## 让视图动起来

任何节点都可以有`motion`键，它在相同的微件上提供与 Go 相同的动效：

@image{light="/assets/constructor/motion-tab-light.webp" dark="/assets/constructor/motion-tab-dark.webp" alt="检查器中 Save 按钮的 Motion 选项卡：按钮如何进入和离开、悬停和按下时的行为及其时序" expand}

```json
{
  "id": "card", "type": "card",
  "motion": {
    "preset": "fadeInUp",
    "exit": { "opacity": 0 },
    "hover": { "scale": 1.03 },
    "transition": { "duration": 0.4, "ease": "easeOut" }
  }
}
```

它还接受`enter`、`tap`、`focus`、`exitPreset`、`effect`（例如`iris`），以及带有`state`绑定的`states`，用于在不同外观之间变形。`wails3 edit check`会验证它，而`wails3 edit list`会在`motion`下输出它接受的内容。自定义着色器只能使用 Go。

### 在屏幕之间切换

Library 的 Layout 组中有一个**Pages**节点，它每次只显示其中一个页面。将其值绑定到导航菜单或切换组所用的同一属性，选择项目时便会切换页面。在 Layers 中选择 pages 节点，然后打开**Motion**。其中的**Scene**部分会在画布上播放切换效果，让两个页面中相互匹配的内容从一页飞向另一页。

@image{light="/assets/constructor/scene-section-light.webp" dark="/assets/constructor/scene-section-dark.webp" alt="pages 节点的 Scene 部分：从 Home 到 Projects、Play 和 Back、拖动条、从下方滑入的页面，以及它建议的两组配对——标题和卡片" expand}

它会根据组件的类型和位置建议配对，但在你作出更改之前不会写入任何内容。你可以关闭某个配对，为其设置适配、淡化或延迟效果；也可以从每个页面各选一个组件来添加配对，或为任意组件单独设置进入效果。拖动拖动条可将场景停在某个时刻。选择页面上的组件后，其 Motion 选项卡会显示它将飞向何处，并可接受场景键，以便按名称配对。请参阅[在屏幕之间移动](/experimental/fluidui/motion/scenes/)。

## 添加另一个窗口

每个视图都是一个窗口。在 Constructor 的 Project 选项卡中选择**New view…**，或运行`wails3 edit new view billing`。这两种方式都会创建`views/billing.view.json`和`views/billing.go`，且无需更改`main.go`。新类型需要编译，因此正在运行的应用程序会重新构建。

要显示该视图，请将按钮连接到内置操作`open:billing`。按钮的<strong>On click…</strong>会列出所有其他视图，你也可以在文件中编写：

```json
{ "id": "billing", "type": "button", "props": { "label": "Billing" },
  "events": { "click": "open:billing" } }
```

它会在自己的窗口中打开；如果已经显示，则会移到前台。在 Go 中，对位于窗口内的视图调用`OpenView("billing")`。`main.go`显示第一个视图的方式与显示任何窗口相同，并在`app.Window.NewFluidUIWindow`中使用`Content: view.Content(page)`。这里省略的标题或尺寸会取自视图文件。

`wails3 edit --view billing.view.json`会在 Constructor 中打开它。

## 构建包含视图的项目

Deploy 面板底部的 Build 和 Package 分别是`wails3 build`和`wails3 package`。视图、组件和主题都会嵌入应用程序，因此应用程序不需要其他文件，也不会监视更改。Deploy 页面的 Pipeline 会根据[Wake](/experimental/wake/)的计划绘制各个步骤，并在执行过程中跟踪它们；Wake 是由`wails.yaml`配置的构建系统。单击已完成的步骤可查看其产物，单击失败的步骤可查看失败原因。

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy 页面：Package 的产物、面板底部的 Build 和 Package，以及 Pipeline" expand}

任一命令完成后，Console 会提供**Open built app**以运行构建结果，状态行则会显示对应的文件：执行 Package 后，在 Linux 上是 AppImage，在 macOS 上是`.app`，在 Windows 上是`.exe`。它的运行方式与客户获得的副本相同，不采用 Constructor 的软件渲染设置，因此在没有 GPU 的计算机上，你会看到应用程序自己的对话框。**Reveal**会在文件管理器中选中该文件。Package 还会列出它创建的所有内容，并为每一项提供**Open**和**Reveal**。对`.deb`或`.rpm`执行 Open，会将其交给相应的安装程序处理。Run 的构建产物保留在`.wails/`中，不会出现在列表里。一次只能运行一条命令，因此当应用程序正在运行时，Build 和 Package 会先询问是否停止它。

下一步：[Constructor 命令](/experimental/constructor/commands/)。
