---
title: "Limites connues"
description: "Ce que FluidUI ne fait pas encore."
slug: "experimental/fluidui/what-to-expect"
sourcePath: "experimental/fluidui/what-to-expect.md"
---

FluidUI est une expérimentation, et ses formats de fichiers sont susceptibles de changer.

## Limites de l’éditeur et de la boîte à outils

- **Listes en Go :** les lignes de `fluidui.List` et de `fluidui.TableOf` ont toutes la même hauteur, celle de la plus haute affichée jusque-là.
- **Combinaison :** Constructor dessine un élément Go sous forme d’espace réservé et ne permet pas de modifier une interface utilisateur créée en Go. Une éjection est irréversible.
- **Dessin personnalisé :** les composants combinent des contrôles existants. Pour effectuer votre propre rendu, `Widget` et `Renderer` sont publics, mais ne sont pas encore stables.
- **Tout nouvel état nécessite du Go :** un composant peut utiliser les propriétés déjà présentes dans votre application, mais l’ajout d’une propriété nécessite de modifier le code Go et d’effectuer une nouvelle compilation.

## Environnements de bureau Linux

- **Linux sans session de bureau :** GTK attend environ 25 secondes le portail du bureau lorsque rien ne peut le démarrer, par exemple via SSH ou sur un serveur X sans environnement de bureau. Constructor et chaque exécution d’une application mettent donc autant de temps à s’ouvrir. Un environnement de bureau démarre le portail, et ils s’ouvrent alors en quelques secondes.
- **Fenêtres translucides sous Linux :** le bureau ne floute ce qui se trouve derrière une fenêtre translucide que si le compositeur le permet, ce que nous avons observé sous KDE Plasma 6.8 avec GTK 4.24. Ailleurs, sous GNOME ou dans une session X11, la barre latérale d’une telle fenêtre est teintée et laisse transparaître le bureau sans flou. macOS affiche son verre dépoli, et Windows 11 son effet Mica. Consultez [Apparence d’une fenêtre](/experimental/fluidui/windows/#how-a-window-looks).
- **Icônes de la zone de notification sous GNOME :** GNOME n’affiche aucune icône dans la zone de notification sans l’extension AppIndicator. L’icône du modèle `fluid-tray` n’y apparaît donc qu’une fois cette extension installée. KDE les affiche telles quelles.
- **Raccourcis globaux sous Wayland :** le bureau peut refuser un raccourci qui fonctionne lorsqu’une autre application détient le focus, tel que celui enregistré par `app.GlobalShortcut`, et ne le signale qu’après le démarrage de l’application, par l’intermédiaire de `ErrorHandler`. Sous `wails3 dev` avec KDE, il est refusé avec le message « An app id is required ». Le modèle `fluid-launcher` le détecte ; la touche Échap le ferme alors au lieu de le masquer, afin qu’il ne reste jamais caché sans moyen de le faire réapparaître.
- **Cartes graphiques NVIDIA :** avec le pilote NVIDIA, une application FluidUI demande à GTK d’utiliser son moteur de rendu OpenGL, car le moteur de rendu Vulkan de GTK divise par deux la fréquence d’images d’une grande fenêtre sous Wayland. Si `GSK_RENDERER` est déjà défini au démarrage de l’application, sa valeur reste inchangée ; `GSK_RENDERER=vulkan` rétablit donc le choix propre à GTK.

## Vues, téléphones et tablettes

- **`dropzone` et `database-form` :** ces éléments ne fonctionnent pas encore dans une vue ; la bibliothèque ne les propose donc pas.
- **Téléphones et tablettes :** rien n’a encore été exécuté sur un appareil Android. Sur un iPhone, seuls la saisie et l’installation ont été testées : nous n’avons pas encore constaté le lancement d’une application installée sur l’appareil, et la fonction qui maintient un champ hors de la zone occupée par le clavier n’y a pas été exécutée. La rotation d’un appareil Android supprime la sélection d’un champ, et l’annulation y revient en arrière lettre par lettre. Une fenêtre d’iPad flottant au-dessus des autres conserve le texte blanc de la barre d’état. Seule la première fenêtre s’affiche, et une vue web système placée dans une fenêtre FluidUI ne s’affiche pas encore : consultez [Téléphones et tablettes](/experimental/fluidui/mobile/).

## Signature sous macOS

- **Signature :** `wails3 package` signe une application macOS de manière ad hoc. Elle s’exécute sur votre propre Mac, mais une personne à qui vous l’envoyez voit une boîte de dialogue intitulée « Non ouverte », indiquant qu’Apple n’a pas pu vérifier l’application, avec pour seules options **Placer dans la corbeille** et **Terminé**. Réglages Système > Confidentialité et sécurité répertorie ensuite l’application avec un bouton **Ouvrir quand même** ; nous avons constaté que ce bouton était proposé, mais nous n’avons pas vérifié que son activation ouvrait l’application. La véritable solution consiste à utiliser un certificat Developer ID et la notarisation : placez-les sous `signing` et `notarization` dans le bloc `darwin` de `wails.yaml`, puis exécutez `wails3 sign`.

## GNOME sous Wayland

- **Une fenêtre recouverte cesse d’effectuer son rendu.** GNOME cesse de demander de nouvelles images à une fenêtre entièrement masquée. Un outil d’automatisation MCP qui nécessite une image, par exemple pour effectuer une capture d’écran, ne peut donc pas fonctionner lorsqu’une autre fenêtre recouvre celle de l’application. Dégagez-la d’abord.
- **`raise_window` ne peut pas ramener une fenêtre au premier plan.** La protection de GNOME contre le vol du focus refuse une demande provenant de l’application elle-même ; la fenêtre reste donc à sa place.
- **Le presse-papiers est propre à la session.** Lors d’une automatisation MCP, ce qu’un outil copie ou colle reste par défaut dans la session et n’affecte pas le presse-papiers du bureau.

## Projets plus anciens

### Taskfile et fichiers de compilation

Un projet créé avant que les projets natifs n’utilisent Wake possède un `Taskfile.yml` et un `build/config.yml`, et continue à les utiliser pour la compilation : Build, Package, Run et la page Deploy fonctionnent toujours, et aucun projet n’est migré sans demande explicite. Ces fichiers ne se mettent pas à jour automatiquement ; si une tâche se comporte différemment de ce qui est décrit dans ce guide, comparez-les avec les versions antérieures de ceux de `wails3 init`.

`wails3 migrate`, qui n’est présent que lorsque `WAILS_EXP_USE_WAKE=1` est défini, ne permet pas encore de migrer un tel projet : il considère le Taskfile natif comme personnalisé et vous indique de le conserver.
Pour effectuer la migration manuellement, créez un nouveau projet avec `wails3 init`, puis copiez-y vos `main.go`, `views/` et images, ainsi que votre nom et votre version.

Retour à la [présentation de FluidUI](/experimental/fluidui/).
