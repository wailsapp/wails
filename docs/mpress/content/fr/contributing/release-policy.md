---
title: "Politique de publication"
description: "Comment Wails v3 numérote ses publications nightly et bimensuelles, comment les mainteneurs les produisent, et pourquoi les utilisateurs devraient épingler les versions."
slug: "contributing/release-policy"
sourcePath: "contributing/release-policy.md"
---

## Le modèle en un tableau

Les publications de Wails v3 suivent un **calendrier, et non les fonctionnalités**. Après la version de référence `v3.0.0` :

| Publication | Tag | Fréquence | Publication GitHub | npm `@wailsio/runtime` |
| --- | --- | --- | --- | --- |
| Nocturne | `v3.<next>.0-nightly.<YYYYMMDD>` (date UTC ; `.N` ajouté en cas de nouvelle exécution le même jour) | automatisée, quotidienne, uniquement lorsque les PR fusionnées dans la plage de publication testée produisent des notes visibles par les utilisateurs | préversion, **pas** Latest | même version sans `v`, dist-tag `nightly` |
| Bimensuelle | `v3.<next>.0` | automatisée, un dimanche sur deux, 20:00 Australia/Sydney **(jour non confirmé)** | publication normale, Latest | même version, dist-tag `latest` |
| Correctif urgent | `v3.<current>.<N>`, `N > 0` | rare, manuelle | version normale, Latest | même version, dist-tag `latest` |
| Majeure | `v4.0.0` | uniquement pour les changements incompatibles | publication normale | `latest` |

`<next>` correspond à la version mineure v3 **publiée** la plus élevée, plus un. Une nightly est un aperçu de la **prochaine publication bimensuelle**. C'est pourquoi sa base est le tag de publication le plus élevé (les préversions sont ignorées) : après un correctif `v3.1.1`, la nightly suivante reste `v3.2.0-nightly.*`. Elle doit indiquer une version supérieure, car une préversion est classée avant sa propre version finale : `v3.0.0-nightly.<date>` serait classée avant `v3.0.0`.

**Un incrément de version mineure n'est pas un jalon fonctionnel.** `v3.4.0` signifie « la publication bimensuelle qui suit `v3.3.0` ». Pour savoir ce qui a changé, lisez les notes de version, et non le numéro de version.

La politique est déterminée par la **forme** de la version : un suffixe `-nightly.` indique une version nocturne ; tout autre suffixe (`-alpha`, `-beta`, `-rc`) indique une ancienne build antérieure à la disponibilité générale ; l’absence de suffixe indique une publication.

### Versions synchronisées

La CLI, le module Go et le paquet npm `@wailsio/runtime` portent la **même version**, tirée de `v3/internal/version/version.txt` (`3.2.0-nightly.20261102` sur npm pour le tag `v3.2.0-nightly.20261102`). Les projets créés avec `wails3 init` épinglent `@wailsio/runtime` à la propre version de la CLI ; les builds de développement de la CLI utilisent `latest` comme solution de repli.

## Exemple détaillé

| Date | Événement | Tag | `go install ...@latest` est résolu en |
| --- | --- | --- | --- |
| Dim. 25 oct. | disponibilité générale, publication manuelle | `v3.0.0` | `v3.0.0` |
| Lun. 26 – sam. 31 oct. | versions nocturnes | `v3.1.0-nightly.20261026` ... `v3.1.0-nightly.20261031` | `v3.0.0` |
| Dim. 1 nov. 20:00, heure de Sydney | version mineure | `v3.1.0` | `v3.1.0` |
| Lun. 2 nov. | nightly (aperçu de la prochaine publication bimensuelle) | `v3.2.0-nightly.20261102` | `v3.1.0` |
| Mer. 4 nov. | correctif urgent, manuel, depuis une branche de publication | `v3.1.1` | `v3.1.1` |
| Dim. 6 déc. 20:00, heure de Sydney | toutes les deux semaines (la première le `FORTNIGHTLY_ANCHOR_SYDNEY`) | `v3.2.0` | `v3.2.0` |
| Dim. 13 déc. | semaine intermédiaire : pas de version bimensuelle, les versions nightly continuent | | `v3.2.0` |
| Dim. 20 déc. 20:00, heure de Sydney | bimensuelle | `v3.3.0` | `v3.3.0` |

Une publication bimensuelle est toujours classée au-dessus de toutes les nightlies portant son numéro, et une nightly ne devient jamais `@latest`.

## Commandes à exécuter par les utilisateurs

| Objectif | Commande |
| --- | --- |
| Publication la plus récente (bimensuelle ou correctif) | `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` ou `wails3 update cli` |
| **Reproductible (recommandé)** | épinglez un tag exact : `v3.1.0` dans `go.mod`, l’intégration continue et la documentation |
| Une version nocturne | son tag exact (`@v3.2.0-nightly.20261102`), ou `wails3 update cli -nightly` |
| Build la plus récente, quel que soit son type | `wails3 update cli -pre` |
| Paquet npm du runtime | `@wailsio/runtime` (`latest` = bimensuelle/correctif, `nightly` = nightly) |

Pourquoi cela fonctionne : Go résout `@latest` vers le tag le plus élevé **sans suffixe de préversion** et ne tient compte des préversions que lorsqu’aucune publication n’existe. La case « pre-release » de GitHub est invisible pour le proxy Go ; les versions nocturnes portent donc un suffixe de préversion semver au lieu de s’appuyer sur cette case. Épinglez toujours les versions en production.

## Branches

| Branche | Objectif |
| --- | --- |
| `master` | Développement et versions nocturnes. |
| `releases/**` | Branches à courte durée de vie destinées aux publications ponctuelles : la disponibilité générale `v3.0.0` et les correctifs urgents. Elles exigent la même intégration continue que `master`. |

Les publications bimensuelles sont produites à partir de `master`, mais **pas à partir de son dernier commit** : le workflow choisit, depuis la publication bimensuelle précédente, le commit le plus récent dont toutes les vérifications requises (`v3 Build Results`, `Run Go Tests`, `Bundled runtime matches source`) ont réussi, et applique un tag exactement à ce commit. Si aucun n'est au vert, rien n'est publié. Les nightlies sont produites à partir de `master` et se contentent d'émettre un avertissement lorsque HEAD n'est pas au vert.

## Comment préparer une publication

Les droits de publication sont réservés au responsable du projet (voir le document de gouvernance). Les contributeurs ne créent jamais de tag et ne publient jamais de version ; ils décrivent les changements visibles par les utilisateurs dans les titres des PR ou dans une section de description `## Release notes`. L’automatisation des publications génère les notes à partir des PR fusionnées dans la plage exacte de commits testée ; `v3/UNRELEASED_CHANGELOG.md` a été supprimé.

Tout s’exécute depuis **Nightly + Fortnightly Release v3** (`.github/workflows/nightly-release-v3.yml`) :

- **Nocturne (automatique)** à 15:00 UTC. Elle est ignorée lorsque le journal des modifications non publiées est vide.
- **Toutes les deux semaines (automatique)** à 20:00, heure de Sydney, un dimanche sur deux. Le cron de GitHub fonctionne uniquement en UTC et ne peut pas exprimer « une semaine sur deux ». Deux crons (09:00 et 10:00 UTC) s'exécutent donc chaque dimanche, et une tâche de garde ne poursuit que s'il est 20:00 à Sydney (heure d'été prise en compte), un dimanche situé à un nombre entier de quinzaines après le `FORTNIGHTLY_ANCHOR_SYDNEY` (6 décembre 2026). La publication bimensuelle franchit le contrôle de publication, sélectionne le commit vert le plus récent, incrémente la version mineure et pose un tag sur ce commit sans modifier le journal des modifications. Elle met ensuite à jour uniquement les champs de version sur `master` (`version.txt` et les versions des paquets du runtime). Les mises à jour des dépendances et des fichiers de verrouillage fusionnées après le commit sélectionné sont ainsi conservées. npm publie à partir du tag, et non à partir de `master`.
- **Manuelle.** Exécutez le workflow avec `channel`, `dry_run` (activé par défaut) et, facultativement, `release_version`. Une simulation affiche la version, le type, les indicateurs GitHub, le dist-tag npm et les notes sans modifier GitHub ni npm.
- **Version GA ou correctif.** Définissez `release_version` (`v3.0.0`, `v3.1.1`). Pour un correctif destiné à une branche de version antérieure, vous pouvez également définir `ref: releases/...` ; son commit de publication est réappliqué par cherry-pick sur `master`.
- **`release_version` depuis `master`.** Définissez également `channel: fortnightly`. La version détermine le type de release et ses indicateurs GitHub et npm, mais le canal détermine la manière dont la release est publiée : `fortnightly` pose un tag sur le commit testé, puis synchronise les champs de version vers `master` ; `nightly`, la valeur par défaut, pousse d’abord un commit d’incrémentation de version vers `master`, puis pose le tag sur ce commit.

Exécution à blanc en local : `cd v3/tasks/release && go run release.go --dry-run --channel fortnightly` ; `go run release.go --print-policy v3.2.0-nightly.20261102` affiche les options dérivées.

### Mécanismes de sécurité

- Une version générée automatiquement doit être strictement supérieure, selon l’ordre SemVer où une préversion est antérieure à la version finale, à toutes les balises existantes, sinon l’outil la refuse.
- Une seule tâche de publication à la fois grâce à un groupe de concurrence partagé.
- La publication npm est déclenchée par la **balise** de publication et compile le commit balisé.
- Une exécution à blanc s’arrête avant tout commit, push ou tag ; elle ne peut donc pas montrer si les push d’une exécution réelle seront acceptés.

**Push vers `master`.** `master` n’accepte les modifications que par la file de fusion ; chaque push que le workflow effectue vers cette branche est donc rejeté :

- Avec `nightly`, le push précède le tag : l’exécution échoue donc après sa CI, sans qu’aucun tag soit créé. Cela vaut également pour la nightly automatique.
- Sur `fortnightly`, le push est la dernière étape, après le tag et la release GitHub. Intégrez plutôt la synchronisation de version au moyen d'une pull request : exécutez les commandes de l'étape « Sync release commit back to master » du workflow sur une branche créée à partir de `master`, puis créez le commit avec le message `chore(v3): sync version to vX.Y.0`.

Tant que le workflow ne peut pas mettre à jour `master` en passant par la file d’attente de fusion, aucune version nightly ne peut être publiée, qu’elle soit automatique ou manuelle. Une publication manuelle depuis `master` qui définit `release_version` doit utiliser `channel: fortnightly`. Sans `release_version`, `fortnightly` incrémente de lui-même la version mineure ; ne l’utilisez donc pas pour remplacer une version nightly.

## Point de contrôle de publication

La **publication bimensuelle** (jamais la nightly) refuse d'appliquer un tag tant que l'un des éléments suivants existe :

1. des issues ou des pull requests ouvertes portant le libellé `P0` ou `release-blocker` ;
2. des tickets ouverts portant le label `regression` et créés depuis la dernière publication bimensuelle ;
3. les alertes Dependabot ouvertes de gravité critique ou élevée, les alertes d’analyse de code ouvertes de gravité critique ou élevée et toute alerte ouverte d’analyse des secrets, **uniquement pour le code distribué**. Les alertes situées exclusivement sous `v2/internal/staticanalysis/test/` (jeux de données de test pour l’analyse statique), `v3/examples/`, `v2/examples/`, `website/`, `docs/`, `.github/` ou dans tout répertoire `examples/` sont ignorées (`SHIPPED_ALERT_IGNORE` dans `v3/tasks/releasegate/main.go`, **à examiner par le propriétaire**) ;
4. des avis de sécurité du dépôt toujours à l’état `triage`.

**Qui peut définir un blocage.** Un label n'est pris en compte que si son événement `labeled` le plus récent (sans événement `unlabeled` ultérieur) a été déclenché par un membre de l'équipe `wailsapp/maintainers` ou par un collaborateur disposant de l'autorisation `maintain`/`admin`. Le même label appliqué par toute autre personne est ignoré et consigné dans le journal, afin qu'aucune personne extérieure ne puisse bloquer ou débloquer une publication. Le label `high-priority` appliqué automatiquement n'est délibérément **pas** utilisé. Les comptes de bots tels que `taliesin-ai` passent la liste d'autorisation s'ils disposent de `maintain` ; c'est intentionnel, et l'agent de triage peut appliquer des labels de blocage en fournissant des éléments justificatifs.

**Comportement en cas d’échec.** Le contrôle de publication échoue en mode **fermé** : si une API d’alertes ou la liste d’autorisation ne peut pas être lue, la publication bimensuelle s’arrête. En cas d’échec, il n’applique aucun tag, écrit la liste (avec les liens) dans le résumé du job et met à jour un commentaire sur l’unique issue « Fortnightly release status » lorsque la variable de dépôt `FORTNIGHTLY_STATUS_ISSUE` est définie.

**Configuration que le propriétaire doit effectuer sur GitHub** (rien n’est créé automatiquement) : créez les labels `P0`, `release-blocker` et `regression` ; créez l’issue « Fortnightly release status » et définissez `FORTNIGHTLY_STATUS_ISSUE` sur son numéro ; accordez à `WAILS_REPO_TOKEN` l’accès en lecture à Issues, Pull requests, Administration (permission de collaborateur), Dependabot alerts, Code scanning alerts, Secret scanning alerts, Repository security advisories et Members de l’organisation, ainsi que l’accès en écriture à Issues pour le commentaire de statut. Le `GITHUB_TOKEN` par défaut ne peut pas lire ces éléments.

**Contournement.** `override_reason`, une entrée de déclenchement manuel du workflow, ignore le point de contrôle. Le motif, l’auteur de l’action et chaque blocage ignoré sont consignés dans le résumé et dans l’issue d’état. Seul le responsable des publications doit l’utiliser. GitHub ne peut pas restreindre une entrée à une seule personne ; exécutez donc la tâche de publication dans un environnement imposant des approbateurs (recommandé), afin qu’un contournement nécessite une approbation explicite.

## Voir aussi

- [Tests et intégration continue](/contributing/testing-ci/)
- [Triage par les mainteneurs](/contributing/maintainer-triage/)
