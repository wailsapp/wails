---
title: "Compiler, empaqueter et signer"
description: "Nommez votre application, choisissez ce que Package crée pour chaque système, signez-la et suivez la compilation dans le Pipeline, depuis l’étape Deploy de Constructor."
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

L’étape **Déployer** transforme votre projet en un livrable. Son panneau de gauche indique le nom de l’application et ce qui doit être produit. Les boutons **Compiler** et **Créer le paquet** se trouvent en bas, tandis que le **Pipeline** à droite suit chaque étape pendant son exécution.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy : à gauche, l’identité de l’application et ce que Package crée, avec Build et Package en bas ; à droite, le Pipeline, des vues à chaque paquet Linux en passant par la compilation" expand}

## Nommer l’application

En haut du panneau Deploy figure l’identité de l’application : **Nom du produit**, **Entreprise**, **ID de l’application**, **Version** et, sous **Détails**, une **Description**. Chaque valeur est enregistrée dans `wails.yaml`, sous `project:`, lorsque vous quittez le champ. Renommer le produit renomme également toute fenêtre dont le titre correspondait à l’ancien nom.

Une même image sert d’icône sur tous les systèmes : un fichier PNG ou JPEG carré, idéalement de 1024 × 1024, conservé sous `build/appicon.png`. Cliquez sur **Modifier…** pour en choisir une autre. Une image non carrée est refusée ; une image trop petite est acceptée, mais un avertissement indique qu’elle paraîtra floue.

## Compiler et empaqueter

- **Build** correspond à `wails3 build` : l’application destinée à cet ordinateur, sans empaquetage.
- **Package** correspond à `wails3 package` : l’application et les paquets sélectionnés sous **Package crée**.

La Console affiche leur sortie. À la fin, son en-tête indique « Compilé » ou « Empaqueté », avec **Afficher** pour afficher le résultat dans votre gestionnaire de fichiers et **Ouvrir l’application compilée** pour la lancer. En cas d’échec, l’en-tête en indique la raison, l’étape ayant échoué devient rouge dans le Pipeline et les étapes suivantes indiquent « Bloqué ».

## Choisir ce que Package crée

**Package crée** répertorie ce que cet ordinateur peut créer. L’application elle-même est toujours créée. Chaque paquet possède un interrupteur ; le bouton **>** adjacent ouvre ses paramètres.

@tabs{sync-key="platform"}
[macOS]
- **Image disque** (`.dmg`), dont la fenêtre permet de faire glisser votre application vers Applications. Activée par défaut.

[Windows]
- **Programme d’installation** (`.exe`), un programme d’installation NSIS. Activé par défaut. Celui fourni est écrit en Go : NSIS lui-même n’est donc nécessaire que pour utiliser votre propre script, des définitions ou une langue autre que l’anglais.
- **MSIX**.

[Linux]
- **Debian et Ubuntu** (`.deb`), **Fedora** (`.rpm`), **Arch** (`.pkg.tar.zst`) et **Void** (`.xbps`), qui utilisent les versions de GTK et WebKitGTK fournies par le système.
- **AppImage**, qui les intègre. Activé par défaut.

@end

Vos choix sont enregistrés dans `wails.yaml`, sous la forme de `formats:` pour chaque système. Si l’outil requis pour un paquet est absent, un bouton d’avertissement, tel que **Nécessite NSIS**, s’affiche à côté de son interrupteur.

La section **Autres cibles**, plus bas, répertorie les autres systèmes et indique le nombre de paquets créés pour chacun. Sélectionnez-en un pour définir ce qu’il crée et, lorsque cet ordinateur le permet, effectuer son empaquetage depuis ici. **Outils** indique ce qui est nécessaire pour compiler pour un autre système, par exemple Docker ou Podman.

## Signer

Activez **Signer** pour signer ce que Package crée afin que le résultat s’ouvre sans avertissement sur l’ordinateur d’une autre personne. Une note adjacente précise l’étendue de cette opération, par exemple « Signé et notarié » ou « Non signé ». La signature nécessite d’abord la configuration d’un élément :

@tabs{sync-key="platform"}
[macOS]
Une **identité de signature** ou un **fichier de certificat** (`.p12`), sous **Signature** dans les paramètres macOS. Sans l’un ou l’autre, l’application est signée ad hoc, uniquement pour ce Mac. Avec un **profil de trousseau** provenant de `xcrun notarytool store-credentials`, ou avec une clé d’API App Store Connect, son identifiant et l’identifiant de son émetteur, Package la fait également notarier.

[Windows]
Un **Fichier de certificat** (`.pfx`) ou une **Empreinte de certificat**, sous **Signature** dans les paramètres Windows. Une empreinte nécessite SignTool. Le **Serveur d’horodatage** est `http://timestamp.digicert.com`, sauf si vous en définissez un autre.

[Linux]
Un **Fichier de clé PGP**, sous **Signature** dans les paramètres Linux. Aucun mécanisme ne signe une AppImage ou un paquet Void ; désactivez-les donc pour signer les autres.

@end

Sign écrit un profil nommé `signed` dans `wails.yaml`. Lorsqu’il est activé, Package correspond à `wails3 build signed`. Si `wails.yaml` contient déjà un profil portant ce nom qui n’a pas été écrit par Sign, renommez-le d’abord.

## Paramètres propres à chaque système

Le bouton **>** adjacent à un paquet, ou un système sous **Autres cibles**, ouvre ses paramètres dans le panneau **Cibles**. Celui-ci remplace le Pipeline et la Console jusqu’à sa fermeture. Ses onglets sont **macOS**, **Windows**, **Linux**, **Valeurs par défaut** et **Outils**.

@tabs{sync-key="platform"}
[macOS]
- **Application** : la **Version minimale de macOS**.
- **Image disque** : **Concevoir l’image disque…** ouvre un éditeur pour sa fenêtre. Faites glisser les icônes pour les positionner, puis choisissez une taille et une couleur, un dégradé ou une image d’arrière-plan. Les modifications sont enregistrées dans `build/darwin/dmg.json` au fur et à mesure.
- **Signature** et **Notarisation**, décrites ci-dessus.

[Windows]
- **Programme d’installation** : **Installer pour** tout le monde ou uniquement pour la personne effectuant l’installation, la **Langue**, les **Raccourcis**, la **Compression**, le **Dossier d’installation**, un **Fichier de licence** et, pour une application comportant une vue web, l’installation éventuelle de **WebView2** s’il est absent. Votre propre **Script d’installation** remplace celui fourni.
- **MSIX** : l’**Éditeur**, qui doit correspondre au sujet du certificat, et le **Manifeste**.
- **Signature**, décrite ci-dessus.

[Linux]
- **Tous les paquets** : le **Responsable**, sous la forme `Name <email>`.
- Les **Dépendances** de chaque paquet, ainsi que la **Section** d’un `.deb`.
- **AppImage** : ses **catégories**, **GTK** 3 ou 4, ses **informations de mise à jour** et un
  **fichier de somme de contrôle**.
- **Signature**, ci-dessus.

@end

Un paramètre provient du fichier `wails.yaml` du projet ou, à défaut, de vos propres valeurs par défaut ou des valeurs
intégrées ; son libellé en indique la provenance. Placez le pointeur sur un paramètre pour le définir dans ce
projet, revenir à la valeur par défaut ou **l’enregistrer comme valeur par défaut pour tous les projets**. L’onglet
**Valeurs par défaut** répertorie les vôtres. Elles sont stockées dans `~/.config/wails/defaults.yaml` sur tous les
systèmes, ou sous `$XDG_CONFIG_HOME` lorsque cette variable est définie.

## Outils

L’onglet **Outils** indique ce qui est installé sur cet ordinateur. Go est le seul outil obligatoire :
les autres ne sont nécessaires que pour les paquets et les cibles qui les mentionnent, comme NSIS, Docker
ou Podman, Xcode ou SignTool. Pour chaque outil manquant, la section **Comment l’installer** fournit la commande adaptée à
votre système. Une fois l’installation terminée, **Vérifier à nouveau** relance la vérification.

## Le pipeline

Avant leur exécution, le **pipeline** représente les étapes de compilation et de création des paquets à partir du plan de
[Wake](/experimental/wake/), le système de build : les vues, les icônes, la compilation,
la signature et chaque paquet. Pendant l’exécution, chaque étape s’illumine, puis affiche sa durée
ou « À jour » si rien n’a changé. Cliquez sur une étape terminée pour voir ce qu’elle a produit, ou sur une étape
ayant échoué pour en connaître la cause dans la console. Faites glisser le pipeline pour vous y déplacer. Utilisez la molette de la souris, un geste de pincement ou
Ctrl-défilement pour zoomer.

Un projet créé avant Wake est compilé à l’aide d’un Taskfile. Son étape Deploy fonctionne, mais certains paramètres sont grisés et Sign affiche « Wake uniquement ». `wails3 migrate` ne permet pas encore de migrer un tel projet. Pour le transférer vers Wake, créez donc un nouveau projet avec `wails3 init`, puis copiez-y vos `main.go`, `views/` et images, comme l’explique la section [Limites connues](/experimental/fluidui/what-to-expect/).

Suite : [Paramètres et tutoriels](/experimental/constructor/settings/).
