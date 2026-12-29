---
title: "实验性功能"
description: "Wails v3 中正在进行的实验汇总——介绍这些实验是什么、为何存在，以及如何提供反馈。"
slug: "experimental"
sourcePath: "experimental/index.md"
---

@note{type="caution" title="这里有实验性功能"}
顾名思义，本节中的所有内容都是实验性的。这里的大多数功能都需要主动启用，默认处于关闭状态；所有功能都可能在不同版本之间改变形式、重命名，甚至完全移除。除非已做好应对频繁变动的准备，否则不要让任何关键功能依赖这些实验。

@end

## “实验性”意味着什么

Wails 公开发布实验性功能。我们认为实验中的想法很有前景，值得尽早交到你手中，但尚未决定完全采用。我们之所以*发布*它，是因为在决定它是否成为 Wails 永久受支持的一部分之前，我们希望了解它在实际使用中的表现。

这意味着本节中的所有内容都有以下几个特点：

- <strong>需要主动启用。</strong>实验绝不会改变`wails3`的默认行为。你需要有意启用它们（通常使用环境变量或构建标志）；关闭它们后，现有工作流不会发生任何变化。使用 FluidUI 模板创建项目或使用`WAILS_EXP_FLUIDUI=1`即可启用 FluidUI。Constructor 是个例外：`wails3 constructor`无需这两者即可工作，运行它本身就表示选择启用。请参阅[启用它](/experimental/fluidui/#turn-it-on)。
- <strong>它可能不会保留下来。</strong>有些实验会发展为稳定功能，有些则会被彻底重做或弃用。相比只发布已经完全确定的内容，我们更愿意公开尝试并快速吸取经验。
- <strong>API 尚未冻结。</strong>在实验逐渐成形的过程中，名称、标志、默认值和行为可能会随版本变化。发布说明会指出这些变更，但不要期待稳定功能所具有的稳定性保证。

## 我们希望收到你的反馈

这是最重要的部分。实验能否继续取决于实际使用者的反馈。如果你尝试了其中一项，我们确实希望了解：

- 它是否适用于你的项目？哪些地方不尽如人意？
- 它是否更快、更清晰、更易用——还是不值得切换？
- 需要满足哪些条件，你才会默认使用它？

最有用的反馈应当具体说明：你运行了什么、预期结果是什么、实际发生了什么。每项实验在 GitHub Discussions 的**实验**类别中都有自己的讨论帖。

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="实验讨论区" href="https://github.com/wailsapp/wails/discussions/categories/experiments" description="找到你所用实验的讨论帖，告诉我们使用效果如何、哪些地方出了问题，或者还缺少什么。"}
@end

## 当前实验

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="FluidUI" href="/experimental/fluidui/" description="使用 Go 构建无需 Web 前端的原生桌面应用程序。界面仅由一个 Go 文件定义、通过 GPU 绘制，并且 AI 代理可以查看和操作它。"}
@linkcard{title="Constructor" href="/experimental/constructor/" description="基于 FluidUI 工具包以可视化方式布置视图，将其连接到 Go，然后构建应用程序并打包。"}
@linkcard{title="Wake" href="/experimental/wake/" description="试用原生 YAML 构建系统：在一个向导中创建并配置项目，构建项目并打包，或者检查从 Taskfile 单向迁移的内容。"}
@linkcard{title="无 CGO 构建" href="/experimental/purego/" description="使用 CGO_ENABLED=0 构建 macOS 和 Linux 应用：无需 C 工具链，无需 Docker 即可交叉编译。通过 WAILS_PUREGO=1 或 purego 构建标签启用。"}
@end
