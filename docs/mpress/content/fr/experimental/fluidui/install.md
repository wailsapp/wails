---
title: "Installation"
description: "Installez Go et wails3, activez FluidUI et vérifiez que votre ordinateur peut l’exécuter sous macOS, Windows ou Linux."
slug: "experimental/fluidui/install"
sourcePath: "experimental/fluidui/install.md"
---

Cette page vous aide à préparer votre ordinateur. À la fin, `wails3` pourra créer et exécuter un projet FluidUI.

## Prérequis

Vous avez besoin de [Go 1.26](https://go.dev/dl/) ou version ultérieure, ainsi que de Git. Le moteur de rendu et le moteur de mise en forme du texte font partie de la boîte à outils ; vous n’avez donc rien d’autre à télécharger pour eux.

Votre système requiert également les éléments suivants :

@tabs{sync-key="platform"}
[macOS]
Les outils en ligne de commande de Xcode :

```sh
xcode-select --install
```

[Windows]
Rien d’autre. Aucun compilateur C.

[Linux]
Un compilateur C, `pkg-config`, ainsi que les paquets de développement GTK 4 et WebKitGTK 6.0. Sous Ubuntu ou Debian :

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

Sur une autre distribution, une fois `wails3` installé, `wails3 doctor` en fournit la liste.

Les fenêtres FluidUI nécessitent GTK 4 ; `wails3` refuse donc `-tags gtk3` dans les projets FluidUI.

@end

Pour exécuter également l’application sur un téléphone ou une tablette, ce qui est facultatif, consultez [Téléphones et tablettes](/experimental/fluidui/mobile/) afin de connaître les autres prérequis.

## Installer Go et wails3

Installez [Go](https://go.dev/dl/), ouvrez un nouveau terminal et vérifiez l’installation :

```sh
go version
```

Installez ensuite la commande `wails3` :

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Go la place dans le dossier `bin` de votre `GOPATH`. Ce dossier doit figurer dans votre `PATH`. Si votre terminal ne trouve pas `wails3`, consultez [Vérifier votre PATH](#vrifier-votre-path).

## Activer FluidUI

FluidUI est une fonctionnalité expérimentale ; `wails3` ne la propose donc pas tant que vous ne l’avez pas demandée. Créer un projet à partir d’un modèle FluidUI revient à la demander :

```sh
wails3 init -n myapp -t fluid-starter
```

Le fichier `wails.yaml` du projet indique qu’il s’agit d’un projet FluidUI (`native: true`) ; vous n’avez donc rien d’autre à configurer dans ce dossier. L’application que vous compilez s’exécute sur un ordinateur sans aucun réglage.

Pour afficher également les modèles FluidUI dans `wails3 init -l`, définissez `WAILS_EXP_FLUIDUI` :

@tabs{sync-key="platform"}
[macOS]
```sh
export WAILS_EXP_FLUIDUI=1
```

[Windows]
Dans PowerShell :

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

[Linux]
```sh
export WAILS_EXP_FLUIDUI=1
```

@end

`wails3 constructor` et `wails3 mcp` activent eux-mêmes FluidUI. Définir la variable sur `0` ou `false` désactive FluidUI, à la fois dans les projets FluidUI et pour `wails3 mcp`. `wails3 constructor` constitue l’exception : il l’active toujours. Vos projets web ne changent pas.

Les projets FluidUI sont compilés avec [Wake](/experimental/yaml-builds/), un système de compilation facultatif. `wails3` l’active pour ces projets ; vous n’avez donc pas à définir vous-même `WAILS_EXP_USE_WAKE`.

## Vérifier votre configuration

Maintenant que `wails3` est installé, demandez-lui ce qu’il détecte :

```sh
wails3 doctor
```

Dans un projet FluidUI, il indique que npm, utilisé uniquement par les projets web, n’est pas nécessaire. Exécuté ailleurs, il demande également npm. FluidUI n’en a pas besoin.

## Machines sans GPU

FluidUI effectue le rendu avec le GPU. Dans une machine virtuelle Windows ou Linux dépourvue de GPU, activez le rendu logiciel dans chaque terminal utilisé. Sans celui-ci, l’application refuse de démarrer et en indique la raison. macOS ne dispose d’aucun moteur de rendu logiciel et nécessite donc un GPU.

@tabs{sync-key="platform"}
[Windows]
Dans PowerShell :

```powershell
$env:WAILS_FLUIDUI_SOFTWARE = "1"
```

[Linux]
```sh
export WAILS_FLUIDUI_SOFTWARE=1
```

@end

Lorsque votre application refuse de démarrer, Constructor’s Console propose la même option sous la forme d’un bouton. Une application compilée et lancée depuis le bureau la propose dans une boîte de dialogue : consultez [Compiler et empaqueter](/experimental/fluidui/build/).

## Vérifier votre PATH

Si Wails était déjà installé, vérifiez quel `wails3` est exécuté. Une ancienne version placée plus tôt dans votre `PATH` ne reconnaît ni `constructor` ni `edit`, sans toutefois le signaler : elle affiche son aide et se ferme comme si tout allait bien. Placez le dossier `bin` de Go en premier, puis vérifiez :

@tabs{sync-key="platform"}
[macOS]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

[Windows]
Dans PowerShell :

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
wails3 version
```

[Linux]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

@end

Si `wails3` est introuvable ou ne correspond pas à la version que vous venez d’installer, la ligne `PATH` ne s’est pas appliquée à ce terminal. `which -a wails3` (`where.exe wails3` dans PowerShell) répertorie toutes les copies dans leur ordre d’essai.

## Cgo et compilation croisée

Vous pouvez ignorer cette section jusqu’à ce que vous souhaitiez compiler pour un autre système.

`wails3 build`, `wails3 dev` et Constructor compilent votre projet avec cgo sous macOS et Linux, comme pour un projet web, et sans cgo sous Windows. Une simple commande `go build` fonctionne également. La compilation pour un autre système fonctionne comme pour un projet web : depuis macOS ou Linux avec Docker ou Podman, et depuis Windows uniquement pour Windows, car les conteneurs ne s’y exécutent pas. L’onglet **Outils** de Constructor indique ce qui manque.

Pour compiler sans cgo, sans compilateur C ni paquets de développement, définissez `CGO_ENABLED: "0"` sur chaque cible macOS et Linux dans `wails.yaml`. Les téléphones sont toujours compilés avec cgo ; ce réglage doit donc être placé sur les cibles de bureau plutôt que sur l’ensemble de la compilation :

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

Ces cibles utilisent alors le backend exclusivement en Go, qui permet de les compiler et de les empaqueter depuis n’importe quel autre système, y compris Windows, sans conteneur. Toute cible omise continue d’utiliser cgo. Un projet qui importe un paquet écrit avec cgo ne peut pas être compilé de cette manière.

Étape suivante : [Démarrage rapide](/experimental/fluidui/first-app/).
