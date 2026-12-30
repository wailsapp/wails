---
title: "La fenêtre de Constructor"
description: "Une vue d’ensemble de la fenêtre de Constructor : la barre supérieure, les quatre étapes et leurs panneaux, l’ancrage et le masquage des panneaux, ainsi que tous les raccourcis clavier."
slug: "experimental/constructor/window"
sourcePath: "experimental/constructor/window.md"
---

Cette page présente la fenêtre de Constructor. Revenez-y lorsque vous cherchez l’emplacement d’un élément. [Utiliser l’éditeur](/experimental/constructor/visual-editor/) vous la fait découvrir avec un projet ouvert.

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Conception : la bibliothèque de composants à gauche, le canevas au centre avec la vue et ses connexions, et l’inspecteur à droite" expand}

## La barre supérieure

La barre supérieure sert de barre de titre à la fenêtre : faites glisser n’importe quelle partie vide pour déplacer la fenêtre.

- **Le menu.** Sous Windows et Linux, le bouton situé à son extrémité gauche ouvre le menu de l’application : Fichier, Édition, Affichage et Aide. Sous macOS, ces éléments se trouvent dans la barre de menus du système.
- **Les étapes**, au centre : Conception, Code, Test et Déploiement. Une pastille colorée sur une étape indique son état :
  - Conception : modifications non enregistrées.
  - Code : rouge lorsque le projet ne se compile pas, orange lorsque du code n’est pas enregistré.
  - Test : vert pendant l’exécution de l’application.
  - Déploiement : orange pendant une compilation ou la création d’un paquet.

  Une cinquième étape, **Composant**, apparaît lorsqu’un composant est ouvert. Un projet qui n’est qu’un `constructor.json`, sans code Go, ne comporte que l’étape Conception.
- **Le sélecteur de fenêtre**, à côté de la marque, lorsque le projet comporte plusieurs fenêtres.
- **À droite**, de gauche à droite :
  - **Exécuter**, qui devient **Arrêter** pendant l’exécution de l’application.
  - **Déboguer**, tant que rien n’est en cours d’exécution, sauf dans Déployer.
  - **Redémarrer à neuf**, pendant l’exécution de l’application, sauf dans Déployer, où cette action l’arrête, efface son état, puis la redémarre.
  - Dans Test, **Afficher l’application** place au premier plan la fenêtre de l’application en cours d’exécution.
  - **Tout enregistrer**, grisé lorsqu’il n’y a rien à enregistrer.
  - **Apparence** : Système, Clair ou Sombre.
  - **Plus** (**⋯**) : Projet…, Paramètres…, Écran de démarrage…, Réinitialiser la disposition, les tutoriels et Nouveautés.

Chaque étape affiche une indication lorsque vous y accédez. Par exemple, Conception affiche « Faites glisser des composants dans votre fenêtre · Double-cliquez sur le texte pour le modifier · Faites un clic droit pour plus d’options ».

## Les étapes et leurs panneaux

| Étape | Panneaux | Fonction |
| --- | --- | --- |
| **Conception** | Bibliothèque, Canevas, Inspecteur | Organiser les vues. Faites glisser des éléments depuis la Bibliothèque, sélectionnez-les sur le canevas et modifiez-les dans l’Inspecteur |
| **Code** | Fichiers, Éditeur, Problèmes | Go. Pendant le débogage, les panneaux du débogueur et la Console rejoignent Problèmes |
| **Test** | Console, Chronologie, État | L’application en cours d’exécution : sa sortie, ses actions et ses propriétés actuelles |
| **Déploiement** | Déploiement, Pipeline, Console ; lorsque Cibles est ouvert, il remplace les deux derniers | Nommer, compiler, empaqueter et signer l’application |
| **Composant** | Bibliothèque, Canevas, Composant, Inspecteur | Un composant isolé |

### Contenu de chaque panneau

Voici le contenu de chaque panneau :

- **Bibliothèque** : les composants à faire glisser sur le canevas, avec un champ de recherche et **Nouveau composant…**. Son menu déroulant permet d’afficher **Calques**, l’arborescence de la page.
- **Canevas** : la vue, avec les commandes Annuler, Rétablir, Zoom et **Aperçu**, qui permet d’essayer l’interface telle qu’elle fonctionnera. **Connexions** représente les éléments auxquels chaque contrôle est connecté dans Go. Faites un clic droit sur un contrôle pour accéder à Couper, Copier, Coller, Dupliquer, Avancer, Reculer, Supprimer et **Créer un composant…**.
- **Inspecteur** : les sections **Propriétés**, **Style** et **Mouvement** du contrôle sélectionné, l’onglet **Projet** pour l’apparence et le thème, et **Historique**.
- **Fichiers** : les fichiers du projet. Double-cliquez sur un fichier pour l’ouvrir dans l’Éditeur. Le menu déroulant permet d’afficher **Projet**.
- **Éditeur** : les fichiers Go dans des onglets, avec la complétion et la recherche.
- **Problèmes** : un tableau des erreurs de compilation, avec le fichier et la ligne correspondants ; sélectionnez une ligne pour l’ouvrir.
- **Console** : la sortie des opérations Exécuter, Compiler et Empaqueter, avec **Effacer** et **Copier**. Les avertissements sans gravité de GTK et GLib sont repliés derrière un bouton.
- **Chronologie** et **État** : consultez [Tester et déboguer](/experimental/constructor/test/).
- **Threads et variables**, **Goroutines** et **Points d’arrêt** : les panneaux du débogueur, également décrits dans [Tester et déboguer](/experimental/constructor/test/).
- **Déploiement**, **Pipeline** et **Cibles** : consultez [Compiler, empaqueter et signer](/experimental/constructor/deploy/).

## Organiser les panneaux

Chaque étape conserve sa propre disposition, et un projet s’ouvre à l’étape où vous l’avez laissé.

- Faites glisser un onglet pour le déplacer vers un autre groupe, ou vers le bord d’un groupe pour le fractionner.
- Le bouton **×** d’un onglet le ferme. Le bouton de liste des onglets du groupe, **Rouvrir un onglet…**, répertorie les onglets ouverts et permet de rétablir ceux qui ont été fermés.
- Le menu d’un groupe permet de le rendre flottant, de l’agrandir au maximum (Ctrl+Shift+Enter, ⌘⇧Enter sous macOS) ou d’activer **Masquage automatique** afin de le replier sous forme de bande jusqu’à ce que vous en ayez besoin. La touche Échap masque une bande déployée et permet de quitter un groupe agrandi.
- Dans le menu Plus, **Réinitialiser la disposition** rétablit la disposition initiale de l’étape actuelle.

## Emplacement des données de Constructor

Constructor conserve les données qui vous appartiennent, plutôt qu’à un projet, dans son propre dossier. Celui-ci contient :

- `settings.json` contient vos paramètres.
- `panels.json` contient la disposition de chaque étape.
- `recent-projects.json` contient la liste de l’écran de démarrage.
- `tour.json` indique votre progression dans les tutoriels.
- `agent-token` contient la clé qu’un agent de programmation utilise pour accéder à Constructor et que vous seul pouvez lire.

### Emplacements des dossiers

@tabs{sync-key="platform"}
[macOS]
`~/Library/Application Support/FluidUI/Constructor`

[Windows]
`%AppData%\FluidUI\Constructor`

[Linux]
`~/.config/FluidUI/Constructor`, ou sous `$XDG_CONFIG_HOME` si vous l’avez défini.

@end

### Utiliser un autre dossier

Définissez `WAILS_CONSTRUCTOR_STATE` sur le dossier de votre choix pour l’utiliser à la place, par exemple afin d’effectuer un essai sans modifier votre écran de démarrage.

## Raccourcis clavier

@tabs{sync-key="platform"}
[macOS]
| Touches | Action |
| --- | --- |
| ⌘1, ⌘2, ⌘3, ⌘4 | Conception, Code, Test, Déploiement. Lorsqu’un composant est ouvert, ⌘5 ouvre Composant |
| ⌘S | Tout enregistrer |
| ⌘O | Projet… |
| ⌘, | Paramètres… |
| ⌘Z, ⌘⇧Z | Annuler, rétablir. Dans un champ de texte, commandes propres au champ |
| ⌘C, ⌘X, ⌘V | Copier, couper et coller des composants sur le canevas ou dans Calques |
| ⌘D | Dupliquer le composant sélectionné |
| Delete | Supprimer le composant sélectionné |
| ⌥↑, ⌥↓ | Déplacer le composant sélectionné vers l’avant ou vers l’arrière |
| Touches fléchées | Le déplacer dans la direction de son parent : vers la gauche et la droite dans une ligne, vers le haut et le bas dans une colonne |
| Maintenir Espace | Déplacer le canevas |
| ⌘0, ⌘⇧0 | Ajuster le zoom, taille réelle |
| ⌘=, ⌘- | Zoom avant, zoom arrière |
| ⌘F | Rechercher dans le fichier ouvert. ⌘G et ⌘⇧G accèdent respectivement à l’occurrence suivante et précédente |
| Control-Space | Demander des suggestions de saisie dans l’Éditeur |
| F5 | Déboguer ou poursuivre après une pause |
| ⇧F5 | Arrêter le débogage |
| F6 | Mettre en pause |
| F9 | Ajouter un point d’arrêt sur la ligne du curseur, dans Code |
| F10, F11, ⇧F11 | Pas à pas principal, détaillé, sortant |
| ⌘⌃F | Plein écran |
| Escape | Annuler un déplacement, un redimensionnement, une modification ou une liste de suggestions |

[Windows]
| Touches | Action |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | Conception, Code, Test, Déploiement. Lorsqu’un composant est ouvert, Ctrl+5 ouvre Composant |
| Ctrl+S | Tout enregistrer |
| Ctrl+O | Projet… |
| Ctrl+, | Paramètres… |
| Ctrl+Z, Ctrl+Shift+Z ou Ctrl+Y | Annuler, rétablir. Dans un champ de texte, commandes propres au champ |
| Ctrl+C, Ctrl+X, Ctrl+V | Copier, couper et coller des composants sur le canevas ou dans Calques |
| Ctrl+D | Dupliquer le composant sélectionné |
| Delete ou Backspace | Supprimer le composant sélectionné |
| Alt+Up, Alt+Down | Déplacer le composant sélectionné vers l’avant ou vers l’arrière |
| Touches fléchées | Le déplacer dans la direction de son parent : vers la gauche et la droite dans une ligne, vers le haut et le bas dans une colonne |
| Maintenir Espace | Déplacer le canevas |
| Ctrl+0, Ctrl+Shift+0 | Ajuster le zoom, taille réelle |
| Ctrl+=, Ctrl+- | Zoom avant, zoom arrière |
| Ctrl+F | Rechercher dans le fichier ouvert. Ctrl+G et Ctrl+Shift+G accèdent respectivement à l’occurrence suivante et précédente |
| Ctrl+Space | Demander des suggestions de saisie dans l’Éditeur |
| F5 | Déboguer ou poursuivre après une pause |
| Shift+F5 | Arrêter le débogage |
| F6 | Mettre en pause |
| F9 | Ajouter un point d’arrêt sur la ligne du curseur, dans Code |
| F10, F11, Shift+F11 | Pas à pas principal, détaillé, sortant. Hors pause, F11 active le plein écran |
| Ctrl+Q | Quitter |
| Escape | Annuler un déplacement, un redimensionnement, une modification ou une liste de suggestions |

[Linux]
| Touches | Action |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | Conception, Code, Test, Déploiement. Lorsqu’un composant est ouvert, Ctrl+5 ouvre Composant |
| Ctrl+S | Tout enregistrer |
| Ctrl+O | Projet… |
| Ctrl+, | Paramètres… |
| Ctrl+Z, Ctrl+Shift+Z ou Ctrl+Y | Annuler, rétablir. Dans un champ de texte, commandes propres au champ |
| Ctrl+C, Ctrl+X, Ctrl+V | Copier, couper et coller des composants, dans le canevas ou dans Calques |
| Ctrl+D | Dupliquer le composant sélectionné |
| Delete ou Backspace | Supprimer le composant sélectionné |
| Alt+Up, Alt+Down | Déplacer le composant sélectionné vers l’avant ou vers l’arrière |
| Touches fléchées | Le déplacer dans la direction de son parent : vers la gauche et la droite dans une ligne, vers le haut et le bas dans une colonne |
| Maintenir Space enfoncée | Déplacer le canevas |
| Ctrl+0, Ctrl+Shift+0 | Ajuster le zoom, taille réelle |
| Ctrl+=, Ctrl+- | Zoom avant, zoom arrière |
| Ctrl+F | Rechercher dans le fichier ouvert. Ctrl+G et Ctrl+Shift+G accèdent respectivement à l’occurrence suivante et précédente |
| Ctrl+Space | Afficher les suggestions de complétion dans l’Éditeur |
| F5 | Déboguer ou continuer après une pause |
| Shift+F5 | Arrêter le débogage |
| F6 | Suspendre l’exécution |
| F9 | Ajouter un point d’arrêt sur la ligne du curseur, dans Code |
| F10, F11, Shift+F11 | Pas à pas principal, détaillé, sortant. Hors pause, F11 active le plein écran |
| Ctrl+Q | Quitter |
| Escape | Annuler un déplacement, un redimensionnement, une modification ou une liste de complétion |

@end

Suite : [Tester et déboguer](/experimental/constructor/test/).
