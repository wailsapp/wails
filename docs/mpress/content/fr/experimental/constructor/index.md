---
title: "Constructor"
description: "Disposez visuellement les vues avec Constructor, reliez-les à Go, puis compilez et empaquetez l’application avec la boîte à outils FluidUI."
slug: "experimental/constructor"
sourcePath: "experimental/constructor/index.md"
---

@note{type="caution" title="Expérimental"}
Constructor est une fonctionnalité expérimentale facultative. Commencez par [l’activer](/experimental/fluidui/#turn-it-on) et attendez-vous à ce que les formats de fichiers changent d’une version à l’autre.

@end

Constructor est l’éditeur visuel de vues : des écrans décrits dans de simples fichiers JSON et composés des mêmes widgets que les applications [FluidUI](/experimental/fluidui/) écrites en Go.
Il fonctionne sous macOS, Windows et Linux, car il utilise Go, gopls et un débogueur installés sur votre ordinateur. Les applications qu’il crée peuvent également s’exécuter sur des [téléphones et tablettes](/experimental/fluidui/mobile/).

Avant de commencer, suivez la procédure [Activez-la](/experimental/fluidui/#turn-it-on) sur la page FluidUI. Cette page suppose que vous avez à portée de main le projet `hello` de la section [Créer une application](/experimental/fluidui/#create-an-application) ; les [commandes](/experimental/constructor/commands/) et les indications sur [ce qui vous attend](/experimental/fluidui/what-to-expect/) qui y figurent s’appliquent également ici.

## Ouvrir Constructor

Constructor est un éditeur visuel pour les vues, c’est-à-dire les fichiers JSON décrits dans [Fichiers de vues](/experimental/constructor/views/). Il permet de mettre rapidement en page un écran avec la même boîte à outils et les mêmes widgets que votre code Go. Il ne modifie pas les interfaces créées en Go : il n’a donc rien à ouvrir dans `hello` et vous l’indique.

### Prérequis de compilation

Constructor est une application Wails compilée sur votre machine lors de sa première exécution. Si un prérequis manque, il vous l’indique.

@tabs{sync-key="platform"}
[macOS]
Les outils en ligne de commande Xcode sont requis :

```sh
xcode-select --install
```

[Windows]
Aucun autre élément ni compilateur n’est requis.

[Linux]
Aucun compilateur n’est requis ; seul GTK 4 est nécessaire, pas WebKitGTK.

@end

### Démarrer Constructor

Quittez `hello`, puis démarrez Constructor :

```sh
cd ..
wails3 constructor
```

Si `wails3` affiche plutôt sa liste de commandes, c’est qu’une ancienne version de `wails3` apparaît avant la bonne dans votre `PATH`. `wails3 version` indique laquelle est exécutée, et `which -a wails3` (`where.exe wails3` dans PowerShell) répertorie toutes les copies.

### L’écran de démarrage

Lors de la première exécution, Constructor est compilé, ce qui prend une minute. L’écran de démarrage s’ouvre ensuite. La première fois, il présente les tutoriels, puis les modèles sous forme d’une image de leur fenêtre. Dès que vous avez des projets, ceux-ci apparaissent en premier, avec les modèles à côté.

@image{light="/assets/constructor/start-light.webp" dark="/assets/constructor/start-dark.webp" alt="L’écran de démarrage lors de la première exécution : un message de bienvenue, les six tutoriels et les modèles représentés par des images de leurs fenêtres" expand}

Les modèles sont répartis en trois onglets : **Modèles de départ**, **Mises en page** et **Exemples**.

@image{light="/assets/constructor/start-examples-light.webp" dark="/assets/constructor/start-examples-dark.webp" alt="L’écran de démarrage avec l’onglet Exemples ouvert et une image de la fenêtre de chaque exemple" expand}

### Créer un projet

Choisissez **Paramètres**, nommez le projet `prefs`, puis appuyez sur **Créer le projet**. Avant de confirmer, vous pouvez voir le chemin qui sera utilisé et choisir une apparence : la boîte de dialogue affiche le modèle avec l’apparence sélectionnée. Le projet est créé avec un dépôt Git et un premier commit, puis s’ouvre immédiatement dans Constructor.

@image{light="/assets/constructor/new-project-light.webp" dark="/assets/constructor/new-project-dark.webp" alt="La boîte de dialogue Nouveau projet : une image du modèle avec l’apparence choisie, à côté d’un nom, du dossier de destination, du modèle, de l’apparence et d’un dépôt Git" expand}

### Exécuter l’application

Vous n’avez pas besoin d’un terminal pour l’exécuter. Appuyez sur **Exécuter** dans la barre d’outils de Constructor.

Une fenêtre intitulée Préférences s’ouvre derrière Constructor, afin que vous restiez là où vous travaillez.
Passez à **Test** et appuyez sur **Afficher l’application** pour la faire passer au premier plan. La première compilation prend un peu plus de temps. Laissez l’application
s’exécuter pendant le reste du tutoriel. Si votre code ne se compile pas, l’erreur apparaît dans
la console, accompagnée d’un bouton qui ouvre le fichier à la ligne concernée dans l’espace de travail Code de Constructor.
L’application reste ouverte et est recompilée lorsque vous corrigez l’erreur. La fermeture de la fenêtre met fin à l’exécution.

### Position et taille de la fenêtre

Après la première exécution, chaque utilisation d’Exécuter, ainsi que `wails3 dev` dans un terminal, replace la fenêtre à l’emplacement et aux dimensions où vous l’avez laissée. Une recompilation fait de même, et la fenêtre ne reprend le focus que si elle l’avait auparavant. Lors de la première exécution de `wails3 dev` dans un terminal, elle s’ouvre au premier plan comme toute application. Si vous modifiez la **Largeur** ou la **Hauteur** d’une fenêtre dans l’onglet Projet, cette dimension prévaut dès que l’application la reçoit : l’état enregistré ne conserve que les dimensions que vous avez modifiées par glissement.

### Fonctionnalités de Constructor

Voici ce que Constructor peut faire pour vous :

| Dans Constructor | Fonction |
| --- | --- |
| **Exécuter** et **Arrêter** | Enregistre tout, puis démarre l’application avec le rechargement à chaud, ou l’arrête. Équivaut à `wails3 dev`. Une recompilation conserve l’état détenu par l’application. Consultez [Conserver l’état après une recompilation](/experimental/fluidui/rebuild-state/) |
| **Redémarrer à neuf** | Pendant l’exécution de l’application, l’arrête puis la redémarre sans rien conserver |
| **Compiler** | Crée l’application dans `bin/`. Équivaut à `wails3 build` |
| **Empaqueter** | Crée les éléments à remettre aux utilisateurs et les répertorie, chacun accompagné de **Ouvrir** et **Afficher dans le dossier**. Équivaut à `wails3 package` |
| **Afficher l’application** | Pendant l’exécution de l’application, place sa fenêtre au premier plan. Si Windows le refuse, l’état l’indique et le bouton de la barre des tâches clignote |
| **Code** | L’espace de travail pour Go : un éditeur et une liste donnant accès à tous les fichiers Go du projet, y compris `main.go` |
| **Console** | La sortie et les journaux de l’application en cours d’exécution, ainsi que les erreurs de compilation. **Ouvrir l’application compilée** exécute ce que Compiler ou Empaqueter a créé, et **Afficher dans le dossier** le sélectionne dans un gestionnaire de fichiers |
| **Chronologie** | Ce que l’application en cours d’exécution a fait et pourquoi : événements, actions et modifications de propriétés sur un axe temporel. Consultez [Déboguer avec la Chronologie](/experimental/constructor/visual-editor/#debug-with-the-timeline) |
| **État** | Les propriétés nommées de l’application en cours d’exécution et leurs valeurs. Saisissez une nouvelle valeur et appuyez sur Entrée pour modifier une propriété pendant l’exécution. Consultez [Le panneau État](/experimental/constructor/visual-editor/#the-state-panel) |
| **Aperçu** | Permet d’essayer l’interface sur le canevas au lieu de la modifier. Votre code Go ne s’exécute qu’après avoir appuyé sur **Exécuter** |
| **Déployer** | Le nom, la version, l’identifiant et l’icône de l’application, les éléments créés par Empaqueter, ainsi qu’un **Pipeline** qui suit pas à pas la compilation et l’empaquetage. Cliquez sur une étape terminée pour afficher ce qu’elle a créé, ou sur une étape ayant échoué pour consulter la Console. Pincez ou faites défiler avec Ctrl pour zoomer |
| L’onglet **Projet** de l’Inspecteur | L’apparence, le titre et la taille de la fenêtre, ainsi que les nouvelles vues, les nouveaux composants et les nouveaux thèmes. Lorsqu’un thème de projet est choisi comme apparence, sa couleur principale, son arrière-plan et son rayon d’angle se modifient ici ; les changements sont écrits dans le fichier de thème et s’affichent sur le canevas à mesure que vous les effectuez |
| Faites un clic droit sur un composant du projet dans la Bibliothèque | Vous pouvez le **modifier**, le **cloner…** ou le **supprimer…**. La commande Supprimer indique d’abord ce qu’elle va faire, et Annuler dans Conception restaure le composant. Le bouton d’information d’une ligne affiche son aperçu, ainsi que les commandes Modifier et Supprimer. |
| Faites un clic droit sur un contrôle, dans le canevas ou dans Calques | Connectez-le sans modifier le JSON : **Au clic…** sélectionne ou crée une action, tandis que **Lier le texte…** sélectionne ou crée une propriété. Le même menu contient **Modifier le code**, **Accéder à la définition** et **Créer un composant…**. Cette dernière commande remplace le contrôle par un nouveau composant, dont le texte devient des propriétés et dont les événements et liaisons restent connectés. Annuler restaure le contrôle, tandis que le composant reste dans la Bibliothèque. |
| **Modifier le code** | Ouvrez le code Go d’une action dans l’espace de travail **Code**. Il est enregistré dans `views/`, et Constructor vous indique si sa compilation réussit. |

Utilisez Exécuter ou `wails3 dev`, mais pas les deux, car un projet ne peut être exécuté qu’une seule fois. Si `wails3 dev` l’exécute déjà, Exécuter vous l’indique et propose de l’arrêter ; une seconde commande `wails3 dev` refuse de démarrer. Lorsque vous fermez Constructor, il vous demande d’abord confirmation, puis arrête ce qu’il a démarré.

### La même chose depuis un terminal

Tout ce que fait Constructor peut aussi être effectué en ligne de commande. En arrière-plan, l’écran de démarrage a exécuté :

```sh
wails3 init -n prefs -d . -t fluid-views -mod prefs -productname prefs --look borealis
```

Utilisez vous-même cette commande si vous préférez, ou placez-la dans un script. `wails3 init -l` répertorie les modèles : `fluid-views` correspond à Paramètres, `views-blank` à une page comportant une propriété Go et une action, et `fluid-starter` à Go vierge. Dans un dossier contenant un projet, `wails3 constructor` l’ouvre, tout comme `wails3 edit`. Ajoutez plutôt `--start` pour afficher l’écran de démarrage, puis fournissez un chemin afin d’y commencer un Nouveau projet.

### Exemples de projets

L’onglet **Exemples** de l’écran de démarrage contient six petites applications terminées, chacune accompagnée de données d’exemple et d’un fichier README indiquant les éléments à examiner. Dans un terminal, il s’agit de modèles comme les autres :

| Modèle | Description | Fonctionnalités présentées |
| --- | --- | --- |
| `demo-notes` | Des notes avec une fonction de recherche, un éditeur et une commande Enregistrer | Listes, texte, composant personnalisé et enregistrement sur disque |
| `demo-tasks` | Un tableau de tâches à trois colonnes | Glisser-déposer, réorganisation, boîte de dialogue avec formulaire et code Go dans une vue |
| `demo-dashboard` | Un tableau de bord commercial avec des chiffres actualisés en temps réel | Graphiques liés à Go, goroutine alimentant des propriétés et élément personnalisé |
| `demo-chat` | Une messagerie qui répond à partir d’un guide ornithologique intégré | Conversation qui défile à mesure qu’elle s’allonge, diffusion de texte en continu et animations |
| `demo-gallery` | Une galerie d’images avec des favoris | Images, grille virtuelle, panneau de détails et boîte de dialogue en plein écran |
| `demo-settings` | Des paramètres avec des apparences actualisées en temps réel, des modes clair et sombre, et des couleurs d’accentuation | Formulaires validés, fichiers de thème et enregistrement sur disque |

### Go vierge et mises en page

**Go vierge**, dans **Projets de départ**, est le projet créé dans [Créer une application](/experimental/fluidui/#create-an-application). Constructor le crée, puis reste sur l’écran de démarrage et vous indique comment poursuivre, car le projet ne contient aucune vue à afficher.

L’onglet **Mises en page** contient six autres projets écrits en Go, chacun présentant une structure d’application courante déjà mise en page : une barre latérale translucide, une application dans la zone de notification, une barre de navigation au-dessus d’une barre latérale, une liste à côté de ses détails, une configuration pas à pas et un lanceur de commandes. Sélectionnez-en un : Constructor le crée de la même manière qu’un projet Go vierge.
[Partir d’une mise en page](/experimental/fluidui/#start-from-a-layout) décrit chacun d’eux.

## Nouveautés

Au premier démarrage de Constructor après une mise à jour, une fenêtre **Nouveautés de FluidUI** répertorie les changements. Elle s’affiche une fois pour chaque ensemble de notes. Pour la consulter de nouveau, sélectionnez **Aide**, puis **Nouveautés de FluidUI**.

## Étape suivante

1. [Utiliser l’éditeur](/experimental/constructor/visual-editor/) : les quatre étapes, la modification d’une vue pendant l’exécution de l’application et la Chronologie.
2. [La fenêtre Constructor](/experimental/constructor/window/) : tous les panneaux, l’emplacement des éléments et les raccourcis clavier.
3. [Fichiers de vue](/experimental/constructor/views/) : ce qu’est une vue et comment en modifier une manuellement.
4. [Connecter les vues à Go](/experimental/constructor/go/) : propriétés, actions, formulaires, listes et données, ainsi que l’association de Go et des vues.
5. [Une application de notes à partir d’un fichier de données](/experimental/constructor/notes-app/).
6. Vos propres [composants et thèmes](/experimental/constructor/components-themes/).
7. [Travailler avec un agent d’IA](/experimental/constructor/agents/).
8. [Tester et déboguer](/experimental/constructor/test/) : Exécuter, la Console, les points d’arrêt et l’exécution pas à pas.
9. [Compiler, empaqueter et signer](/experimental/constructor/deploy/) : l’identité de l’application, les paquets pour chaque système, la signature et le Pipeline.
10. [Arrière-plans, importation shadcn, animations, fenêtres et builds](/experimental/constructor/more/) : arrière-plans, shadcn/ui, animations, fenêtres supplémentaires et compilation.
11. [Paramètres, tutoriels et écran de démarrage](/experimental/constructor/settings/).

## Faites-nous part de vos découvertes

Constructor est une expérimentation : nous souhaitons donc connaître votre expérience. Publiez votre témoignage dans la [catégorie Experiments de GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Indiquez ce que vous avez essayé, ce qui s’est produit et votre plateforme. Les captures d’écran sont utiles. Nous souhaitons tout particulièrement savoir à quel endroit ce guide a cessé de fonctionner et ce que vous avez essayé de créer sans y parvenir.
