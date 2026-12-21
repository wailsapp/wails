---
title: "Windows 打包"
description: "打包 Wails 应用以便在 Windows 上分发"
slug: "guides/build/windows"
sourcePath: "guides/build/windows.md"
---

## NSIS 安装程序

默认打包格式会创建 NSIS 安装程序：

```bash
wails3 package GOOS=windows
```

这会运行`wails3 task windows:package`，其操作如下：

1. 构建应用
2. 生成 WebView2 引导程序
3. 创建 NSIS 安装程序

输出：`bin/<AppName>-<arch>-installer.exe`。NSIS 源脚本保留在`build/windows/nsis/`下。

### MSIX 包

如需通过 Microsoft Store 分发或使用现代 Windows 部署方式：

```bash
wails3 package GOOS=windows FORMAT=msix
```

输出：`bin/<AppName>-<arch>.msix`

@note{type="note"}
MSIX 需要`makeappx.exe`（Windows SDK）或独立的 MSIX 工具。Windows Taskfile 将安装任务公开为`wails3 task install:msix:tools`。

@end

## Installer Options

A Wake project sets the installer's options in `wails.yaml`, or in Constructor's Deploy stage:

```yaml
packages:
  nsis:
    install_scope: user        # machine or user
    language: Welsh            # one of NSIS's language files
    license: build/eula.txt    # a .txt or .rtf that has to be accepted
    install_directory: Acme\Notes # under Program Files, or the user's Programs folder
    shortcuts: start_menu      # both, start_menu, desktop or none
    compression: lzma          # zlib, bzip2 or lzma
    webview2: skip             # install or skip
```

## Defaults for Every Project

A value a project leaves out comes from `~/.config/wails/defaults.yaml`, and a value it sets wins, even an empty one. The file's `targets` section has one block for each format, and `linux` for what all Linux packages share:

```yaml
targets:
  nsis:
    install_scope: user
    language: Welsh
  dmg:
    window_width: 640
  linux:
    maintainer: Ada <ada@example.com>
```

`wails3 build --plan --json` shows where each value came from: an operation's `origins` name the defaults file for a value taken from it. A path in the defaults has to be a full path. Secrets are not kept here. Signing passwords stay in the keychain or the environment.

## 自定义安装程序

NSIS 配置位于`build/windows/nsis/project.nsi`中。编辑此文件可自定义：

- 安装程序界面和品牌元素
- 安装目录
- 开始菜单和桌面快捷方式
- 文件关联
- 许可协议

应用元数据来自`build/windows/info.json`：

```json
{
  "fixed": {
    "file_version": "1.0.0"
  },
  "info": {
    "0409": {
      "ProductVersion": "1.0.0",
      "CompanyName": "My Company",
      "FileDescription": "My Application",
      "ProductName": "MyApp"
    }
  }
}
```

## 代码签名

为可执行文件和安装程序签名，以避免出现 SmartScreen 警告：

```bash
# Using the wrapper (auto-detects platform)
wails3 sign GOOS=windows

# Or using tasks directly
wails3 task windows:sign
wails3 task windows:sign:installer
```

在`build/windows/Taskfile.yml`中配置签名：

```yaml
vars:
  SIGN_CERTIFICATE: "path/to/certificate.pfx"
  # Or use thumbprint for certificates in Windows store
  SIGN_THUMBPRINT: "certificate-thumbprint"
  TIMESTAMP_SERVER: "http://timestamp.digicert.com"
```

安全地存储证书密码：

```bash
wails3 signing
```

有关详细信息，请参阅[应用签名](/guides/build/signing/)。

## 为 ARM 构建

```bash
wails3 build GOOS=windows GOARCH=arm64
wails3 package GOOS=windows GOARCH=arm64
```

## 故障排除

### 找不到 makensis

安装 NSIS：

```bash
# Windows
winget install NSIS.NSIS

# Or download from https://nsis.sourceforge.io/
```

### SmartScreen 警告

你的可执行文件未签名。请参阅上面的[代码签名](#heading-1)。

### 缺少 WebView2

安装程序包含 WebView2 引导程序，可在需要时下载运行时。如果需要离线安装，请从 Microsoft 下载 Evergreen Standalone Installer。
