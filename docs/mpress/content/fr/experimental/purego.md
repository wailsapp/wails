---
title: "Builds sans CGO (purego)"
description: "Créez des applications macOS et Linux avec CGO_ENABLED=0, sans chaîne d’outils C, et effectuez des compilations croisées sans Docker."
slug: "experimental/purego"
sourcePath: "experimental/purego.md"
---

@note{type="caution" title="Fonctionnalité expérimentale"}
Le backend sans CGO doit être activé explicitement au moyen du tag de compilation `purego` (ou `WAILS_PUREGO=1`) et n’est **pas** utilisé par défaut. Sans ce tag, les builds macOS et Linux utilisent le backend cgo exactement comme auparavant. Le comportement peut changer d’une version à l’autre.

@end

## Présentation

Sous macOS et Linux, Wails communique normalement avec les bibliothèques d’interface utilisateur du système (AppKit et WKWebView sous macOS, GTK et WebKitGTK sous Linux) par l’intermédiaire de cgo. Le backend sans CGO effectue les mêmes appels depuis du Go pur à l’aide de [purego](https://github.com/ebitengine/purego), qui charge les bibliothèques système à l’exécution.

L’API publique de l’application reste inchangée. Sélectionnez le backend lors de la compilation ; aucun changement du code de l’application n’est nécessaire. Testez votre application sur le système de destination avant de la distribuer.

Avantages :

- **Aucune chaîne d’outils C pour la compilation Go.** Le build Go ne nécessite ni les outils en ligne de commande de Xcode, ni `gcc`, ni les en-têtes de développement Linux. Les builds frontend nécessitent toujours leurs outils JavaScript habituels.
- **Compilation croisée sans Docker.** Créez un binaire macOS ou Linux depuis n’importe quel système d’exploitation avec simplement `go build`.

Windows est déjà compilé sans cgo et n’est pas concerné.

## Avant l’activation

Utilisez des versions de la CLI et du framework qui incluent toutes deux cette fonctionnalité expérimentale. La seule mise à jour de la CLI n’ajoute pas le backend à une ancienne dépendance du framework dans le fichier `go.mod` de votre application. Pour essayer la version de développement, exécutez ces commandes depuis le répertoire de votre application :

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@master
go get github.com/wailsapp/wails/v3@master
```

Les deux commandes suivent la branche `master`, qui évolue continuellement. Pour des builds reproductibles, utilisez le même commit testé pour la CLI et le framework. Consultez le [guide d’installation](/getting-started/installation/) pour configurer la chaîne d’outils Go et la CLI.

Les backends expérimentaux pour macOS et Linux prennent en charge `amd64` et `arm64`. La compilation croisée crée un exécutable pour la cible demandée ; elle ne l’exécute pas sur la machine de compilation. Testez-le sur le système d’exploitation et l’architecture cibles.

## Utilisation

Choisissez l’une des méthodes suivantes pour sélectionner le backend.

### Avec la CLI Wails

Dans un projet généré avec cette version de la CLI, `build`, `package` et `dev` utilisent le backend expérimental lorsque `WAILS_PUREGO` est activé. Dans un shell POSIX :

```sh
WAILS_PUREGO=1 wails3 dev
WAILS_PUREGO=1 wails3 build
WAILS_PUREGO=1 wails3 package
```

Dans PowerShell :

```powershell
$env:WAILS_PUREGO = "1"
wails3 build
```

La CLI reconnaît `1`, `true`, `on` et `yes`, sans tenir compte de la casse ni des espaces environnants. Une valeur vide n’active pas cette fonctionnalité expérimentale.

Vous pouvez également transmettre le tag à une seule commande de compilation ou de création de paquet :

```sh
wails3 build -tags purego
wails3 package -tags purego
```

Lorsque le tag est défini, les Taskfiles standard mis à jour compilent avec `CGO_ENABLED=0` en utilisant la chaîne d’outils Go de l’hôte. Par exemple, créez un exécutable Linux ARM64 depuis macOS ou Windows :

```sh
wails3 build -tags purego GOOS=linux ARCH=arm64
```

Les anciens projets conservent leurs Taskfiles existants. Comparez les tâches de compilation personnalisées avec les modèles mis à jour, ou utilisez directement Go pour tester le backend sans modifier ces tâches. La variable d’environnement sélectionne le tag dans les commandes de la CLI Wails ; une commande `go build` directe nécessite que le tag soit indiqué explicitement.

### Directement avec Go

Compilez d’abord votre frontend afin que toutes les ressources référencées par `go:embed` existent, puis compilez l’application :

```sh
CGO_ENABLED=0 go build -tags purego,production .
```

`CGO_ENABLED=1 go build -tags purego` fonctionne également : le backend reste le même, mais cgo demeure disponible pour le reste de votre programme.

Pour une compilation croisée, définissez également `GOOS` et `GOARCH` :

```sh
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -tags purego,production -o myapp .
```

Sous Linux, sélectionnez la pile GTK3 avec `-tags purego,gtk3,production`.

Pour revenir au backend par défaut, supprimez le tag `purego` et annulez la définition de `WAILS_PUREGO` (avec `unset WAILS_PUREGO` dans un shell POSIX ou `Remove-Item Env:WAILS_PUREGO` dans PowerShell). Supprimez également tout paramètre `CGO_ENABLED=0` explicite lorsque vous revenez au backend cgo sous macOS ou Linux.

Si vous compilez avec `CGO_ENABLED=0` mais oubliez le tag, la compilation s’arrête avec une seule erreur qui indique le correctif :

```
undefined: requires_CGO_ENABLED_1_or_build_tag_purego
```

## Prérequis d’exécution

L’application charge les bibliothèques système à son démarrage. La machine cible doit donc les avoir installées, comme avec un build cgo :

| Plateforme | Bibliothèques | Version minimale prise en charge |
|---|---|---|
| macOS | AppKit, WebKit (inclus dans le système d’exploitation) | Identique au backend cgo |
| Linux (par défaut) | GTK 4, WebKitGTK 6.0 | GTK 4.8, WebKitGTK 2.40 (Debian 12) |
| Linux (`gtk3`) | GTK 3, WebKit2GTK 4.1 | GTK 3.24, WebKit2GTK 2.36 (Ubuntu 22.04) |

Les fonctions plus récentes que ces versions minimales sont recherchées au démarrage de l’application et utilisées uniquement si la bibliothèque installée les fournit. Un même binaire fonctionne ainsi sur les anciens systèmes comme sur les nouveaux.

L’application utilise toujours les bibliothèques d’interface utilisateur natives et peut établir des liaisons dynamiques avec des bibliothèques système telles que la libc de Linux. `CGO_ENABLED=0` ne désigne pas un exécutable entièrement statique. Lorsqu’une bibliothèque d’exécution requise est absente, installez la pile GTK/WebKit correspondante sur le système de destination ; installer des en-têtes C sur la machine de compilation ne corrige pas l’absence d’une bibliothèque d’exécution.

## Création de paquets et signature

Le backend élimine le besoin d’une chaîne d’outils C pour la compilation. Chaque format de paquet conserve ses propres prérequis. En particulier, sélectionner `purego` ne rend pas multiplateformes les outils de déploiement AppImage existants. Consultez la page [Création de paquets Linux](/guides/build/linux/).

Les applications macOS issues d’une compilation croisée doivent toujours être signées et notariées comme il convient avant leur distribution. Les programmes d’installation Windows nécessitent toujours leurs outils de création. Consultez les pages [Création de paquets macOS](/guides/build/macos/) et [Création de paquets Windows](/guides/build/windows/). Pour les dépendances qui utilisent cgo, `CGO_ENABLED=1` nécessite également un compilateur C ainsi que les en-têtes ou bibliothèques de la cible ; sélectionner le backend Wails en Go pur ne supprime pas les prérequis de ces dépendances.

## Validation

Les vérifications des liaisons générées et `puregocheck` examinent les symboles natifs, les gardes de version facultatives et la couverture des backends. Le workflow de parité Linux teste GTK4 et GTK3 avec les deux backends, notamment les requêtes de ressources, les corps de requête binaires et la répartition native ; il effectue également des compilations croisées pour des cibles Linux ARM64. Les vérifications de compilation croisée établissent que le code se compile, tandis que les vérifications d’exécution testent les bibliothèques natives installées sur la machine de test.

Le [guide de test des backends](https://github.com/wailsapp/wails/blob/master/v3/TESTING.md) décrit les sondes de parité et les tests d’entrée de bout en bout. Lorsque vous signalez un problème, distinguez un échec de compilation d’un échec d’exécution ou de création de paquet.

## Différences connues

- **Sous Linux, les raccourcis de menu utilisent un enregistrement au niveau de l’application.** Évitez d’attribuer des raccourcis incompatibles à différents menus. La suppression explicite du menu d’une fenêtre avec `SetMenu(nil)` empêche également l’activation, dans cette fenêtre, des raccourcis du menu supprimé ; les autres fenêtres conservent leurs menus et leurs raccourcis.
- **Les boîtes de dialogue d’ouverture et d’enregistrement de macOS** s’exécutent dans un processus système distinct, comme avec cgo ; les tests vérifient qu’elles s’ouvrent et s’annulent correctement.

Vous avez constaté autre chose ? Dites-le-nous.

## Commentaires

Racontez-nous votre expérience dans la discussion **Compilations sans CGO**, sous [Expériences](https://github.com/wailsapp/wails/discussions/categories/experiments) : indiquez votre système d’exploitation et sa version, la méthode de compilation utilisée, ainsi que ce qui a fonctionné ou non. Le signalement le plus utile que vous puissiez nous fournir est un cas d’échec accompagné de la sortie de `wails3 doctor`.
