---
title: "组件库"
description: "创建一个包含 FluidUI 组件实时展示库的项目，其中包括按钮、图表、地图和 PDF 查看器，并可复制其中任一组件的 Go 代码。"
slug: "experimental/fluidui/components"
sourcePath: "experimental/fluidui/components.md"
---

有一个模板展示了许多组件，而且每个组件都可以实际操作。使用该模板创建项目：

```sh
wails3 init -n components -t fluid-components
cd components
wails3 dev
```

## 浏览组件库

@carousel{label="组件库"}
@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="组件库：左侧是各分区的侧边栏，其上方有搜索框；右侧是包含统计信息块、图表、日历和任务表格的仪表板" expand}

**仪表板。**侧边栏列出了各个分区。在**查找组件**中输入内容以缩小范围，然后选择一个分区即可跳转到该分区。
---
@image{light="/assets/fluidui/components-buttons-light.webp" dark="/assets/fluidui/components-buttons-dark.webp" alt="四种样式的按钮、长按确认按钮、头像组、带分隔线的图像对比、输入框、标签输入框、日期和时间选择器、滑块及旋钮" expand}

<strong>控件。</strong>按钮、仅长按时才确认的按钮、头像、图像对比、输入框、标签、日期和时间、滑块及旋钮。
---
@image{light="/assets/fluidui/components-charts-light.webp" dark="/assets/fluidui/components-charts-dark.webp" alt="按地区显示每周活动的条形图、显示总数的环形图，以及展示工作区存储空间的矩形树图" expand}

<strong>图表。</strong>条形图、环形图和矩形树图，支持悬停、选择和图例。
---
@image{light="/assets/fluidui/components-data-grid-light.webp" dark="/assets/fluidui/components-data-grid-dark.webp" alt="包含800个文件的数据网格，支持调整列宽和分页；绘制心形的像素网格；以及带工具栏的富文本编辑器" expand}

<strong>数据网格和富文本。</strong>排序、调整大小、重新排序和分页、像素网格，以及可编辑的富文本。
---
@image{light="/assets/fluidui/components-graph-light.webp" dark="/assets/fluidui/components-graph-dark.webp" alt="关系图、带有相连节点和缩略图的工作流构建器、虚拟卡片网格，以及可编辑网格" expand}

<strong>图和网格。</strong>关系图、工作流构建器、包含1,200张卡片的虚拟网格，以及单元格可编辑的网格。
---
@image{light="/assets/fluidui/components-inspectors-light.webp" dark="/assets/fluidui/components-inspectors-dark.webp" alt="检查器内含搜索框、路径栏、大纲、属性列表和盒模型，下方是可停靠工作区" expand}

<strong>检查器和停靠。</strong>搜索、大纲、属性列表和盒模型，以及可以拖开后重新放回的面板。
---
@image{light="/assets/fluidui/components-terminal-light.webp" dark="/assets/fluidui/components-terminal-dark.webp" alt="支持 ANSI 颜色的终端、图标按钮和开关、对话框启动器、三种语气的通知、进度指示和卡片堆叠" expand}

<strong>终端和反馈。</strong>终端、图标工具、对话框、通知、进度指示和卡片堆叠。
---
@image{light="/assets/fluidui/components-conversation-light.webp" dark="/assets/fluidui/components-conversation-dark.webp" alt="通知、进度指示、卡片堆叠、排版示例，以及包含消息、活动行和消息编辑器的对话" expand}

<strong>对话。</strong>带头像和活动状态的消息，以及用于撰写下一条消息的编辑器。
---
@image{light="/assets/fluidui/components-map-light.webp" dark="/assets/fluidui/components-map-dark.webp" alt="地图分区：悉尼的 OpenStreetMap 地图图块上方有城市搜索框，地图上有城市标记和缩放按钮" expand}

<strong>地图。</strong>移动地图时会加载 OpenStreetMap 图块，并可使用搜索框查找城市。
---
@image{light="/assets/fluidui/components-pdf-light.webp" dark="/assets/fluidui/components-pdf-dark.webp" alt="PDF 查看器正在显示《This is Wales》宣传册：左侧是下方标有页码的纵向页面缩略图，旁边是以173% 缩放显示的封面，上方有翻页和缩放控件" expand}

<strong>PDF 查看器。</strong>它使用 Go 读取并绘制文档，提供页面缩略图、翻页和缩放控件。
@end

### 切换浅色和深色模式

页眉中的开关可在浅色与深色模式之间切换，窗口也会跟随桌面的设置。使用此开关后，它会保持所选模式，直到桌面设置下次发生变化。

## 包含的内容

- 控件：按钮、仅长按时才确认的按钮、开关、滑块、旋钮、输入框、标签、日期和时间、颜色、菜单及上下文菜单。
- 数据：支持排序、调整大小、重新排序和分页的数据网格，以及单元格可编辑的数据网格；包含
  1,200 张卡片的虚拟网格；树、属性列表和大纲。
- 图表：条形图、环形图、矩形树图、色调曲线和关系图。
- 文档：可编辑的富文本、Markdown、统一差异、终端和 PDF 查看器。
- 布局：可以拖开后重新放回的停靠面板、网格布局、卡片堆叠和对话框。
- 对话：带头像和活动状态的消息，以及用于撰写下一条消息的编辑器。
- 媒体：带滑块的图像对比、头像和图标。

## 查找代码

`main.go`用于打开窗口。其中的所有内容都属于`gallery`包，仅使用`github.com/wailsapp/wails/v3/pkg/fluidui`构建，不使用 Wails 的其他功能。每个分区都是`Demo`上的一个方法，返回对应的窗口部分。要查看某个分区的构建方式，请找到相应方法，例如`gallery/maps.go`中的`func (d *Demo) maps()`，然后将所需内容复制到自己的项目中。

组件库全程使用该工具包自身的微件，因此你在此处看到的微件都可以直接使用。`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid`等内容介绍了各个微件。

接下来：[组件](/experimental/fluidui/reference/components/)，每个组件都有单独的页面，其中包含图片、示例和 API。
