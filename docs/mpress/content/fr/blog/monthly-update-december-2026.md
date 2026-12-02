---
title: "Point mensuel : décembre 2026"
description: "Les versions mineures passent à un rythme de publication toutes les deux semaines, l’interface rendue par le GPU est en phase de test et Wails v2 entre en maintenance."
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
image: "/assets/blog-images/christmas-2026.webp"
sourcePath: "blog/monthly-update-december-2026.md"
---

@image{src="/assets/blog-images/christmas-2026.webp" alt="Le logo Wails coiffé d’un bonnet de Père Noël, entre un chalet enneigé avec un bonhomme de neige et une plage australienne au coucher du soleil avec un barbecue." expand}

Bienvenue dans le premier point mensuel de Wails. Chaque mois, nous vous présenterons ce qui a changé dans la façon dont nous publions Wails, ce sur quoi nous travaillons et tout ce que vous devez prévoir.

## Les versions mineures passent à un rythme de deux semaines

Lors de la sortie de v3.0.0, nous avions prévu de publier une nouvelle version mineure chaque semaine. En pratique, cela ne s’est pas produit : v3.1.0 est sortie le 1 novembre, et aucune autre version mineure n’a été publiée depuis.

Un mois, c’est long pour attendre une version autre qu’une nightly. Des correctifs et des fonctionnalités ont été intégrés aux nightlies, mais si vous épinglez des versions stables, vous ne les avez pas reçus.

Nous changeons donc de rythme. **Les versions mineures seront désormais publiées toutes les deux semaines.** C’est un calendrier que nous pouvons tenir, et il vous apporte les changements bien plus tôt qu’auparavant.

Rien d’autre ne change :

- Les **nightlies** continuent comme avant, pour celles et ceux qui veulent les derniers changements dès leur intégration.
- Les **correctifs urgents** sont toujours publiés sous forme de versions de correctif lorsqu’un problème urgent doit être corrigé.
- **`@latest`** pointe toujours vers la version stable la plus récente, et nous recommandons toujours d’épingler une version exacte en production.

Consultez la [politique de publication](/contributing/release-policy/) pour comprendre le fonctionnement des versions, des tags et des canaux.

## L’interface rendue par le GPU est en phase de test

Nous développons une boîte à outils d’interface rendue par le GPU pour Wails, et un petit groupe de testeurs précoces l’essaie actuellement. Jusqu’ici, les résultats sont prometteurs.

Elle vous permet de créer une application de bureau native entièrement en Go, sans frontend web. Vous écrivez l’interface en Go, et le GPU la dessine dans une fenêtre Wails. Vos services, vos événements et le reste de Wails fonctionnent comme aujourd’hui.

Voici `wails3 setup` reconstruit avec la boîte à outils. Il reprend les mêmes étapes, les mêmes textes et le même comportement que l’assistant web, avec un rendu natif :

@image{light="/assets/screenshots/gpu-ui/setup-welcome-light.png" dark="/assets/screenshots/gpu-ui/setup-welcome-dark.png" alt="L’étape d’accueil de l’assistant de configuration wails3 dessinée par la boîte à outils d’interface GPU, avec le logo Wails, un bouton Let's Start et une barre latérale listant les sept étapes de configuration." expand}

*L’API est si flexible que vous pouvez donner à vos applications GPU exactement le même aspect qu’à vos applications web.*

### Conçu en Go

- **Aucun compilateur C sous Windows ni sous Linux.** Les applications se compilent avec CGO désactivé. Les appels aux API graphiques de la plateforme passent par purego, et la mise en forme du texte est effectuée en Go.
- **Graphismes natifs sur chaque plateforme.** Metal sous macOS, Direct3D 11 sous Windows et OpenGL via GTK 4 sous Linux. Aucune webview n’est créée pour une fenêtre GPU.
- **Go pilote l’interface.** La mise en page, les entrées et les animations s’exécutent en Go. Le GPU dessine les formes, les ombres, le découpage et la transparence, et seules les parties d’une fenêtre qui changent sont redessinées.

### Contenu de la boîte à outils

- **Composants.** Des portages des 64 familles de composants du catalogue shadcn/ui, des boutons et formulaires aux graphiques, tableaux de données, barres latérales et tiroirs. Les thèmes clair et sombre sont fournis en standard.
- **Mise en page.** Des moteurs de mise en page Flexbox et grille, avec des formulaires adaptatifs et l’alignement sur la ligne de base du texte.
- **Contenu riche.** Édition de texte, coloration syntaxique, 1,866 icônes Lucide, cartes, canevas de workflow, lecture vidéo et visionneuse PDF.
- **Animation.** Ressorts, images clés, chronologies, animations pilotées par les gestes et 97 préréglages d’animation prêts à l’emploi.
- **Fenêtres natives.** Les barres latérales translucides utilisent l’effet de verre dépoli sous macOS et Mica sous Windows 11. Sous Linux, le bureau les floute lorsque le compositeur le prend en charge.

### Les outils qui l’accompagnent

- **Modèles.** Six mises en page d’application comme point de départ : une barre latérale translucide, une application de zone de notification, une barre de navigation au-dessus d’une barre latérale, une liste à côté de ses détails, une configuration pas à pas et un lanceur de commandes.
- **Inspecteur en direct.** Sélectionnez n’importe quel élément d’une application en cours d’exécution pour voir sa mise en page, l’endroit de votre code où il a été créé et les problèmes d’accessibilité courants, et modifiez ses propriétés en direct.
- **État conservé entre les recompilations.** Enregistrez un fichier Go sous `wails3 dev` et l’application recompilée s’ouvre avec les mêmes valeurs, le même onglet, la même position de défilement et le même curseur.
- **Captures d’écran sans fenêtre.** `wails3 shot` dessine une application directement dans une image. Les captures d’écran de l’assistant de configuration ci-dessus ont été réalisées de cette façon.
- **Conçu pour les agents IA.** Les agents peuvent créer un projet, ajouter des composants, prendre des captures d’écran et piloter l’application avec une souris et un clavier virtuels via MCP.
- **Portage d’applications existantes.** Une skill Claude Code porte un frontend web Wails v3 (React, Vue, Svelte ou JavaScript pur) vers une fenêtre native. Vos services Go restent inchangés.

Il s’agit encore d’un aperçu précoce. Les formats de fichier peuvent changer, et la prise en charge des téléphones et des tablettes n’en est qu’à ses débuts. Nous vous en dirons plus lorsqu’elle sera prête à être essayée.

## Wails v2 est en mode maintenance

Lors de la sortie de v3.0.0, nous avions indiqué que v2 ne disparaîtrait pas et continuerait de recevoir les mises à jour critiques. Voici précisément ce que cela signifie désormais :

- **Aucune nouvelle fonctionnalité.** Nous n’ajouterons pas de fonctionnalités à v2, et les nouvelles pull requests de fonctionnalités ne seront pas acceptées. Les nouvelles fonctionnalités ont leur place dans v3. Les pull requests de fonctionnalités ouvertes avant la sortie de v3.0.0, le 26 octobre 2026, seront tout de même examinées pour v2.
- **Corrections de bogues jusqu’au 26 avril 2027.** Nous continuerons de corriger les bogues et d’accepter les pull requests de correction pour v2 pendant six mois après la sortie de v3.0.0, jusqu’au 26 avril 2027.
- **Les mises à jour de sécurité continuent.** Nous continuerons de publier des correctifs de sécurité pour v2.

Si vous utilisez encore v2, c’est le bon moment pour planifier votre migration. Le [guide de migration v3](/migration/v2-to-v3/) décrit les changements, et vous pouvez poser vos questions sur [Discord](https://discord.gg/JDdSxwjhGf) ou dans [GitHub Discussions](https://github.com/wailsapp/wails/discussions).

Merci de développer avec Wails. À le mois prochain !

Joyeux Noël à toutes celles et ceux qui le fêtent !
