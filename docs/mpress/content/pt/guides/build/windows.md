---
title: "Empacotamento para Windows"
description: "Empacote seu aplicativo Wails para distribuição no Windows"
slug: "guides/build/windows"
sourcePath: "guides/build/windows.md"
---

## Instalador NSIS

O formato de empacotamento padrão cria um instalador NSIS:

```bash
wails3 package GOOS=windows
```

Isso executa `wails3 task windows:package`, que:

1. Compila o aplicativo
2. Gera o bootstrapper do WebView2
3. Cria um instalador NSIS

Saída: `bin/<AppName>-<arch>-installer.exe`. Os scripts-fonte do NSIS permanecem em `build/windows/nsis/`.

### Pacote MSIX

Para distribuição pela Microsoft Store ou implantação moderna no Windows:

```bash
wails3 package GOOS=windows FORMAT=msix
```

Saída: `bin/<AppName>-<arch>.msix`

@note{type="note"}
O MSIX requer `makeappx.exe` (Windows SDK) ou as ferramentas MSIX independentes. O Taskfile do Windows disponibiliza a tarefa de instalação como `wails3 task install:msix:tools`.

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

## Personalização do instalador

A configuração do NSIS está em `build/windows/nsis/project.nsi`. Edite esse arquivo para personalizar:

- Interface e identidade visual do instalador
- Diretório de instalação
- Atalhos do menu Iniciar e da área de trabalho
- Associações de arquivos
- Contrato de licença

Os metadados do aplicativo vêm de `build/windows/info.json`:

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

## Assinatura de código

Assine o executável e o instalador para evitar avisos do SmartScreen:

```bash
# Using the wrapper (auto-detects platform)
wails3 sign GOOS=windows

# Or using tasks directly
wails3 task windows:sign
wails3 task windows:sign:installer
```

Configure a assinatura em `build/windows/Taskfile.yml`:

```yaml
vars:
  SIGN_CERTIFICATE: "path/to/certificate.pfx"
  # Or use thumbprint for certificates in Windows store
  SIGN_THUMBPRINT: "certificate-thumbprint"
  TIMESTAMP_SERVER: "http://timestamp.digicert.com"
```

Armazene a senha do certificado de forma segura:

```bash
wails3 signing
```

Consulte [Assinatura de aplicativos](/guides/build/signing/) para obter detalhes.

## Compilação para ARM

```bash
wails3 build GOOS=windows GOARCH=arm64
wails3 package GOOS=windows GOARCH=arm64
```

## Solução de problemas

### makensis não encontrado

Instale o NSIS:

```bash
# Windows
winget install NSIS.NSIS

# Or download from https://nsis.sourceforge.io/
```

### Aviso do SmartScreen

Seu executável não está assinado. Consulte [Assinatura de código](#assinatura-de-cdigo) acima.

### WebView2 ausente

O instalador inclui um bootstrapper do WebView2 que baixa o runtime quando necessário. Se você precisar fazer a instalação offline, baixe o Evergreen Standalone Installer da Microsoft.
