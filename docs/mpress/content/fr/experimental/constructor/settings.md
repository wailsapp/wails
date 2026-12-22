---
title: "Paramètres, tutoriels et écran d’accueil"
description: "Les paramètres de Constructor, ses six tutoriels et les options proposées par l’écran d’accueil : vos projets récents, les modèles et la réparation d’un projet déplacé."
slug: "experimental/constructor/settings"
sourcePath: "experimental/constructor/settings.md"
---

## Paramètres

Ouvrez **Paramètres…** depuis le menu Plus (**⋯**), ou appuyez sur Ctrl+, (⌘, sous macOS). Toute modification s’applique immédiatement et est conservée pour la prochaine fois. **Rétablir les valeurs par défaut** réinitialise tous les paramètres.

| Paramètre | Choix |
| --- | --- |
| **Apparence** | Digital Wales, aux couleurs de la marque Wails, ou Classique |
| **Clair ou sombre** | Comme le bureau, Clair ou Sombre. Le bouton Apparence de la barre supérieure modifie également ce paramètre |
| **Dégradés de la marque sur les éléments mis en évidence** | Activés ou désactivés, avec Digital Wales |
| **Éclairages** | Jusqu’à quatre sources lumineuses sur les propres contrôles de Constructor, avec initialement une lumière blanche venant d’en haut. Cliquez sur une source pour la placer sur un socle rond et régler son intensité et sa couleur, ou utilisez **+** pour en ajouter une. |
| **Taille du texte** | Plus petite, Par défaut, Plus grande ou La plus grande, pour tout le texte de Constructor |
| **Police de l’interface** | Inter ou une autre police détectée sur votre ordinateur, à compter du prochain démarrage |
| **Réduire les animations** | Désactive l’animation des panneaux, du sélecteur d’étape et de la progression |
| **Tutoriels sur l’écran d’accueil** | Activés, ou désactivés pour les masquer |
| **Police** et **Taille de la police** | Celles de l’éditeur ; la police s’applique à compter du prochain démarrage |
| **Valeurs à côté du code pendant la pause** | Activées ou désactivées |
| **Valeurs sous le pointeur pendant la pause** | Activées ou désactivées |
| **Suspendre en cas de panic** | Désactivé, ou activé pour interrompre l’exécution sur une panic pendant le débogage |
| **Afficher les goroutines du runtime** | Désactivé, ou activé pour répertorier celles de Go dans Goroutines |

L’apparence de Constructor ne détermine pas celle de votre application. Vous choisissez l’apparence de votre application, Borealis ou Australis, lors de sa création, puis pouvez la modifier dans l’onglet **Projet** de l’inspecteur.

## Tutoriels

Six tutoriels vous apprennent à utiliser Constructor par la pratique. Chacun repose sur son propre projet d’exercice, de sorte qu’aucun de vos projets n’est modifié. Ils durent environ 18 minutes au total.

| Tutoriel | Ce que vous faites | Durée |
| --- | --- | --- |
| **Votre premier écran** | Ajoutez un bouton, indiquez son action, élargissez-le et exécutez votre application | 3 minutes |
| **Connexion à Go** | Reliez un bouton à Go, écrivez une ligne de code et essayez-la dans votre application | 4 minutes |
| **Voir ce qu’a fait votre application** | Exécutez votre application, appuyez sur l’un de ses boutons et retrouvez cet appui dans la chronologie | 3 minutes |
| **Donnez-lui vie** | Ajoutez une animation d’entrée à un bouton et lancez-la sur le canevas. Aucune compilation n’est nécessaire | 2 minutes |
| **Créer un composant** | Créez votre propre contrôle, conservez-le dans la bibliothèque et utilisez-le sur la page | 3 minutes |
| **Distribuez-la** | Nommez votre application et empaquetez-la pour quelqu’un d’autre | 3 minutes |

Lancez un tutoriel depuis l’écran d’accueil ou depuis **Aide** › **Tutoriel : <name>** dans le menu. Une carte dans le coin indique l’étape suivante et passe automatiquement à la suite une fois l’action effectuée, où que vous l’ayez réalisée. Sur la carte :

- **Retour** revient à l’étape précédente.
- **Ignorer l’étape** continue sans l’effectuer. Si les étapes suivantes en dépendent, le bouton indique **Faites-le pour moi** et l’effectue.
- **Quitter le tutoriel** masque la carte et mémorise votre progression. Reprenez-le avec **Continuer** sur l’écran d’accueil ou **Continuer le tutoriel** dans le menu.

À la fin d’un tutoriel, le suivant vous est proposé. Vous pouvez conserver son projet d’exercice, placé dans votre dossier personnel, dans un dossier nommé `Constructor tutorials`.

## L’écran d’accueil

L’écran d’accueil s’ouvre lorsqu’aucun projet n’est à ouvrir. Vous pouvez également l’ouvrir avec **Écran d’accueil…** dans le menu Plus.

La première fois, il vous souhaite la bienvenue et affiche **Démarrer le premier tutoriel**, **Nouveau projet…** et **Ouvrir un dossier…**, puis les tutoriels et les modèles. Une fois que vous avez des projets, la section **Projets récents** apparaît en premier, avec les modèles et les tutoriels à côté. Si le dossier d’un projet récent a disparu, la mention « Introuvable » et l’option **Supprimer** s’affichent.

Les modèles sont répartis en trois onglets : **Projets de départ** pour commencer, **Mises en page** et **Exemples** d’applications terminées. Chacun présente une image de la fenêtre correspondante. Choisissez-en un pour ouvrir **Nouveau projet** avec ce modèle, comme l’indique [Ouvrir Constructor](/experimental/constructor/#open-constructor).

### Masquer les tutoriels

Si vous ne souhaitez pas voir les tutoriels, cliquez sur **Masquer** à côté de leur titre. Ils disparaissent définitivement de l’écran d’accueil, mais **Annuler** les rétablit tant que la page reste ouverte. Pour les afficher de nouveau ultérieurement, activez **Tutoriels sur l’écran d’accueil** dans les paramètres ou choisissez **Tutoriels…** dans le menu. Même masqués, ils restent accessibles dans le menu.

### Un projet déplacé

Un projet créé avec une version publiée de `wails3` utilise le module de FluidUI comme n’importe quelle autre dépendance Go ; vous pouvez donc le déplacer où vous voulez. En revanche, un projet créé avec un `wails3` compilé depuis une copie de travail de Wails est compilé à partir de celle-ci, par l’intermédiaire d’une ligne `replace` dans son fichier `go.mod`. Si vous déplacez ce projet ou la copie de travail, cette ligne ne pointe plus vers rien et, à l’ouverture du projet, l’écran de démarrage s’affiche avec une note qui le signale. **Pointer vers cette boîte à outils** réécrit la ligne pour qu’elle désigne la copie de travail d’où provient Constructor, puis ouvre le projet. La commande `wails3 edit
toolkit`, exécutée dans le dossier du projet, produit le même résultat.

## Nouveautés

Constructor affiche les nouveautés de FluidUI lors de son premier démarrage après une mise à jour. Pour les consulter à nouveau, choisissez **Nouveautés** dans le menu Plus.
