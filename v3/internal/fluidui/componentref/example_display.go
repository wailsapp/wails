package componentref

import (
	"image"
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func textExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewText("Text wraps at the width it is given, and a single line is only as wide as itself.", fluidui.TextProps{}),
		fluidui.NewText("Heavier and larger", fluidui.TextProps{Size: 20, Weight: 700}),
		// Truncate keeps one line and ends it with an ellipsis where the width runs out.
		fluidui.NewText("Quarterly planning notes, revised after the review with the whole design and platform teams", fluidui.TextProps{Truncate: true}).
			WithWidth(fluidui.Px(320)))
}

func typographyExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewTypography("Project FluidUI", fluidui.TypographyProps{Style: fluidui.Heading1}),
		fluidui.NewTypography("Getting started", fluidui.TypographyProps{Style: fluidui.Heading3}),
		fluidui.NewTypography("Build a desktop app with one codebase and a native look.", fluidui.TypographyProps{Style: fluidui.Lead}),
		fluidui.NewTypography("Typography picks the size, weight and colour for a role, so a page keeps one rhythm.", fluidui.TypographyProps{}),
		fluidui.NewTypography("Simplicity is the ultimate sophistication.", fluidui.TypographyProps{Style: fluidui.Blockquote}),
		fluidui.NewTypography("Last edited two days ago", fluidui.TypographyProps{Style: fluidui.MutedText}))
}

func badgeExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Default", fluidui.Default),
			fluidui.NewBadge("Secondary", fluidui.Secondary),
			fluidui.NewBadge("Outline", fluidui.Outline),
			fluidui.NewBadge("Destructive", fluidui.Destructive)),
		// A tone colours a badge by what it means, in light and dark themes alike.
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Shipped", fluidui.Secondary).Tone(fluidui.ToneSuccess),
			fluidui.NewBadge("In review", fluidui.Secondary).Tone(fluidui.ToneWarning),
			fluidui.NewBadge("Beta", fluidui.Secondary).Tone(fluidui.TonePurple)))
}

func avatarExample() fluidui.Element {
	// Without a picture an avatar shows its fallback, usually initials.
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "MK"}).WithWidth(fluidui.Px(32)).WithHeight(fluidui.Px(32)),
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "AL"}).WithWidth(fluidui.Px(40)).WithHeight(fluidui.Px(40)),
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "JR"}).WithWidth(fluidui.Px(56)).WithHeight(fluidui.Px(56)))
}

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

func kbdExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Save", fluidui.TextProps{}),
			fluidui.NewKbd("Ctrl"), fluidui.NewKbd("S")).ID("save"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Command palette", fluidui.TextProps{}),
			fluidui.NewKbd("⌘").ID("cmd"), fluidui.NewKbd("⇧"), fluidui.NewKbd("P")))
}

func iconExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 20, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon(lucide.Search, fluidui.IconOptions{}),
		// With no colour an icon follows the theme's foreground.
		fluidui.NewIcon(lucide.Heart, fluidui.IconOptions{Color: color.NRGBA{R: 225, G: 29, B: 72, A: 255}}),
		fluidui.NewIcon(lucide.Settings, fluidui.IconOptions{StrokeWidth: 1}).ID("settings"),
		fluidui.NewIcon(lucide.Star, fluidui.IconOptions{}).WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)))
}

func imageExample() fluidui.Element {
	// Any image.Image becomes a Bitmap. fluidui.LoadBitmap reads one from a file, and
	// ImageProps.Source loads one in the background by path or data:image URL.
	canvas := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := range 180 {
		for x := range 320 {
			canvas.Set(x, y, color.NRGBA{R: uint8(40 + x/3), G: uint8(90 + y/2), B: 200, A: 255})
		}
	}
	photo, _ := fluidui.NewBitmap(canvas)
	// An SVG draws as a vector, so it stays sharp at any size.
	tick, _ := fluidui.DecodeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48">
		<circle cx="24" cy="24" r="22" fill="#6d4aff"/>
		<path d="M14 25l7 7 13-15" fill="none" stroke="#fff" stroke-width="4"/>
	</svg>`))
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(240)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(135)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: tick, Fit: fluidui.ImageContain}).
			WithWidth(fluidui.Px(72)).WithHeight(fluidui.Px(72)))
}

func separatorExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(320)},
		fluidui.NewTypography("Wails", fluidui.TypographyProps{Style: fluidui.Heading4}).ID("name"),
		fluidui.NewText("Desktop apps in Go.", fluidui.TextProps{}),
		fluidui.NewSeparator().WithHeight(fluidui.Px(1)),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(20)},
			fluidui.NewText("Docs", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Source", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Blog", fluidui.TextProps{})))
}

func skeletonExample() fluidui.Element {
	// A skeleton holds the place of content that is still loading.
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSkeleton().ID("avatar").WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
			fluidui.NewSkeleton().WithWidth(fluidui.Px(260)).WithHeight(fluidui.Px(16)),
			fluidui.NewSkeleton().WithWidth(fluidui.Px(190)).WithHeight(fluidui.Px(16))))
}

func spinnerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSpinner().WithWidth(fluidui.Px(24)).WithHeight(fluidui.Px(24)),
		fluidui.NewText("Syncing your library…", fluidui.TextProps{}))
}

func progressExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewText("Uploading photos, 60%", fluidui.TextProps{}),
		fluidui.NewProgress(0.6),
		fluidui.NewText("Backup complete", fluidui.TextProps{}),
		fluidui.NewProgress(1))
}

func statusDotExample() fluidui.Element {
	dot := func(id string, props fluidui.StatusDotProps, label string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewStatusDot(props).ID(id), fluidui.NewText(label, fluidui.TextProps{}).ID(id+"-label")).ID(id + "-row")
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10},
		dot("running", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}, "Build running"),
		dot("passed", fluidui.StatusDotProps{Tone: fluidui.ToneSuccess, Label: "Passed"}, "Tests passed"),
		dot("failed", fluidui.StatusDotProps{Tone: fluidui.ToneDestructive, Label: "Failed"}, "Deploy failed"),
		dot("offline", fluidui.StatusDotProps{Tone: fluidui.ToneMuted, Label: "Offline"}, "Agent offline"))
}

func alertExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewAlert("Changes saved", fluidui.AlertProps{Description: "Your profile is up to date.", Icon: "info"}),
		fluidui.NewAlert("Could not connect", fluidui.AlertProps{
			Description: "Check your network and try again.", Icon: "info", Variant: fluidui.Destructive}))
}

func notificationExample() fluidui.Element {
	status := fluidui.NewText("Nothing dismissed yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Update ready", Description: "Restart to finish installing version 3.2.",
			Severity:  fluidui.ToneInfo,
			OnDismiss: func() { status.Widget.Text = "Dismissed" }}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Upload finished", Description: "12 photos were added to Holiday.", Severity: fluidui.ToneSuccess}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Storage almost full", Description: "You have used 95% of your space.", Severity: fluidui.ToneWarning}),
		status)
}

func emptyExample() fluidui.Element {
	status := fluidui.NewText("", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewEmpty("No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "folder"}),
		fluidui.NewButton("Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}),
		status)
}

func cardExample() fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{
		Title: "Team plan", Description: "Everything your team needs to ship.",
		Actions: []fluidui.Element{fluidui.NewBadge("Popular", fluidui.Secondary)}},
		fluidui.NewText("$24 per seat each month", fluidui.TextProps{Weight: 600}),
		fluidui.NewText("Up to 20 seats, 100 GB of shared storage.", fluidui.TextProps{}),
		fluidui.NewButton("Choose plan", fluidui.ButtonProps{})).ID("plan").
		WithWidth(fluidui.Px(380))
}

func itemExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(420)},
		fluidui.NewItem("Documentation", fluidui.ItemProps{Description: "Guides and the API reference.", Icon: "info", Variant: fluidui.Outline}),
		fluidui.NewItem("Release notes", fluidui.ItemProps{Description: "What changed in version 3.2."}))
}

func aspectRatioExample() fluidui.Element {
	// The box is 16:9 whatever its width, so a picture placed in it never jumps.
	return fluidui.NewAspectRatio(16.0/9,
		fluidui.NewCard(fluidui.CardProps{},
			fluidui.NewTypography("16 : 9", fluidui.TypographyProps{Style: fluidui.Heading2})).ID("poster").Fill()).ID("video").
		WithWidth(fluidui.Px(320))
}

func customExample() fluidui.Element {
	// meter is a bar filled to share, from 0 to 1, painted by hand.
	meter := func(share float64) fluidui.Element {
		return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Fill(b, 4, r.Theme.Muted)
			r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
		}).Height(fluidui.Px(8))
	}
	row := func(label string, share float64) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6},
			fluidui.NewText(label, fluidui.TextProps{}), meter(share))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(320)},
		row("Storage, 72% used", .72), row("Memory, 35% used", .35), row("Battery, 90% left", .9))
}
