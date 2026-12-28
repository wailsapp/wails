---
title: "Commandes de Constructor"
description: "Les commandes wails3 pour Constructor et les vues JSON qu’il modifie."
slug: "experimental/constructor/commands"
sourcePath: "experimental/constructor/commands.md"
---

Voici les commandes de Constructor et les vues qu’il modifie. Celles utilisées par tous les projets FluidUI, telles que `wails3 dev` et `wails3 build`, figurent dans la [Référence des commandes](/experimental/fluidui/reference/).

## Ouvrir Constructor

| Commande | Fonction |
| --- | --- |
| `wails3 constructor [path] [--start]` | Ouvrir le projet dans le répertoire actuel, ou l’écran de démarrage pour en créer un. Avec `--start`, le chemin indique le répertoire initial de Nouveau projet |
| `wails3 init -n <name> -t fluid-views` | Créer un projet. Ajouter `--look australis` pour utiliser l’autre apparence, ou `--no-git` pour ne pas inclure le dépôt |
| `wails3 edit` | Ouvrir Constructor. Ajouter `--view <file>` pour choisir une vue |

## Ajouter des vues et des propriétés

| Commande | Fonction |
| --- | --- |
| `wails3 edit sync` | Régénérer les liaisons après une modification du code Go, ce que `wails3 dev` fait pour vous |
| `wails3 edit new view\|component\|theme <name>` | Ajouter un fichier initial |
| `wails3 edit add property <model>.<Name> <type>` | Ajouter une propriété au code Go d’une vue, puis synchroniser. `<type>` peut être `string`, `bool`, `float64`, `[]string`, ou une structure sous la forme `Note` ou `[]Note`. Si cette structure n’existe pas, elle est écrite avec un `ID` et un `Title` |
| `wails3 edit add action [--trigger <text>] [--takes <Struct>] <model>.<Name>` | Ajouter une méthode `func() error`, puis synchroniser. `--trigger` termine son commentaire. `--takes Note` la transforme en `func(row Note) error`, que chaque ligne d’une liste appelle avec cette ligne |

## Lire et modifier le code Go

| Commande | Fonction |
| --- | --- |
| `wails3 edit code get <model>.<Name>` | Afficher au format JSON le code Go d’une action, avec le hachage requis par `set` |
| `wails3 edit code set --hash <hash> <model>.<Name>` | Remplacer depuis l’entrée standard le code Go d’une action. Opération refusée si le fichier a changé depuis `get` |
| `wails3 edit code get-file <file.go\|model\|model.Name>` | Afficher un fichier Go entier au format JSON, même s’il ne peut pas être analysé |
| `wails3 edit code set-file --hash <hash> <file.go\|model\|model.Name>` | Remplacer un fichier Go entier depuis l’entrée standard. Le texte est écrit même s’il ne peut pas être analysé, et le résultat indique le problème |
| `wails3 edit code where <model>.<Name>` | Afficher l’emplacement où une propriété ou une action est déclarée |
| `wails3 edit code uses <name.view.json>` | Indiquer si chaque membre du modèle d’une vue peut être supprimé et, dans le cas contraire, pourquoi |
| `wails3 edit remove property [--type <type>] <model>.<Name>` | Supprimer une propriété qui n’est utilisée nulle part dans le projet, puis synchroniser. Opération refusée, avec indication du motif, si une vue ou du code Go l’utilise, ou si elle comporte un commentaire |
| `wails3 edit remove action <model>.<Name>` | Supprimer une action qui correspond encore au squelette écrit par `add action`, puis synchroniser. Une action contenant du code est conservée |

## Travailler avec des objets de données

| Commande | Fonction |
| --- | --- |
| `wails3 edit data new [--fields <fields>] <object>` | Créer un objet de données et sa structure générée. Les champs utilisent la forme `title!,body:text,done:bool`, où `!` rend un champ obligatoire. Les types possibles sont `string`, `text`, `bool`, `int`, `float64`, `time` et `[]string`. Les résultats sont au format JSON |
| `wails3 edit data list\|show` | Répertorier les objets ou afficher un fichier de données |
| `wails3 edit data add-field [--required] <object> <name[:type]>` | Ajouter un champ ou restaurer un champ supprimé |
| `wails3 edit data rename-field <object> <field> <name>` | Renommer un champ tout en conservant son ID et ses valeurs, puis modifier les vues qui l’utilisent |
| `wails3 edit data remove-field [--force] <object> <field>` | Supprimer un champ. Opération refusée si une vue l’utilise ou si des enregistrements contiennent une valeur. Sa colonne est conservée |
| `wails3 edit data scaffold [--view <name>] [--replace] <object>` | Écrire une vue avec une liste, un formulaire, Nouveau, Enregistrer et Supprimer |
| `wails3 edit data hook <object> <BeforeSave\|BeforeDelete>` | Ajouter un squelette pour un hook dans du code Go écrit à la main |

## Vérifier et prévisualiser un projet

| Commande | Fonction |
| --- | --- |
| `wails3 edit toolkit` | Réparer le lien du projet vers FluidUI après avoir déplacé le projet |
| `wails3 edit eject [--view <file>]` | Écrire une vue en Go dans `views/<name>_view.go`, de façon unidirectionnelle |
| `wails3 edit check --json` | Valider les vues, les composants et les thèmes |
| `wails3 edit list --json` | Répertorier les composants, les propriétés et les jetons de thème |
| `wails3 edit shot --out <file>` | Générer le rendu d’une vue dans un fichier PNG. Le texte lié affiche le nom de sa propriété. `--view`, `--dark`, `--width` et `--height` sont facultatifs |

## Importer des thèmes

| Commande | Fonction |
| --- | --- |
| `wails3 edit import theme <css> <name>` | Convertir une feuille de style shadcn |
| `wails3 edit import shadcn <directory>` | Produire une liste des tâches de conversion |
