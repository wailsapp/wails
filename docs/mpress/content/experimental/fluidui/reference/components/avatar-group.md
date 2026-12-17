---
title: "Avatar group"
description: "An avatar group shows several people at once, either overlapping in a stack or side by side. When there are more than Max, the rest collapse into a +N circle."
slug: "experimental/fluidui/reference/components/avatar-group"
sourcePath: "experimental/fluidui/reference/components/avatar-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-group-dark.webp?theme=dark" alt="An overlapping stack of four circles, three with initials and a fourth reading +3, over a row of three separate larger avatars" width="237" height="190">
<img src="/assets/fluidui/reference/avatar-group-light.webp?theme=light" alt="An overlapping stack of four circles, three with initials and a fourth reading +3, over a row of three separate larger avatars" width="237" height="190">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func avatarGroupExample() fluidui.Element {
	people := []fluidui.AvatarMember{
		{Name: "Maya Kim", Fallback: "MK"}, {Name: "Alex Lee", Fallback: "AL"},
		{Name: "Jon Reyes", Fallback: "JR"}, {Name: "Sam Ortiz", Fallback: "SO"},
		{Name: "Priya Nair", Fallback: "PN"}, {Name: "Tom Berg", Fallback: "TB"},
	}
	return fluidui.NewFlex("avatar-group-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// Max counts the overflow circle, so six people with Max 4 show three and "+3".
		fluidui.NewAvatarGroup("team", fluidui.AvatarGroupProps{Label: "Design team", Max: 4, Size: 40}, people...),
		fluidui.NewAvatarGroup("row", fluidui.AvatarGroupProps{Label: "Reviewers", Layout: fluidui.AvatarGroupRow, Size: 40}, people[:3]...))
}
```

## API

### NewAvatarGroup

```go
func NewAvatarGroup(id string, props AvatarGroupProps, members ...AvatarMember) Element
```

NewAvatarGroup composes retained NewAvatar widgets in a flex row and adds a focusable overflow button when members exceed Max. The group exposes a labelled group node, each rendered avatar exposes its member name, and the overflow button is a keyboard-operable button whose accessible label and tooltip list the hidden members and their count.

Generated child IDs are "\<id>::avatar:\<index>" and "\<id>::overflow".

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

AvatarGroupProps configures a horizontal group of avatars. Size defaults to 32 logical pixels and is clamped to \[16, 96]. Align defaults to AlignCenter.

In AvatarGroupStack mode Overlap is the fraction of a member's diameter that is hidden by the next member; zero uses 0.25 (eight pixels at the default size) and the result is clamped to \[0, 0.9]. AvatarGroupRow uses Gap instead, defaulting to four pixels.

Max is the maximum number of circles that are rendered, including the overflow indicator. Zero renders every member. For example, eight members with Max 4 render three avatars and a "+5" indicator.

Label prefixes the group's accessible name; the member count is appended automatically. Ring supplies the separator colour behind overlapping members; nil follows the active theme's background.

### AvatarMember

```go
type AvatarMember struct {
	Name     string
	Fallback string
	Image    *Bitmap
	Fit      ImageFit
}
```

AvatarMember is one person in an AvatarGroup. Name is used for accessible semantics and the overflow indicator's tooltip; when empty, Fallback is used. Image and Fit are forwarded to NewAvatar.

### AvatarGroupLayout

```go
type AvatarGroupLayout uint8
```

AvatarGroupLayout selects how members are arranged.

```go
const (
	// AvatarGroupStack overlaps members from left to right. This is the default.
	AvatarGroupStack AvatarGroupLayout = iota
	// AvatarGroupRow places members side by side with AvatarGroupProps.Gap.
	AvatarGroupRow
)
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatarGroup`, with any name above.
