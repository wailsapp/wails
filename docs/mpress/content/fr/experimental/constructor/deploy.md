---
title: "Compiler, empaqueter et signer"
description: "Nommez votre application, choisissez ce que Package crée pour chaque système, signez-la et suivez la compilation dans le Pipeline, depuis l’étape Deploy de Constructor."
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

L’étape **Deploy** transforme votre projet en un produit que vous pouvez distribuer. Son panneau de gauche indique le nom de l’application et ce qu’il faut créer. **Build** et **Package** se trouvent en bas, tandis que le **Pipeline**, à droite, suit chaque étape pendant son exécution.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy : à gauche, l’identité de l’application et ce que Package crée, avec Build et Package en bas ; à droite, le Pipeline, depuis les vues jusqu’à chaque paquet Linux en passant par la compilation" expand}

## Nommer l’application

Le haut du panneau Deploy contient l’identité de l’application : **Nom du produit**, **Entreprise**, **ID de l’application**, **Version** et, sous **Détails**, une **Description**. Chaque valeur est enregistrée dans `wails.yaml`, sous `project:`, lorsque vous quittez le champ. Renommer le produit renomme également toute fenêtre dont le titre correspondait à l’ancien nom.

Une même image sert d’icône sur tous les systèmes : un fichier PNG ou JPEG carré, idéalement de 1024 × 1024, conservé sous le nom `build/appicon.png`. Cliquez sur **Modifier…** pour en choisir une autre. Une image non carrée est refusée. Une petite image est acceptée, mais un avertissement signale qu’elle paraîtra floue.

## Compiler et empaqueter

- **Build** correspond à `wails3 build` : l’application destinée à cet ordinateur, sans empaquetage.
- **Package** correspond à `wails3 package` : l’application et les paquets sélectionnés sous **Package crée**.

La Console affiche leur sortie. Une fois l’opération terminée, son en-tête indique « Compilé » ou « Empaqueté », avec **Afficher** pour afficher le résultat dans votre gestionnaire de fichiers et **Ouvrir l’application compilée** pour la lancer. En cas d’échec, l’en-tête en indique la raison, l’étape concernée devient rouge dans le Pipeline et les étapes suivantes affichent « Bloqué ».

## Choisir ce que Package crée

**Package crée** répertorie ce que cet ordinateur peut créer. L’application elle-même est toujours créée. Chaque paquet dispose d’un interrupteur, et le bouton **>** adjacent ouvre ses paramètres.

@tabs{sync-key="platform"}
[macOS]
- **Image disque** (`.dmg`), la fenêtre depuis laquelle l’utilisateur fait glisser votre application vers Applications. Activée par défaut.

[Windows]
- **Programme d’installation** (`.exe`), un programme d’installation NSIS. Activé par défaut. Celui fourni est écrit en Go : NSIS lui-même n’est donc nécessaire que pour utiliser votre propre script, des définitions ou une langue autre que l’anglais.
- **MSIX**.

[Linux]
- **Debian et Ubuntu** (`.deb`), **Fedora** (`.rpm`), **Arch** (`.pkg.tar.zst`) et **Void** (`.xbps`), qui demandent GTK et WebKitGTK au système.
- **AppImage**, qui les inclut. Activé par défaut.

@end

Vos choix sont enregistrés dans `wails.yaml`, sous la forme `formats:` pour chaque système. Si l’outil nécessaire à un paquet est absent, un bouton d’avertissement, tel que **NSIS requis**, apparaît à côté de son interrupteur.

La section **Autres cibles**, située en dessous, répertorie les autres systèmes et indique pour chacun le nombre de paquets qu’il crée. Sélectionnez-en un pour choisir ce qu’il crée et lancer son empaquetage depuis cet écran, lorsque cet ordinateur le permet. **Outils** indique les outils nécessaires pour compiler pour un autre système, comme Docker ou Podman.

## Signer

Activez **Signer** pour signer ce que Package crée, afin que le résultat s’ouvre sur l’ordinateur d’une autre personne sans avertissement. Une note adjacente précise la portée de la signature, par exemple « Signé et notarié » ou « Non signé ». La signature exige d’abord la configuration d’un élément :

@tabs{sync-key="platform"}
[macOS]
Une **Identité de signature** ou un **Fichier de certificat** (`.p12`), sous **Signature** dans les paramètres macOS. Sans l’un ou l’autre, l’application est signée ad hoc, uniquement pour ce Mac. Avec un **Profil de trousseau** provenant de `xcrun notarytool store-credentials`, ou une clé d’API App Store Connect accompagnée de son ID et de l’ID de son émetteur, Package la fait également notarier.

[Windows]
Un **Fichier de certificat** (`.pfx`) ou une **Empreinte de certificat**, sous **Signature** dans les paramètres Windows. Une empreinte nécessite SignTool. Le **Serveur d’horodatage** est `http://timestamp.digicert.com`, sauf si vous en configurez un autre.

[Linux]
Un **Fichier de clé PGP**, sous **Signature** dans les paramètres Linux. AppImage et les paquets Void ne peuvent pas être signés ; désactivez-les donc pour signer les autres.

@end

Signer écrit un profil nommé `signed` dans `wails.yaml` et, lorsque cette option est activée, Package correspond à `wails3 build signed`. Si `wails.yaml` contient déjà un profil de ce nom qui n’a pas été écrit par Signer, renommez-le d’abord.

## Paramètres de chaque système

Le bouton **>** situé à côté d’un paquet, ou un système sous **Autres cibles**, ouvre ses paramètres dans le panneau **Cibles**. Celui-ci remplace le Pipeline et la Console jusqu’à sa fermeture. Ses onglets sont **macOS**, **Windows**, **Linux**, **Valeurs par défaut** et **Outils**.

@tabs{sync-key="platform"}
[macOS]
- **App** : la **Version minimale de macOS**.
- **Image disque** : **Concevoir l’image disque…** ouvre un éditeur pour sa fenêtre. Faites glisser les icônes pour les positionner, puis choisissez une taille et une couleur, un dégradé ou une image d’arrière-plan. Les modifications sont enregistrées dans `build/darwin/dmg.json` au fur et à mesure.
- **Signature** et **Notarisation**, décrites ci-dessus.

[Windows]
- **Programme d’installation** : **Installer pour** tout le monde ou uniquement la personne qui effectue l’installation, la **Langue**, les **Raccourcis**, la **Compression**, le **Dossier d’installation**, un **Fichier de licence** et, pour une application dotée d’une vue Web, l’installation éventuelle de **WebView2** s’il est absent. Votre propre **Script d’installation** remplace celui fourni.
- **MSIX** : l’**Éditeur**, qui doit correspondre au sujet du certificat, et le **Manifeste**.
- **Signature**, décrite ci-dessus.

[Linux]
- **Tous les paquets** : le **Responsable de maintenance**, au format `Name <email>`.
- Les **Dépendances** de chaque paquet et la **Section** d’un `.deb`.
- **AppImage** : ses **Catégories**, **GTK** 3 ou 4, ses **Informations de mise à jour** et un
  **Fichier de somme de contrôle**.
- **Signature**, ci-dessus.

@end

La valeur d'un paramètre provient du fichier `wails.yaml` du projet, à défaut de vos propres valeurs par défaut, ou à défaut des
valeurs intégrées ; son libellé en indique la provenance. Placez le pointeur sur un paramètre pour le définir dans ce
projet, rétablir la valeur par défaut ou sélectionner **Enregistrer comme valeur par défaut pour tous les projets**. L'onglet
**Valeurs par défaut** répertorie les vôtres, qui sont conservées dans `~/.config/wails/defaults.yaml` sur tous les
systèmes, ou sous `$XDG_CONFIG_HOME` lorsque cette variable est définie.

## Téléphones et tablettes

**Autres cibles** répertorie également iOS et Android. Choisissez-en une ; si le projet ne peut pas encore être compilé
pour celle-ci, **Ajouter iOS** ou **Ajouter Android** l'ajoute. Seule la cible est alors inscrite dans
`wails.yaml` : vos vues et votre code Go restent inchangés, et Wake crée le projet pour téléphone
sous `.wails` à chaque compilation. Un projet compilé avec un Taskfile doit d'abord migrer vers
Wake.

- **iOS** se compile sur un Mac avec Xcode. Sous Windows ou Linux, vous pouvez tout de même l'ajouter et le
  configurer, puis le compiler sur un Mac. **Compiler pour le simulateur** crée une application pour le simulateur iOS et
  ne nécessite aucun compte Apple. **Créer un paquet pour iOS** crée un fichier `.ipa` pour un appareil ou l'App Store,
  et nécessite une **Identité de signature** ainsi qu'un **Profil de provisionnement**.
- **Android** nécessite Java, le SDK Android et le NDK Android ; l'onglet **Outils** indique comment installer chacun d'eux. **Créer un paquet pour Android** crée un paquet
  non signé, que la Play Console refuse donc. **Créer et signer le paquet** en crée un signé
  et nécessite un **Magasin de clés**, un **Alias de clé** et une **Variable de mot de passe** : le nom d'une
  variable d'environnement contenant le mot de passe, définie avant le démarrage de Constructor.

La page d'un téléphone indique tout outil manquant, et le résultat de chaque compilation apparaît dans le Pipeline.
[Téléphones et tablettes](/experimental/fluidui/mobile/) décrit les outils et l'exécution sur un
simulateur, un émulateur ou un appareil.

## Outils

L'onglet **Outils** indique ce qui est installé sur cet ordinateur. Go est le seul outil obligatoire :
les autres ne sont nécessaires que pour les paquets et les cibles qui les mentionnent, par exemple NSIS, Docker
ou Podman, Xcode ou SignTool. Pour chaque outil manquant, **Comment l'installer** fournit la commande adaptée à
votre système ; après l'installation, **Vérifier à nouveau** relance la vérification.

## Le pipeline

Le **Pipeline** représente les étapes de compilation et de création des paquets avant leur exécution, d'après le plan
de [Wake](/experimental/wake/), le système de compilation : les vues, les icônes, la compilation,
la signature et chaque paquet. Lors de l'exécution, chaque étape s'illumine, puis affiche sa durée,
ou « À jour » si rien n'a changé. Cliquez sur une étape terminée pour voir ce qu'elle a produit, ou sur une
étape ayant échoué pour en connaître la raison dans la console. Faites glisser pour vous déplacer dans le diagramme. Utilisez la molette de la souris, un geste de pincement ou
Ctrl-défilement pour zoomer.

Un projet créé avant Wake se compile avec un Taskfile. Son étape Deploy fonctionne, mais certains
paramètres sont grisés et Sign affiche « Wake uniquement ». `wails3 migrate` ne permet pas encore de migrer un tel
projet ; pour le transférer vers Wake, créez donc un nouveau projet avec `wails3 init` et copiez-y
vos `main.go`, `views/` et images, comme l'explique [Limites connues](/experimental/fluidui/what-to-expect/).

Suite : [Paramètres et tutoriels](/experimental/constructor/settings/).
