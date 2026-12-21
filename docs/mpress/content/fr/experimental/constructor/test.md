---
title: "Tester et déboguer"
description: "Exécutez votre application depuis Constructor, consultez sa Console, observez son état et déboguez son code Go à l’aide de points d’arrêt, de l’exécution pas à pas et des valeurs affichées dans le code."
slug: "experimental/constructor/test"
sourcePath: "experimental/constructor/test.md"
---

C’est à l’étape **Test** que votre application s’exécute. À n’importe quelle étape, appuyez sur **Exécuter** : Constructor enregistre les modifications non enregistrées, compile l’application et l’ouvre dans sa propre fenêtre. Tant qu’elle s’exécute, chaque enregistrement déclenche une nouvelle compilation.

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Test : chronologie d’une application en cours d’exécution, avec un clic sur Enregistrer sélectionné ainsi que l’action, la modification de propriété et le contrôle auxquels il a conduit" expand}

## Exécuter

Exécuter correspond à `wails3 dev`, dans le dossier du projet. La **Console** affiche ce que l’application écrit, et son en-tête indique son état : « Démarrage… », « En cours d’exécution » ou la raison de son arrêt.

- Pendant l’exécution de l’application, **Arrêter** remplace Exécuter.
- **Redémarrer à neuf** arrête l’application, efface son état, puis la redémarre.
- Dans Test, **Afficher l’application** ramène sa fenêtre au premier plan. Sous Windows, le système peut la laisser en arrière-plan et faire clignoter son bouton dans la barre des tâches à la place.
- Une seule commande s’exécute à la fois. Exécuter est grisé pendant l’exécution de Compiler ou Empaqueter. Si vous appuyez sur Compiler ou Empaqueter pendant l’exécution de l’application, Constructor vous propose d’abord de l’arrêter.
- Si `wails3 dev` exécute déjà le projet dans un terminal, la Console l’indique et affiche **L’arrêter et exécuter**.

Si vos modifications ne se compilent pas, l’application continue d’exécuter la dernière compilation réussie. La Console indique « Exécution de la dernière compilation réussie » et propose **Ouvrir le fichier** pour accéder au problème. Dans Code, **Problèmes** répertorie toutes les lignes concernées.

Si l’application ne trouve aucun GPU, par exemple dans une machine virtuelle, elle s’arrête et la Console propose **Utiliser le rendu logiciel**.

## Voir ce qu’elle a fait

Exécuter enregistre également les opérations effectuées par l’application. À côté de la Console, la **Chronologie** affiche chaque clic, action et modification de propriété sur un axe temporel. Pour l’élément sélectionné, elle indique ce qui y a conduit et où se trouve le code correspondant. Le panneau **État** répertorie les propriétés nommées de l’application et permet d’en modifier une pendant l’exécution. Ces deux fonctions sont expliquées dans [Déboguer avec la chronologie](/experimental/constructor/visual-editor/#debug-with-the-timeline) et [Le panneau État](/experimental/constructor/visual-editor/#the-state-panel).

L’enregistrement reste sur votre ordinateur et une compilation de production ne peut pas enregistrer.

## Déboguer le code Go

**Déboguer** exécute l’application sous [Delve](https://github.com/go-delve/delve), le débogueur Go, avec une compilation sans optimisations afin que chaque variable puisse être lue. Lors de la première utilisation, si Delve est absent, la Console propose **Installer Delve**, ce qui exécute `go install github.com/go-delve/delve/cmd/dlv@latest`.

Pour arrêter l’exécution à un endroit précis, ouvrez le fichier dans **Code** et cliquez sur un numéro de ligne, ou placez le curseur sur la ligne et appuyez sur F9. Appuyez ensuite sur **Déboguer** ou sur F5, puis utilisez l’application jusqu’à ce qu’elle atteigne cette ligne. Constructor passe à Code, marque la ligne et ouvre trois panneaux sous l’éditeur :

- **Threads et variables** : la goroutine arrêtée, sa pile d’appels ainsi que ses variables locales et ses arguments. Saisissez une expression dans le champ pour l’évaluer, ou appuyez sur Entrée pour l’ajouter aux expressions surveillées.
- **Goroutines** : toutes les goroutines, regroupées selon leur emplacement. **Afficher les goroutines du runtime** ajoute celles de Go lui-même.
- **Points d’arrêt** : chaque point d’arrêt, avec une case permettant de le désactiver et **×** pour le supprimer. Sélectionnez-en un pour le rendre conditionnel (« Arrêter uniquement si cette condition est vraie, par exemple count > 3 »), pour ne provoquer l’arrêt qu’après un certain nombre de passages, ou pour consigner un message et poursuivre l’exécution.

Pendant la pause, les valeurs apparaissent à côté du code et le survol d’un nom avec le pointeur affiche sa valeur. Vous pouvez désactiver l’un ou l’autre dans **Paramètres**.

| Touche | Action |
| --- | --- |
| F5 | Déboguer ou continuer pendant une pause |
| Shift+F5 | Arrêter |
| F6 | Mettre en pause |
| F9 | Placer un point d’arrêt sur la ligne du curseur |
| F10 | Exécuter l’instruction suivante sans entrer dans les appels |
| F11 | Entrer dans l’appel |
| Shift+F11 | Sortir de l’appel |

**Mettre en pause en cas de panic**, dans la barre d’outils du débogueur et dans Paramètres, interrompt l’exécution lors d’une panic avant que l’application ne s’arrête, afin que vous puissiez en déterminer la cause.

Si vous enregistrez pendant une pause, l’application doit reprendre son exécution pour que son état soit conservé. Les points d’arrêt sont donc désactivés jusqu’au démarrage de l’application recompilée.

## Essayer une taille

La taille de la fenêtre de l’application se définit dans Design. Sélectionnez la fenêtre puis, dans l’Inspecteur, choisissez un **Préréglage de fenêtre d’affichage**, de « Bureau compact · 800 × 600 » à « Téléphone · 390 × 844 » et « Tablette · 820 × 1180 », ou saisissez une largeur et une hauteur. **Faire pivoter l’orientation** permute ces dimensions. Les tailles de fenêtre sont exprimées en pixels logiques.

Étape suivante : [Compiler, empaqueter et signer](/experimental/constructor/deploy/).
