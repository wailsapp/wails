---
title: "Téléphones et tablettes"
description: "Exécutez une application FluidUI sur iOS et Android à partir du même fichier main.go : prérequis, exécution, compilation et fonctionnalités disponibles sur un téléphone."
slug: "experimental/fluidui/mobile"
sourcePath: "experimental/fluidui/mobile.md"
---

Le même `main.go` fonctionne sur un iPhone, un iPad ou un appareil Android. Sous iOS, la fenêtre est dessinée avec Metal, et sous Android avec OpenGL ES. Votre code ne contient aucun élément propre à une plateforme. La première fenêtre que vous ouvrez avec `app.Window.NewFluidUIWindow` occupe tout l’écran, et les widgets acceptent aussi bien les interactions tactiles que la souris et le clavier. Sur un téléphone, une mise en page conçue pour une fenêtre large peut nécessiter un retour à la ligne : les dernières étapes du [tutoriel sur les notes](/tutorials/05-notes-fluidui/) montrent comment procéder.

@carousel{label="La galerie de composants sous Android"}
@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="La galerie de composants sur deux téléphones Android : l’un affiche le tableau de bord composé de tuiles statistiques et d’une fiche de profil, l’autre la section des graphiques, chacun sous le logo Wails et un sélecteur de section" expand}

**Téléphone.** Sur un écran étroit, la barre latérale de la galerie devient un sélecteur en haut, et chaque section occupe toute la largeur.
---
@image{light="/assets/fluidui/mobile-tablet-light.webp" dark="/assets/fluidui/mobile-tablet-dark.webp" alt="La galerie de composants sur une tablette Android en mode paysage : la barre latérale des sections à gauche et le tableau de bord à côté" expand}

**Tablette.** Une tablette offre assez de place pour utiliser la même disposition que sur ordinateur. Les deux suivent le réglage clair ou sombre du système.
@end

@video{src="/assets/videos/gallery-android-av1.mp4, /assets/videos/gallery-android-h264.mp4" poster="/assets/videos/gallery-android-poster.webp" title="La galerie de composants dans l’émulateur Android : le tableau de bord défile, le thème sombre est activé et le sélecteur ouvre les graphiques" width="540" height="1212"}

@note{type="caution" title="Nouveau"}
La prise en charge des téléphones et des tablettes est plus récente que celle des ordinateurs. La saisie et l’installation ont été testées sur un iPhone, et le reste dans le simulateur iOS et l’émulateur Android ; rien n’a encore été exécuté sur un appareil Android. Consultez les [limitations connues](/experimental/fluidui/what-to-expect/) pour connaître les fonctionnalités qui ne fonctionnent pas.
@end

## Prérequis

| Plateforme | Également requis |
| --- | --- |
| iOS et iPadOS | Un Mac avec l’installation complète de Xcode, et pas seulement ses outils en ligne de commande |
| Android | Le SDK Android avec platform-tools, une plateforme SDK (API 36), build-tools et le NDK (r29) ; un JDK, tel qu’OpenJDK 21, pour Gradle ; et `ANDROID_HOME` défini sur le SDK |

### Outils Android

`wails3 doctor` répertorie les SDK iOS et les outils Android qu’il détecte. Pour installer les composants Android avec les outils en ligne de commande et créer un émulateur :

```sh
sdkmanager "platform-tools" "platforms;android-36" "build-tools;36.0.0" \
           "ndk;29.0.14206865" "emulator" "system-images;android-36;google_apis;arm64-v8a"
avdmanager create avd --name wails --device pixel_7 \
           --package "system-images;android-36;google_apis;arm64-v8a"
```

Sur un ordinateur Intel ou AMD, utilisez `x86_64` à la place de `arm64-v8a` pour l’émulateur.

## Exécuter l’application

Depuis votre projet :

```sh
# The iOS Simulator
wails3 run --target ios/arm64
# A connected iPhone or iPad, by its identifier
wails3 run --target ios/arm64 --destination device --device <udid>
# A connected Android device, or the Android Emulator on a Mac with Apple silicon
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

Chaque commande compile l’application, l’installe et la démarre ; sous Android, elle affiche également son journal. `--device` sélectionne un appareil ou un simulateur précis, et doit être indiqué pour un iPhone ou un iPad ; sous Android, `--emulator` désigne l’appareil virtuel à démarrer. `wails3 dev` accepte le même `--target`.

Une application qui stocke des données avec `data` ou le service SQLite s’arrête immédiatement dans l’émulateur Android sur PC, qui exécute Android x86_64 : la bibliothèque SQLite qu’ils utilisent effectue des appels système interdits par Android x86_64. En attendant que ce problème soit corrigé en amont, exécutez d’abord `go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1` et `go mod tidy` dans le projet. Les téléphones et l’émulateur arm64 ne sont pas concernés.

L’émulateur Android doit effectuer le rendu avec le GPU de votre ordinateur. Le rendu logiciel avec SwiftShader, utilisé par l’émulateur lorsqu’aucun GPU n’est disponible, est refusé : l’application s’ouvre puis se ferme immédiatement, et son journal affiche `hardware GPU required`. Sur un téléphone, aucun réglage ne permet encore d’utiliser le rendu logiciel. Démarrez donc l’émulateur avec le GPU :
`emulator -avd <name> -gpu host`.

## Compiler l’application

```sh
# An .app for the iOS Simulator: bin/<product_name>-ios.app, beside the macOS .app
wails3 build --targets ios/arm64
# An AAB for Google Play: bin/<binary_name>.aab (wails3 run makes the APK it installs)
wails3 build --targets android/arm64
```

`product_name` et `binary_name` sont les noms figurant sous `project` dans `wails.yaml`.

### Signature et boutiques d’applications

Un appareil, l’App Store et Google Play exigent une signature : placez une identité de signature et un profil d’approvisionnement sous `signing` dans le bloc `ios` de `wails.yaml`, et un magasin de clés sous `signing` dans le bloc `android`. `wails3 package --targets android/arm64 --formats aab` crée un `.aab`, puis `wails3 sign --targets android/arm64 --formats aab` le signe pour Google Play. Il vous appartient de le téléverser vers l’une ou l’autre boutique.

Un iPhone, un iPad ou l’App Store nécessite un `.ipa`, compilé pour un appareil et non pour le simulateur. Ajoutez-lui un profil dans `wails.yaml` :

```yaml
profiles:
  appstore:
    targets:
      ios/arm64:
        destination: device
        formats: [ipa]
        sign: true
```

Une fois la signature iOS ci-dessus configurée, `wails3 package --profile appstore` crée un `bin/<binary_name>.ipa` signé. Cette opération nécessite un Mac.

## Sur un téléphone

### Écran et interactions tactiles

- **L’écran :** la première fenêtre FluidUI occupe tout l’écran. Son contenu reste dans la zone sûre, à l’écart de l’encoche, de la barre d’état et de la barre de navigation. L’espace qui l’entoure prend la couleur de la page.
- **Interactions tactiles :** le toucher, le glissement et le défilement fonctionnent comme sur n’importe quel écran tactile. Un champ reçoit le focus lorsque le doigt se relève, tandis qu’un glissement sur ce champ fait défiler le contenu.

### Texte et claviers

- **Texte :** un champ ayant le focus est modifié avec les contrôles natifs de la plateforme, par-dessus le texte dessiné par la boîte à outils : le caret, la sélection et ses poignées, la loupe, le menu d’édition ainsi que le clavier et ses suggestions sont ceux d’iOS ou d’Android. Le champ reste au-dessus du clavier. Les champs de codes à usage unique, d’heures et de texte enrichi conservent les fonctions d’édition propres à la boîte à outils.
- **Claviers, souris et pavés tactiles :** un clavier physique permet d’interagir avec le contenu, y compris avec les touches fléchées et les raccourcis. Un pavé tactile ou une souris déplace un pointeur ; les éléments affichent donc leur état de survol, et le défilement fonctionne comme sur un ordinateur.

### Presse-papiers et réglages système

- **Copier et coller** utilisent le presse-papiers du système, avec les formats enrichis copiés par la boîte à outils. Comme pour toute application, iOS demande l’autorisation de la personne avant qu’une application ne colle ce qu’une autre a copié.
- **La barre d’état** est sombre ou claire selon la couleur de la page, sauf si l’application définit son style.
- **Réglages :** le contenu suit les changements de thème clair ou sombre, de taille du texte, de réduction des animations, de contraste accru, de langue et de région. Sous Android, il suit également l’horloge au format 24 heures et la couleur d’accentuation du système.

### Accessibilité et fichiers

- **VoiceOver et TalkBack** lisent le contenu : son texte, ses champs, ses boutons, ses interrupteurs, ses curseurs et ses zones de défilement, avec leurs états et dans l’ordre de lecture. Ils énoncent également ses annonces.
- **Les fichiers déposés**, par exemple depuis Fichiers sur un iPad ou depuis l’autre côté d’un écran partagé sous Android, sont copiés dans le dossier propre à l’application et transmis au contenu en tant que fichiers déposés.

### Cycle de vie et limitations

- **Passage au premier plan et à l’arrière-plan :** rien n’est dessiné lorsque l’application est en arrière-plan, puis elle reprend là où elle en était. Sous Android, Retour place l’application en arrière-plan, comme Accueil. Une application iOS ne se ferme pas.
- **Aucun effet** pour la taille et la position des fenêtres, les barres de titre, les curseurs et les menus ; seule la première fenêtre est affichée. Une vue web système intégrée à une fenêtre FluidUI ne s’affiche pas encore.
- **Aucun serveur d’agent sur iOS :** `WAILS_FLUIDUI_MCP` n’est pas proposé par une application iOS ; un agent ne peut donc ni l’inspecter ni la piloter. Utilisez-le sur l’ordinateur avec le même `main.go`.

## Partager un même main.go avec la version pour ordinateur

Sur un téléphone, `runtime.GOOS` vaut `"ios"` ou `"android"`. Un fichier qui doit être compilé uniquement pour un Mac nécessite `//go:build darwin && !ios`, car `ios` est considéré comme `darwin`. Un fichier réservé à un ordinateur Linux nécessite `//go:build linux && !android`, car `android` est considéré comme `linux`.

### Boîtes de dialogue et dossiers

Une boîte de dialogue d’enregistrement de fichier renvoie une erreur sur les deux plateformes, et Android ne permet pas de choisir un dossier. Écrivez plutôt dans le stockage propre à l’application et proposez de partager ce que vous avez créé.

À suivre : [Galerie de composants](/experimental/fluidui/components/).
