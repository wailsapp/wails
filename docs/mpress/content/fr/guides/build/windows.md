---
title: "Création de packages Windows"
description: "Créez un package de votre application Wails pour la distribuer sous Windows"
slug: "guides/build/windows"
sourcePath: "guides/build/windows.md"
---

## Programme d’installation NSIS

Le format de package par défaut crée un programme d’installation NSIS :

```bash
wails3 package GOOS=windows
```

Cette commande exécute `wails3 task windows:package`, qui :

1. Compile l’application
2. Génère le programme d’amorçage WebView2
3. Crée un programme d’installation NSIS

Sortie : `bin/<AppName>-<arch>-installer.exe`. Les scripts sources NSIS restent dans `build/windows/nsis/`.

### Package MSIX

Pour une distribution via le Microsoft Store ou un déploiement Windows moderne :

```bash
wails3 package GOOS=windows FORMAT=msix
```

Sortie : `bin/<AppName>-<arch>.msix`

@note{type="note"}
MSIX nécessite soit `makeappx.exe` (Windows SDK), soit les outils MSIX autonomes. Le Taskfile Windows expose la tâche d’installation sous le nom `wails3 task install:msix:tools`.

@end

## Options du programme d’installation

Un projet Wake définit les options du programme d’installation dans `wails.yaml` ou à l’étape Deploy de Constructor :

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

## Valeurs par défaut pour tous les projets

Toute valeur omise par un projet provient de `~/.config/wails/defaults.yaml`, tandis que toute valeur définie dans le projet prévaut, même si elle est vide. La section `targets` du fichier contient un bloc pour chaque format, ainsi que `linux` pour les paramètres communs à tous les paquets Linux :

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

`wails3 build --plan --json` indique l’origine de chaque valeur : pour une valeur provenant du fichier de valeurs par défaut, le champ `origins` de l’opération indique le nom de ce fichier. Tout chemin défini dans les valeurs par défaut doit être un chemin complet. Les secrets n’y sont pas conservés. Les mots de passe de signature restent dans le trousseau ou dans l’environnement.

## Personnalisation du programme d’installation

La configuration NSIS se trouve dans `build/windows/nsis/project.nsi`. Modifiez ce fichier pour personnaliser :

- L’interface utilisateur et l’identité visuelle du programme d’installation
- Le répertoire d’installation
- Les raccourcis du menu Démarrer et du bureau
- Les associations de fichiers
- Le contrat de licence

Les métadonnées de l’application proviennent de `build/windows/info.json` :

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

## Signature du code

Signez votre exécutable et votre programme d’installation pour éviter les avertissements SmartScreen :

```bash
# Using the wrapper (auto-detects platform)
wails3 sign GOOS=windows

# Or using tasks directly
wails3 task windows:sign
wails3 task windows:sign:installer
```

Configurez la signature dans `build/windows/Taskfile.yml` :

```yaml
vars:
  SIGN_CERTIFICATE: "path/to/certificate.pfx"
  # Or use thumbprint for certificates in Windows store
  SIGN_THUMBPRINT: "certificate-thumbprint"
  TIMESTAMP_SERVER: "http://timestamp.digicert.com"
```

Stockez le mot de passe de votre certificat de manière sécurisée :

```bash
wails3 signing
```

Pour plus de détails, consultez [Signature des applications](/guides/build/signing/).

## Compilation pour ARM

```bash
wails3 build GOOS=windows GOARCH=arm64
wails3 package GOOS=windows GOARCH=arm64
```

## Dépannage

### makensis introuvable

Installez NSIS :

```bash
# Windows
winget install NSIS.NSIS

# Or download from https://nsis.sourceforge.io/
```

### Avertissement SmartScreen

Votre exécutable n’est pas signé. Consultez la section [Signature du code](#signature-du-code) ci-dessus.

### WebView2 manquant

Le programme d’installation inclut un programme d’amorçage WebView2 qui télécharge le runtime si nécessaire. Si vous avez besoin d’une installation hors ligne, téléchargez Evergreen Standalone Installer auprès de Microsoft.
