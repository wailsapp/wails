---
title: "Groupe d’avatars"
description: "Un groupe d’avatars affiche plusieurs personnes à la fois, soit dans une pile avec chevauchement, soit côte à côte. Lorsque le nombre de membres dépasse Max, il affiche Max cercles, le dernier indiquant +N pour les membres restants."
slug: "experimental/fluidui/reference/components/avatar-group"
sourcePath: "experimental/fluidui/reference/components/avatar-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-group-dark.webp?theme=dark" alt="Une pile superposée de quatre cercles, dont trois contiennent des initiales et le quatrième affiche +3, au-dessus d’une rangée de trois avatars distincts plus grands" width="237" height="190">
<img src="/assets/fluidui/reference/avatar-group-light.webp?theme=light" alt="Une pile superposée de quatre cercles, dont trois contiennent des initiales et le quatrième affiche +3, au-dessus d’une rangée de trois avatars distincts plus grands" width="237" height="190">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func avatarGroupExample() fluidui.Element {
	people := []fluidui.AvatarMember{
		{Name: "Maya Kim", Fallback: "MK"}, {Name: "Alex Lee", Fallback: "AL"},
		{Name: "Jon Reyes", Fallback: "JR"}, {Name: "Sam Ortiz", Fallback: "SO"},
		{Name: "Priya Nair", Fallback: "PN"}, {Name: "Tom Berg", Fallback: "TB"},
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// Max counts the overflow circle, so six people with Max 4 show three and "+3".
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Design team", Max: 4, Size: 40}, people...),
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Reviewers", Layout: fluidui.AvatarGroupRow, Size: 40}, people[:3]...))
}
```

## API

### NewAvatarGroup

```go
func NewAvatarGroup(props AvatarGroupProps, members ...AvatarMember) Element
```

NewAvatarGroup compose des widgets NewAvatar conservés dans une ligne flexible et ajoute un bouton de débordement pouvant recevoir le focus lorsque le nombre de membres dépasse Max. Le groupe expose un nœud de groupe étiqueté, chaque avatar affiché expose le nom de son membre et le bouton de débordement est utilisable au clavier ; son libellé accessible et son infobulle indiquent les membres masqués ainsi que leur nombre.

Les identifiants enfants générés sont « \<id>::avatar:\<index> » et « \<id>::overflow ».

### AvatarGroupProps

```go
type AvatarGroupProps struct {
	Label      string
	Size       float64
	Max        int
	Layout     AvatarGroupLayout
	Overlap    float64
	Gap        float64
	Align      FlexAlign
	Ring       *color.NRGBA
	OnOverflow func()
}
```

AvatarGroupProps configure un groupe horizontal d’avatars. Par défaut, Size vaut 32 pixels logiques et est limité à l’intervalle \[16, 96]. Par défaut, Align vaut AlignCenter.

En mode AvatarGroupStack, Overlap représente la fraction du diamètre d’un membre qui est masquée par le membre suivant. Une valeur nulle utilise 0.25 (huit pixels avec la taille par défaut), puis le résultat est limité à l’intervalle \[0, 0.9]. AvatarGroupRow utilise plutôt Gap, dont la valeur par défaut est de quatre pixels.

Max est le nombre maximal de cercles affichés, indicateur de débordement compris. Une valeur nulle affiche tous les membres. Par exemple, avec huit membres et Max égal à 4, trois avatars et un indicateur « +5 » sont affichés.

Label est placé au début du nom accessible du groupe ; le nombre de membres est ajouté automatiquement. Ring définit la couleur du séparateur derrière les membres superposés ; nil utilise l’arrière-plan du thème actif.

### AvatarMember

```go
type AvatarMember struct {
	Name     string
	Fallback string
	Image    *Bitmap
	Fit      ImageFit
}
```

AvatarMember représente une personne dans un AvatarGroup. Name est utilisé pour la sémantique d’accessibilité et l’infobulle de l’indicateur de débordement ; s’il est vide, Fallback est utilisé. Image et Fit sont transmis à NewAvatar.

### AvatarGroupLayout

```go
type AvatarGroupLayout uint8
```

AvatarGroupLayout détermine la disposition des membres.

```go
const (
	// AvatarGroupStack overlaps members from left to right. This is the default.
	AvatarGroupStack AvatarGroupLayout = iota
	// AvatarGroupRow places members side by side with AvatarGroupProps.Gap.
	AvatarGroupRow
)
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatarGroup` avec l’un des noms ci-dessus.
