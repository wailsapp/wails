---
title: "Tutoriel : créer avec un agent d’IA"
description: "Connectez un agent de programmation à Wails, demandez-lui de créer une application et d’y ajouter des composants, puis interagissez avec ce qu’il a créé."
slug: "experimental/fluidui/agent-tutorial"
sourcePath: "experimental/fluidui/agent-tutorial.md"
---

Dans ce tutoriel, un agent de programmation effectue le travail sous vos yeux. Il crée une application, examine ce qu’il a dessiné, ajoute un composant et l’utilise trois fois, puis appuie sur les boutons dans l’application en cours d’exécution. Dans la seconde moitié, il ajoute un composant à un projet constitué de vues, d’abord sous forme de fichier, puis dans Constructor sous vos yeux.

@image{light="/assets/fluidui/agent-tutorial-light.webp" dark="/assets/fluidui/agent-tutorial-dark.webp" alt="L’application créée par l’agent dans ce tutoriel : un formulaire de salutation au-dessus de trois vignettes, toutes issues d’un même composant" expand}

Comptez environ 20 minutes. Il vous faut :

- `wails3` installé avec FluidUI activé, comme l’explique [L’activer](/experimental/fluidui/#turn-it-on). `wails3 doctor` doit réussir.
- Un agent compatible avec [MCP](https://modelcontextprotocol.io). Les commandes présentées ici sont destinées à [Claude Code](https://claude.com/claude-code), avec leur équivalent pour Codex et pour tout agent qui lit la configuration JSON habituelle.

## Trois serveurs

Un agent accède à Wails par l’intermédiaire de trois serveurs MCP. Vous allez tous les utiliser :

| Serveur | Démarrage | Ce que l’agent en fait |
| --- | --- | --- |
| `wails3 mcp` | L’agent le démarre | Crée des projets, les dessine, modifie les vues, les composants et les fichiers de données, puis effectue la compilation |
| L’application en cours d’exécution | `WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev` | Voit les widgets, clique et saisit du texte, prend des captures d’écran et lit ce qui s’est passé |
| Constructor | **Nouveau composant**, puis **Demander à un agent de le créer** | Crée un composant dans l’éditeur de composants sous vos yeux, une étape d’annulation à la fois |

L’agent lit également `AGENTS.md`, présent dans chaque nouveau projet. Ce fichier sert de guide pour ce type de projet : il explique comment l’exécuter, comment fonctionnent les widgets, l’état et les composants, ainsi que le rôle de chaque outil. Un fichier `CLAUDE.md` placé à côté y renvoie Claude Code.

Il ne s’agit pas du serveur [LLM Control (MCP)](/guides/mcp-service/), qui est destiné aux applications web compilées avec la balise `mcp`.

## 1. Connecter `wails3 mcp`

### Ajouter le serveur

Créez un dossier dans lequel l’agent pourra travailler, puis ajoutez-y le serveur :

```sh
mkdir agent-apps
cd agent-apps
claude mcp add wails -- wails3 mcp
```

### Autres agents

Pour Codex, utilisez `codex mcp add wails -- wails3 mcp`. Pour tout autre agent, utilisez cette configuration :

```json
{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }
```

### Vérifier la connexion

Vérifiez qu’il se connecte :

```sh
claude mcp list
```

```text
wails: wails3 mcp - ✔ Connected
```

### Périmètre de fonctionnement et jeton

L’agent démarre le serveur dans son dossier de travail, et le serveur ne fonctionne qu’à l’intérieur de ce dossier. Les instructions du serveur, que l’agent lit lors de la connexion, contiennent un jeton. L’agent l’envoie sous la forme `token` avec chaque outil qui modifie quelque chose ou démarre un processus ; les outils qui se contentent de lire ou de dessiner n’en ont pas besoin. Vous n’avez pas à le copier.

`claude mcp add` réserve le serveur à ce dossier. Avec `--scope project`, il écrit plutôt `.mcp.json` pour toutes les personnes qui ouvrent le dossier ; Claude Code l’affiche alors comme « En attente d’approbation » jusqu’à ce que vous y démarriez `claude` et que vous l’approuviez.

## 2. Lui faire créer une application

### Demander l’application

Démarrez l’agent dans `agent-apps` et demandez-lui :

```text
Use the wails MCP server to make a native Wails application called pulse. It has a
greeting form, and under it two tiles: Visits 1,204 and Sign-ups 87. Show me a picture.
```

### Ce que l’agent appelle

Observez ses appels :

1. `wails_project_templates` répertorie les modèles. Ceux marqués `native` sont dessinés par le GPU, sans interface web. `fluid-starter` est un modèle vierge, tandis que les six dispositions, telles que `fluid-sidebar` et `fluid-tray`, fournissent une structure d’application déjà mise en page.
2. `wails_project_init`, avec `name: pulse` et `template: fluid-starter`, crée `agent-apps/pulse` et renvoie son contenu.
3. Il lit `pulse/AGENTS.md` et `main.go`, puis modifie `main.go` avec ses propres outils de gestion de fichiers. L’intégralité de l’interface se trouve dans ce seul fichier.
4. `wails_project_shot` compile l’application et dessine sa première fenêtre, sans afficher de fenêtre à l’écran, puis renvoie l’image. Si la compilation échoue, il renvoie plutôt les messages du compilateur, chacun accompagné d’un fichier et d’un numéro de ligne ; l’agent corrige alors le code et réessaie.

### Taille de la fenêtre et images

La fenêtre du projet de démarrage mesure 420 sur 220, et une capture ne montre que ce qui y tient. Attendez-vous à ce que l’agent voie les vignettes tronquées ou comprimées sur sa première image, puis augmente `Width` et `Height` dans `FluidUIWindowOptions`, conformément aux instructions de `AGENTS.md`. Une taille de 560 sur 300 convient au formulaire et à une rangée de vignettes. Une image est dessinée à l’échelle de l’écran : 1120 sur 600 sur un Mac Retina, et 560 sur 300 sur un écran réglé à 100 %.

S’il crée plutôt une application web, c’est qu’il a choisi le modèle par défaut. Demandez explicitement `fluid-starter`.

## 3. Ajouter un composant

### Demander la modification

Demandez une modification qui nécessite d’utiliser plusieurs fois la même partie de l’interface :

```text
Make the tile a component, and add a third one: Revenue £3,420.
```

### Le composant en Go

En Go, un composant est une fonction qui renvoie un `Element`. Comme `AGENTS.md` lui montre comment procéder, l’agent en écrit un de cette manière :

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

```go
visits, signups, revenue := fluidui.NewProperty("1,204"), fluidui.NewProperty("87"), fluidui.NewProperty("£3,420")
fluidui.FlexRow(
	statTile("Visits", visits),
	statTile("Sign-ups", signups),
	statTile("Revenue", revenue),
).Gap(12)
```

### Ce qui le rend réutilisable

Deux caractéristiques le rendent réutilisable. Il n’a besoin d’aucun identifiant propre et peut donc être utilisé plusieurs fois dans une fenêtre : ce qu’il crée est nommé d’après son emplacement. De plus, il reçoit sa valeur sous forme de `fluidui.Ref`, ce qui permet de le piloter à l’aide d’une propriété. Définissez `revenue` depuis une action, et la tuile est mise à jour en conséquence. `Grow(1).Basis(fluidui.Px(0))` attribue aux trois tuiles des parts égales de la ligne.

`wails_project_shot` affiche le résultat, illustré par l’image en haut de cette page, dans une fenêtre d’une largeur de 560. Dans une fenêtre plus étroite, « £3,420 » passe à la ligne et l’agent élargit de nouveau la fenêtre.

## 4. Le laisser utiliser l’application en cours d’exécution

Une capture ne représente que la première image. Pour appuyer sur les boutons, l’agent a besoin que l’application soit en cours d’exécution et dispose d’une adresse de bouclage lui permettant d’y accéder. Dans votre propre terminal, depuis `agent-apps/pulse` :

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

### Se connecter à l’application en cours d’exécution

Une fois la fenêtre ouverte, le journal affiche `View automation: http://127.0.0.1:8765/mcp`. Depuis `agent-apps`, ajoutez ce serveur à l’agent :

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp
```

Pour Codex, utilisez `codex mcp add app --url http://127.0.0.1:8765/mcp`. Redémarrez l’agent afin qu’il détecte le nouveau serveur, puis demandez-lui :

```text
In the running app, type Ada in the name field, press Greet, and show me the window.
```

### Ce que fait l’agent

Il appelle `inspect` pour obtenir l’ID et la position de chaque widget, puis `input` pour cliquer dans le champ, saisir du texte et cliquer sur **Saluer**, comme le ferait une personne. `view_trace` montre les effets produits : la modification du champ, l’action du bouton et le remplacement de « Who are you? » par « Hello, Ada » dans le message de salutation. `screenshot` renvoie la fenêtre telle qu’elle apparaît à l’écran.

### Recompilation à chaque enregistrement

Chaque enregistrement de `main.go` recompile et redémarre l’application à la même adresse, puis restaure le texte saisi. Si un outil échoue pendant le redémarrage, l’agent réessaie. Pour voir ce que fait l’agent, demandez-lui d’appeler d’abord `show_input` : les captures d’écran montrent alors son pointeur, ses clics et ce qu’il a saisi.

Rien n’écoute tant que vous ne définissez pas `WAILS_FLUIDUI_MCP`, et une application compilée ne peut pas le servir.

## 5. Composants dans un projet de vues

Un projet constitué de vues décrit son interface dans des fichiers JSON, que Constructor modifie et qu’une application en cours d’exécution redessine à mesure qu’ils changent. Dans ce cas, un composant est un fichier dans `views/components/` et figure dans la bibliothèque de Constructor. Demandez :

```text
Make a views project called stats with a component stat-tile, a caption over a number.
Use it twice on the home view, for Visits 1,204 and Sign-ups 87, and show me.
```

### Écrire le fichier du composant

L’agent appelle `wails_project_init` avec `template: views-blank`, lit le nouveau `AGENTS.md`, qui décrit les fichiers de composants, puis écrit `views/components/stat-tile.component.json` avec `wails_view_write` :

```json
{
  "version": 1,
  "description": "A number with a caption",
  "category": "display",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 2 } }
    ]
  }
}
```

### L’utiliser dans une vue

Le nom du fichier devient le nouveau type ; la vue l’utilise donc sous la forme `"type": "stat-tile"`. L’agent ajoute une ligne de deux éléments au `children` de la page dans `views/home.view.json`, situé à `windows[0].root.children`, et `flex-grow` avec un `flex-basis` égal à zéro répartit la ligne à parts égales :

```json
{
  "id": "tiles",
  "type": "row",
  "style": { "gap": "12px" },
  "children": [
    { "id": "visits", "type": "stat-tile", "props": { "caption": "Visits", "value": "1,204" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } },
    { "id": "signups", "type": "stat-tile", "props": { "caption": "Sign-ups", "value": "87" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } }
  ]
}
```

### Vérifier le résultat

`wails_view_catalog` répertorie tous les types qu’une vue peut utiliser, y compris le nouveau. Chaque écriture renvoie `ok` ainsi que les éventuels `problems`, en indiquant le fichier, le nœud et la propriété en cause ; l’agent corrige alors les problèmes signalés. `wails_view_shot` dessine une seule vue et affiche le nom d’une propriété liée. `wails_project_shot` dessine l’application entière avec ses valeurs réelles. Aucune recompilation n’est nécessaire. Une application en cours d’exécution dispose du composant dès l’écriture du fichier.

## 6. Construire un composant dans Constructor sous vos yeux

Pour voir chaque modification au moment où elle se produit et annuler celles qui ne vous conviennent pas, demandez à l’agent de travailler dans Constructor :

1. Ouvrez le projet : `wails3 constructor stats`.
2. Dans la bibliothèque, choisissez **Nouveau composant…**, puis **Demander à un agent de le construire** et **Suivant**.
3. Donnez-lui un nom, par exemple `trend-badge`, et précisez son rôle : « Une variation d’un nombre, à la hausse ou à la baisse, sous forme de petit badge ». Choisissez **Suivant**.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="Dernière étape de la création d’un nouveau composant par un agent : la commande qui ajoute Constructor à Claude Code, le serveur MCP destiné à un autre agent et la requête à formuler" expand}

### Connecter votre agent

La dernière étape comporte trois éléments à copier :

- **La commande** qui ajoute Constructor à Claude Code, à exécuter dans le shell ouvert par votre système. Elle se présente ainsi :

  ```sh
  cd <project> && claude mcp add --transport http constructor http://127.0.0.1:8766/mcp --header "Authorization: Bearer <token>"
  ```

  Le jeton est conservé sur cet ordinateur ; vous n’ajoutez donc le serveur qu’une seule fois.
- **Le serveur MCP** au format JSON, pour tout autre agent.
- **La requête à formuler** : le nom du composant, le projet et son rôle, dans une formulation qui nomme les outils.

Exécutez la commande, démarrez l’agent dans le projet et collez la requête. Lorsque l’agent se connecte, le point situé en dessous devient vert et affiche **Connecté**. Vous pouvez alors choisir **Ouvrir l’éditeur** ou laisser la première modification de l’agent l’ouvrir.

### Outils utilisés par l’agent

L’agent construit le composant avec les outils suivants. Chaque modification correspond pour vous à une étape d’annulation, et rien n’atteint le projet avant `component_save` :

| Outil | Fonction |
| --- | --- |
| `component_get` | Le composant ouvert : ses propriétés, ses événements, son arborescence et les éventuels problèmes |
| `component_create`, `component_open` | Créer un composant ou en ouvrir un qui existe dans le projet |
| `component_catalog` | Les éléments à partir desquels construire un composant et, avec `type`, les propriétés de cet élément |
| `component_set_tree`, `component_set_node` | Remplacer toute l’arborescence ou modifier un seul nœud |
| `component_set_props` | Son libellé, sa description, sa section dans la bibliothèque, ses propriétés et ses événements |
| `component_expose` | Permettre à chaque utilisation de définir une propriété d’un nœud interne ou de déclencher son propre événement |
| `component_preview` | Une image du canevas et de chaque état, en mode clair et sombre |
| `component_save`, `component_delete` | Écrire `views/components/<name>.component.json` ou en supprimer un |

Pour le badge, l’agent place un `badge` et un `text` atténué sur une même ligne, puis expose le texte du badge sous le nom `change`, sa variante sous le nom `tone` et le texte sous le nom `period`. Chaque utilisation peut alors indiquer `{ "change": "-3%", "tone": "danger" }`.

### Limites d’accès

Constructor écoute uniquement sur cet ordinateur, et seulement tant que l’assistant ou le composant est ouvert. Il propose les outils de composant et les deux outils du tutoriel, mais aucun outil permettant de piloter la fenêtre. L’agent n’a accès ni à votre souris, ni à votre clavier, ni à votre bouton de fermeture.

## En cas de problème

- **Le serveur indique « Approbation en attente ».** Il a été ajouté avec `--scope project`. Démarrez `claude` dans ce dossier et approuvez-le, ou ajoutez-le de nouveau sans `--scope`.
- **« se trouve en dehors de la racine MCP autorisée ».** `wails3 mcp` fonctionne uniquement dans le dossier où l’agent a été démarré. Démarrez l’agent dans le dossier qui contient les projets.
- **Les outils de l’application cessent de répondre.** Chaque enregistrement redémarre l’application. Attendez `View automation` dans le journal, puis réessayez.
- **Aucune image dans une machine virtuelle.** `wails3 shot` ne nécessite aucun GPU. Pour `wails3 dev` sous Windows ou Linux, définissez `WAILS_FLUIDUI_SOFTWARE=1`.
- **La commande de Constructor utilise un autre port que 8766.** Un autre processus utilisait déjà 8766 ; Constructor en a donc choisi un de libre. Exécutez la commande affichée, qui contient le bon port.

Les outils de l’application en cours d’exécution sont répertoriés dans [Captures d’écran et agents d’IA](/experimental/fluidui/agents/), ainsi que chaque outil `wails3 mcp` présenté dans [Travailler avec un agent d’IA](/experimental/constructor/agents/).

Étape suivante : [Compiler et empaqueter](/experimental/fluidui/build/).
