---
title: "Fenêtres"
description: "Une deuxième fenêtre, l’apparence d’une fenêtre, la coexistence de fenêtres web et FluidUI, et ce qui se trouve au-delà de la fenêtre : menus, zone de notification, boîtes de dialogue et notifications."
slug: "experimental/fluidui/windows"
sourcePath: "experimental/fluidui/windows.md"
---

## Une deuxième fenêtre

Une deuxième fenêtre correspond à un deuxième appel. Chaque fenêtre possède ses propres widgets et ses propres identifiants, et une propriété liée par deux fenêtres a la même valeur dans les deux. Remplacez `main.go` par ceci :

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	pressed := fluidui.NewProperty(0)
	total := fluidui.Computed(pressed, func(n int) string { return fmt.Sprint("Pressed ", n, " times") })

	app := application.New(application.Options{
		Name: "Windows",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Button", Width: 300, Height: 200,
		Content: window.Content(func() fluidui.Element {
			return fluidui.FlexColumn(
				fluidui.Button("Press").Do(func() error {
					pressed.Set(pressed.Get() + 1)
					return nil
				}),
				fluidui.Button("One more window").Do(func() error {
					app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
						Title: "Another", Width: 240, Height: 120,
						Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(total).Padding(24) }),
					})
					return nil
				}),
			).Padding(24).Gap(12)
		}),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Total", Width: 240, Height: 120,
		Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(total).Padding(24) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/windows-light.webp" dark="/assets/fluidui/windows-dark.webp" alt="La première fenêtre, avec Press et One more window" expand}

### Ouvrir et retrouver des fenêtres

`NewFluidUIWindow` fonctionne avant `app.Run` et à tout moment après celui-ci, comme le montre le bouton **One more window**. La valeur renvoyée est une fenêtre Wails : `SetTitle`, `Close` et le reste de son API sont donc disponibles comme pour toute fenêtre Wails, tandis que `app.Window.GetByName` et `GetAll` permettent de la retrouver. Attribuez-lui un `Name` pour pouvoir la rechercher. `FluidUIWindowOptions` contient les champs de `WebviewWindowOptions` qui ne nécessitent pas de page web, avec les mêmes noms et valeurs par défaut : `MinWidth`, `X`, `Frameless`, `Mac`, etc. La taille par défaut de Wails est de 800 sur 600. Sur tous les systèmes, `Width` et `Height` correspondent à la taille du contenu telle que Constructor le dessine : sous Windows, où la taille d’une fenêtre de vue web comprend son cadre, une fenêtre FluidUI s’ouvre avec une taille augmentée de celle de son cadre et de sa barre de titre.

### Adapter la taille au contenu

Pour adapter la taille d’une fenêtre à son contenu, définissez `SizeToContent: true` et omettez la taille. Elle s’ouvre à cette taille, sans rien de visible au-delà, et la barre de titre l’encadre. Une `Width` reste fixe et la hauteur est calculée ; le texte provenant de `fluidui.Text` ou de `fluidui.NewTypography` revient donc à la ligne à cette largeur, sauf si `.Truncate()` le maintient sur une seule ligne. `MinWidth` et les options similaires limitent le résultat, qui est également ajusté à l’écran. Cette opération n’a lieu qu’une fois, à l’ouverture de la fenêtre ; celle-ci peut ensuite être redimensionnée normalement. Une liste demande l’espace nécessaire à ses lignes, dans la limite de 400 pixels de haut. Une page qui ne contient que `Grow` n’a aucune taille à demander et reçoit donc la taille par défaut.

## Ajouter un arrière-plan

Tout élément peut recevoir derrière lui une couleur, un dégradé ou une image, en une seule ligne, et les couleurs du thème suivent les modes clair et sombre. [Arrière-plans](/experimental/fluidui/backgrounds/) propose un programme complet et toutes les autres informations à leur sujet.

## Apparence d’une fenêtre

Le reste de `FluidUIWindowOptions` fonctionne comme pour une fenêtre web, sous réserve de quelques particularités.

### Déplacer une fenêtre

Une fenêtre dépourvue de barre de titre à saisir, ou dont la barre de titre est masquée, se déplace au moyen de ce que vous désignez : appelez `.WindowDrag()` sur un élément, comme le fait `--wails-draggable` sur une page web. Les contrôles qu’il contient continuent de fonctionner, et un double-clic dessus produit le même effet qu’un double-clic sur une barre de titre sur la plateforme concernée. Sous macOS, une barre de titre masquée et intégrée laisse les boutons de fenêtre par-dessus votre contenu, comme sur le web ; prévoyez donc de la place pour eux : environ 28 pixels en haut, ou 52 avec une barre d’outils. Le `titlebar` d’une vue remplit la même fonction.

### Fenêtres transparentes

Sous Windows et Linux, une fenêtre transparente utilise `BackgroundType:
application.BackgroundTypeTranslucent` ou `Transparent`. Sous Windows, `Windows.BackdropType` sélectionne Mica ou Acrylic. Sous macOS, `BackgroundType` n’est pas déterminant : c’est `Mac.Backdrop`, qui peut être Liquid Glass, qui rend la fenêtre transparente. La page n’est alors plus peinte, ce qui laisse apparaître l’arrière-plan, tandis que vos widgets et votre texte y sont dessinés normalement. Il s’agit de la propriété `Background` du thème : elle est effacée, sauf si votre thème lui confère sa propre transparence, qui teinte alors l’arrière-plan. Peignez les éléments qui doivent rester opaques, comme une zone de contenu, avec `fluidui.ColorCard`.

### Barres latérales

Un `fluidui.NewSidebar` s’utilise de la même manière, et le modèle `fluid-sidebar` est une fenêtre agencée ainsi. Chaque système procède à sa façon. Les images sont présentées sur un arrière-plan chargé afin de rendre le flou visible : net autour de la fenêtre, adouci sous la barre latérale.

@tabs{sync-key="platform"}
[macOS]
Une fenêtre translucide utilise le verre dépoli du système, et la barre latérale est effacée afin que ce verre constitue la barre latérale, comme dans Finder.

@image{src="/assets/fluidui/sidebar-macos.webp" alt="Le modèle fluid-sidebar sous macOS sur des rayures vives, des cercles et une bande à damier : ces éléments sont nets autour de la fenêtre et deviennent des formes colorées adoucies sous la barre latérale dépolie, sous les boutons de fenêtre et à côté d’une zone de contenu opaque" expand}

[Windows]
Une fenêtre translucide utilise le verre dépoli du système, Mica, et la barre latérale est effacée afin que ce verre constitue la barre latérale. Mica tire sa couleur de l’image du bureau plutôt que des fenêtres situées derrière, comme le fait l’application Paramètres du système.

@image{src="/assets/fluidui/sidebar-windows.webp" alt="Le modèle fluid-sidebar sous Windows 11 : la barre latérale et la barre de titre utilisent Mica, légèrement teinté par l’image du bureau, à côté d’une zone de contenu blanche" expand}

[Linux]
Une fenêtre translucide demande au compositeur de flouter ce qui se trouve derrière elle, et la barre latérale superpose à ce flou une teinte de sa couleur. KDE Plasma applique ce flou avec GTK 4.24 ou version ultérieure, comme nous l’avons constaté sous Plasma 6.8. GNOME et les sessions X11 ne le font pas ; la barre latérale y utilise une teinte plus prononcée qui laisse faiblement apparaître le bureau. Voici KDE Plasma :

@image{src="/assets/fluidui/sidebar-kde.webp" alt="Le modèle fluid-sidebar sous KDE Plasma sur des rayures vives, des cercles et une bande à damier : ces éléments sont nets autour de la fenêtre et se fondent en un flou doux sous la barre latérale, à côté d’une zone de contenu opaque" expand}

@end

### Dépôt de fichiers

Avec `EnableFileDrop: true`, la fenêtre accepte les fichiers glissés depuis le gestionnaire de fichiers du système. `OnFileDrop` sur un élément détecte ce qui y est déposé, tandis que `WindowFilesDropped` sur la fenêtre détecte chaque dépôt, avec l’identifiant de l’élément dans `DropTargetDetails`.

### Options sans effet

Une option qui n’a aucune signification ici l’indique dans le journal au lieu de rester silencieusement sans effet ; il en va de même pour les appels tels que `ExecJS`.

| Options | Dans une fenêtre FluidUI |
| --- | --- |
| `Mac.Backdrop`, `DisableShadow`, `CornerRadius`, `TitleBar`, `Appearance`, `InvisibleTitleBarHeight`, `WindowLevel`, `CollectionBehavior`, `TabbingMode`, `LiquidGlass`, `WindowClass`, `PanelPreferences` | Fonctionnent. Une fenêtre sans cadre a des angles droits, sauf si vous définissez `CornerRadius`, tandis qu’une fenêtre web a des angles arrondis |
| `Mac.WebviewPreferences`, `Mac.EnableFraudulentWebsiteWarnings` | Web uniquement |
| `Windows.BackdropType`, `DisableIcon`, `Theme`, `CustomTheme`, `DisableFramelessWindowDecorations`, `WindowMask`, `HiddenOnTaskbar`, `Menu`, `DisableMenu`, `ExStyle`, `WindowDidMoveDebounceMS` | Fonctionnent |
| `Windows.NonClientRegionSupport`, `WebView2CompositionHosting`, `EnableSwipeGestures`, `Permissions`, `GeneralAutofillEnabled`, `PasswordAutosaveEnabled` | Web uniquement |
| `Linux.Menu`, `MenuStyle` | Fonctionnent |
| `Linux.WebviewGpuPolicy` | Web uniquement |
| `Linux.Icon`, `WindowIsTranslucent`, `WindowDidMoveDebounceMS` | N’ont actuellement aucun effet sur les fenêtres Linux : utilisez l’icône de l’application et `BackgroundType` |

## Fenêtres web et FluidUI côte à côte

Une fenêtre web peut coexister avec celles-ci. `app.Window.NewWithOptions` en ouvre une dans la même application, `app.Event.Emit` permet d’accéder aux deux types de fenêtres et `app.Event.On` détecte les deux. Les appels qui nécessitent une page web, tels que `ExecJS` ou `SetURL`, n’ont aucun effet sur une fenêtre FluidUI et consignent un avertissement dans le journal.

## Au-delà de la fenêtre

Tout ce qui entoure la fenêtre relève de Wails ; la documentation de Wails s’applique donc. Voici un programme complet comportant une confirmation, un raccourci, un menu, une icône de zone de notification et un sélecteur de fichiers :

<!-- compile: beyond -->
```go
package main

import (
	"log"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	chosen := fluidui.NewProperty("No file chosen")
	asking := fluidui.NewProperty(false)
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})

	// A file picker waits for an answer, so it runs in an action.
	choose := func() error {
		path, err := app.Dialog.OpenFile().SetTitle("Open a note").
			AttachToWindow(app.Window.Current()).PromptForSingleSelection()
		if err == nil && path != "" {
			chosen.Set(path)
		}
		return err
	}

	// CloseTarget and CancelID name these, so they have IDs.
	const (
		confirmDialog = "confirm"
		keepButton    = "keep"
	)

	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(chosen).Muted(),
			fluidui.Button("Open").Do(choose),
			fluidui.Button("Delete").Variant(fluidui.Outline).OnClick(func() { asking.Set(true) }),
			fluidui.AlertDialog(
				fluidui.FlexRow(
					fluidui.Button("Keep").ID(keepButton).Variant(fluidui.Outline).CloseTarget(confirmDialog),
					fluidui.Button("Delete").CloseTarget(confirmDialog).
						OnClick(func() { chosen.Set("No file chosen") }),
				),
			).ID(confirmDialog).Title("Forget this file?").Description("The file stays where it is.").
				CancelID(keepButton).BindOpen(asking),
		).Padding(24).Gap(12)
	}

	// CmdOrCtrl is Command on macOS and Control elsewhere.
	app.KeyBinding.Add("CmdOrCtrl+K", func(application.Window) { asking.Set(true) })

	menu := app.Menu.New()
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}
	menu.AddSubmenu("File").Add("Forget").SetAccelerator("CmdOrCtrl+D").
		OnClick(func(*application.Context) { asking.Set(true) })
	app.Menu.Set(menu)

	tray := app.SystemTray.New()
	tray.SetLabel("Notes")
	tray.SetMenu(menu)

	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", UseApplicationMenu: true,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/beyond-light.webp" dark="/assets/fluidui/beyond-dark.webp" alt="Une boîte de dialogue de confirmation intitulée Forget this file?, avec Keep et Delete, par-dessus la fenêtre" expand}

### Boîtes de dialogue, menus et touches

Une ligne unique dans un `AlertDialog` constitue son pied de page, et `CancelID` est le bouton qui reçoit le focus, afin que la touche Entrée ne confirme pas. Un `Dialog` empile ses enfants et utilise une dernière ligne de boutons comme pied de page. Sous Windows et Linux, `UseApplicationMenu` place le menu provenant de `app.Menu.Set` dans une fenêtre, comme pour une fenêtre web ; sous macOS, le menu se trouve de toute façon en haut de l’écran. `KeyBinding` fonctionne partout dans la fenêtre : `UI.OnKey` reçoit d’abord une touche, tandis que la saisie destinée à un champ ayant le focus est transmise à ce champ. Une boîte de dialogue qui attend une réponse doit se trouver dans une action, et `AttachToWindow` la maintient au-dessus de la fenêtre sous Linux. Une icône de zone de notification peut également ouvrir une fenêtre FluidUI avec `tray.AttachWindow`.

### Lier les titres des boîtes de dialogue

Un titre qui dépend du choix de l’utilisateur suit une propriété avec `BindTitle`, et `BindDescription` fait de même pour la ligne située en dessous. Ils fonctionnent, dans un seul sens, sur un `Dialog`, un `AlertDialog`, un `Sheet`, un `Popover` et une carte au survol ; si l’élément est ouvert, la modification apparaît immédiatement :

```go
name := fluidui.NewProperty("gaming-pc")
title := fluidui.Computed(name, func(n string) string { return "Remove " + n + "?" })

fluidui.AlertDialog(keep, remove).BindTitle(title).CancelID(keepButton).BindOpen(asking)
```

Tout autre type d’élément les refuse, de même que `BindText` refuse ce qui ne contient aucun texte.

### Services

Un service se place dans `application.Options` comme dans toute application Wails, avec `Services: []application.Service{application.NewService(&Store{})}`, et démarre et s’arrête avec l’application. Le code Go d’une fenêtre peut l’appeler directement ; il sert donc à une fenêtre web adjacente ou à partager un cycle de vie.

### Arrêt sous macOS

Sous macOS, `app.Run` ne rend pas la main lorsque l’application se ferme. Fermez donc ce que `main` a ouvert avec `OnShutdown`, et non avec `defer`. À ce stade, les enregistrements provenant de `fluidui.Keep` et les actions en file d’attente sont terminés, ou ont disposé de quelques secondes pour se terminer :

```go
app := application.New(application.Options{
	Name:       "Notes",
	Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	OnShutdown: func() { db.Close() },
})
```

Suite : [Thèmes et habillages](/experimental/fluidui/themes/).
