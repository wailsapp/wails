---
title: "Captures d’écran et agents d’IA"
description: "Un agent d’IA peut inspecter une application en cours d’exécution, en faire des captures d’écran, la piloter et dessiner une fenêtre sans écran."
slug: "experimental/fluidui/agents"
sourcePath: "experimental/fluidui/agents.md"
---

Jusqu’ici, tout tient dans un seul fichier Go. Un agent peut donc aussi s’en charger, et chaque projet comprend un
`AGENTS.md` qui explique comment faire : comment l’exécuter, trouver un widget et comprendre le fonctionnement des éléments et des
liaisons. Essayez de demander une modification, par exemple « ajoute un compteur de mots sous la note ».
[Tutoriel : créer avec un agent d’IA](/experimental/fluidui/agent-tutorial/) vous guide pour
connecter un agent, depuis la création d’une application jusqu’à l’ajout de composants et à l’utilisation de ce qu’il
a créé.

@image{light="/assets/fluidui/agent-light.webp" dark="/assets/fluidui/agent-dark.webp" alt="Un agent au travail avec show_input activé : son pointeur dans le champ du nom et les lettres qu’il a saisies affichées sous la fenêtre" expand}

## Prendre une capture d’écran

L’agent examine son travail de la même manière que vous :

```sh
wails3 shot                  # draw the first window to shot.png
wails3 shot --dark           # the same in dark mode
wails3 shot --width 800 --height 900 --out tall.png
```

@image{light="/assets/fluidui/wails3-shot-light.webp" dark="/assets/fluidui/wails3-shot-dark.webp" alt="Ce que wails3 shot dessine de l’application de démarrage, sans fenêtre affichée à l’écran" expand}

`wails3 shot` compile et exécute le projet sans fenêtre visible, dessine la première fenêtre,
puis s’arrête ; il fonctionne donc dans un terminal comme dans une machine virtuelle. Une véritable fenêtre hors écran
produit l’image à l’échelle de l’affichage, sur tout périphérique graphique disponible, y compris logiciel. Une erreur de compilation est renvoyée sous forme de texte. L’image montre la première frame : les propriétés
contiennent les valeurs que `main` leur a attribuées, et aucun bouton n’a été actionné. Définissez une propriété avant
`app.Run` pour voir un état.

## Connecter un agent

`wails3 mcp` est un serveur MCP que l’agent démarre lui-même pour travailler sur des projets. Il les crée
à partir d’un modèle, les dessine et modifie les vues et les fichiers de données. Ajoutez-le dans le dossier où
l’agent travaillera, car il ne fonctionne qu’à l’intérieur de ce dossier :

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Un autre agent utilise `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
Le serveur fournit lui-même son jeton à l’agent. Ses outils pour un projet Go sont
`wails_project_templates`, qui répertorie les modèles, `wails_project_init`, qui crée un
projet à partir de l’un d’eux, et `wails_project_shot`, qui correspond à `wails3 shot` avec l’image renvoyée.
Les autres sont présentés dans [Travailler avec un agent d’IA](/experimental/constructor/agents/).

## Utiliser l’application en cours d’exécution

Pour utiliser également l’application en cours d’exécution, un agent doit disposer d’une adresse de bouclage permettant de la joindre.
Cela concerne l’application de bureau : une application iOS n’en fournit pas.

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

### Ajouter le serveur de l’application

Une fois la fenêtre ouverte, cela sert [MCP](https://modelcontextprotocol.io) à l’adresse `http://127.0.0.1:8765/mcp`,
et le journal l’indique. Ajoutez-le à l’agent :

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp   # Claude Code
codex mcp add app --url http://127.0.0.1:8765/mcp               # Codex
```

### Outils pour l’application en cours d’exécution

Le serveur fournit les outils suivants à l’agent :

| Outil | Fonction |
| --- | --- |
| `inspect` | Tous les widgets : l’ID que vous lui avez attribué, son type, son texte, sa position à l’écran et s’il a le focus, est masqué ou est désactivé. Une zone de défilement fournit également `scroll_x`, `scroll_y` et `scrolling`, tandis que `settled` indique si un défilement fluide est encore en mouvement |
| `input` | Effectue les clics, défilements, frappes et saisies de texte dans l’ordre, comme le ferait une personne. La réponse est concise ; voir ci-dessous |
| `screenshot` | Ce que la fenêtre affiche, dessiné par le GPU |
| `view_trace` | Ce qui s’est produit en conséquence : l’événement, l’action et chaque propriété modifiée |
| `show_input` | Dessine dans la fenêtre le pointeur de l’agent, ses clics et les touches qu’il a saisies, afin qu’ils apparaissent dans les captures d’écran et les enregistrements, comme dans l’image ci-dessus |
| `logs` | Ce que l’application a consigné, tel que l’afficherait la console d’un navigateur. Voir ci-dessous |
| `frame_timing` | La fluidité avec laquelle la fenêtre a été dessinée. Voir ci-dessous |
| `start_video`, `stop_video` | Un enregistrement de la fenêtre |
| `list_properties`, `get_property`, `set_property` | Les propriétés nommées, consultées et modifiées. Voir ci-dessous |
| `windows`, `select_window`, `raise_window` | Les fenêtres ouvertes, celle sur laquelle agissent les autres outils et une demande pour l’amener au premier plan. Voir ci-dessous |
| `close_window` | Demande la fermeture de la fenêtre, comme le fait son bouton de fermeture |
| `add_components`, `replace_components` | Modifie les widgets uniquement en mémoire, à titre expérimental ; ils sont donc perdus au redémarrage |

### Réponses aux entrées

`input` répond avec `ok`, `focused` (l’ID du widget ayant le focus), `viewport` et `settled`,
mais pas avec l’arborescence complète, qui représentait environ 58 Ko par clic. Définissez `"inspect": "changed"` pour obtenir également
les widgets dont l’état ou les limites diffèrent de ceux de la dernière réponse de `inspect` ou de `changed`/`full`,
avec dans `removed` les ID qui ont disparu, ou utilisez `"inspect": "full"` pour tous les widgets.
`add_components` et `replace_components` acceptent la même option, dont la valeur par défaut est `changed`.
Le défilement fluide est animé sur plusieurs frames. Un lot `input` qui effectue un défilement attend,
pendant au plus 3 secondes, qu’il s’arrête avant de répondre ; ainsi, `bounds` indique où se trouvent les widgets
et `settled` précise si le défilement s’est arrêté.

### Fenêtres masquées

Une fenêtre recouverte ou réduite peut cesser d’être dessinée, car certains compositeurs Wayland, dont celui de GNOME,
n’envoient aucune frame à une fenêtre masquée, et une fenêtre n’est mise à jour que lorsqu’elle est dessinée.
Après environ 2 secondes sans frame, `inspect`, `list_properties`, `get_property` et
`frame_timing` répondent à partir de la dernière frame dessinée, avec `"stale": true` et
`last_frame_age_ms`. Les outils qui nécessitent une frame, tels que `input` et `screenshot`, échouent
immédiatement avec « the window isn't drawing » au lieu d’attendre 30 secondes. Rendez la fenêtre visible pour
qu’ils fonctionnent de nouveau. `raise_window` demande seulement au système de fenêtrage de placer la fenêtre au premier plan et de lui donner le focus ;
un compositeur peut refuser. Sous Wayland, GNOME ignore la demande de focus d’un programme, même si
l’outil répond qu’il l’a effectuée. Si la fenêtre ne passe pas au premier plan, faites-le vous-même.

Sous Linux, une fenêtre créée masquée, comme une fenêtre affichée par une icône de la zone de notification, n’a aucun contenu tant qu’elle n’a pas été affichée une première fois. `windows` ne la répertorie donc pas avant.

### Adresse déjà utilisée

Si une autre exécution utilise encore l’adresse, le journal l’indique immédiatement et la fenêtre attend jusqu’à
30 secondes qu’elle se termine, comme l’exige `wails3 dev` lorsqu’il démarre la nouvelle version compilée avant l’arrêt de
l’ancienne.

### Presse-papiers

Sous `WAILS_FLUIDUI_MCP`, le presse-papiers de chaque fenêtre est propre à la session de l’agent, afin
qu’un test ne touche à aucune de vos données. Le copier-coller fonctionne dans l’application, mais
coller du texte copié depuis un autre programme ne produit aucun effet. Définissez
`WAILS_FLUIDUI_MCP_CLIPBOARD=system` pour utiliser plutôt le presse-papiers du système.

### Recompilations

Chaque enregistrement sous `wails3 dev` redémarre l’application à la même adresse et restaure
ses propriétés ainsi que le texte saisi.

### Propriétés

`list_properties` répertorie les propriétés nommées de l’application avec, pour chacune, son type Go et
sa valeur, tandis que `get_property` en lit une. Ce sont les noms qu’une recompilation conserve, par exemple
`name.value` pour une propriété liée au champ `name`. Consultez
[Conserver l’état après une recompilation](/experimental/fluidui/rebuild-state/). `set_property` modifie
une propriété pendant l’exécution de l’application, comme le ferait un contrôle ; tout ce qui lui est lié suit donc cette modification. La
valeur est du JSON correspondant au type de la propriété, par exemple `"Ada"` ou `5`, et une valeur d’un type incorrect
est refusée. Un `fluidui.Nav` accepte une position, telle que `"settings"`, ou un historique complet,
`{"entries": ["home", "settings"], "at": 1}`. Un secret est répertorié sans valeur et ne peut être
ni lu ni modifié. `view_trace` présente chaque modification sous la forme `set from outside`.

### Journaux

`logs` renvoie ce que l’application a écrit avec le paquet Go `log` depuis l’ouverture de sa première fenêtre,
y compris les messages du journaliseur par défaut de slog et ceux de la boîte à outils, tels que les afficherait la
console d’un navigateur. Transmettez le `next` de la dernière réponse comme `since` pour ne lire que les
nouveaux messages. Il ne voit ni ce qui est écrit directement dans stderr, ni les messages d’un journaliseur doté de son
propre gestionnaire, tel que le journaliseur d’application Wails. Pour qu’ils soient lus eux aussi, consignez-les via
`slog.Default()`. Les 2000 dernières lignes sont conservées.

### Mesure du temps des frames

`frame_timing` mesure la fluidité du rendu de la fenêtre. Appelez-le avec `"reset": true`, effectuez l’action à mesurer (faites défiler une longue liste, ouvrez une page), puis appelez-le de nouveau. Pour chaque image ayant modifié l’affichage, il indique le temps écoulé depuis l’image précédente et le temps processeur nécessaire, sous la forme des valeurs p50, p95, p99 et de la valeur la plus lente, en millisecondes, ainsi que la proportion de ces images plus lentes qu’un rafraîchissement à 60, 120 et 144 Hz. Lorsqu’un agent est connecté, la fenêtre dessine également, à une cadence régulière ne dépassant pas celle de l’écran, des images qui ne modifient rien. Elles sont prises en compte dans le nombre d’images par seconde, mais pas dans les temps. Les entrées de l’agent sont traitées à la prochaine de ces images ; la première modification après un clic doit donc en attendre une. Mesurez le défilement et les animations, qui produisent des images successives, plutôt que des clics isolés. Le temps propre au GPU n’est pas mesuré.

### Accès

Un simple `wails3 dev` laisse cette fonctionnalité désactivée, car n’importe quel élément de votre ordinateur pourrait accéder à l’adresse, et une application compilée ne peut pas du tout la servir.

Étape suivante : [Tutoriel : compiler avec un agent d’IA](/experimental/fluidui/agent-tutorial/).
