---
title: "Упаковка для Windows"
description: "Упаковка приложения Wails для распространения в Windows"
slug: "guides/build/windows"
sourcePath: "guides/build/windows.md"
---

## Установщик NSIS

При использовании формата упаковки по умолчанию создаётся установщик NSIS:

```bash
wails3 package GOOS=windows
```

При этом запускается `wails3 task windows:package`, который:

1. Собирает приложение
2. Создаёт загрузчик WebView2
3. Создаёт установщик NSIS

Результат: `bin/<AppName>-<arch>-installer.exe`. Исходные сценарии NSIS остаются в каталоге `build/windows/nsis/`.

### Пакет MSIX

Для распространения через Microsoft Store или современного развёртывания в Windows:

```bash
wails3 package GOOS=windows FORMAT=msix
```

Результат: `bin/<AppName>-<arch>.msix`

@note{type="note"}
Для MSIX требуется либо `makeappx.exe` (Windows SDK), либо отдельный набор инструментов MSIX. В Taskfile для Windows задача установки доступна как `wails3 task install:msix:tools`.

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

## Настройка установщика

Конфигурация NSIS находится в файле `build/windows/nsis/project.nsi`. Измените этот файл, чтобы настроить:

- Интерфейс и фирменное оформление установщика
- Каталог установки
- Ярлыки в меню «Пуск» и на рабочем столе
- Ассоциации файлов
- Лицензионное соглашение

Метаданные приложения берутся из `build/windows/info.json`:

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

## Подписание кода

Подпишите исполняемый файл и установщик, чтобы избежать предупреждений SmartScreen:

```bash
# Using the wrapper (auto-detects platform)
wails3 sign GOOS=windows

# Or using tasks directly
wails3 task windows:sign
wails3 task windows:sign:installer
```

Настройте подписание в `build/windows/Taskfile.yml`:

```yaml
vars:
  SIGN_CERTIFICATE: "path/to/certificate.pfx"
  # Or use thumbprint for certificates in Windows store
  SIGN_THUMBPRINT: "certificate-thumbprint"
  TIMESTAMP_SERVER: "http://timestamp.digicert.com"
```

Храните пароль сертификата в безопасном месте:

```bash
wails3 signing
```

Подробности см. в разделе [«Подписание приложений»](/guides/build/signing/).

## Сборка для ARM

```bash
wails3 build GOOS=windows GOARCH=arm64
wails3 package GOOS=windows GOARCH=arm64
```

## Устранение неполадок

### Команда makensis не найдена

Установите NSIS:

```bash
# Windows
winget install NSIS.NSIS

# Or download from https://nsis.sourceforge.io/
```

### Предупреждение SmartScreen

Ваш исполняемый файл не подписан. См. раздел [«Подписание кода»](#--1) выше.

### Компонент WebView2 отсутствует

Установщик содержит загрузчик WebView2, который при необходимости скачивает среду выполнения. Если требуется автономная установка, скачайте Evergreen Standalone Installer с сайта Microsoft.
