---
title: "Compiler et empaqueter"
description: "Compilez et empaquetez une application pour votre ordinateur, puis exécutez-la sur une machine dépourvue de GPU."
slug: "experimental/fluidui/build"
sourcePath: "experimental/fluidui/build.md"
---

Exécutez ceci :

```sh
wails3 build
```

L’application se trouve dans `bin/`. Elle ne nécessite aucun autre fichier et ne surveille pas les modifications.

## Empaqueter l’application

Pour la transmettre à quelqu’un, exécutez ceci :

```sh
wails3 package
```

Cette commande crée un `.app` et un `.dmg` sous macOS, le `.exe` et un programme d’installation sous Windows, ainsi que le programme accompagné de paquets `.deb`, `.rpm`, Arch et AppImage sous Linux, tous dans `bin/`. Les `.app` et `.dmg` reprennent le nom de produit du projet. Si cet ordinateur ne peut pas créer un paquet, celui-ci est ignoré avec l’indication de la raison, tandis que les autres sont tout de même créés. Le programme d’installation est écrit en Go ; il ne nécessite NSIS que si le projet demande une fonctionnalité propre à NSIS, telle que son propre script d’installation. Une AppImage ne peut être créée que sous Linux.

### Choisir les formats de paquet

Votre code, vos vues, vos images et vos thèmes sont compilés dans l’application : il n’y a donc aucun fichier à choisir. Vous pouvez en revanche choisir les formats dans lesquels elle est empaquetée, dans `wails.yaml` :

```yaml
darwin:
  formats: [dmg]
windows:
  formats: [nsis]
linux:
  formats: [deb, rpm, archlinux, appimage]
```

Retirez un format et `wails3 package` ne le créera pas. Le `.app`, le `.exe` et le programme sont toujours créés. Chaque ordinateur lit sa propre liste.

## Téléphones et tablettes

Le même projet peut être compilé pour iOS et Android : `wails3 build --targets ios/arm64` crée `bin/<product_name>-ios.app` pour le simulateur iOS, et `wails3 build --targets android/arm64` crée un AAB pour Google Play. Les prérequis de chacun, ainsi que la procédure pour l’exécuter et le signer, sont décrits dans [Téléphones et tablettes](/experimental/fluidui/mobile/).

## Icônes et compilation

`build/appicon.png` est l’icône de l’application sur toutes les plateformes : remplacez-la et la prochaine exécution de `wails3 package` l’utilisera. Une image carrée de 1024 × 1024 est préférable. La fenêtre de l’image disque affiche `build/darwin/dmg-background.png`, de 540 × 380, qui est initialement celle de Wails ; remplacez-la également avant de transmettre l’application à qui que ce soit.

### Wake et plans de compilation

Un projet natif est compilé avec Wake, le moteur de compilation de Wails, et il lui suffit de `project.native: true` dans `wails.yaml`. `wails3 build --plan` affiche ce qu’effectuerait une compilation sans l’exécuter, et les éléments générés par une compilation sont conservés dans `.wails/`, qui n’est pas inclus dans Git.

## Sur une machine dépourvue de GPU

Une application compilée refuse d’utiliser un moteur de rendu logiciel tant que personne ne l’y a autorisée. Elle écrit immédiatement la raison sur stderr, quelle que soit sa destination, puis se termine avec le code 1. `WAILS_FLUIDUI_SOFTWARE=1` l’autorise à s’exécuter ainsi une fois.

### Boîte de dialogue du rendu logiciel

Lorsqu’elle est lancée depuis un gestionnaire de fichiers, où rien ne peut lire stderr, elle affiche également une boîte de dialogue : **Utiliser le rendu logiciel** la relance et mémorise ce choix pour cette application dans `Wails/software-rendering`, dans votre dossier de configuration utilisateur. Supprimez ce fichier pour que la question vous soit de nouveau posée. Ce choix lui permet uniquement d’accepter un périphérique logiciel. Si l’ordinateur possède un GPU, elle utilise celui-ci. Aucune boîte de dialogue ne s’affiche lorsque stderr est un terminal, un tube ou un fichier, lorsque `CI` ou `SSH_CONNECTION` est défini, ou en l’absence d’affichage ; SIGTERM ou SIGINT met fin à une application en attente. Sous Windows, lorsqu’une application compilée est exécutée depuis PowerShell, elle affiche la raison après l’invite, et PowerShell ne reçoit pas son code de sortie. macOS ne propose aucun moteur de rendu logiciel.

Suite : [Téléphones et tablettes](/experimental/fluidui/mobile/).
