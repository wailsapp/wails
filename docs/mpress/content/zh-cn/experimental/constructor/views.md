---
title: "查看文件"
description: "视图是用纯 JSON 文件描述的界面，由与 Go 中的 FluidUI 相同的部件构成，并且可以在应用程序运行时更改。"
slug: "experimental/constructor/views"
sourcePath: "experimental/constructor/views.md"
---

视图是描述界面的纯文本文件。它会编译为与 Go 代码相同的部件；保存后，正在运行的应用程序无需编译便会重新绘制视图。本节使用你通过 Constructor 创建的项目。

@image{light="/assets/constructor/view-json-light.webp" dark="/assets/constructor/view-json-dark.webp" alt="在 Constructor 的“代码”阶段打开 preferences.view.json：视图的 JSON 显示在项目文件旁边" expand}

## 项目中的文件

浏览一下这个项目。你将使用以下文件：

| 文件 | 用途 |
| --- | --- |
| `views/preferences.view.json` | 用户界面 |
| `views/preferences.go` | 界面背后的状态和操作 |
| `main.go` | 启动应用程序并打开窗口 |
| `AGENTS.md` | 供项目 AI 智能体使用的说明 |

`views/`中的其他所有内容都是生成的。

## 在运行时更改

让应用程序保持运行。在编辑器中打开`views/preferences.view.json`，找到标题并修改其文本：

```json
{ "id": "title", "type": "heading", "props": { "text": "Hello from a file", "level": 2 } }
```

保存。窗口会立即更新，无需编译；你在表单中输入的内容仍会保留，因为状态存储在 Go 中，只重新绘制了视图。更改 Go 代码会重启应用程序，而应用程序原先保存的大部分内容都会恢复，具体请参阅[在重新构建后保留状态](/experimental/fluidui/rebuild-state/)。

### 制造一个错误

现在制造一个错误：将`"heading"`更改为`"headng"`并保存。窗口会保留上一个正常版本，并显示出错原因。修复错误后再次保存。

下一步：[将视图连接到 Go](/experimental/constructor/go/)。
