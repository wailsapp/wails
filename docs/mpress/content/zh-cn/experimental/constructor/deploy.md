---
title: "构建、打包和签名"
description: "为应用命名，选择 Package 在各系统上生成的内容，对其进行签名，并在 Constructor 的 Deploy 阶段通过 Pipeline 跟踪构建过程。"
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

**部署**阶段会将项目转换为可交付给他人的成果。左侧面板显示应用程序的名称以及要生成的内容。面板底部提供**构建**和**打包**，右侧的**流水线**会在每个步骤运行时跟踪其进度。

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy：左侧显示应用的标识信息、Package 要生成的内容，底部是 Build 和 Package；右侧是 Pipeline，展示从视图到编译，再到各个 Linux 软件包的流程" expand}

## 为应用命名

Deploy 面板顶部是应用的标识信息：**Product name**、**Company**、**Application ID**、**Version**，以及 **Details** 下的 **Description**。离开字段时，每项都会保存到 `wails.yaml` 的 `project:` 下。重命名产品时，标题仍为旧名称的窗口也会随之重命名。

所有系统共用一张图标图片：应为正方形 PNG 或 JPEG，最佳尺寸为 1024 × 1024，并保存为 `build/appicon.png`。按 **Change…** 可选择其他图片。非正方形图片会被拒绝；尺寸较小的图片可以使用，但会显示警告，提示其效果将不够清晰。

## 构建和打包

- **Build** 即 `wails3 build`：为当前计算机构建应用，但不进行打包。
- **Package** 即 `wails3 package`：生成应用以及在 **Package makes** 下选择的软件包。

Console 会显示它们的输出。完成时，其标题会显示“Built”或“Packaged”，并提供 **Reveal**，用于在文件管理器中显示结果，以及 **Open built app**，用于启动应用。如果出现失败，标题会说明原因，Pipeline 中失败的步骤会变为红色，其后的步骤则显示“Blocked”。

## 选择 Package 生成的内容

**Package makes** 会列出当前计算机可以生成的内容。应用本身始终会生成。每个软件包都有一个开关，旁边的 **>** 可打开其设置。

@tabs{sync-key="platform"}
[macOS]
- **Disk image**（`.dmg`）：显示一个窗口，用户可从中将应用拖入 Applications。默认启用。

[Windows]
- **Installer**（`.exe`）：NSIS 安装程序。默认启用。内置安装程序使用 Go 构建，因此只有使用自定义脚本、定义或英语之外的语言时才需要 NSIS 本身。
- **MSIX**。

[Linux]
- **Debian and Ubuntu**（`.deb`）、**Fedora**（`.rpm`）、**Arch**（`.pkg.tar.zst`）和 **Void**（`.xbps`）：这些软件包会要求系统提供 GTK 和 WebKitGTK。
- **AppImage**：会自行携带这些依赖项。默认启用。

@end

你的选择会保存在`wails.yaml`中，作为每个系统下的`formats:`。如果缺少某个软件包所需的工具，其开关旁会显示警告按钮，例如**需要 NSIS**。

下方的 **Other targets** 会列出其他系统，并显示每个系统会生成多少个软件包。选择一个系统即可设置要生成的内容；如果当前计算机支持，也可从此处为该系统打包。**Tools** 会说明为其他系统构建所需的工具，例如 Docker 或 Podman。

## 签名

启用 **Sign** 可对 Package 生成的内容进行签名，使其在其他人的计算机上打开时不显示警告。旁边的说明会指出签名达到的程度，例如“Signed and notarised”或“Not signed”。使用 Sign 前需要先完成以下设置：

@tabs{sync-key="platform"}
[macOS]
在 macOS 设置的**签名**下，指定**签名身份**或**证书文件**（`.p12`）。如果两者均未指定，应用程序将使用仅适用于这台 Mac 的临时签名。如果提供来自`xcrun notarytool store-credentials`的**钥匙串配置文件**，或者提供 App Store Connect API 密钥及其 ID 和颁发者 ID，Package 还会对应用程序进行公证。

[Windows]
在 Windows 设置的 **Signing** 下设置 **Certificate file**（`.pfx`）或 **Certificate thumbprint**。使用证书指纹需要 SignTool。除非另行设置，否则 **Timestamp server** 为 `http://timestamp.digicert.com`。

[Linux]
在 Linux 设置的 **Signing** 下设置 **PGP key file**。AppImage 和 Void 软件包都不会被签名，因此若要签名其他软件包，请将这两项关闭。

@end

Sign 会将名为 `signed` 的配置文件写入 `wails.yaml`；启用后，Package 为 `wails3 build signed`。如果 `wails.yaml` 中已有同名配置文件，但它并非由 Sign 写入，请先将其重命名。

## 各系统的设置

软件包旁边的 **>**，或 **Other targets** 下的某个系统，会在 **Targets** 面板中打开相应设置。关闭该面板前，它会取代 Pipeline 和 Console。面板中的选项卡为 **macOS**、**Windows**、**Linux**、**Defaults** 和 **Tools**。

@tabs{sync-key="platform"}
[macOS]
- **App**：**Minimum macOS**。
- **Disk image**：**Design disk image…** 会打开用于设计其窗口的设计器。拖动图标来放置它们，并选择尺寸以及背景颜色、渐变或图片。更改会随时保存到 `build/darwin/dmg.json`。
- 上述 **Signing** 和 **Notarising**。

[Windows]
- **Installer**：通过 **Install for** 选择为所有人安装还是仅为执行安装的用户安装，并设置 **Language**、**Shortcuts**、**Compression**、**Install folder** 和 **License file**；对于带 Web 视图的应用，还可设置在缺少 **WebView2** 时是否安装它。自定义的 **Installer script** 会取代内置脚本。
- **MSIX**：**Publisher** 和 **Manifest**；Publisher 必须与证书的主题匹配。
- 上述 **Signing**。

[Linux]
- **All packages**：以 `Name <email>` 表示的 **Maintainer**。
- 每个软件包的 **Dependencies**，以及 `.deb` 的 **Section**。
- **AppImage**：其**类别**、**GTK** 3或4、**更新信息**以及一个**校验和文件**。
- 见上文的**签名**。

@end

设置取自项目的`wails.yaml`；若项目中没有，则取自你的默认值；若仍没有，则使用内置值。设置的标签会注明其来源。将指针停在某项设置上，即可为当前项目设置该项、恢复默认值，或**保存为所有项目的默认值**。**默认值**选项卡列出了你的默认值；在所有系统上，这些默认值都保存在`~/.config/wails/defaults.yaml`中；如果设置了`$XDG_CONFIG_HOME`，则保存在该目录下。

## 工具

**工具**选项卡会显示此计算机上已安装的工具。Go 是唯一必须安装的工具；其余工具仅在名称中指定了它们的软件包和目标需要，例如 NSIS、Docker 或 Podman、Xcode 或 SignTool。缺少的工具旁会显示**如何安装**，其中包含适用于你的系统的命令；安装后，点击**再次检查**即可重新检查。

## 流水线

**流水线**会在运行构建和打包之前，根据构建系统[Wake](/experimental/wake/)的计划绘制各个步骤：视图、图标、编译、签名以及每个软件包。运行时，各步骤会依次亮起，随后显示耗时；如果没有任何更改，则显示“已是最新”。点击已完成的步骤可查看其生成的内容；点击失败的步骤可在控制台中查看失败原因。拖动可在其中移动。使用鼠标滚轮、双指捏合或按住 Ctrl 滚动可进行缩放。

在 Wake 推出之前创建的项目使用 Taskfile 构建。其 Deploy 阶段可以运行，但部分设置会呈灰色，Sign 会显示“仅限 Wake”。`wails3 migrate`目前还不能迁移此类项目，因此要将其迁移到 Wake，请使用`wails3 init`新建一个项目，然后按照[已知限制](/experimental/fluidui/what-to-expect/)中的说明，将你的`main.go`、`views/`和图片复制进去。

下一步：[设置和教程](/experimental/constructor/settings/)。
