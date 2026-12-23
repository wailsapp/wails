---
title: "Utiliser l’éditeur"
description: "Concevoir, coder, tester et déployer : les étapes de Constructor et la Timeline qui indique ce qu’a fait une application en cours d’exécution."
slug: "experimental/constructor/visual-editor"
sourcePath: "experimental/constructor/visual-editor.md"
---

Constructor comporte quatre étapes, en haut de sa fenêtre. Chacune affiche les panneaux correspondant à une partie du travail. **Exécuter** est disponible à chaque étape, et **Déboguer** à toutes sauf Déployer.

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Concevoir : la bibliothèque de composants à gauche, le canevas au centre avec la vue et ses connexions, et l’inspecteur à droite" expand}

**Concevoir** correspond au canevas. Faites glisser des composants de la bibliothèque située à gauche vers la fenêtre, sélectionnez-en un pour le modifier dans l’inspecteur à droite, puis activez **Connexions** pour voir à quoi chaque contrôle est relié dans votre code Go.

@image{light="/assets/constructor/code-light.webp" dark="/assets/constructor/code-dark.webp" alt="Code : les fichiers du projet à gauche et un fichier Go ouvert dans l’éditeur" expand}

**Code** est l’espace de travail Go : il comprend les fichiers du projet, un éditeur à onglets et le panneau Problèmes, qui répertorie dans un tableau les éléments qui ne se compilent pas ; cliquez sur une ligne du tableau pour ouvrir la ligne de code correspondante.

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Tester : la Timeline d’une application en cours d’exécution, avec un clic sur Enregistrer sélectionné ainsi que l’action, la modification de propriété et le contrôle auxquels il a conduit" expand}

**Tester** contient la console de l’application en cours d’exécution et sa Timeline : chaque clic, action et modification de propriété figure sur un axe temporel. Pour l’élément sélectionné, vous pouvez voir de quoi il s’agit, où se trouve son code et les relations de causalité. [Déboguer avec la Timeline](#dboguer-avec-la-timeline) fournit des explications détaillées.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Déployer : à gauche, l’identité de l’application et ce que crée Empaqueter, avec Compiler et Empaqueter en bas ; à droite, le pipeline, depuis les vues jusqu’à chaque paquet Linux en passant par la compilation" expand}

**Déployer** présente le nom, l’identifiant, la version et l’icône de l’application, ce que crée Empaqueter, ainsi que **Compiler** et **Empaqueter** en bas de ce panneau. Le pipeline suit chaque étape pendant son exécution.

## Modifier la vue

Constructor est toujours ouvert sur votre vue. Si vous l’avez fermé, exécutez ceci dans le dossier du projet :

```sh
wails3 constructor
```

Faites glisser un séparateur de la bibliothèque vers la fenêtre, modifiez un élément dans l’inspecteur, puis cliquez sur **Tout enregistrer**. L’application en cours d’exécution est mise à jour. Constructor réécrit le fichier selon son propre ordre normalisé : son aspect différera donc de votre saisie. Il prend aussi en compte les modifications apportées par d’autres outils pendant qu’il est ouvert. Si vous le fermez alors que des modifications ne sont pas enregistrées, il demande d’abord confirmation. Si le fichier a été modifié sur le disque entre-temps, Tout enregistrer vous permet de choisir la version à conserver.

@image{light="/assets/constructor/inspector-style-light.webp" dark="/assets/constructor/inspector-style-dark.webp" alt="Le bouton Enregistrer sélectionné sur le canevas et son onglet Style dans l’inspecteur : remplissage, taille, marge intérieure, espacement et bordure" expand}

### Lors de l’enregistrement des modifications

Les modifications effectuées sur le canevas y restent jusqu’à ce que vous cliquiez sur Tout enregistrer : une liaison ou un changement d’apparence modifie la conception, puis le fichier et l’application en cours d’exécution sont mis à jour lorsque vous cliquez sur ce bouton. Exécuter et Compiler commencent par enregistrer. L’ajout d’une propriété ou d’une action depuis le menu d’un contrôle constitue l’exception : comme cette opération écrit du code Go, elle enregistre aussi immédiatement la vue.

### Modifier le code Go associé à un contrôle

Pour travailler directement sur le code Go, faites un clic droit sur un contrôle ou sur la page, puis choisissez **Modifier le code** pour une action, ou **Modifier le fichier** pour le fichier entier ; celui-ci s’ouvre alors dans l’espace de travail **Code**. Tout enregistrer recompile une application en cours d’exécution ainsi que l’ensemble du projet, `main.go` compris ; toute modification qui provoque une erreur ailleurs est donc signalée. Un fichier qui ne peut pas être analysé syntaxiquement est tout de même enregistré, afin que vous puissiez terminer la correction ultérieurement. Pour du texte non enregistré, un avertissement unique s’affiche : cliquez sur Tout enregistrer, ou cliquez de nouveau sur la commande que vous aviez choisie pour abandonner les modifications. Lors de l’enregistrement, votre bloc d’importations reste tel que vous l’avez saisi, sauf si une importation doit être ajoutée ou supprimée.

### Connecter un contrôle sans JSON

Sélectionnez le bouton Enregistrer et ouvrez Propriétés dans l’inspecteur. **Événements** indique que `click` exécute `preferences.save`, tandis que **Liaisons** relie les propriétés à l’état Go ; vous pouvez ainsi connecter une interface sans toucher au JSON.

## Déboguer avec la Timeline

Exécuter enregistre ce que fait l’application et la console l’indique. Ouvrez l’onglet **Timeline** situé à côté, puis utilisez l’application : chaque clic, action et modification de propriété apparaît sur un axe temporel, dans les lignes Événements, Actions et Propriétés. La ligne Exécution indique le démarrage de l’application ; après une recompilation, une seconde exécution s’ajoute à la suite de la première. Les deux onglets se trouvent dans l’espace de travail **Tester**.

### Lire la Timeline

Faites défiler pour zoomer, faites glisser pour vous déplacer et cliquez sur **Ajuster** pour tout afficher. Une action est représentée par une barre dont la longueur correspond à sa durée ; elle est rouge en cas d’échec, tandis qu’une action toujours en cours est représentée par un contour. Cliquez sur un enregistrement, faites glisser le long de la règle pour parcourir la chronologie, ou utilisez les touches fléchées, Début et Fin. **Pause** retient les nouveaux enregistrements jusqu’à la reprise. Filtrez par type ou par nom de contrôle, d’action ou de propriété.

### Inspecter un enregistrement

L’enregistrement sélectionné indique ce qui a été envoyé, ce qui a été renvoyé, la durée de l’opération, l’éventuelle erreur ainsi que le fichier et la ligne d’une action. **Afficher sur le canevas** sélectionne le contrôle, et **Ouvrir le code** ouvre la méthode de l’action. À côté figure un graphe montrant ce qui a conduit à l’enregistrement et ce qu’il a lui-même entraîné. Cliquez sur un nœud pour sélectionner cet enregistrement. Une ligne continue représente une cause connue de la boîte à outils, et **certain** indique qu’un contrôle écrit une propriété via une liaison bidirectionnelle. Une ligne en tirets portant la mention **pendant** signifie seulement qu’une propriété a changé pendant l’exécution de cette action. Go ne peut pas déterminer quelle goroutine l’a modifiée : il peut donc s’agir d’une coïncidence. Les lignes pointillées portant la mention **également** correspondent aux autres éléments qui étaient en cours d’exécution. Une modification **en arrière-plan** n’a pas de ligne, car rien n’était en cours d’exécution.

### Valeurs au moment d’un enregistrement

**État** répertorie les valeurs des propriétés au moment de l’enregistrement sélectionné ; parcourir la chronologie montre donc leur évolution. Ces valeurs proviennent de l’enregistrement. Une propriété est répertoriée dès qu’elle a changé, et sa valeur antérieure est déduite de sa première modification. Les valeurs de plus de 1 Kio sont tronquées, et seuls les 10,000 enregistrements les plus récents sont conservés.

### Enregistrer et ouvrir des traces

**Enregistrer la trace…** écrit dans un fichier le contenu du panneau, tandis que **Ouvrir une trace…** affiche un tel fichier sans qu’aucune application soit en cours d’exécution ; une personne qui teste votre application peut donc vous en envoyer un. Une trace enregistrée contient les données réelles de l’application. Les champs de mot de passe et tout ce qui leur est lié ne sont jamais enregistrés et apparaissent comme masqués. Une version de production ne peut pas effectuer d’enregistrement, et la Timeline suit uniquement ce qui a été lancé par Exécuter.

### Ce que la Timeline ne fait pas

La Timeline ne réexécute rien. Pour revenir réellement dans le temps, chaque action devrait être une fonction pure de ses entrées enregistrées, ou le monde extérieur avec lequel elle interagit devrait également être enregistré. Or, à ce jour, seuls `fluidui.With` les arguments et les erreurs renvoyées sont capturés, avec une limite de 1 Kio. Il faudrait également restaurer l’arborescence des widgets au moment d’un enregistrement et disposer d’un enregistrement complet, plutôt que des seuls 10,000 enregistrements les plus récents.

Un agent obtient les mêmes enregistrements depuis l’outil `view_trace`. Consultez le document `AGENTS.md` du projet.

## Recompilations dans la Timeline

L’enregistrement du code Go recompile et redémarre l’application ; la version en cours d’exécution transmet son état à celle qui la remplace.
[Conserver l’état après une recompilation](/experimental/fluidui/rebuild-state/) indique ce qui est restauré.
Chaque recompilation ajoute un enregistrement **recompilation** sur la ligne Exécution. Chaque valeur qui n’a pas pu être restaurée en reçoit également un, avec le motif. **Redémarrer à neuf**, à côté d’Arrêter, relance l’application sans rien conserver.

## Le panneau État

Le panneau **État**, situé à côté de la console et de la Timeline, répertorie les propriétés nommées de l’application en cours d’exécution, avec le type Go et la valeur de chacune. Pour en modifier une pendant l’exécution de l’application, saisissez une nouvelle valeur et appuyez sur Entrée ou sur **Définir**. La valeur est écrite au format JSON : `"Ada"` avec ses guillemets pour une chaîne, `5` pour un nombre, `true` pour un booléen. L’application la traite comme si un contrôle l’avait modifiée ; tout élément qui lui est lié est donc mis à jour. Dans la Timeline, la cause de la modification est un enregistrement **définition externe** sur la ligne Événements.

### Valeurs refusées et secrets

Une valeur d’un type incorrect est refusée, et le motif s’affiche sous sa ligne. Un secret s’affiche comme secret et ne peut pas être modifié.

### Valeurs à un point d’arrêt

À un point d’arrêt, l’application ne peut pas répondre. Le panneau affiche donc les valeurs antérieures à son arrêt, et toute modification reste en attente, avec la mention « en attente », jusqu’à ce que vous repreniez l’exécution ou avanciez pas à pas. Si vous enregistrez du code Go alors que l’application est arrêtée, elle reprend d’abord son exécution, avec ses points d’arrêt désactivés, afin de pouvoir transmettre son état. Les points d’arrêt sont rétablis dans l’application reconstruite.

Suite : [Afficher les fichiers](/experimental/constructor/views/).
