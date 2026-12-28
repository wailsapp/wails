---
title: "构建、打包和签名"
description: "为应用命名，选择 Package 在各系统上生成的内容，为其签名，并在 Constructor 的 Deploy 阶段通过 Pipeline 跟踪构建过程。"
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

**Deploy** 阶段会将项目转换为可交付给他人的成品。左侧面板显示应用名称及要生成的内容。底部有 **Build** 和 **Package**，右侧的 **Pipeline** 会在每个步骤运行时跟踪其进度。

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy：左侧显示应用标识和 Package 生成的内容，底部是 Build 和 Package；右侧是 Pipeline，从视图开始，经过编译，直至生成各个 Linux 软件包" expand}

## 为应用命名

Deploy 面板顶部是应用标识，包括 **产品名称**、**公司**、**应用 ID**、**版本**，以及 **详细信息** 下的 **描述**。离开相应字段时，每项内容都会保存到 `wails.yaml` 的 `project:` 下。重命名产品时，标题仍为旧名称的窗口也会随之重命名。

所有系统共用一张图标图片：最好是尺寸为 1024 × 1024 的正方形 PNG 或 JPEG，并保存为 `build/appicon.png`。按 <strong>更改…</strong>可选择其他图片。非正方形图片会被拒绝；尺寸较小的图片可以使用，但系统会警告其显示效果可能模糊。

## 构建和打包

- **Build** 即 `wails3 build`：为当前计算机构建应用，但不进行打包。
- **Package** 即 `wails3 package`：构建应用以及在 **Package 生成内容** 下选择的软件包。

Console 会显示其输出。完成后，标题会显示“已构建”或“已打包”，并提供 **显示位置**以在文件管理器中显示结果，以及 **打开已构建的应用**以启动应用。如果出现失败，标题会说明原因，Pipeline 中失败的步骤会变为红色，后续步骤则显示“已阻止”。

## 选择 Package 生成的内容

**Package 生成内容**列出当前计算机可以生成的内容。应用本身始终会生成。每种软件包都有一个开关，旁边的 **>** 可打开其设置。

@tabs{sync-key="platform"}
[macOS]
- **磁盘映像**（`.dmg`）：用户可从其窗口将应用拖入 Applications。默认启用。

[Windows]
- **安装程序**（`.exe`）：NSIS 安装程序。默认启用。内置安装程序使用 Go 构建，因此只有使用自定义脚本、定义或英语以外的语言时才需要 NSIS 本身。
- **MSIX**。

[Linux]
- **Debian 和 Ubuntu**（`.deb`）、**Fedora**（`.rpm`）、**Arch**（`.pkg.tar.zst`）和 **Void**（`.xbps`）：这些软件包会从系统获取 GTK 和 WebKitGTK。
- **AppImage**：会自带 GTK 和 WebKitGTK。默认启用。

@end

所做选择会作为各系统下的 `formats:` 保存到 `wails.yaml`。如果缺少某种软件包所需的工具，其开关旁会显示警告按钮，例如 **需要 NSIS**。

下方的 **其他目标**列出其他系统，并显示每个系统会生成多少种软件包。如果当前计算机具备相应能力，可在此选择一个系统，设置要为其生成的内容并进行打包。**工具**会说明为其他系统构建所需的工具，例如 Docker 或 Podman。

## 签名

启用 **签名**可对 Package 生成的内容进行签名，使其在其他人的计算机上打开时不出现警告。旁边的说明会显示签名达到的程度，例如“已签名并经过公证”或“未签名”。签名前需要先设置以下内容：

@tabs{sync-key="platform"}
[macOS]
在 macOS 设置的 **签名** 下设置 **签名身份**或 **证书文件**（`.p12`）。如果两者都没有设置，应用将使用临时签名，且仅适用于这台 Mac。如果有来自 `xcrun notarytool store-credentials` 的 **钥匙串配置文件**，或者 App Store Connect API 密钥及其 ID 和颁发者 ID，Package 还会对应用进行公证。

[Windows]
在 Windows 设置的 **签名** 下设置 **证书文件**（`.pfx`）或 **证书指纹**。使用证书指纹需要 SignTool。除非另行设置，否则 **时间戳服务器**为 `http://timestamp.digicert.com`。

[Linux]
在 Linux 设置的 **签名** 下设置 **PGP 密钥文件**。AppImage 和 Void 软件包均无法签名，因此要为其他软件包签名，请关闭这两项。

@end

Sign 会将名为 `signed` 的配置文件写入 `wails.yaml`；启用后，Package 为 `wails3 build signed`。如果 `wails.yaml` 中已有同名但并非由 Sign 写入的配置文件，请先将其重命名。

## 各系统的设置

软件包旁的 **>**，或 **其他目标** 下的系统，可在 **目标** 面板中打开相应设置。关闭该面板之前，它会取代 Pipeline 和 Console。面板包含 **macOS**、**Windows**、**Linux**、**默认值**和 **工具**选项卡。

@tabs{sync-key="platform"}
[macOS]
- **应用**：**最低 macOS 版本**。
- <strong>磁盘映像</strong>：<strong>设计磁盘映像…</strong>会打开其窗口设计器。拖动图标来放置它们，并选择尺寸、背景颜色、渐变或图片。更改会随时保存到 `build/darwin/dmg.json`。
- 上文所述的 **签名**和 **公证**。

[Windows]
- **安装程序**：**安装范围**可选择所有人或仅安装者，还可设置 **语言**、**快捷方式**、**压缩**、**安装文件夹**、**许可证文件**，以及对于包含 Web 视图的应用，在缺少 **WebView2** 时是否安装它。自定义的 **安装程序脚本**会取代内置脚本。
- **MSIX**：**发布者**（必须与证书的主题匹配）以及 **清单**。
- 上文所述的 **签名**。

[Linux]
- **所有软件包**：**维护者**，格式为 `Name <email>`。
- 每种软件包的 **依赖项**，以及 `.deb` 的 **分类**。
- **AppImage**：它的**类别**、**GTK** 3或4、**更新信息**以及一个
  **校验和文件**。
- 见上文的**签名**。

@end

设置取自项目的`wails.yaml`；如果项目中没有，则取自你的默认设置；如果仍没有，则使用内置值。设置的标签会标明其来源。将指针停在某项设置上，即可为当前项目设置它、恢复默认值，或**保存为所有项目的默认值**。**默认值**选项卡会列出你的默认设置；在所有系统上，这些设置都保存在`~/.config/wails/defaults.yaml`中，若设置了`$XDG_CONFIG_HOME`，则保存在该目录下。

## 手机和平板电脑

**其他目标**中也列出了 iOS 和 Android。选择其中一个；如果项目尚不能为该目标构建，**添加 iOS**或**添加 Android**会将其添加到项目中。此操作只会将目标写入`wails.yaml`：视图和 Go 代码保持不变，而 Wake 每次构建时都会在`.wails`下生成手机项目。使用 Taskfile 构建的项目必须先迁移到 Wake。

- **iOS**需要在装有 Xcode 的 Mac 上构建。在 Windows 或 Linux 上，你仍可添加并配置 iOS 目标，然后在 Mac 上构建。**为模拟器构建**会生成供 iOS Simulator 使用的应用，无需 Apple 账户。**为 iOS 打包**会生成用于设备或 App Store 的`.ipa`，并且需要**签名身份**和**预置描述文件**。
- **Android**需要 Java、Android SDK 和 Android NDK；**工具**选项卡会说明如何安装每一项。**为 Android 打包**会生成未签名的软件包，因此 Play Console 会拒绝它。**打包并签名**会生成已签名的软件包，并且需要**密钥库**、**密钥别名**和**密码变量**。密码变量是存放密码的环境变量名称，必须在启动 Constructor 前设置。

每个手机目标的页面都会列出缺少的工具，而每次构建生成的内容则显示在流水线中。[手机和平板电脑](/experimental/fluidui/mobile/)介绍了所需工具，以及如何在模拟器、仿真器或设备上运行。

## 工具

**工具**选项卡会显示这台计算机上已安装的工具。Go 是唯一必须安装的工具；其余工具仅在使用明确要求它们的软件包和目标时才需要，例如 NSIS、Docker 或 Podman、Xcode 或 SignTool。缺少的工具会提供**安装方法**，其中包含适用于你的系统的命令；安装后，选择**重新检查**即可再次检测。

## 流水线

**流水线**会在运行前，根据构建系统[Wake](/experimental/wake/)的计划绘制“构建”和“打包”的各个步骤：视图、图标、编译、签名以及各个软件包。运行时，每个步骤会亮起，随后显示所用时间；如果没有任何变化，则显示“已是最新”。单击已完成的步骤可查看其生成的内容；单击失败的步骤可在控制台中查看原因。拖动可以在流水线中移动。使用鼠标滚轮、双指捏合或按住 Ctrl 滚动可以缩放。

在 Wake 出现之前创建的项目使用 Taskfile 构建。其 Deploy 阶段可以工作，但部分设置会变灰，而且 Sign 会显示“仅限 Wake”。`wails3 migrate`目前还不能迁移此类项目。因此，要将项目迁移到 Wake，请使用`wails3 init`创建新项目，再复制你的`main.go`、`views/`和图片，具体方法见[已知限制](/experimental/fluidui/what-to-expect/)。

下一步：[设置和教程](/experimental/constructor/settings/)。
