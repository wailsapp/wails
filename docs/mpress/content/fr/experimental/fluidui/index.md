---
title: "FluidUI"
description: "Créez une application de bureau native en Go sans frontend web : un seul fichier Go, rendu par le GPU et visible par un agent d’IA."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="Un tableau de bord commercial rendu par FluidUI dans le thème sombre : tuiles de statistiques, graphique en courbes, graphique en anneau, graphique à barres et tableau des commandes récentes" expand}

*L’exemple `demo-dashboard`, rendu par le GPU. `wails3 init -n dashboard -t demo-dashboard` vous permet de créer le vôtre.*

@note{type="caution" title="Expérimental"}
FluidUI est une fonctionnalité expérimentale à activer explicitement. Elle reste désactivée jusqu’à ce que vous [l’activiez](#activer-fluidui), et ses API et formats de fichiers peuvent changer d’une version à l’autre.

@end

FluidUI vous permet de créer une application de bureau native en Go sans frontend web. Vous écrivez toute l’interface à la main dans un seul fichier Go, le GPU en assure le rendu, et un agent d’IA peut en faire autant et examiner ce qu’il a créé.

**Ce guide prend environ 15 minutes.** Vous installerez la boîte à outils, créerez une application, lirez son code ligne par ligne, écrirez une application de notes dans un seul fichier, modifierez son apparence, permettrez à un agent de la voir, puis la compilerez. Les vues, qui décrivent les mêmes widgets dans des fichiers en texte brut, ainsi que [Constructor](/experimental/constructor/), leur éditeur visuel, sont facultatifs et disposent de leur propre page.

## Prérequis

Vous avez besoin de [Go 1.26](https://go.dev/dl/) ou version ultérieure, ainsi que de Git. Go télécharge lui-même toute chaîne d’outils plus récente dont il a besoin. Le moteur de rendu, une version modifiée d’Ebitengine, et le moteur de composition de texte font partie de la boîte à outils : vous n’avez donc rien d’autre à installer ni à préparer. Si Go est absent, `wails3` vous l’indique et précise où l’obtenir. Installez-le, ouvrez un nouveau terminal, puis relancez la commande.

### Configuration requise

Autres éléments requis par votre système :

@tabs{sync-key="platform"}
[macOS]
Les outils de ligne de commande Xcode :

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

`wails3 doctor` les répertorie pour votre distribution.

Les fenêtres rendues par le GPU nécessitent GTK 4 ; `wails3` refuse donc `-tags gtk3` pour ces projets.

@end

`wails3 build`, `wails3 dev` et Constructor compilent vos projets avec cgo sous macOS et Linux, comme pour un projet web, et sans cgo sous Windows. La compilation pour un autre système fonctionne comme pour un projet web : depuis macOS ou Linux avec Docker ou Podman, et depuis Windows uniquement pour Windows, car les conteneurs ne s’y exécutent pas. L’onglet **Outils** de Constructor indique ce qui manque.

Un simple `go build` fonctionne également.

Pour compiler sans cgo, ni compilateur C ni paquets de développement, définissez `CGO_ENABLED: "0"` sur chaque cible macOS et Linux dans `wails.yaml`. Les téléphones sont toujours compilés avec cgo : appliquez donc ce réglage aux cibles de bureau, et non à l’ensemble de la compilation :

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

Ces cibles utilisent alors le backend exclusivement en Go, qui permet de les compiler et de les empaqueter depuis n’importe quel autre système, y compris Windows, sans conteneur. Toute cible omise continue d’utiliser cgo. Un projet qui importe un paquet écrit avec cgo ne peut pas être compilé ainsi.

### Téléphones et tablettes

Pour exécuter aussi l’application sur un téléphone ou une tablette, ce qui est facultatif, vous avez besoin de Xcode sur un Mac, ou du SDK Android, du NDK et d’un JDK. Consultez [Téléphones et tablettes](/experimental/fluidui/mobile/).

### Vérifier votre configuration

`wails3 doctor` affiche ce qu’il détecte. Exécutez-le dans un projet FluidUI : il indique que npm, utilisé uniquement par les projets web, n’est pas nécessaire et ne tient pas compte de son absence pour déterminer si la configuration est prête. Si vous l’exécutez ailleurs, il exige aussi npm.

### Machines sans GPU

Les vues sont rendues par le GPU. Dans une machine virtuelle Windows ou Linux dépourvue de GPU, exécutez cette commande dans chaque terminal que vous utilisez, faute de quoi l’application refusera de démarrer et vous en indiquera la raison. macOS ne dispose d’aucun moteur de rendu logiciel et nécessite donc un GPU.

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


Lorsque votre application refuse de démarrer, la console de Constructor propose le même réglage sous forme de bouton. Une application compilée et lancée depuis le bureau le propose dans une boîte de dialogue : consultez [Compiler et empaqueter](/experimental/fluidui/build/).

## Activer FluidUI

FluidUI étant expérimental, `wails3` le laisse désactivé jusqu’à ce que vous demandiez son activation. Installez `wails3` de la manière habituelle :

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Pour activer FluidUI, créez un projet à partir d’un modèle FluidUI :

```sh
wails3 init -n myapp -t fluid-starter
```

Le fichier `wails.yaml` du projet indique qu’il s’agit d’un projet FluidUI (`native: true`). Dans ce dossier, `wails3 build`, `wails3 dev`, `wails3 edit` et `wails3 constructor` fonctionnent donc sans aucun autre réglage. Une application compilée avec FluidUI s’exécute sur n’importe quel ordinateur sans nécessiter le moindre réglage.

`wails3 constructor` fonctionne partout, sans aucun réglage. Pour afficher les modèles FluidUI dans `wails3 init -l`, définissez `WAILS_EXP_FLUIDUI`. Avec Bash ou Zsh :

```sh
export WAILS_EXP_FLUIDUI=1
```

Dans PowerShell sous Windows :

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

Définir ce paramètre sur `0` ou `false` désactive FluidUI, aussi bien dans les projets que pour `wails3 mcp`.
`wails3 constructor` constitue l’exception : il active toujours FluidUI. Sans projet FluidUI ni ce paramètre, rien ne change dans vos projets existants ni dans votre flux de travail.

Les projets FluidUI sont compilés avec [Wake](/experimental/yaml-builds/), le même système de compilation à activer explicitement, et `wails3` l’active automatiquement pour eux. Vous ne devez pas définir vous-même `WAILS_EXP_USE_WAKE`.

### Vérifier votre PATH

Si Wails est déjà installé, vérifiez quel `wails3` est exécuté. Une version plus ancienne placée plus tôt dans votre `PATH` ne connaît ni `constructor` ni `edit` et ne le signale pas : elle affiche son aide et se termine comme si tout allait bien. Placez le dossier bin de Go en premier, puis vérifiez :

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

Si `wails3` est introuvable ou ne correspond pas à la version que vous venez d’installer, la ligne `PATH` ne s’est pas appliquée à ce terminal. `which -a wails3` (`where.exe wails3` dans PowerShell) répertorie toutes les copies dans l’ordre où elles sont essayées.

## Créer une application

Créez un projet :

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

### Première exécution

Lors de la première exécution, `wails3 init` résout les modules Go, et la première compilation compile la boîte à outils : cela prend donc une ou deux minutes. Une fenêtre s’ouvre ensuite et vous demande qui vous êtes. Saisissez un nom, puis appuyez sur **Saluer**. Laissez l’application s’exécuter pour la page suivante.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="L’application de démarrage : un titre qui vous demande qui vous êtes, un champ de nom et un bouton Saluer" expand}

### Fichiers du projet

Voici les fichiers avec lesquels vous travaillerez :

| Fichier | Description |
| --- | --- |
| `main.go` | L’application entière |
| `AGENTS.md` | Instructions destinées aux agents d’IA qui travaillent sur le projet |
| `wails.yaml`, `build/` | La manière dont l’application est compilée et empaquetée, ainsi que les images qu’elle utilise |

### Options du projet

Le projet contient un dépôt Git et un premier commit. Ajoutez `--no-git` pour ne pas les créer, et `--look australis` pour partir de l’autre apparence. `wails3 init -l` répertorie les autres options. Sans `-t`, `wails3 init` crée le frontend web Wails habituel, ou le modèle enregistré dans vos paramètres par défaut Wails.

### Partir d’une mise en page

Ces modèles sont également `main.go`. Chacun propose une structure d’application courante déjà mise en page et prête à être complétée. Utilisez-en un à la place de `fluid-starter`, comme dans `wails3 init -n hello -t fluid-sidebar` :

| Modèle | Description |
| --- | --- |
| `fluid-sidebar` | Une fenêtre standard : une barre latérale contenant les pages sur l’arrière-plan dépoli du système, à côté d’une zone de contenu opaque |
| `fluid-tray` | Une application dans la zone de notification, ou dans la barre des menus sous macOS, dont l’icône ouvre un petit panneau |
| `fluid-navbar` | Une barre de navigation en haut, au-dessus d’une barre latérale contenant les pages et de la page sélectionnée |
| `fluid-list-detail` | Une liste à côté des détails de l’élément sélectionné, avec un séparateur que vous pouvez faire glisser |
| `fluid-wizard` | Un assistant de configuration : des étapes, une barre de progression, Précédent et Suivant |
| `fluid-launcher` | Un lanceur de commandes sans cadre, semblable à Spotlight, qu’un raccourci global fait réapparaître |

Le README de chaque projet indique où se trouve chaque élément et ce qu’il faut modifier en premier.

## Le guide

Lisez-le dans l’ordre : chaque page s’appuie sur la précédente.

1. [Démarrage rapide](/experimental/fluidui/first-app/)
2. [Créer une application de prise de notes](/experimental/fluidui/notes-app/)
3. [Fenêtres](/experimental/fluidui/windows/)
4. [Thèmes et apparences](/experimental/fluidui/themes/)
5. [Captures d’écran et agents d’IA](/experimental/fluidui/agents/)
6. [Compiler et empaqueter](/experimental/fluidui/build/)
7. [Téléphones et tablettes](/experimental/fluidui/mobile/)
8. [Référence des commandes](/experimental/fluidui/reference/) et [composants](/experimental/fluidui/reference/components/)
9. [Limites connues](/experimental/fluidui/what-to-expect/)

Trois guides vont plus loin que le tutoriel : [Arrière-plans](/experimental/fluidui/backgrounds/), pour la couleur, le dégradé ou l’image placés derrière les autres éléments, [Mouvement](/experimental/fluidui/motion/), pour les animer, et la [Galerie de composants](/experimental/fluidui/components/), un projet qui contient tous les composants.

Étape suivante : [Démarrage rapide](/experimental/fluidui/first-app/).

## Faites-nous part de vos découvertes

FluidUI est une expérimentation : nous souhaitons donc savoir comment elle se passe pour vous. Publiez un message dans la [catégorie Experiments de GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Indiquez ce que vous avez essayé, ce qui s’est passé et votre plateforme. Les captures d’écran sont utiles. Nous souhaitons tout particulièrement savoir à quel endroit ce guide a cessé de fonctionner et ce que vous avez essayé de créer sans y parvenir.
