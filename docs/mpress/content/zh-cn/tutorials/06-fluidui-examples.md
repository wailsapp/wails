---
title: "FluidUI 示例"
description: "六个可供阅读、运行和保留的小型原生应用：笔记、任务看板、仪表板、聊天、图库和主题设置"
slug: "tutorials/06-fluidui-examples"
sourcePath: "tutorials/06-fluidui-examples.md"
---

每个示例都是一个小巧完整的 FluidUI 应用，带有自己的示例数据，因此首次运行时无需账户和网络也显得内容充实。每个示例都足够简短，可以一次读完；每个项目的`README.md`都说明了要关注的内容。

@note{type="caution" title="实验性功能"}
FluidUI 是一项需要主动启用的实验性功能。阅读本页之前，请先[将其启用](/experimental/fluidui/#turn-it-on)。

@end

## 获取一个示例

在 Constructor 的“开始”屏幕中打开**示例**选项卡，选择一个示例，然后为其指定名称和文件夹。也可以在终端中运行：

```bash
wails3 init -n tasks -t demo-tasks
cd tasks
wails3 dev
```

启用[FluidUI](/experimental/fluidui/#turn-it-on)后，`wails3 init -l`会列出所有示例；`wails3 constructor`会打开一个项目，并通过 Connections 图显示各项之间的连接关系。

## 示例

| 模板 | 简介 | 展示内容 |
| --- | --- | --- |
| `demo-notes` | 带搜索、编辑器和保存功能的笔记应用 | 列表、文本、`{row.title}`行、无需编译的自定义组件、磁盘上的文件 |
| `demo-tasks` | 三列任务看板 | 使用鼠标或键盘拖放、重新排序、带表单的对话框、视图中的 Go、无需窗口即可测试拖动操作的测试 |
| `demo-dashboard` | 显示实时数据的销售仪表板 | 绑定到 Go 的图表、为属性提供数据的 goroutine、带绑定值的组件、自行绘制的自定义元素 |
| `demo-chat` | 根据内置鸟类指南回答问题的聊天应用 | 随内容增加而自动跟随的对话、逐词显示的回复、表单、动效 |
| `demo-gallery` | 带收藏功能的图片库 | 图片、虚拟网格、详情面板、全尺寸对话框、键盘导航 |
| `demo-settings` | 支持实时换肤、浅色和深色模式以及强调色的设置 | 带验证的表单、无需编译的主题文件、`SetFamily`和`SetAppearance`、保存到磁盘 |

每个示例都使用`pkg/fluidui`中的公共 API 编写，视图文件与对应的 Go 代码并列放置，因此可以复制任何有用的内容。
