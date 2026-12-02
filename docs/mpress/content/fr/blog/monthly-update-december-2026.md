---
title: "Mise à jour mensuelle : décembre 2026"
description: "Les versions mineures passent à un rythme de deux semaines, l'interface à rendu GPU est en phase de test et Wails v2 passe en maintenance."
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
sourcePath: "blog/monthly-update-december-2026.md"
---

Bienvenue dans la première mise à jour mensuelle de Wails. Chaque mois, nous vous présenterons ce qui a changé dans notre façon de publier Wails, les sujets sur lesquels nous travaillons et tout ce que vous devriez anticiper.

## Les versions mineures passent à un rythme de deux semaines

Lors de la sortie de v3.0.0, nous avions prévu de publier une nouvelle version mineure chaque semaine. Dans les faits, cela ne s'est pas produit : v3.1.0 est sortie le 1 novembre, et aucune autre version mineure n'a été publiée depuis.

Un mois, c'est long pour attendre une version autre qu'une nightly. Les correctifs et les fonctionnalités arrivent dans les nightlies, mais si vous vous en tenez aux versions stables, vous ne les avez pas encore reçus.

Nous modifions donc le rythme. **Les versions mineures seront désormais publiées toutes les deux semaines.** Nous pouvons tenir ce rythme, et il vous apportera tout de même les changements bien plus tôt qu'auparavant.

Rien d'autre ne change :

- **Les nightlies** continuent comme avant, pour tous ceux qui veulent obtenir les derniers changements dès leur intégration.
- **Les correctifs urgents** sont toujours publiés sous forme de versions correctives lorsqu'un problème doit être corrigé d'urgence.
- **`@latest`** pointe toujours vers la version stable la plus récente, et nous recommandons toujours de fixer une version exacte en production.

Consultez la [politique de publication](/contributing/release-policy/) pour savoir comment fonctionnent les versions, les tags et les canaux.

## L'interface à rendu GPU est en phase de test

Nous travaillons sur une interface utilisateur à rendu GPU pour Wails, et elle est désormais en phase de test. Les premiers résultats sont prometteurs. Nous vous en dirons plus dès qu'elle sera prête à être essayée.

## Wails v2 passe en mode maintenance

Lors de la sortie de v3.0.0, nous avions indiqué que v2 n'allait pas disparaître et qu'elle continuerait de recevoir des mises à jour critiques. Voici précisément ce que cela signifie désormais :

- **Aucune nouvelle fonctionnalité.** Nous n'ajouterons plus de fonctionnalités à v2, et les nouvelles pull requests de fonctionnalités ne seront pas acceptées. Les nouvelles fonctionnalités ont leur place dans v3. Les pull requests de fonctionnalités ouvertes avant la sortie de v3.0.0, le 26 octobre 2026, seront tout de même examinées pour v2.
- **Corrections de bugs jusqu'au 28 février 2027.** Nous continuerons de corriger les bugs et d'accepter les pull requests de correction de bugs pour v2 jusqu'à la fin de février 2027.
- **Les mises à jour de sécurité se poursuivent.** Nous continuerons de publier des correctifs de sécurité pour v2.

Si vous utilisez encore v2, c'est le bon moment pour planifier votre migration. Le [guide de migration v3](/migration/v2-to-v3/) présente les changements, et vous pouvez poser vos questions sur [Discord](https://discord.gg/JDdSxwjhGf) ou dans [GitHub Discussions](https://github.com/wailsapp/wails/discussions).

Merci de développer avec Wails. Rendez-vous le mois prochain !
