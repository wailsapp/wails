---
title: "月度更新：2026年12月"
description: "次版本改为每两周发布一次，GPU 渲染的 UI 进入测试阶段，Wails v2进入维护模式。"
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
image: "/assets/blog-images/christmas-2026.webp"
sourcePath: "blog/monthly-update-december-2026.md"
---

@image{src="/assets/blog-images/christmas-2026.webp" alt="戴着圣诞帽的 Wails 标志，位于一座旁边有雪人的雪中冬日小屋和一片日落时摆着烧烤架的澳大利亚海滩之间。" expand}

欢迎阅读第一期 Wails 月度更新。每个月，我们都会分享 Wails 发布方式的变化、我们正在开展的工作，以及你需要提前规划的事项。

## 次版本改为每两周发布一次

发布v3.0.0时，我们计划每周发布一个新的次版本。但实际上并没有做到：v3.1.0于11月1日发布，此后再没有发布过新的次版本。

对于非每夜构建版本来说，一个月的等待时间太长了。修复和新功能一直在进入每夜构建版本，但如果你锁定使用稳定版本，就看不到这些更改。

因此，我们将调整发布节奏。<strong>今后次版本将每两周发布一次。</strong>两周一次的节奏是我们能够坚持下去的，而且与此前相比，你仍能更早地获得更改。

其他一切保持不变：

- **每夜构建版本**照常提供，供希望在更改合入后第一时间获取最新更改的用户使用。
- **热修复**在有紧急问题需要修复时，仍以补丁版本的形式发布。
- <strong>`@latest`</strong>仍会解析为最新的稳定版本，我们也仍然建议在生产环境中锁定确切版本。

有关版本、标签和渠道的工作方式，请参阅[发布策略](/contributing/release-policy/)。

## GPU 渲染的 UI 正在测试中

我们一直在为 Wails 构建一个 GPU 渲染的 UI 工具包，目前一小批早期测试者正在试用。到目前为止，效果看起来不错。

借助它，你可以完全用 Go 构建原生桌面应用程序，无需 Web 前端。你用 Go 编写界面，由 GPU 在 Wails 窗口中绘制。你的服务、事件以及 Wails 的其他部分都与现在一样工作。

下面是用该工具包重新构建的`wails3 setup`。它与 Web 版向导拥有相同的步骤、文字和行为，只是以原生方式绘制：

@image{light="/assets/screenshots/fluidui/setup-welcome-light.png" dark="/assets/screenshots/fluidui/setup-welcome-dark.png" alt="由 FluidUI 工具包绘制的 wails3 设置向导欢迎步骤，包含 Wails 标志、Let's Start 按钮，以及列出七个设置阶段的侧边栏。" expand}

*API 非常灵活，你可以让 GPU 应用看起来与 Web 应用一模一样。*

### 使用 Go 构建

- <strong>在 Windows 和 Linux 上无需 C 编译器。</strong>应用程序在禁用 CGO 的情况下构建。对平台图形 API 的调用通过 purego 完成，文本整形也在 Go 中完成。
- <strong>每个平台都使用原生图形 API。</strong>macOS 上使用 Metal，Windows 上使用 Direct3D 11，Linux 上通过 GTK 4使用 OpenGL。GPU 窗口不会创建 webview。
- <strong>界面由 Go 运行。</strong>布局、输入和动画都在 Go 中运行。GPU 负责绘制形状、阴影、裁剪和透明效果，窗口中只有发生变化的部分才会重绘。

### 工具包包含哪些内容

- <strong>组件。</strong>移植了 shadcn/ui 目录中全部64个组件系列，从按钮和表单到图表、数据表格、侧边栏和抽屉。默认提供浅色和深色主题。
- <strong>布局。</strong>Flexbox 和网格布局引擎，支持响应式表单和文本基线对齐。
- <strong>富内容。</strong>文本编辑、语法高亮、1,866个 Lucide 图标、地图、工作流画布、视频播放和 PDF 查看器。
- <strong>动效。</strong>弹簧动画、关键帧、时间轴、手势驱动的动画，以及97个现成的动画预设。
- <strong>原生窗口。</strong>半透明侧边栏在 macOS 上使用毛玻璃效果，在 Windows 11上使用 Mica。在 Linux 上，如果合成器支持，桌面会对其进行模糊处理。

### 配套工具

- <strong>模板。</strong>提供六种可作为起点的应用布局：半透明侧边栏、托盘应用、导航栏位于侧边栏之上、列表与详情并排、分步设置流程，以及命令启动器。
- <strong>实时检查器。</strong>在运行中的应用里选择任意元素，即可查看其布局、它在代码中的创建位置以及常见的无障碍问题，并实时编辑其属性。
- <strong>重新构建后保留状态。</strong>在`wails3 dev`下保存 Go 文件后，重新构建的应用打开时会保留相同的值、标签页、滚动位置和光标位置。
- **无需窗口即可截图。**`wails3 shot`会将应用直接绘制为图像。上面的设置向导截图也是用同样的方式生成的。
- <strong>专为 AI 智能体打造。</strong>智能体可以通过 MCP 创建项目、添加组件、截取屏幕截图，并使用虚拟鼠标和键盘输入操控应用。
- <strong>移植现有应用。</strong>一个 Claude Code 技能可以将 Wails v3的 Web 前端（React、Vue、Svelte 或纯 JavaScript）移植到原生窗口。你的 Go 服务保持不变。

它目前仍是早期预览版。文件格式可能会发生变化，对手机和平板电脑的支持也还处于早期阶段。等它可以供你试用时，我们会分享更多信息。

## Wails v2已进入维护模式

发布v3.0.0时，我们曾表示v2不会消失，并将继续获得关键更新。从现在起，这具体意味着：

- <strong>不再添加新功能。</strong>我们不会再为v2添加功能，也不会接受新的功能拉取请求。新功能应在v3中实现。在v3.0.0于2026年10月26日发布之前提交的功能拉取请求，仍会针对v2进行审查。
- <strong>错误修复将持续到2027年4月26日。</strong>在v3.0.0发布后的六个月内，即直至2027年4月26日，我们将继续修复v2的错误，并接受针对它的错误修复拉取请求。
- <strong>安全更新将继续提供。</strong>我们将继续为v2发布安全修复。

如果你仍在使用v2，现在正是规划迁移的好时机。[v3迁移指南](/migration/v2-to-v3/)介绍了相关变更，你也可以在[Discord](https://discord.gg/JDdSxwjhGf)或[GitHub Discussions](https://github.com/wailsapp/wails/discussions)中提问。

感谢你使用 Wails 进行开发。下个月见！

祝所有过圣诞节的朋友圣诞快乐！
