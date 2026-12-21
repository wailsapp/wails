package setupui

import (
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/internal/setupwizard"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The pages of the build documentation the Platform step links to.
const (
	buildYourOwnURL  = "https://v3.wails.io/guides/build/cross-platform#build-your-own-image"
	dockerDesktopURL = "https://docs.docker.com/get-docker/"
)

// platformIcons are the Windows, Apple and Linux glyphs, size px each.
func (a *App) platformIcons(id string, size, spacing float64) fluidui.Element {
	glyph := func(name, path string) fluidui.Element {
		return custom(id+"-"+name, size, size, func(r *fluidui.Renderer, b fluidui.Rect) {
			drawBitmap(r, b, a.assets.glyph(path, box24, pick(r, gray600, gray400)))
		})
	}
	return fluidui.FlexRow(glyph("windows", windowsPath), glyph("apple", applePath), glyph("linux", linuxPath)).ID(id).Gap(spacing)
}

// dockerIcon is the Docker whale in its rounded square, as the cross-compiler
// pages show it; grey and faded while Docker is not running.
func (a *App) dockerIcon(id string, idle bool) fluidui.Element {
	return custom(id, 64, 64, func(r *fluidui.Renderer, b fluidui.Rect) {
		ink := dockerBlue
		if idle {
			ink = gray500
			r.WithOpacity(0.5, func() {
				r.Fill(b, 16, pick(r, gray200, gray800))
				drawBitmap(r, b.Inset(12), a.assets.glyph(dockerPath, dockerBox, ink))
			})
			return
		}
		r.Fill(b, 16, alpha(blue500, 0.2))
		drawBitmap(r, b.Inset(12), a.assets.glyph(dockerPath, dockerBox, ink))
	})
}

// crossPlatformPage is CrossPlatformPage: ready when the image is already there,
// and otherwise the question.
func (a *App) crossPlatformPage() fluidui.Element {
	ready := fluidui.Computed(a.deps, func(deps []setupwizard.DependencyStatus) bool {
		for _, d := range deps {
			if d.Name == "docker" {
				return d.Installed && d.ImageBuilt
			}
		}
		return false
	})
	notReady := fluidui.Computed(ready, func(r bool) bool { return !r })
	readyView := centred("cross-ready",
		greenCheck("cross-ready-check", 80),
		gap("cross-ready-check-gap", 24),
		a.platformIcons("cross-ready-icons", 32, 16),
		gap("cross-ready-icons-gap", 16),
		title("cross-ready-title", "Cross-platform builds ready!"),
		gap("cross-ready-title-gap", 8),
		subtitle("cross-ready-body", "You can build for Windows, macOS, and Linux from this machine").MaxWidth(fluidui.Px(448)),
		gap("cross-ready-body-gap", 32),
		actions("cross-ready-actions", []fluidui.Element{
			a.backButton("cross-ready-back"),
			button("cross-ready-continue", "Continue", stylePrimary).Do(a.do(a.toMobile)),
		}, none, 0),
	).BindVisible(ready)
	question := centred("cross-question",
		a.platformIcons("cross-icons", 48, 24),
		gap("cross-icons-gap", 32),
		title("cross-title", "Build for multiple platforms?"),
		gap("cross-title-gap", 8),
		subtitle("cross-body", "Wails can compile your app for Windows, macOS, and Linux from a single machine").MaxWidth(fluidui.Px(448)),
		gap("cross-body-gap", 8),
		smallCentred("cross-note", "Requires Docker for cross-compilation"),
		gap("cross-note-gap", 32),
		actions("cross-actions", []fluidui.Element{
			a.backButton("cross-back"),
			button("cross-yes", "Yes, set this up", stylePrimary).Do(a.do(func() { a.navigate(stepDockerOptions) })),
		}, button("cross-skip", "Not right now", styleLink).Do(a.do(a.toMobile)), 8),
	).BindVisible(notReady)
	return fluidui.FlexColumn(readyView, question).ID("cross-platform").Fill()
}

// toMobile loads the defaults and goes on to the Mobile step, as every way off
// the Platform step does.
func (a *App) toMobile() {
	a.loadDefaults()
	a.navigate(stepMobileOptions)
}

// loadDefaults reads the saved defaults for the Projects and Templates steps.
func (a *App) loadDefaults() {
	defaults, err := a.backend.Defaults()
	if err != nil {
		return
	}
	a.defaults.Set(defaults)
	a.useInterfaces.Set(defaults.Project.UseInterfaces)
}

// dockerOptionsPage is DockerOptionsPage.
func (a *App) dockerOptionsPage() fluidui.Element {
	return centred("docker-options",
		a.dockerIcon("docker-options-icon", false),
		gap("docker-options-icon-gap", 24),
		heading("docker-options-title", "Set up cross-compiler", 20),
		gap("docker-options-title-gap", 8),
		subtitle("docker-options-body", "Choose how to get the Docker cross-compilation image").MaxWidth(fluidui.Px(384)),
		gap("docker-options-body-gap", 32),
		fluidui.FlexColumn(
			iconButton("docker-download", "Download official image", stylePrimary, icon(lucide.Download), nil).Height(fluidui.Px(44)).Fluid().
				Do(a.do(func() { a.navigate(stepSDKLicense) })),
			iconButton("docker-build-own", "Build your own image", styleBack, icon(lucide.CodeXml), icon(lucide.ExternalLink)).Height(fluidui.Px(44)).Fluid().
				Do(a.do(func() { a.open(buildYourOwnURL) })),
		).ID("docker-options-choices").Gap(12).Width(fluidui.Px(320)),
		gap("docker-options-choices-gap", 24),
		fluidui.FlexColumn(
			a.backButton("docker-options-back"),
			button("docker-options-skip", "Skip for now", styleLink).Do(a.do(a.toMobile)),
		).ID("docker-options-nav").Gap(8).Align(fluidui.AlignCenter),
	)
}

// licenseState is the Apple SDK licence page's checkbox.
type licenseState struct {
	agreed *fluidui.Property[bool]
}

// sdkLicensePage is SDKLicensePage: Apple's licence, which the cross-compilation
// image needs accepted.
func (a *App) sdkLicensePage() fluidui.Element {
	document := fluidui.Element(fluidui.Text("The licence could not be shown.").ID("sdk-license-error").Muted())
	if viewer, err := fluidui.NewPDFViewerFromBytes("sdk-license-pdf", setupwizard.AppleLicensePDF(), fluidui.PDFViewerProps{
		Label: "Apple Xcode and SDK License Agreement", FitWidth: true,
	}); err == nil {
		// The web shows the licence in an iframe with toolbar=0 and navpanes=0: the
		// page alone. Hide the viewer's toolbar, page rail and status line.
		root := viewer.Element
		hidden := fluidui.NewProperty(false)
		if len(root.Children) == 3 {
			root.Children[0] = root.Children[0].BindVisible(hidden)
			root.Children[2] = root.Children[2].BindVisible(hidden)
			if body := root.Children[1]; len(body.Children) == 2 {
				body.Children[0] = body.Children[0].BindVisible(hidden)
			}
		}
		if root.Widget.Flex != nil {
			root.Widget.Flex.Padding = fluidui.Edges{}
			root.Widget.Flex.Gap = 0
		}
		document = root.Fill()
	}
	agreed := a.license.agreed
	check := fluidui.FlexRow(
		fluidui.Checkbox().ID("sdk-license-checkbox").BindChecked(agreed),
		fluidui.Text("I agree to Apple's Xcode and SDK License Agreement").ID("sdk-license-label").FontSize(14).Muted(),
	).ID("sdk-license-agree").Gap(8).Align(fluidui.AlignCenter)
	return centred("sdk-license",
		heading("sdk-license-title", "Apple SDK License Agreement", 18),
		gap("sdk-license-title-gap", 4),
		fluidui.Text("Cross-platform builds for macOS require the Apple SDK. Please review and accept the licence terms.").ID("sdk-license-body").
			FontSize(14).Muted().TextAlign(fluidui.TextAlignCenter).MaxWidth(fluidui.Px(448)),
		gap("sdk-license-body-gap", 16),
		fluidui.FlexColumn(document).ID("sdk-license-document").Width(fluidui.Px(672)).MaxWidth(fluidui.Percent(100)).Height(fluidui.Px(288)).
			Radius(8).Border(1, fluidui.Solid(fluidui.ColorBorder)).Background(fluidui.Solid(white)).ClipContent(),
		gap("sdk-license-document-gap", 16),
		check,
		gap("sdk-license-agree-gap", 20),
		actions("sdk-license-actions", []fluidui.Element{
			a.backButton("sdk-license-back"),
			a.agreeButton(agreed),
		}, button("sdk-license-skip", "Skip for now", styleLink).Do(a.do(a.toMobile)), 8),
	)
}

// agreeButton is the licence page's Continue: red once agreed, grey before.
func (a *App) agreeButton(agreed *fluidui.Property[bool]) fluidui.Element {
	b := fluidui.Button("Continue").ID("sdk-license-continue").Width(fluidui.Px(textWidth("Continue", 14, 500) + 42)).Height(fluidui.Px(40)).BindEnabled(agreed).Do(a.do(func() {
		a.docker.Set(a.backend.Docker())
		a.navigate(stepDockerSetup)
	}))
	b.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		fill, ink := gray200, gray400
		if !s.Disabled {
			fill, ink = red500, white
			if s.Hovered {
				fill = red600
			}
		}
		r.Fill(w.Bounds, 8, fill)
		r.Text(w.Bounds, w.Text, 14, 500, ink, true)
		return true
	}
	return b
}

// The cross-compiler's states, as DockerSetupPage tells them apart.
const (
	dockerMissing = "missing"
	dockerStopped = "stopped"
	dockerPulling = "pulling"
	dockerFailed  = "failed"
	dockerBuilt   = "built"
	dockerReady   = "ready"
)

func (a *App) dockerState(d setupwizard.DockerStatus, building bool) string {
	switch {
	case !d.Installed:
		return dockerMissing
	case !d.Running:
		return dockerStopped
	case building || d.PullStatus == "pulling":
		return dockerPulling
	case d.PullStatus == "error":
		return dockerFailed
	case d.ImageBuilt:
		return dockerBuilt
	}
	return dockerReady
}

// dockerSetupPage is DockerSetupPage, one view per state of Docker.
func (a *App) dockerSetupPage() fluidui.Element {
	state := fluidui.Computed2(a.docker, a.buildingImage, a.dockerState)
	is := func(s string) fluidui.Ref[bool] {
		return fluidui.Computed(state, func(v string) bool { return v == s })
	}
	skip := func(id, label string) fluidui.Element {
		return button(id, label, styleLink).Do(a.do(a.toMobile))
	}
	checkAgain := a.do(func() { a.docker.Set(a.backend.Docker()) })

	missing := centred("docker-missing",
		a.dockerIcon("docker-missing-icon", false),
		gap("docker-missing-icon-gap", 24),
		heading("docker-missing-title", "Install Docker", 20),
		gap("docker-missing-title-gap", 8),
		subtitle("docker-missing-body", "Cross-platform builds require Docker Desktop").MaxWidth(fluidui.Px(384)),
		gap("docker-missing-body-gap", 24),
		iconButton("docker-desktop", "Download Docker Desktop", styleSolidBlue, nil, icon(lucide.ExternalLink)).
			Do(a.do(func() { a.open(dockerDesktopURL) })),
		gap("docker-desktop-gap", 16),
		smallCentred("docker-missing-note", "After installing, come back and we'll continue setting up. Some platforms may require a reboot.").MaxWidth(fluidui.Px(320)),
		gap("docker-missing-note-gap", 24),
		actions("docker-missing-actions", []fluidui.Element{
			a.backButton("docker-missing-back"),
			sized("docker-missing-check", "Check Again", styleSoft, 20, 32).Do(checkAgain),
		}, skip("docker-missing-skip", "Skip for now"), 6),
	).BindVisible(is(dockerMissing))

	stopped := centred("docker-stopped",
		a.dockerIcon("docker-stopped-icon", true),
		gap("docker-stopped-icon-gap", 24),
		heading("docker-stopped-title", "Start Docker", 20),
		gap("docker-stopped-title-gap", 8),
		subtitle("docker-stopped-body", "Please start Docker Desktop to continue").MaxWidth(fluidui.Px(384)),
		gap("docker-stopped-body-gap", 32),
		actions("docker-stopped-actions", []fluidui.Element{
			a.backButton("docker-stopped-back"),
			button("docker-stopped-check", "Check Again", stylePrimary).Do(checkAgain),
		}, skip("docker-stopped-skip", "Skip for now"), 6),
	).BindVisible(is(dockerStopped))

	progress := fluidui.Computed(a.docker, func(d setupwizard.DockerStatus) float64 { return float64(d.PullProgress) / 100 })
	stageText := fluidui.Computed(a.docker, func(d setupwizard.DockerStatus) string {
		if d.PullMessage == "" {
			return "Connecting"
		}
		return d.PullMessage
	})
	pulling := centred("docker-pulling",
		a.dockerIcon("docker-pulling-icon", false),
		gap("docker-pulling-icon-gap", 24),
		heading("docker-pulling-title", "Downloading cross-compiler image", 20),
		gap("docker-pulling-title-gap", 8),
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Text("").ID("docker-pulling-stage").BindText(stageText).FontSize(14).Muted().Grow(1),
				text("docker-pulling-percent", a.docker, func(d setupwizard.DockerStatus) string { return strconv.Itoa(d.PullProgress) + "%" }).FontSize(14).Muted(),
			).ID("docker-pulling-labels"),
			custom("docker-pulling-bar", 256, 8, func(r *fluidui.Renderer, b fluidui.Rect) {
				r.Fill(b, 4, pick(r, gray200, gray700))
				b.W *= progress.Get()
				r.Fill(b, 4, blue500)
			}),
		).ID("docker-pulling-progress").Gap(4).Width(fluidui.Px(256)),
		gap("docker-pulling-progress-gap", 16),
		smallCentred("docker-pulling-note", "This may take several minutes"),
		gap("docker-pulling-note-gap", 32),
		button("docker-background", "Continue in background", stylePrimary).Do(a.do(a.continueInBackground)),
	).BindVisible(is(dockerPulling))

	failed := a.dockerFailedView(is(dockerFailed))

	built := centred("docker-built",
		badge("docker-built-check", 64, 32, 16, fixed(alpha(green500, 0.2)), lucide.Check, fixed(green500), 2.5),
		gap("docker-built-check-gap", 24),
		heading("docker-built-title", "Cross-platform builds ready!", 20),
		gap("docker-built-title-gap", 8),
		subtitle("docker-built-body", "You can now build for Windows, macOS, and Linux").MaxWidth(fluidui.Px(384)),
		gap("docker-built-body-gap", 32),
		actions("docker-built-actions", []fluidui.Element{
			a.backButton("docker-built-back"),
			button("docker-built-continue", "Continue", stylePrimary).Do(a.do(a.continueInBackground)),
		}, none, 0),
	).BindVisible(is(dockerBuilt))

	ready := centred("docker-ready",
		a.dockerIcon("docker-ready-icon", false),
		gap("docker-ready-icon-gap", 24),
		heading("docker-ready-title", "Docker is ready!", 20),
		gap("docker-ready-title-gap", 8),
		subtitle("docker-ready-body", "Download the cross-compilation image to enable building for all platforms").MaxWidth(fluidui.Px(384)),
		gap("docker-ready-body-gap", 8),
		smallCentred("docker-ready-note", "This will download ~800MB and may take several minutes"),
		gap("docker-ready-note-gap", 32),
		actions("docker-ready-actions", []fluidui.Element{
			a.backButton("docker-ready-back"),
			button("docker-ready-download", "Download Image", styleSolidBlue).Do(a.do(a.buildImage)),
		}, skip("docker-ready-skip", "Skip, I'll do it later"), 8),
	).BindVisible(is(dockerReady))

	return fluidui.FlexColumn(missing, stopped, pulling, failed, built, ready).ID("docker-setup").Fill()
}

// dockerFailedView is DockerBuildError, with its logs.
func (a *App) dockerFailedView(visible fluidui.Ref[bool]) fluidui.Element {
	notLogs := fluidui.Computed(a.showLogs, func(v bool) bool { return !v })
	summary := centred("docker-failed-summary",
		badge("docker-failed-icon", 64, 32, 16, fixed(alpha(amber500, 0.2)), lucide.TriangleAlert, fixed(amber500), 2),
		gap("docker-failed-icon-gap", 24),
		heading("docker-failed-title", "Build failed", 20),
		gap("docker-failed-title-gap", 8),
		fluidui.Text("Check your internet connection and try again, or download the SDK manually.").ID("docker-failed-body").
			FontSize(14).Muted().TextAlign(fluidui.TextAlignCenter).MaxWidth(fluidui.Px(384)),
		gap("docker-failed-body-gap", 8),
		button("docker-failed-logs", "View logs", styleTextBlue).Do(a.do(func() {
			if a.logs.Get() == "" {
				a.logs.Set(a.backend.DockerLogs())
			}
			a.showLogs.Set(true)
		})),
		gap("docker-failed-logs-gap", 24),
		actions("docker-failed-actions", []fluidui.Element{
			button("docker-failed-retry", "Try again", styleSolidBlue).Height(fluidui.Px(40)).Do(a.do(a.buildImage)),
			button("docker-failed-own", "Build your own", stylePrimary).Height(fluidui.Px(40)).Do(a.do(func() { a.open(buildYourOwnURL) })),
		}, button("docker-failed-skip", "Skip for now", styleLink).Do(a.do(a.toMobile)), 12),
	).BindVisible(notLogs)
	logs := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("Build Logs").ID("docker-logs-title").FontSize(18).Weight(600).Grow(1),
			button("docker-logs-back", "Back", styleLink).OnClick(func() { a.showLogs.Set(false) }),
		).ID("docker-logs-head").Align(fluidui.AlignCenter),
		fluidui.ScrollArea(
			text("docker-logs-text", a.logs, func(s string) string {
				if s == "" {
					return "No logs available"
				}
				return s
			}).FontSize(12).WithFontFamily(fluidui.MonospaceFont).Color(gray100).Fluid(),
		).ID("docker-logs-scroll").Height(fluidui.Px(384)).Fluid().Padding(16).Radius(8).Background(fluidui.Solid(gray900)),
	).ID("docker-logs").Gap(16).Justify(fluidui.JustifyCenter).Fill().Padding(0, 40).BindVisible(a.showLogs)
	return fluidui.FlexColumn(summary, logs).ID("docker-failed").Fill().BindVisible(visible)
}

// buildImage starts the image's download and follows it, as
// handleDockerBuildImage does.
func (a *App) buildImage() {
	a.buildingImage.Set(true)
	a.showLogs.Set(false)
	a.logs.Set("")
	a.backend.StartDockerPull()
	go a.followPull()
}

// followPull follows the download until it ends, in place of the web's event
// stream, and shows the toast when it finishes away from the Docker page.
func (a *App) followPull() {
	for {
		status := a.backend.DockerProgress()
		// A finished download is a built image: publish both at once, or the
		// page shows "Download Image" for a moment and a click starts it again.
		if status.PullStatus == "complete" {
			status.ImageBuilt = true
		}
		a.docker.Set(status)
		if status.PullStatus != "pulling" && status.PullStatus != "" {
			a.buildingImage.Set(false)
			if status.PullStatus == "complete" {
				if a.step.Get() != stepDockerSetup {
					a.dockerToast.Set(true)
					time.AfterFunc(3*time.Second, func() { a.dockerToast.Set(false) })
				}
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// continueInBackground leaves the download running and goes on, as
// handleDockerContinueBackground does.
func (a *App) continueInBackground() {
	if a.buildingImage.Get() || a.docker.Get().PullStatus == "pulling" {
		a.background.Set(true)
	}
	a.toMobile()
}
