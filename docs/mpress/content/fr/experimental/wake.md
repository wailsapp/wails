---
title: "Bien démarrer avec Wake"
description: "Créez votre premier projet Wake, suivez l’assistant de création de projet, compilez et exécutez le projet, puis migrez un projet Taskfile existant."
slug: "experimental/wake"
sourcePath: "experimental/wake.md"
---

Wake est le système de compilation expérimental de Wails. Un seul `wails.yaml` décrit votre application, son frontend, les plateformes cibles, les paquets et les paramètres de signature. Wake utilise cette configuration pour planifier et exécuter les compilations, mettre en cache les tâches inchangées et indiquer les fichiers produits.

Dans ce tutoriel, vous allez créer une petite application de bureau, la configurer dans le navigateur, la compiler pour votre ordinateur et l’exécuter en mode développement. Commencez avec une seule cible locale et une compilation non signée. Ajoutez ensuite la compilation croisée et les formats de distribution, une fois cette première compilation fonctionnelle.

Vous avez déjà une application ? Consultez [Migrer un projet existant](#migrer-un-projet-existant). Pour en savoir plus sur les différents champs et les flux de travail avancés, consultez le [guide de compilation YAML](/experimental/yaml-builds/) et la [référence du manifeste](/reference/wails-yaml-fields/).

## À quoi s’attendre avec cette fonctionnalité expérimentale

@note{type="caution" title="Utilisez un projet de test ou une branche distincte"}
Wake doit être activé explicitement, et sa configuration, ses commandes et son comportement peuvent changer entre les versions préliminaires. Il n’offre pas encore les garanties de compatibilité d’un système de compilation stable. Conservez une révision fonctionnelle connue de votre projet et consignez les versions de la CLI et du framework que vous testez. Testez les paquets sur leurs systèmes de destination avant de les distribuer.
@end

Wake et le backend **Pure Go** sont deux options indépendantes. L’activation de Wake n’active pas automatiquement Pure Go. Ce tutoriel utilise le backend standard ; les compilations d’interfaces graphiques pour macOS et Linux nécessitent donc les outils de développement natifs habituels.

L’assistant vérifie les prérequis et enregistre la configuration. Cet enregistrement ne lance aucune compilation et ne prouve pas que toutes les cibles sélectionnées sont prêtes. Vous pourrez installer ultérieurement les outils ou identifiants manquants, par exemple sur un hôte d’intégration continue. Vous devez corriger toute combinaison non valide de cible et de paquet avant l’enregistrement.

La migration est **irréversible**. Wake n’exécute pas les Taskfiles, ne développe pas les modèles Task et ne reconvertit pas le YAML en Taskfiles. Les projets non migrés continuent d’utiliser l’ancien moteur d’exécution Task distinct. Un `wails.yaml` actif ne se rabat jamais silencieusement sur celui-ci.

## Avant de commencer

Vous avez besoin de Go, de Node.js avec npm pour le frontend de démarrage, ainsi que des [dépendances propres à la plateforme](/getting-started/installation/#platform-specific-dependencies) de votre ordinateur. Placez-vous dans le répertoire où vous souhaitez créer le dossier du nouveau projet. L’assistant nécessite également un navigateur.

Les écrans de création d’un projet Wake décrits ici sont disponibles dans la dernière version de la CLI. Installez-la :

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

Vérifiez que le répertoire des exécutables Go figure dans `PATH` ; le [guide d’installation](/getting-started/installation/) explique comment procéder. Plus loin dans ce tutoriel, vous ferez pointer la dépendance Go de l’application vers la même version. Pour obtenir des compilations reproductibles, utilisez la même version de la CLI et du framework.

### Activer Wake dans votre terminal

Dans Bash ou Zsh :

```bash
export WAILS_EXP_USE_WAKE=1
```

Dans PowerShell :

```powershell
$env:WAILS_EXP_USE_WAKE = '1'
```

Gardez ce terminal ouvert pendant le reste du tutoriel. Définissez de nouveau la variable dans tout nouveau terminal ou toute tâche d’intégration continue qui exécute des commandes Wake. Sa **présence** active Wake : lui affecter `false` ou une chaîne vide ne le désactive pas. L’ancien nom `WAILS_USE_WAKE` est ignoré.

## Créer l’application

Exécutez l’assistant de création de projet :

```sh
wails3 init -ui
```

L’assistant de projet s’ouvre dans le navigateur. Lorsque Wake est activé, il regroupe les choix relatifs au code source et à la compilation dans un même parcours. Rien n’est créé avant l’utilisation du dernier bouton **Créer le projet**. `wails3 setup` est un assistant distinct consacré aux préférences globales, aux outils et aux identifiants de signature ; il ne configure pas le profil Wake de ce projet.

| Écran | Choix pour ce tutoriel | Étape suivante |
| --- | --- | --- |
| **Projet — Créer un projet Wails** | Saisissez `wake-demo`, puis sélectionnez **Continuer**. | Le projet sera créé dans un nouveau dossier `wake-demo` sous le répertoire affiché. |
| **Framework — Choisir un framework** | Sélectionnez **Vanilla**, puis **Continuer**. | Vous obtenez un petit frontend sans avoir à apprendre les particularités d’un framework. |
| **Langage — Langage préféré** | Sélectionnez **JavaScript**, puis **Continuer**. | L’écran **Liaisons**, réservé à TypeScript, est ignoré. |
| **Détails — Détails du projet** | Utilisez `Wake Demo` comme nom de produit, `com.example.wakedemo` comme identifiant de bundle et `0.1.0` comme version. Cliquez sur **Continuer**. | Vos métadonnées restent dans l’assistant pendant que vous choisissez les paramètres de compilation. |

N’utilisez pas **Utiliser les valeurs globales par défaut** dans ce tutoriel : cette option ignore le choix du framework et du langage. Si vous choisissez TypeScript dans un autre projet, l’écran **Liaisons** vous permet de choisir entre des interfaces et des classes pour les liaisons de données Go générées.

## Choisir les paramètres de compilation avant la création

Poursuivez dans la même fenêtre de navigateur. Les captures d’écran ci-dessous montrent cette procédure sous Linux. La cible hôte et les outils requis seront différents sous Windows ou macOS.

### Application — Que compilez-vous ?

Conservez **Application de bureau** et choisissez **Backend standard**. Cliquez sur **Continuer**.

![Écran Application de l’assistant de création de projet, avec Application de bureau et Backend standard sélectionnés.](/assets/screenshots/wake/application.png)

Ce tutoriel crée une interface graphique dotée d’un frontend web. **Pure Go (expérimental)** est une option distincte à activer explicitement. Pour les compilations de bureau prises en charge, il supprime la nécessité d’un compilateur C, à condition que vos dépendances puissent également être compilées sans CGo. Il ne supprime ni les bibliothèques d’exécution de la cible ni tous les outils de création de paquets et de signature.

Le backend est un **paramètre commun à tout le projet**. Les autres profils qui héritent de ces paramètres utilisent eux aussi le backend sélectionné.

### Cibles — Où l’application doit-elle s’exécuter ?

Conservez uniquement la cible correspondant à l’ordinateur que vous utilisez, puis cliquez sur **Continuer**. L’assistant sélectionne initialement le système d’exploitation et l’architecture de l’hôte.

![Écran Cibles avec uniquement linux/amd64 sélectionné pour l’hôte utilisé dans le tutoriel.](/assets/screenshots/wake/targets.png)

Les noms de cible associent un système d’exploitation et une architecture de processeur : par exemple, `windows/amd64`, `darwin/arm64` pour un Mac Apple Silicon ou `linux/amd64`. `darwin` désigne macOS. Sélectionner une autre cible demande la création d’un exécutable pour cette machine ; cela ne rend pas cet exécutable utilisable sur votre ordinateur actuel.

Vous ajouterez ultérieurement les architectures supplémentaires, les compilations universelles pour macOS et les cibles mobiles. Vous pourrez les ajouter à `wails.yaml` après la première compilation locale.

### Paquets — Choisir les formats de publication

Laissez les cases des formats de paquets décochées et désactivez **Signer les fichiers de publication**. Cliquez sur **Continuer**.

![Écran Paquets sans format de paquet Linux supplémentaire sélectionné et avec la signature désactivée.](/assets/screenshots/wake/packages.png)

Si aucun format supplémentaire n’est sélectionné, Wake produit la sortie par défaut de la cible : un exécutable de bureau ou, pour une interface graphique macOS, un paquet d’application macOS. Cela suffit pour vérifier l’application localement. La sélection de formats ajoute, lorsqu’ils sont pris en charge, des livrables de distribution tels que DMG, MSIX, NSIS, DEB ou AppImage.

La signature est facultative pour cette première compilation locale. La réussite d’une compilation non signée ne signifie pas que l’application est prête à être distribuée publiquement. Pour un projet signé, configurez des identifiants réutilisables avec `wails3 setup` avant la création, ou configurez ensuite la signature dans `wails.yaml`. L’assistant de création utilise les identifiants configurés ; il ne modifie pas vos préférences globales de signature.

Wake peut utiliser des fichiers de certificat configurés et situés hors du projet sans copier les clés privées ni les mots de passe dans `wails.yaml`. Les paramètres de signature explicites du projet sont prioritaires. Avant de préparer une version publique, suivez les [instructions de configuration de la signature](/getting-started/setup/) et le [guide de création des paquets et de signature](/experimental/yaml-builds/#package-and-sign-for-distribution). La signature mobile se configure en YAML.

### Outils — Outils nécessaires à votre compilation

Lisez les prérequis correspondant à vos sélections. La liste provient du plan de compilation de Wake ; elle ne vous demande pas d’installer tous les outils sur chaque plateforme.

![Écran Outils affichant les prérequis déterminés pour la compilation locale des sources sous Linux.](/assets/screenshots/wake/tools.png)

Pour cette leçon, vous aurez besoin de Go et des outils frontend, ainsi que des outils de développement natifs requis par le backend d’interface graphique standard de votre système hôte. Docker n’est pas systématiquement requis. Une compilation croisée avec CGo peut nécessiter un compilateur et les bibliothèques de la cible, ou une chaîne d’outils prise en charge dans un conteneur.

Corrigez les lignes marquées **Non prêt**, **Configuration requise** ou **Mise à jour requise** avant de tenter la compilation locale. Suivez les instructions affichées lorsqu’elles sont disponibles, ou consultez le [guide d’installation propre à la plateforme](/getting-started/installation/), puis cliquez sur **Revérifier les prérequis**. Si une installation a modifié la variable `PATH` du terminal, redémarrez `wails3 init -ui` depuis un terminal actualisé et refaites vos sélections.

L’assistant peut créer un projet valide même si cet ordinateur ne dispose pas des outils ou des identifiants de signature nécessaires. Cela est utile pour configurer l’intégration continue, mais, dans ce tutoriel, l’objectif est d’obtenir une compilation exécutable sur cet ordinateur. Toute configuration non valide doit être corrigée avant la création.

### Créer le projet

Vérifiez vos choix : application de bureau, backend standard, cible correspondant à votre système hôte et signature désactivée. Dans **Outils**, cliquez sur **Créer le projet** et attendez le message **Choix du projet acceptés**. Revenez au terminal et attendez que la CLI termine la création du projet ; la confirmation dans le navigateur ne fait qu’accepter vos choix.

![Écran de confirmation des choix du projet affichant le chemin prévu de l’application et les commandes à utiliser une fois la création terminée.](/assets/screenshots/wake/save.png)

L’assistant crée les sources et enregistre les choix de cible, de paquet et de signature sous `profiles.setup` dans `wails.yaml`. Il définit également le type d’application, l’activation du frontend et le backend utilisé dans l’ensemble du projet. Vous pouvez fermer le navigateur et revenir au terminal. Attendez la fin de la création du projet, puis exécutez :

```sh
cd wake-demo
go get github.com/wailsapp/wails/v3@latest
```

Vous devriez maintenant disposer de `main.go`, d’un module Go, d’un répertoire `frontend` et d’un fichier `wails.yaml` natif. Le modèle intégré utilise Wake directement ; vous n’avez pas besoin de migrer ce nouveau projet. Un modèle de la communauté peut comporter des tâches héritées personnalisées et nécessiter à la place l’examen de migration décrit ci-dessous.

L’écran de fin affiche `wails3 build setup` et `wails3 dev`. Le nom du profil est important : `wails3 build setup` utilise les sélections que vous venez d’enregistrer. La commande `wails3 build` seule ne sélectionne pas automatiquement le profil `setup`. Le nom du profil ne signifie pas que vous devez exécuter `wails3 setup`.

## Compiler et exécuter votre première application

Exécutez la commande affichée par l’assistant :

```sh
wails3 build setup
```

La première compilation installe les dépendances frontend, génère les liaisons et compile l’application. Les compilations suivantes peuvent réutiliser les éléments qui n’ont pas changé. Attendez le message **Compilation réussie** et consultez les chemins de sortie affichés par la CLI. Le répertoire de sortie par défaut est `bin` ; une interface graphique macOS est assemblée dans un paquet `.app`.

Lancez le mode développement sur votre propre ordinateur :

```sh
wails3 dev
```

La fenêtre de l’application de démarrage devrait s’afficher. Saisissez votre nom et essayez son message de bienvenue. Modifiez le texte indicatif du champ de saisie du nom dans `frontend/index.html`, puis enregistrez le fichier ; le frontend devrait s’actualiser. Modifiez le message de bienvenue dans `greetservice.go` pour déclencher une recompilation Go. Lorsque vous avez terminé, appuyez sur **Ctrl+C** dans le terminal.

Le développement s’effectue localement sur le système hôte. Un profil de publication peut contenir plusieurs cibles de compilation croisée sans modifier l’ordinateur capable d’exécuter la fenêtre de développement. Pour compiler et lancer localement une application de production, utilisez `wails3 run` ; consultez la [référence de la commande run](/reference/wails-yaml-run/).

Vous disposez maintenant d’un projet source, d’un profil de compilation vérifié et d’une boucle de développement locale fonctionnelle. Validez les sources et `wails.yaml` dans le système de gestion de versions. Les fichiers de travail `.wails/` générés ne constituent pas la source de votre configuration.

## Étapes suivantes possibles

| Objectif | Prise en charge par Wake | Premier point à vérifier |
| --- | --- | --- |
| Compiler pour un autre environnement de bureau | Cibles Windows, macOS et Linux, y compris les deux architectures macOS et la sortie universelle. | Pure Go et CGo ont des exigences différentes en matière de compilateur. Testez sur le système d’exploitation et l’architecture de destination. |
| Créer des programmes d’installation ou des paquets | MSIX, NSIS, application macOS/DMG, DEB, RPM, Arch, Void et AppImage. | NSIS nécessite `makensis`. AppImage nécessite un environnement d’exécution cible ; la création croisée de paquets d’interface graphique nécessite également une arborescence d’environnement d’exécution Linux fournie. |
| Signer une version | Signature portable par clé exportée pour Windows, macOS et DEB/RPM/Arch ; les magasins d’identités natifs restent disponibles. | Chaque identité, format et système hôte présente des limites. AppImage et Void ne disposent d’aucun processus de signature intégré. |
| Notarier une application macOS | Envoi avec une clé d’API d’équipe et agrafage du ticket, ou utilisation d’un profil de trousseau macOS. | Une signature Developer ID appropriée et un horodatage restent obligatoires. Le fait que des signatures de test générées par Go passent les vérifications natives ne prouve pas qu’Apple acceptera votre version. |
| Compiler plusieurs programmes | Un programme principal avec interface graphique, en ligne de commande ou de type serveur, accompagné de programmes complémentaires nommés. | Déclarez les paquets et les types des programmes complémentaires dans le fichier YAML. L’assistant ne génère pas leurs sources. |
| Créer des paquets à partir de fichiers compilés ailleurs | `wails3 build setup --skip-build`. | Fournissez dans `build.output` les noms d’exécutables et les architectures correspondants. Cet indicateur est un choix ponctuel de la commande, et non un paramètre permanent du profil. |
| Ajouter l’automatisation des versions | Profils nommés, hooks de cycle de vie délimités, mise en cache et création parallèle des paquets. | Utilisez du YAML littéral et des scripts déclarés appartenant au projet. Le comportement arbitraire d’un Taskfile ne constitue pas un mécanisme d’extension de Wake. |

Modifiez `profiles.setup`, les autres profils nommés et les paramètres avancés dans `wails.yaml`. Utilisez `wails3 setup` pour modifier les préférences et identifiants partagés. Consultez le [guide de compilation YAML](/experimental/yaml-builds/) pour obtenir des exemples complets et connaître les prérequis des paquets. Les applications avec interface graphique ont toujours besoin des bibliothèques système de la destination ; Pure Go ne les transforme pas en applications entièrement statiques.

iOS et Android nécessitent leurs SDK de plateforme et CGo, et ne sont pas abordés dans cette première leçon consacrée aux applications de bureau. L’assistant ne rend pas les compilations mobiles portables entre des systèmes hôtes arbitraires.

## Migrer un projet existant

Travaillez sur une branche distincte ou sur une copie d’un projet **Wails v3** en état de fonctionnement. Il s’agit d’une migration de la configuration de compilation, et non d’une mise à niveau depuis Wails v2. Conservez le résultat de compilation et les tests existants afin de pouvoir comparer le comportement après l’activation.

@note{type="note" title="Commencer par une migration relue"}
Les nouveaux projets générés à partir des modèles historiques intégrés actuels peuvent être migrés avant la compilation de leur frontend. Wake reconnaît leurs sélecteurs de tâches standard et leur cycle de développement sans exécuter de Taskfiles ni évaluer d’expressions personnalisées.

Les tâches personnalisées, les substitutions de variables et les politiques de développement nécessitent toujours une vérification. Si l’analyse ne peut pas représenter votre projet, conservez le système de compilation historique et signalez les diagnostics. Ne supprimez pas un comportement dont vous avez besoin dans le seul but de réussir l’activation. Le tutoriel ci-dessus consacré aux nouveaux projets ne nécessite aucune migration.
@end

### 1. Analyser sans modifier le système de compilation actif

Activez Wake et utilisez la CLI de préversion indiquée au début de cette page. Depuis la racine du projet existant, exécutez :

```sh
wails3 migrate --dry-run
```

Consultez les paramètres pris en charge et les blocages signalés. L’analyseur lit les déclarations historiques ; il n’exécute pas leurs commandes. L’exécution à blanc ne crée pas de manifeste actif. Pour obtenir des diagnostics lisibles par une machine, utilisez `wails3 migrate --json` ; utilisez `--dry-run --json` si vous souhaitez également éviter l’écriture d’un brouillon.

### 2. Créer et vérifier la proposition inactive

```sh
wails3 migrate
```

Cette opération crée **`wails.migrated.yaml`**, et non `wails.yaml`. Examinez ce fichier avec vos Taskfiles existants et `build/config.yml`. Vérifiez les métadonnées du projet, les commandes du frontend, les architectures cibles, le contenu des paquets, les ressources et les paramètres de signature. Conservez les secrets dans des variables d’environnement ou dans votre gestionnaire d’identifiants.

Les tâches intégrées connues peuvent être associées à des paramètres natifs. Les tâches de cycle de vie prudentes, sans argument, qui appellent un script appartenant au projet peuvent devenir des hooks. Tout autre comportement de tâche personnalisée accessible constitue un blocage : Wake ne l’ignore pas silencieusement et ne l’exécute pas via Task comme solution de repli.

Si un brouillon existe déjà, la migration n’écrase pas les modifications que vous avez vérifiées. Conservez-en une copie avant de le remplacer ou de le régénérer délibérément. Ne renommez pas un brouillon bloqué en `wails.yaml` pour contourner les contrôles d’activation. Réduisez ou remplacez le comportement historique non pris en charge, puis relancez l’analyse avant l’activation. Si le projet ne peut pas encore être représenté, conservez son système de compilation historique et signalez cette lacune.

### 3. Activer explicitement

Après avoir vérifié le brouillon et résolu les blocages, exécutez :

```sh
wails3 migrate --activate --dry-run
wails3 migrate --activate
```

La première commande vérifie l’activation sans la rendre effective. La seconde contrôle de nouveau les déclarations historiques et valide le brouillon avant de créer atomiquement `wails.yaml` ; une activation réussie supprime le fichier inactif `wails.migrated.yaml`. Elle ne modifie ni les Taskfiles, ni `build/config.yml`, ni les scripts, ni les ressources. À partir de ce moment, le manifeste actif contrôle les compilations Wake. Les anciens fichiers ne constituent pas une seconde source de configuration.

Certains projets plus anciens possèdent déjà un fichier `wails.yaml` contenant uniquement des métadonnées, avec une section `info:` au niveau supérieur. Bien qu’il ne s’agisse pas d’un manifeste Wake natif, il occupe tout de même l’emplacement de destination de l’activation. Conservez ce fichier historique et déplacez-le délibérément avant l’activation ; l’outil de migration ne l’écrasera pas et ne le renommera pas à votre place.

### 4. Vérifier l’application migrée

```sh
wails3 config check
wails3 build
wails3 dev
```

Comparez l’application et le contenu des paquets avec la compilation précédente, notamment votre comportement de publication personnalisé. Exécutez les tests de votre projet. Vérifiez explicitement chaque profil migré, par exemple `wails3 config check release` et `wails3 build release` lorsque le brouillon contient un profil `release`.

Modifiez directement les profils migrés dans `wails.yaml`. `wails3 init -ui` crée de nouveaux projets ; `wails3 setup` gère les préférences globales. Aucun des deux ne permet de modifier le profil de publication d’un projet existant.

### Si vous devez arrêter l’expérimentation

La suppression de `WAILS_EXP_USE_WAKE` désactive l’activation volontaire, mais un fichier `wails.yaml` actif bloque toujours le routage automatique vers les Taskfiles. Un YAML non valide provoque également un arrêt avec une erreur. Il n’existe aucune commande de migration inverse.

Pour revenir à l’ancien flux de travail, restaurez dans le contrôle de version la révision complète du projet antérieure à la migration, y compris l’absence du manifeste actif, puis utilisez la CLI et les dépendances compatibles avec cette révision. Avant cela, conservez toutes les nouvelles modifications du code source dont vous avez besoin. L’utilisation d’une branche d’essai distincte facilite grandement cette restauration délibérée.

## Diagnostiquer un problème et transmettre vos retours

| Symptôme | Première vérification |
| --- | --- |
| La création du projet ignore les étapes Application, Cibles, Paquets et Outils | Définissez `WAILS_EXP_USE_WAKE` dans le terminal de lancement et vérifiez quel exécutable `wails3` se trouve dans `PATH`. La commande globale `wails3 setup` conserve toujours son processus de configuration des préférences. |
| Un modèle communautaire doit être migré | Vérifiez sa configuration historique à l’aide des commandes de migration avant l’activation. |
| Une compilation enregistrée signale des outils manquants | La création d’un projet enregistre l’intention. Installez les prérequis signalés sur la machine hôte avant de lancer la compilation ; la création n’installe pas tous les outils sélectionnés. |
| Un exécutable produit par compilation croisée ne démarre pas ici | Exécutez-le sur le système d’exploitation et l’architecture sélectionnés ; utilisez la cible hôte pour le développement local. |
| Le mode précompilé ne trouve pas de binaire | Vérifiez les [noms de fichiers et chemins des binaires précompilés](/experimental/yaml-builds/#use-prebuilt-desktop-executables), notamment les sous-répertoires propres aux différentes cibles. |
| Une modification du manifeste échoue | Exécutez `wails3 config check` pour le profil concerné et suivez le diagnostic du champ. Wake ne se rabat pas sur les Taskfiles. |

Inspectez une compilation avant de l’exécuter avec `wails3 build setup --plan --json`. `wails3 config check` valide la configuration, et `wails3 eject` écrit un instantané inactif `wails.ejected.yaml` sans modifier le manifeste actif. Vérifiez la sortie des commandes avant de la partager : les chemins du projet et les emplacements des identifiants peuvent permettre d’identifier votre environnement local.

Faites part de vos retours dans les [discussions sur les expérimentations](https://github.com/wailsapp/wails/discussions/categories/experiments) ou [signalez un bug reproductible](https://github.com/wailsapp/wails/issues). Indiquez les révisions de votre CLI et du framework, le système d’exploitation et l’architecture de l’hôte, la cible sélectionnée, la commande exacte, si vous avez sélectionné Pure Go, ainsi que le diagnostic pertinent. Précisez si l’échec s’est produit lors de la compilation, de la création du paquet, de la signature ou de l’exécution de l’application. Joignez, si cela est utile, un manifeste minimal dont les secrets ont été supprimés ainsi que la sortie de `wails3 doctor`.
