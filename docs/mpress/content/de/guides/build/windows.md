---
title: "Windows-Paketierung"
description: "Paketieren Sie Ihre Wails-Anwendung für die Verteilung unter Windows"
slug: "guides/build/windows"
sourcePath: "guides/build/windows.md"
---

## NSIS-Installationsprogramm

Das standardmäßige Paketformat erstellt ein NSIS-Installationsprogramm:

```bash
wails3 package GOOS=windows
```

Dadurch wird `wails3 task windows:package` ausgeführt. Dieser Task:

1. Erstellt die Anwendung
2. Generiert den WebView2-Bootstrapper
3. Erstellt ein NSIS-Installationsprogramm

Ausgabe: `bin/<AppName>-<arch>-installer.exe`. Die NSIS-Quellskripte verbleiben unter `build/windows/nsis/`.

### MSIX-Paket

Für die Verteilung über den Microsoft Store oder die moderne Windows-Bereitstellung:

```bash
wails3 package GOOS=windows FORMAT=msix
```

Ausgabe: `bin/<AppName>-<arch>.msix`

@note{type="note"}
MSIX erfordert entweder `makeappx.exe` (Windows SDK) oder die eigenständigen MSIX-Tools. Das Windows-Taskfile stellt den Installationstask als `wails3 task install:msix:tools` bereit.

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

## Installationsprogramm anpassen

Die NSIS-Konfiguration befindet sich in `build/windows/nsis/project.nsi`. Bearbeiten Sie diese Datei, um Folgendes anzupassen:

- Benutzeroberfläche und Branding des Installationsprogramms
- Installationsverzeichnis
- Verknüpfungen im Startmenü und auf dem Desktop
- Dateizuordnungen
- Lizenzvereinbarung

Die Anwendungsmetadaten stammen aus `build/windows/info.json`:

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

## Codesignierung

Signieren Sie Ihre ausführbare Datei und das Installationsprogramm, um SmartScreen-Warnungen zu vermeiden:

```bash
# Using the wrapper (auto-detects platform)
wails3 sign GOOS=windows

# Or using tasks directly
wails3 task windows:sign
wails3 task windows:sign:installer
```

Konfigurieren Sie die Signierung in `build/windows/Taskfile.yml`:

```yaml
vars:
  SIGN_CERTIFICATE: "path/to/certificate.pfx"
  # Or use thumbprint for certificates in Windows store
  SIGN_THUMBPRINT: "certificate-thumbprint"
  TIMESTAMP_SERVER: "http://timestamp.digicert.com"
```

Speichern Sie das Passwort Ihres Zertifikats sicher:

```bash
wails3 signing
```

Weitere Informationen finden Sie unter [Anwendungen signieren](/guides/build/signing/).

## Für ARM erstellen

```bash
wails3 build GOOS=windows GOARCH=arm64
wails3 package GOOS=windows GOARCH=arm64
```

## Fehlerbehebung

### makensis nicht gefunden

Installieren Sie NSIS:

```bash
# Windows
winget install NSIS.NSIS

# Or download from https://nsis.sourceforge.io/
```

### SmartScreen-Warnung

Ihre ausführbare Datei ist nicht signiert. Siehe oben unter [Codesignierung](#codesignierung).

### WebView2 fehlt

Das Installationsprogramm enthält einen WebView2-Bootstrapper, der die Runtime bei Bedarf herunterlädt. Wenn Sie eine Offlineinstallation benötigen, laden Sie den Evergreen Standalone Installer von Microsoft herunter.
