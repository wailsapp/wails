---
title: "Fonctionnalités expérimentales"
description: "Un espace consacré aux expérimentations en cours dans Wails v3 : leur nature, leur raison d’être et la manière de donner votre avis."
slug: "experimental"
sourcePath: "experimental/index.md"
---

@note{type="caution" title="Terrain d’expérimentation"}
Par définition, tout ce qui figure dans cette section est expérimental. La plupart de ces fonctionnalités sont facultatives et désactivées par défaut. Elles peuvent toutes changer de forme, être renommées ou disparaître entièrement d’une version à l’autre. Ne les utilisez pas comme fondations d’un élément critique sans être prêt à vous adapter à des changements fréquents.

@end

## Ce que signifie « expérimental »

Wails propose ses expérimentations au grand jour. Une expérimentation est une idée qui nous semble assez prometteuse pour vous être confiée dès maintenant, mais que nous ne nous sommes pas encore pleinement engagés à pérenniser. Nous la publions *parce que* nous voulons tirer des enseignements de son utilisation réelle avant de décider si elle doit devenir une composante permanente et prise en charge de Wails.

Cela implique plusieurs choses pour tout ce qui figure dans cette section :

- **Elle est facultative.** Les expérimentations ne modifient jamais le comportement par défaut de `wails3`. Vous les activez délibérément, généralement au moyen d’une variable d’environnement ou d’un indicateur de compilation. Tant qu’elles sont désactivées, votre flux de travail existant ne change en rien. Pour activer FluidUI, créez un projet à partir d’un modèle FluidUI ou utilisez `WAILS_EXP_FLUIDUI=1`. Constructor constitue l’exception : `wails3 constructor` fonctionne sans l’un ni l’autre et son exécution vaut activation. Consultez [Activer la fonctionnalité](/experimental/fluidui/#turn-it-on).
- **Elle pourrait ne pas être conservée.** Certaines expérimentations deviennent des fonctionnalités stables. D’autres sont remaniées au point de devenir méconnaissables ou sont abandonnées. Nous préférons expérimenter publiquement et apprendre rapidement plutôt que de ne publier que ce dont nous sommes déjà certains.
- **L’API n’est pas figée.** Les noms, les indicateurs, les valeurs par défaut et le comportement peuvent évoluer d’une version à l’autre pendant qu’une expérimentation prend forme. Les notes de version signaleront ces changements, mais ne vous attendez pas aux garanties de stabilité offertes par les fonctionnalités stables.

## Nous voulons connaître votre avis

C’est le point essentiel. L’avenir des expérimentations dépend des retours des personnes qui les utilisent réellement. Si vous en essayez une, nous voulons vraiment savoir :

- A-t-elle fonctionné pour votre projet ? Où a-t-elle montré ses limites ?
- Était-elle plus rapide, plus claire ou plus agréable à utiliser, ou le changement n’en valait-il pas la peine ?
- Quelles conditions devraient être réunies pour que vous l’utilisiez par défaut ?

Les retours les plus utiles sont concrets : ce que vous avez exécuté, le résultat attendu et ce qui s’est réellement produit. Chaque expérimentation dispose de son propre fil dans la catégorie **Expérimentations** de GitHub Discussions.

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="Discussions sur les expérimentations" href="https://github.com/wailsapp/wails/discussions/categories/experiments" description="Trouvez le fil consacré à l’expérimentation que vous utilisez et dites-nous si elle a répondu à vos attentes, ce qui n’a pas fonctionné ou ce qui lui manque."}
@end

## Expérimentations actuelles

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="FluidUI" href="/experimental/fluidui/" description="Créez une application de bureau native en Go sans interface web. Son interface tient dans un seul fichier Go, est dessinée par le GPU et peut être observée et pilotée par un agent d’IA."}
@linkcard{title="Constructor" href="/experimental/constructor/" description="Disposez visuellement les vues, reliez-les à Go, puis compilez et empaquetez l’application avec la boîte à outils FluidUI."}
@linkcard{title="Wake" href="/experimental/wake/" description="Essayez le système de compilation YAML natif : créez et configurez un projet dans un même assistant, compilez-le et empaquetez-le, ou examinez une migration à sens unique depuis des Taskfiles."}
@linkcard{title="Compilations sans CGO" href="/experimental/purego/" description="Compilez des applications macOS et Linux avec CGO_ENABLED=0 : aucune chaîne d’outils C n’est nécessaire et la compilation croisée s’effectue sans Docker. Activez cette fonctionnalité avec WAILS_PUREGO=1 ou l’étiquette de compilation purego."}
@end
