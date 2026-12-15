---
title: "Windows Packaging"
description: "Package your Wails application for Windows distribution"
slug: "guides/build/windows"
sourcePath: "guides/build/windows.md"
---

## NSIS Installer

The default packaging format creates an NSIS installer:

```bash
wails3 package GOOS=windows
```

This runs `wails3 task windows:package` which:

1. Builds the application
2. Generates the WebView2 bootstrapper
3. Creates an NSIS installer

Output: `bin/<AppName>-<arch>-installer.exe`. The NSIS source scripts remain under `build/windows/nsis/`.

### MSIX Package

For Microsoft Store distribution or modern Windows deployment:

```bash
wails3 package GOOS=windows FORMAT=msix
```

Output: `bin/<AppName>-<arch>.msix`

@note{type="note"}
MSIX requires either `makeappx.exe` (Windows SDK) or the standalone MSIX tooling. The Windows Taskfile exposes the install task as `wails3 task install:msix:tools`.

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

`wails3 build --plan --json` shows where each value came from: an operation's `origins` name the defaults file for a value taken from it. A path in the defaults has to be a full path. Secrets are not kept here: signing passwords stay in the keychain or the environment.

## Customizing the Installer

NSIS configuration is in `build/windows/nsis/project.nsi`. Edit this file to customize:

- Installer UI and branding
- Installation directory
- Start menu and desktop shortcuts
- File associations
- License agreement

Application metadata comes from `build/windows/info.json`:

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

## Code Signing

Sign your executable and installer to avoid SmartScreen warnings:

```bash
# Using the wrapper (auto-detects platform)
wails3 sign GOOS=windows

# Or using tasks directly
wails3 task windows:sign
wails3 task windows:sign:installer
```

Configure signing in `build/windows/Taskfile.yml`:

```yaml
vars:
  SIGN_CERTIFICATE: "path/to/certificate.pfx"
  # Or use thumbprint for certificates in Windows store
  SIGN_THUMBPRINT: "certificate-thumbprint"
  TIMESTAMP_SERVER: "http://timestamp.digicert.com"
```

Store your certificate password securely:

```bash
wails3 signing
```

See [Signing Applications](/guides/build/signing/) for details.

## Building for ARM

```bash
wails3 build GOOS=windows GOARCH=arm64
wails3 package GOOS=windows GOARCH=arm64
```

## Troubleshooting

### makensis not found

Install NSIS:

```bash
# Windows
winget install NSIS.NSIS

# Or download from https://nsis.sourceforge.io/
```

### SmartScreen warning

Your executable isn't signed. See [Code Signing](#code-signing) above.

### WebView2 missing

The installer includes a WebView2 bootstrapper that downloads the runtime if needed. If you need offline installation, download the Evergreen Standalone Installer from Microsoft.
