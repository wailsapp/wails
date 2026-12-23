---
title: "Travailler avec un agent d’IA"
description: "Permettez à un agent d’IA de modifier, de vérifier et d’examiner les vues, puis d’interagir avec ce qu’il a créé."
slug: "experimental/constructor/agents"
sourcePath: "experimental/constructor/agents.md"
---

Les vues, les composants, les thèmes et les données sont de simples fichiers. Un agent peut donc lui aussi réaliser toutes les opérations de ce guide, et chaque projet contient un `AGENTS.md` qui explique comment procéder. Laissez l’application s’exécuter pour observer les changements, puis demandez-en un, par exemple : « ajoute une section de notifications à l’aide d’un nouveau composant ».
Le [tutoriel : créer avec un agent d’IA](/experimental/fluidui/agent-tutorial/) vous guide pas à pas, notamment pour créer un composant dans Constructor sous vos yeux.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="Dernière étape de la création d’un nouveau composant par un agent : la commande qui ajoute Constructor à Claude Code, le serveur MCP destiné à un autre agent et la demande à formuler" expand}

## Outils utilisables par un agent

L’agent utilise les mêmes outils que vous :

```sh
wails3 edit list --json       # every component, property and theme token
wails3 edit check --json      # problems, naming the node and property at fault
wails3 edit shot --out a.png  # a picture of the view; add --height 900 for a long one
```

Les agents compatibles avec MCP peuvent effectuer ces opérations directement avec `wails3 mcp`. L’agent le démarre ; comme il ne fonctionne que dans le dossier depuis lequel il a été lancé, ajoutez-le à cet emplacement :

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Un autre agent utilise `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
Lorsque vous exécutez manuellement `wails3 mcp` dans un terminal, il fournit à la place un service HTTP diffusable sur un port libre, puis affiche l’adresse et le jeton. `--stdio` et `--http` permettent de choisir, `--port` définit le port et `--root` le dossier dans lequel il peut travailler.

Il dispose de 34 outils. Quatorze concernent les vues : `wails_view_catalog`, `wails_view_files`, `wails_view_read`, `wails_view_write`, `wails_view_check`, `wails_view_shot`, `wails_view_add_property`, `wails_view_add_action`, `wails_view_method_read`, `wails_view_method_write`, `wails_view_file_read`, `wails_view_file_write`, `wails_view_remove_property` et `wails_view_remove_action`. Huit concernent les objets de données et ne compilent rien : `wails_data_list`, `wails_data_read`, `wails_data_new`, `wails_data_add_field`, `wails_data_rename_field`, `wails_data_remove_field`, `wails_data_scaffold` et `wails_data_add_hook`. Douze créent et exécutent des projets : `wails_project_templates`, `wails_project_init`, `wails_project_inspect`, `wails_project_shot`, `wails_project_doctor`, `wails_project_task_list`, `wails_project_task_run`, `wails_project_build`, `wails_project_dev_start`, `wails_project_generate_bindings`, `wails_job_status` et `wails_job_stop`. `wails_project_shot` affiche l’ensemble de l’application avec ses valeurs réelles, tandis que `wails_view_shot` affiche une seule vue ainsi que le nom d’une propriété liée.

Chaque écriture est enregistrée dans `views/` : l’application en cours d’exécution actualise donc son affichage et le travail est déjà sauvegardé. `wails_view_write` écrit un fichier qui ne passe pas la validation, situation fréquente pendant le travail d’un agent, et renvoie `ok` et `problems`, comme `wails_view_check`. Les écritures nécessitent le jeton de session, que `wails3 mcp` fournit à l’agent dans ses instructions. Définissez `WAILS_MCP_TOKEN` pour choisir votre propre jeton.

## Permettre à un agent d’utiliser l’application en cours d’exécution

Pour permettre également à un agent de voir et d’utiliser l’application en cours d’exécution, démarrez-la avec une adresse de bouclage :

@tabs{sync-key="platform"}
[macOS]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
Dans PowerShell :

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

L’agent peut alors se connecter à `http://127.0.0.1:8765/mcp` pour utiliser `inspect`, `screenshot` et `input`, interagir avec ce qu’il vient de créer et observer l’arrivée de l’événement du composant. Cela fonctionne également pour une fenêtre créée depuis Go, comme l’explique [Captures d’écran et agents d’IA](/experimental/fluidui/agents/).

### Quand le port est activé

Un simple `wails3 dev` laisse cette fonctionnalité désactivée tant que vous ne définissez pas cette adresse, car n’importe quel élément de votre ordinateur pourrait y accéder. L’exécution dans Constructor l’active pour cette session, car l’aperçu et l’inspection l’utilisent : elle écoute uniquement sur un port libre de `127.0.0.1`, et la console affiche l’adresse. Elle n’est jamais présente dans une application compilée.

## Un composant créé sous vos yeux

Un agent peut écrire un fichier de composant avec `wails_view_write`, de la même manière qu’il écrit une vue. Pour le regarder créer un composant et annuler ce qui ne vous convient pas, sélectionnez **Nouveau composant…** dans la bibliothèque, puis **Demander à un agent de le créer**. La dernière étape fournit la commande qui ajoute Constructor à Claude Code, le même serveur au format JSON pour un autre agent et la demande à lui adresser. Dans l’éditeur de composants, **Demander à un agent…** permet de revenir à cette étape pour un composant ouvert.

### Outils mis à la disposition de l’agent

Constructor écoute alors sur `http://127.0.0.1:8766/mcp`, ou sur un port libre si celui-ci est occupé, uniquement sur cet ordinateur et tant que l’assistant ou le composant est ouvert. Il nécessite le jeton inclus dans la commande. Ce jeton étant conservé, la commande n’est nécessaire qu’une seule fois. L’agent dispose des outils suivants, mais pas de votre souris, de votre clavier ni de votre bouton de fermeture :

| Outil | Fonction |
| --- | --- |
| `component_get` | Le composant ouvert : son nom, son fichier, son état d’enregistrement, ses propriétés, ses événements, son arborescence, `ok` et `problems` |
| `component_create`, `component_open` | Démarre un nouveau composant, avec `clone` pour partir d’un type, ou ouvre l’un des composants du projet |
| `component_catalog` | Les éléments à partir desquels un composant peut être créé et, avec `type`, les propriétés, les options et les événements de l’élément choisi |
| `component_set_tree`, `component_set_node` | Remplace toute l’arborescence ou modifie les éléments `props`, `style` ou `children` d’un nœud |
| `component_set_props` | Son libellé, sa description, sa section dans la bibliothèque, ses propriétés et ses événements |
| `component_expose` | Permet à chaque utilisation de définir la propriété d’un nœud sous un nom qui lui est propre, ou transforme l’événement d’un nœud en événement du composant |
| `component_preview` | Une image du canevas et de chaque état, en mode clair et sombre |
| `component_save` | Écrit `views/components/<name>.component.json` et refuse tout contenu qui ne pourrait pas être chargé |
| `component_delete` | Supprime un composant ; l’opération est refusée tant qu’un élément l’utilise, sauf si `inline_uses` vaut true |

Chaque modification constitue une étape d’annulation, et rien n’est enregistré dans le projet avant `component_save`.

Étape suivante : [Arrière-plans, importation de shadcn, mouvement, fenêtres et compilations](/experimental/constructor/more/).
