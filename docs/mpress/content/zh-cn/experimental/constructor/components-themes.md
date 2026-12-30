---
title: "组件与主题"
description: "使用视图创建自己的组件，并创建自己的主题。"
slug: "experimental/constructor/components-themes"
sourcePath: "experimental/constructor/components-themes.md"
---

## 创建自己的组件

组件是组合了其他组件的文件。要在 Constructor 中创建组件，请打开检查器的**项目**选项卡，然后选择**新建组件…**。组件文件会在设计旁边打开；以后可在同一选项卡中选择**编辑 stat-tile**，再次将其打开。也可以在终端中执行：

@image{light="/assets/constructor/component-wizard-light.webp" dark="/assets/constructor/component-wizard-dark.webp" alt="新建组件的第一步：从空白开始、克隆现有组件，或让代理构建组件" expand}

```sh
wails3 edit new component stat-tile
```

### 编写组件文件

将`views/components/stat-tile.component.json`中的所有内容替换为以下内容，然后保存：

```json
{
  "version": 1,
  "description": "A number with a caption",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "events": ["press"],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 3 } },
      { "id": "open", "type": "button", "props": { "label": "Open" }, "events": { "click": "{press}" } }
    ]
  }
}
```

### 在视图中使用组件

像添加其他组件一样，将它添加到视图的`children`列表中。你可以直接设置`value`，也可以绑定它；该绑定会应用到每个名称与`{value}`完全相同的内部属性：

```json
{
  "id": "taps",
  "type": "stat-tile",
  "props": { "caption": "Taps" },
  "bindings": { "value": { "source": "preferences.count", "mode": "oneWay" } }
}
```

保存后，它会立即显示，并出现在 Constructor 的“项目”库中。由于它只使用标准控件，因此适用于所有主题。`{ "type": "slot" }`节点用于标记子项的放置位置。若要在其他项目中复用它，请复制该文件。

### 组件事件

即使尚未编写任何 Go 代码，组件事件也能工作。`events`声明`press`，按钮则通过`{press}`触发它。按下“打开”后，控制台中会显示`component event`。准备就绪后，可使用`"events": { "press": "preferences.tap" }`将它连接到操作；也可以在`main.go`中的`LoadView`之后添加以下内容，以监听每个组件：

```go
page.OnComponentEvent(func(event view.ComponentEvent) {
	log.Printf("%s %q raised %s", event.Component, event.Node, event.Event)
})
```

### 在运行时添加组件

组件就是数据，因此应用程序也可以在运行时从任何来源接收组件，例如用户选择的文件或服务器响应。在`main.go`中，已有`bindings`，并且`data`以`[]byte`形式保存组件文件的内容时：

```go
err := bindings.RegisterComponent("stat-tile", data)
```

此后，它就与其他组件一样，使用它的已打开视图会重新绘制。这也适用于构建后的应用程序，插件或 LLM 正是通过这种方式向应用程序添加组件。

## 创建自己的主题

### 比较内置外观

有两种内置外观：`borealis`和`australis`。要比较它们，请在检查器的**项目**选项卡中，从**外观**下选择一种。画布会立即变化，而 Constructor 自身的面板保持不变。按**全部保存**可将其写入视图文件，运行中的应用程序也会随之变化。手动设置时，请在视图顶部使用`theme.family`。浅色和深色模式之间会平滑过渡：可在运行中的应用程序里试试**外观**。

@image{light="/assets/constructor/project-tab-light.webp" dark="/assets/constructor/project-tab-dark.webp" alt="检查器的“项目”选项卡：外观、主题的主色和圆角半径，以及新建视图、组件和主题的选项" expand}

### 编写自己的主题

要创建自己的主题，请在 Project 选项卡中选择**新建主题…**，这会打开设计旁边的文件；也可以创建一个主题文件。在 Go 中，`skins.ParseTheme`会读取相同的格式，而`window.Theme`则接受其返回结果。要从终端创建该文件，请运行：

```sh
wails3 edit new theme brand
```

将`views/themes/brand.theme.json`中的所有内容替换为以下内容：

```json
{
  "extends": "australis",
  "tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
  "dark": { "primary": "#a78bfa" },
  "metrics": { "buttonHeight": 40 }
}
```

### 应用主题

在“外观”下选择**品牌**，或在视图中设置`"theme": { "family": "brand" }`，然后保存。所有控件都会随之变化，因为主题更改的是同一批小部件，而不是替换它们。若令牌拼写错误，系统会报告可用的名称。

应用程序也可以在运行时更改主题，例如在设置界面中对已加载的视图使用`page.SetFamily("brand")`。控件会保留其状态。

下一步：[使用 AI 代理](/experimental/constructor/agents/)。
