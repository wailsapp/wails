---
title: "Vidéo"
description: "Une vidéo lit un fichier, un flux ou une adresse YouTube au moyen de l’infrastructure multimédia de la plateforme et affiche ses images sur le GPU avec le reste de la fenêtre, sous des commandes de lecture, de progression, de temps et de son. Le lecteur intégré est disponible sur macOS et Linux, où il nécessite GStreamer ; il n’existe ni sous Windows ni sous iOS. Une adresse YouTube nécessite yt-dlp. Le bouton Plein écran ne fait pas partie des commandes par défaut et nécessite un rappel Fullscreen pour fonctionner."
slug: "experimental/fluidui/reference/components/video"
sourcePath: "experimental/fluidui/reference/components/video.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/video-dark.webp?theme=dark" alt="Lecture du clip musical Lion de Casi, avec une rangée de commandes en dessous : pause, chronologie, temps, sourdine, volume et plein écran" width="828" height="505">
<img src="/assets/fluidui/reference/video-light.webp?theme=light" alt="Lecture du clip musical Lion de Casi, avec une rangée de commandes en dessous : pause, chronologie, temps, sourdine, volume et plein écran" width="828" height="505">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il ajoute le composant à un `*fluidui.UI`, sous le widget dont l’ID est `parent`.

```go
// A video plays through the platform's media framework and is drawn with the
// rest of the window. It is added to a live UI, inside the element named parent.
func videoExample(u *fluidui.UI, parent string) error {
	// A file, a stream, or a YouTube address, which needs yt-dlp installed.
	player, err := media.Open("https://www.youtube.com/watch?v=873g5wS7ltM")
	if err != nil {
		return err
	}
	video, err := fluidui.NewVideo(player, fluidui.VideoOptions{
		Title: "Casi - Lion",
		// The classic skin keeps its controls below the picture; the floating
		// one lays them over it and hides them while the video plays.
		Skin:     fluidui.VideoSkinClassic,
		Controls: fluidui.VideoDefaultControls | fluidui.VideoFullscreen,
		Radius:   12,
	})
	if err != nil {
		player.Close()
		return err
	}
	// The player decodes away from the UI; Update brings in its newest frame, so
	// call it once a frame.
	host := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1}).ID("player").
		OnFrame(func(float64) bool { return video.Update() })
	if err := u.AddChildTree(parent, host); err != nil {
		return err
	}
	if err := video.Mount(u, &fluidui.Widget{ID: "video", Parent: "player", Flex: &fluidui.FlexStyle{Grow: 1}}); err != nil {
		return err
	}
	_ = player.SetMuted(true)
	return player.Play()
}
```

## API

### NewVideo

```go
func NewVideo(player media.Player, options VideoOptions) (*Video, error)
```

### VideoOptions

```go
type VideoOptions struct {
	Poster              *Bitmap
	ReducedTransparency bool
	Skin                VideoSkin
	Title               string
	TextTracks          []VideoTextTrack
	Chapters            []media.Cue
	// FullscreenActive allows the control to reflect host/OS fullscreen changes.
	FullscreenActive func() bool
	// PictureInPicture is offered only when the host implements it.
	PictureInPicture func()

	// Controls is a bitmask; zero intentionally shows the picture only.
	Controls VideoControls
	Fit      ImageFit
	Radius   float64
	// Fullscreen belongs to the host application; nil disables that control.
	Fullscreen func()
	OnError    func(error)
}
```

### VideoControls

```go
type VideoControls uint8
```

```go
const (
	VideoPlayPause VideoControls = 1 << iota
	VideoTimeline
	VideoTime
	VideoMute
	VideoVolume
	VideoFullscreen
	VideoDefaultControls = VideoPlayPause | VideoTimeline | VideoTime | VideoMute | VideoVolume
)
```

### VideoSkin

```go
type VideoSkin uint8
```

```go
const (
	VideoSkinClassic VideoSkin = iota
	VideoSkinFloating
)
```

### Video

```go
type Video struct {
	// contains filtered or unexported fields
}
```

Video assemble des widgets ordinaires autour d’un lecteur natif interchangeable. Toutes les méthodes s’exécutent dans la goroutine d’interface utilisateur et de rendu. NewVideo ne transfère la propriété du lecteur qu’en cas de réussite ; Close libère à la fois le lecteur et le présentateur. Appelez Update à chaque tick de l’interface utilisateur et utilisez sa valeur de retour pour invalider un moteur de rendu à la demande.

#### Méthodes

```go
func (v *Video) Bind(ui *UI) error
```

Bind relie les mises à jour d’état aux enregistrements de widgets copiés par AddTree ou Replace. Appelez-la de nouveau après avoir remplacé l’arbre. La validation laisse une liaison existante intacte.

```go
func (v *Video) Err() error
```

```go
func (v *Video) Load(source string) error
```

Load remplace la source et efface l’image conservée. La lecture démarre en pause ; le code appelant peut lancer explicitement la lecture avec Play depuis les commandes ou le lecteur.

```go
func (v *Video) Mount(ui *UI, root *Widget) error
```

Mount ajoute et lie le composant en une seule opération. root fournit son ID, son parent et sa disposition ; le composant utilise une disposition flex en colonne. Si la validation échoue, l’interface utilisateur, la définition de root et la liaison précédente restent inchangées.

```go
func (v *Video) State() media.State
```

```go
func (v *Video) Widgets(id, parent string) []*Widget
```

Widgets renvoie un arbre vidéo pouvant être monté. Définissez la position et la taille de la racine avant AddTree, puis appelez Bind afin que la lecture mette à jour les copies montées. Pour un usage courant, Mount regroupe ces étapes. Un Video possède un seul arbre de commandes ; les autres vues nécessitent un autre Video. Les commandes utilisent les comportements standard de focus, de clavier, d’infobulle et de curseur.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVideo` avec l’un des noms ci-dessus.
