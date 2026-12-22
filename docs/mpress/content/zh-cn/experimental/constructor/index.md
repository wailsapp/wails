---
title: "Constructor"
description: "使用 Constructor 直观地布置视图，将其连接到 Go，并基于 FluidUI 工具包构建和打包应用程序。"
slug: "experimental/constructor"
sourcePath: "experimental/constructor/index.md"
---

@note{type="caution" title="实验性功能"}
Constructor 是一项需要主动启用的实验性功能。请先[将其启用](/experimental/fluidui/#turn-it-on)，并注意文件格式可能会随版本变化。

@end

Constructor 是视图的可视化编辑器：视图是使用纯 JSON 文件描述的屏幕，由与使用 Go 编写的[FluidUI](/experimental/fluidui/)应用程序相同的部件组成。
Constructor 使用您计算机上的 Go、gopls 和调试器，因此可在 macOS、Windows 和 Linux 上运行。它创建的应用程序也可以在[手机和平板电脑](/experimental/fluidui/mobile/)上运行。

开始之前，请按照 FluidUI 页面上的[将其启用](/experimental/fluidui/#turn-it-on)进行操作。本页假定你身边已有[创建应用程序](/experimental/fluidui/#create-an-application)中的`hello`项目；其中的[命令](/experimental/constructor/commands/)和[预期结果](/experimental/fluidui/what-to-expect/)也适用于此处。

## 打开 Constructor

Constructor 是视图的可视化编辑器；视图就是[视图文件](/experimental/constructor/views/)中所述的 JSON 文件。它可以让你使用与 Go 代码相同的工具包和微件快速布置屏幕。它不会编辑使用 Go 构建的 UI，因此在`hello`中没有任何可打开的内容，并会明确提示这一点。

### 编译要求

Constructor 是一个 Wails 应用程序，首次运行时会在你的计算机上编译。如果缺少所需内容，它会予以提示。

@tabs{sync-key="platform"}
[macOS]
它需要 Xcode Command Line Tools：

```sh
xcode-select --install
```

[Windows]
它不需要任何其他组件，也不需要编译器。

[Linux]
它不需要编译器，只需要 GTK 4，不需要 WebKitGTK。

@end

### 启动 Constructor

离开`hello`并启动 Constructor：

```sh
cd ..
wails3 constructor
```

如果`wails3`反而输出了命令列表，说明你的`PATH`中有较旧的`wails3`排在前面。`wails3 version`会指出实际运行的是哪一个，而`which -a wails3`（在 PowerShell 中为`where.exe wails3`）会列出所有副本。

### 启动屏幕

首次启动时会编译 Constructor，这需要一分钟。随后会打开启动屏幕。首次打开时，屏幕上会显示教程，其下方是模板；每个模板都配有其窗口的图片。创建项目后，项目会显示在最前面，模板则位于旁边。

@image{light="/assets/constructor/start-light.webp" dark="/assets/constructor/start-dark.webp" alt="首次打开的启动屏幕：欢迎信息、六个教程，以及以窗口图片形式显示的模板" expand}

模板分为三个选项卡：用于创建起点的**入门模板**、**布局**和**示例**。

@image{light="/assets/constructor/start-examples-light.webp" dark="/assets/constructor/start-examples-dark.webp" alt="打开“示例”选项卡的启动屏幕，其中显示了每个示例的窗口图片" expand}

### 创建项目

选择**设置**，将项目命名为`prefs`，然后按**创建项目**。确认之前，你可以查看将要使用的路径并选择外观；对话框会按所选外观显示模板图片。项目创建时会包含一个 Git 仓库和首次提交，并立即在 Constructor 中打开。

@image{light="/assets/constructor/new-project-light.webp" dark="/assets/constructor/new-project-dark.webp" alt="“新建项目”对话框：一侧是采用所选外观的模板图片，另一侧是名称、目标文件夹、模板、外观和 Git 仓库选项" expand}

### 运行应用程序

运行应用程序不需要终端。按 Constructor 工具栏中的**运行**。

一个名为 Preferences 的窗口会在 Constructor 后方打开，让你可以留在当前工作位置。
切换到**Test**，然后按**Show app**将其置于前台。首次构建需要稍长时间。在本教程的后续步骤中让它保持运行。如果代码无法编译，错误会显示在 Console 中，并附有一个按钮，可在 Constructor 的 Code 工作区中打开文件并跳转到相应行；应用程序会保持打开，并在你修复错误后重新构建。关闭窗口会结束此次运行。

### 窗口位置和大小

首次运行之后，每次“运行”以及在终端中执行`wails3 dev`，都会按你上次离开时的位置和大小恢复窗口。重新构建时也是如此，而且只有窗口原本拥有焦点时才会重新获得焦点。首次在终端中执行`wails3 dev`时，窗口会像其他应用程序一样在前方打开。在“项目”选项卡中更改窗口的**宽度**或**高度**后，只要应用程序取得该尺寸，就会以此为准；保存的状态只会保留你通过拖动设置的尺寸。

### Constructor 的功能

Constructor 可以为你完成以下工作：

| Constructor 中的功能 | 作用 |
| --- | --- |
| **运行**和**停止** | 保存所有内容，然后通过实时重新加载启动应用程序，或者将其停止。等同于`wails3 dev`。重新构建会保留应用程序持有的内容。请参阅[在重新构建期间保留状态](/experimental/fluidui/rebuild-state/) |
| **全新重启** | 在应用程序运行期间停止它，然后在不保留任何内容的情况下重新启动 |
| **构建** | 在`bin/`中生成应用程序。等同于`wails3 build` |
| **打包** | 生成要交付给他人的内容，并逐项列出，每项均提供**打开**和**在文件管理器中显示**操作。等同于`wails3 package` |
| **显示应用程序** | 在应用程序运行期间，将其窗口移到前方。如果 Windows 拒绝执行此操作，状态信息会予以说明，任务栏按钮也会闪烁 |
| **代码** | 用于 Go 的工作区：包含一个编辑器和一个可访问项目中每个 Go 文件的列表，其中也包括`main.go` |
| **控制台** | 显示正在运行的应用程序的输出、日志和编译错误。**打开已构建的应用程序**会运行“构建”或“打包”生成的内容，**在文件管理器中显示**则会在文件管理器中将其选中 |
| **时间线** | 按时间轴显示正在运行的应用程序执行了什么以及原因：事件、操作和属性变化。请参阅[使用时间线调试](/experimental/constructor/visual-editor/#debug-with-the-timeline) |
| **状态** | 显示正在运行的应用程序中已命名的属性及其值。应用程序运行时，输入新值并按 Enter 即可更改属性。请参阅[“状态”面板](/experimental/constructor/visual-editor/#the-state-panel) |
| **预览** | 在画布上试用界面，而不是编辑界面。只有按下**运行**后，你的 Go 代码才会运行 |
| **部署** | 显示应用程序的名称、版本、标识符和图标、“打包”生成的内容，以及逐步执行“构建”和“打包”的**流水线**。单击已完成的步骤可显示其生成的内容；单击失败的步骤可查看控制台。通过双指捏合或按住 Ctrl 滚动进行缩放 |
| 检查器中的**项目**选项卡 | 设置外观、窗口标题和大小，以及新视图、组件和主题。如果选择项目主题作为外观，可在此编辑其主色、背景和圆角半径；更改会写入主题文件，并实时显示在画布上 |
| 在资源库中右键单击项目组件 | 对其执行<strong>编辑</strong>、<strong>克隆…</strong>或<strong>删除…</strong>操作。删除前会先说明将执行的操作，而“设计”中的“撤销”可恢复该组件。行中的信息按钮会显示其预览，其中也有“编辑”和“删除”操作 |
| 右键单击画布或“图层”中的控件 | 无需修改 JSON 即可连接控件：**单击时…**用于选择或创建操作，**绑定文本…**用于选择或创建属性。同一菜单还包含**编辑代码**、**转到定义**和**创建组件…**。最后一项会用新组件替换该控件，将其文本作为属性，同时保持事件和绑定的连接。撤销操作可恢复该控件，而组件仍会保留在“库”中 |
| **编辑代码** | 在**代码**工作区中打开某个操作的 Go 代码。代码会保存到`views/`，并告知你能否编译通过 |

请使用“运行”或`wails3 dev`，不要同时使用两者，因为一个项目只能运行一次。如果`wails3 dev`已在运行该项目，“运行”会说明这一情况并询问是否停止它，而第二个`wails3 dev`会拒绝启动。关闭 Constructor 时，它会先询问，然后停止由它启动的进程。

### 在终端中执行相同操作

Constructor 所做的一切都可以通过命令行完成。实际上，“开始”屏幕运行的是：

```sh
wails3 init -n prefs -d . -t fluid-views -mod prefs -productname prefs --look borealis
```

如果愿意，你可以自行运行该命令，也可以在脚本中使用它。`wails3 init -l`会列出模板：`fluid-views`是“设置”，`views-blank`是一个页面，其中包含一个 Go 属性和一个操作，`fluid-starter`是“空白 Go”。在包含项目的文件夹中，`wails3 constructor`会像`wails3 edit`一样打开该项目。若要改为打开“开始”屏幕，请添加`--start`；如果还提供路径，则会在其中开始“新建项目”。

### 示例项目

“开始”屏幕的**示例**选项卡中有六个已完成的小型应用程序，每个应用程序都包含示例数据和一份 README，说明应重点查看哪些内容。在终端中，它们与其他模板的用法相同：

| 模板 | 项目简介 | 展示内容 |
| --- | --- | --- |
| `demo-notes` | 带搜索、编辑器和保存功能的笔记应用 | 列表、文本、自定义组件以及保存到磁盘 |
| `demo-tasks` | 三列式任务看板 | 拖放、重新排序、带表单的对话框以及视图中的 Go 代码 |
| `demo-dashboard` | 显示实时数据的销售仪表板 | 绑定到 Go 的图表、由 goroutine 持续更新的属性以及自定义元素 |
| `demo-chat` | 根据随附鸟类指南作答的聊天应用 | 随内容增长自动跟随的对话、流式文本和动效 |
| `demo-gallery` | 带收藏功能的图片库 | 图片、虚拟网格、详情面板和全尺寸对话框 |
| `demo-settings` | 包含实时皮肤、浅色与深色模式以及强调色的设置界面 | 经过验证的表单、主题文件以及保存到磁盘 |

### 空白 Go 和布局

**起始模板**下的**空白 Go**，就是[创建应用程序](/experimental/fluidui/#create-an-application)中的项目。Constructor 创建该项目后会留在“开始”屏幕，并告诉你下一步该去哪里，因为该项目没有可供绘制的视图。

**布局**选项卡中还有六个用 Go 编写的项目，每个项目都已预先排好一种常见的应用程序布局：半透明侧边栏、托盘应用程序、位于侧边栏上方的导航栏、列表与其详情并列、分步设置流程，以及命令启动器。选择其中一个后，Constructor 会像创建“空白 Go”一样创建它。[从布局开始](/experimental/fluidui/#start-from-a-layout)介绍了每种布局。

## 新增功能

更新后首次启动 Constructor 时，**FluidUI 新增功能**窗口会列出发生的变化。每组发行说明只显示一次。若要再次查看，请依次选择**帮助**、**FluidUI 新增功能**。

## 下一步

1. [使用编辑器](/experimental/constructor/visual-editor/)：四个阶段、在应用程序运行时更改视图，以及时间线。
2. [Constructor 窗口](/experimental/constructor/window/)：各个面板、内容的存放位置以及键盘快捷键。
3. [视图文件](/experimental/constructor/views/)：视图是什么，以及如何手动编辑视图。
4. [将视图连接到 Go](/experimental/constructor/go/)：属性、操作、表单、列表与数据，以及如何混合使用 Go 和视图。
5. [基于数据文件的笔记应用](/experimental/constructor/notes-app/)。
6. [创建自己的组件和主题](/experimental/constructor/components-themes/)。
7. [与 AI 智能体协作](/experimental/constructor/agents/)。
8. [测试和调试](/experimental/constructor/test/)：运行、控制台、断点和单步执行。
9. [构建、打包和签名](/experimental/constructor/deploy/)：应用程序标识、各系统的软件包、签名和流水线。
10. [背景、shadcn 导入、动效、窗口和构建](/experimental/constructor/more/)：背景、shadcn/ui、动效、更多窗口以及构建。
11. [设置、教程和“开始”屏幕](/experimental/constructor/settings/)。

## 告诉我们你的发现

Constructor 是一项实验，因此我们希望了解你的使用体验。请在[GitHub Discussions 的 Experiments 分类](https://github.com/wailsapp/wails/discussions/categories/experiments)中发帖。请说明你尝试了什么、结果如何以及所用平台。截图会很有帮助。我们尤其希望知道本指南从哪里开始不再适用，以及你尝试构建但未能实现的内容。
