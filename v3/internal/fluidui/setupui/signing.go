package setupui

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/setupwizard"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// signingDocs is the Wails code-signing guide.
const signingDocs = "https://v3.wails.io/guides/build/signing"

// tools is SigningStep's TOOL_INFO: how to get each signing tool, per host.
var tools = map[string]struct {
	label, desc, link string
	install           map[string]string
}{
	"gpg": {"GnuPG (gpg)", "Signs Linux releases, packages and checksums.", signingDocs + "/#linux-package-signing", map[string]string{
		"darwin": "brew install gnupg", "linux": "sudo apt install gnupg   # or: sudo dnf install gnupg2", "windows": "winget install GnuPG.Gpg4win"}},
	"openssl": {"OpenSSL", "Needed to generate a self-signed test certificate.", signingDocs + "/#windows-code-signing", map[string]string{
		"darwin": "brew install openssl", "linux": "sudo apt install openssl", "windows": "winget install ShiningLight.OpenSSL.Light"}},
	"signtool": {"signtool (Windows SDK)", "Required on Windows for certificate-store/provider identities, MSI packages and legacy RC2 PFX exports.", signingDocs + "/#windows-code-signing", map[string]string{
		"windows": "winget install Microsoft.WindowsSDK"}},
}

var platformNames = map[string]string{"darwin": "macOS", "windows": "Windows", "linux": "Linux"}

// signingState is SigningStep's state. The form's fields are properties of
// their own, gathered into a SigningDefaults when it is saved.
type signingState struct {
	a    *App
	host string

	mu     sync.Mutex
	config setupwizard.SigningDefaults

	status     *fluidui.Property[setupwizard.SigningStatus]
	loading    *fluidui.Property[bool]
	loadError  *fluidui.Property[string]
	saveError  *fluidui.Property[string]
	rechecking *fluidui.Property[bool]
	platform   *fluidui.Property[string]
	view       *fluidui.Property[string] // status, identity or notarize

	identity, teamID, p12, apiKeyID, apiIssuer, apiKeyPath *fluidui.Property[string]
	certPath, thumbprint, timestamp                        *fluidui.Property[string]
	gpgKeyID, gpgKeyPath                                   *fluidui.Property[string]

	// Notarization, in a terminal window of its own.
	profile, appleID, command, notarizeError *fluidui.Property[string]
	starting, cancelling                     *fluidui.Property[bool]
	// attempt numbers each Terminal window; Cancel and a new Save move it on,
	// so a poll for an earlier window never changes the current one's state.
	attempt atomic.Uint64
	// pollMu makes a poll's "is this still my attempt?" and its change to the
	// waiting page one step, against Cancel and a new Save.
	pollMu sync.Mutex

	// A key configured by ID with no file: its export.
	exportState, exportError, exportPass *fluidui.Property[string]
	exported                             string     // the key last tried automatically, under mu
	exportMu                             sync.Mutex // one GPG export at a time

	// A new GPG key.
	gpgOpen                          *fluidui.Property[bool]
	gpgCancelled                     *fluidui.Property[bool] // Cancel closes the form even when it opened by itself
	gpgName, gpgEmail, gpgPass       *fluidui.Property[string]
	gpgCreating                      *fluidui.Property[bool]
	gpgError, gpgDoneID, gpgDonePath *fluidui.Property[string]

	// A self-signed Windows certificate.
	certOpen            *fluidui.Property[bool]
	certName, certPass  *fluidui.Property[string]
	certCreating        *fluidui.Property[bool]
	certError, certDone *fluidui.Property[string]
}

func newSigningState(a *App) *signingState {
	s := func(v string) *fluidui.Property[string] { return fluidui.NewProperty(v) }
	b := func(v bool) *fluidui.Property[bool] { return fluidui.NewProperty(v) }
	host := a.system.Get().OS
	if host == "" {
		host = "linux"
	}
	st := &signingState{a: a, host: host,
		status: fluidui.NewProperty(setupwizard.SigningStatus{}), loading: b(true), loadError: s(""), saveError: s(""), rechecking: b(false),
		platform: s("darwin"), view: s("status"),
		identity: s(""), teamID: s(""), p12: s(""), apiKeyID: s(""), apiIssuer: s(""), apiKeyPath: s(""),
		certPath: s(""), thumbprint: s(""), timestamp: s(""), gpgKeyID: s(""), gpgKeyPath: s(""),
		profile: s("wails-notary"), appleID: s(""), command: s(""), notarizeError: s(""), starting: b(false), cancelling: b(false),
		exportState: s(""), exportError: s(""), exportPass: s(""),
		gpgOpen: b(false), gpgCancelled: b(false), gpgName: s(""), gpgEmail: s(""), gpgPass: s(""), gpgCreating: b(false), gpgError: s(""), gpgDoneID: s(""), gpgDonePath: s(""),
		certOpen: b(false), certName: s(""), certPass: s(""), certCreating: b(false), certError: s(""), certDone: s(""),
	}
	// The web wizard exports a key configured by ID only when its notice mounts,
	// which is on the Linux form: never from the status page or another tab.
	st.platform.Watch(func(string) { go st.autoExport() })
	st.view.Watch(func(string) { go st.autoExport() })
	return st
}

// arrive starts the step afresh, as mounting SigningStep does.
func (s *signingState) arrive() {
	s.gpgCancelled.Set(false)
	s.platform.Set("darwin")
	s.view.Set("status")
	s.loading.Set(true)
	go s.load()
}

// load reads the signing status and configuration (loadData).
func (s *signingState) load() {
	s.loadError.Set("")
	status := s.a.backend.SigningStatus()
	config, err := s.a.backend.Signing()
	if err != nil {
		s.loadError.Set("Failed to load signing configuration. Please try again.")
		s.loading.Set(false)
		return
	}
	// s.host is set once, from the state New read: builders and tabs read it.
	state := s.a.backend.State()
	if s.gpgName.Get() == "" {
		s.gpgName.Set(state.System.GitName)
	}
	if s.gpgEmail.Get() == "" {
		s.gpgEmail.Set(state.System.GitEmail)
	}
	s.setConfig(config)
	s.status.Set(status)
	s.loading.Set(false)
	s.autoExport()
}

// autoExport tries once, without a passphrase, to export the selected key when
// it has no file, as GPGExportNotice does when it appears on the Linux form.
func (s *signingState) autoExport() {
	if s.platform.Get() != "linux" || s.view.Get() != "identity" {
		return
	}
	id := s.gpgKeyID.Get()
	if id == "" || s.gpgKeyPath.Get() != "" || !hasKey(s.status.Get(), id) {
		return
	}
	s.mu.Lock()
	tried := s.exported == id
	s.exported = id
	s.mu.Unlock()
	if !tried {
		s.export(id, "")
	}
}

func hasKey(status setupwizard.SigningStatus, id string) bool {
	for _, k := range status.Linux.GPGKeys {
		if k.KeyID == id {
			return true
		}
	}
	return false
}

// setConfig shows a configuration in the form's fields.
func (s *signingState) setConfig(c setupwizard.SigningDefaults) {
	s.mu.Lock()
	s.config = c
	s.mu.Unlock()
	s.identity.Set(c.Darwin.Identity)
	s.teamID.Set(c.Darwin.TeamID)
	s.p12.Set(c.Darwin.P12Path)
	s.apiKeyID.Set(c.Darwin.APIKeyID)
	s.apiIssuer.Set(c.Darwin.APIIssuerID)
	s.apiKeyPath.Set(c.Darwin.APIKeyPath)
	s.certPath.Set(c.Windows.CertificatePath)
	s.thumbprint.Set(c.Windows.Thumbprint)
	s.timestamp.Set(c.Windows.TimestampServer)
	s.gpgKeyID.Set(c.Linux.GPGKeyID)
	s.gpgKeyPath.Set(c.Linux.GPGKeyPath)
	if c.Darwin.KeychainProfile != "" {
		s.profile.Set(c.Darwin.KeychainProfile)
	}
}

// gather is the configuration the form shows, over the one loaded.
func (s *signingState) gather() setupwizard.SigningDefaults {
	s.mu.Lock()
	c := s.config
	s.mu.Unlock()
	c.Darwin.Identity, c.Darwin.TeamID, c.Darwin.P12Path = s.identity.Get(), s.teamID.Get(), s.p12.Get()
	c.Darwin.APIKeyID, c.Darwin.APIIssuerID, c.Darwin.APIKeyPath = s.apiKeyID.Get(), s.apiIssuer.Get(), s.apiKeyPath.Get()
	c.Windows.CertificatePath, c.Windows.Thumbprint, c.Windows.TimestampServer = s.certPath.Get(), s.thumbprint.Get(), s.timestamp.Get()
	c.Linux.GPGKeyID, c.Linux.GPGKeyPath = s.gpgKeyID.Get(), s.gpgKeyPath.Get()
	return c
}

var teamIDPattern = regexp.MustCompile(`\(([A-Z0-9]+)\)$`)

func extractTeamID(identity string) string {
	if m := teamIDPattern.FindStringSubmatch(identity); m != nil {
		return m[1]
	}
	return ""
}

// selectIdentity chooses a macOS identity, taking its Team ID from its name and
// keeping one typed by hand (selectSigningIdentity).
func (s *signingState) selectIdentity(identity string) {
	derived := extractTeamID(identity)
	previous := extractTeamID(s.identity.Get())
	manual := ""
	if s.teamID.Get() != previous {
		manual = s.teamID.Get()
	}
	s.identity.Set(identity)
	if derived != "" {
		s.teamID.Set(derived)
	} else {
		s.teamID.Set(manual)
	}
}

// configure opens the form, choosing the keychain's first identity on a Mac when
// none is saved (enterConfigMode).
func (s *signingState) configure() {
	status := s.status.Get()
	if s.platform.Get() == "darwin" && s.identity.Get() == "" && len(status.Darwin.Identities) > 0 {
		s.selectIdentity(status.Darwin.Identities[0])
	}
	s.view.Set("identity")
}

// save saves the form (handleSave), and reports whether it could.
func (s *signingState) save() bool {
	s.saveError.Set("")
	if err := s.a.backend.SaveSigning(s.gather()); err != nil {
		s.saveError.Set("Failed to save configuration. Please try again.")
		return false
	}
	return true
}

// signingPage is SigningStep.
func (a *App) signingPage() fluidui.Element {
	s := a.signing
	configured := fluidui.Computed(s.status, func(st setupwizard.SigningStatus) int {
		n := 0
		for _, ok := range []bool{st.Darwin.HasIdentity, st.Windows.HasCertificate, st.Linux.HasGPGKey} {
			if ok {
				n++
			}
		}
		return n
	})
	sub := subtitle("signing-sub", "").BindText(fluidui.Computed(configured, func(n int) string {
		if n > 0 {
			return fmt.Sprintf("%d of 3 platforms configured", n)
		}
		return "Sign your apps for distribution"
	}))
	loaded := fluidui.Computed2(s.loading, s.loadError, func(loading bool, err string) bool { return !loading && err == "" })
	failed := fluidui.Computed2(s.loading, s.loadError, func(loading bool, err string) bool { return !loading && err != "" })

	recheck := iconButton("signing-recheck", "Recheck installed tools", styleLink, icon(lucide.RefreshCw), nil).
		BindText(fluidui.Computed(s.rechecking, func(r bool) string {
			if r {
				return "Rechecking…"
			}
			return "Recheck installed tools"
		})).BindEnabled(fluidui.Computed(s.rechecking, func(r bool) bool { return !r })).WithTooltip("Re-detect installed signing tools").
		Do(a.do(func() {
			s.rechecking.Set(true)
			s.load()
			s.rechecking.Set(false)
		}))
	tabs := fluidui.FlexRow(
		a.platformTab("darwin", applePath), a.platformTab("windows", windowsPath), a.platformTab("linux", tabLinuxPath),
	).ID("signing-tabs").Gap(8)
	inView := func(view string) fluidui.Ref[bool] {
		return fluidui.Computed(s.view, func(v string) bool { return v == view })
	}
	body := fluidui.FlexColumn(
		fluidui.FlexRow(spacer("signing-recheck-space"), recheck).ID("signing-recheck-row"),
		gap("signing-recheck-gap", 8),
		tabs,
		gap("signing-tabs-gap", 24),
		a.signingStatusView().BindVisible(inView("status")),
		a.signingForm().BindVisible(inView("identity")),
		a.notarizationView().BindVisible(inView("notarize")),
	).ID("signing-main").Width(fluidui.Px(512)).MaxWidth(fluidui.Percent(100)).AlignSelf(fluidui.AlignCenter).BindVisible(loaded)
	loadingView := fluidui.FlexColumn(spinner("signing-spinner", 32, 2)).ID("signing-loading").Height(fluidui.Px(192)).Align(fluidui.AlignCenter).Justify(fluidui.JustifyCenter).Fluid().BindVisible(s.loading)
	errorView := fluidui.FlexColumn(
		fluidui.Text("").ID("signing-error-text").BindText(s.loadError).FontSize(14).Tone(fluidui.ToneDestructive),
		button("signing-retry", "Retry", styleSolidRed).Do(a.do(func() {
			s.loading.Set(true)
			s.load()
		})),
	).ID("signing-error").Gap(16).Height(fluidui.Px(192)).Align(fluidui.AlignCenter).Justify(fluidui.JustifyCenter).Fluid().BindVisible(failed)

	next := a.do(func() { a.navigate(stepLanguageSelect) })
	footer := actions("signing-actions", []fluidui.Element{
		a.backButton("signing-back"),
		button("signing-continue", "Continue", stylePrimary).Do(next),
	}, button("signing-later", "Set up later", styleLink).Do(next), 6)
	return a.pageTemplate("signing", "Code Signing", sub,
		fluidui.FlexColumn(loadingView, errorView, body).ID("signing-content"),
		fluidui.FlexColumn(footer).ID("signing-footer-box").BindVisible(inView("status")),
	)
}

// platformTab is PlatformTab: the platform's glyph and name, and a green dot
// when it is configured.
func (a *App) platformTab(platform, glyph string) fluidui.Element {
	s := a.signing
	label := platformNames[platform]
	b := fluidui.Button(label).ID("signing-tab-" + platform).Height(fluidui.Px(44)).Grow(1).OnClick(func() {
		// The view first: with the platform first, a watcher could see the Linux
		// form for a moment (from another platform's form) and export a key.
		s.view.Set("status")
		s.platform.Set(platform)
	})
	b.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, st fluidui.ControlState) bool {
		bounds := w.Bounds
		active := s.platform.Get() == platform
		ink, iconInk := pick(r, gray500, gray400), pick(r, gray400, gray500)
		if active {
			r.Fill(bounds, 8, pick(r, gray100, gray800))
			ink, iconInk = pick(r, gray900, white), pick(r, gray900, white)
		} else if st.Hovered {
			r.Fill(bounds, 8, pick(r, gray50, alpha(gray800, 0.5)))
		}
		status := s.status.Get()
		configured := map[string]bool{"darwin": status.Darwin.HasIdentity, "windows": status.Windows.HasCertificate, "linux": status.Linux.HasGPGKey}[platform]
		tw, th := r.Measure(label, 14, 500)
		total := 20 + 8 + tw
		if configured {
			total += 8 + 8
		}
		x := bounds.X + (bounds.W-total)/2
		drawBitmap(r, fluidui.Rect{X: x, Y: bounds.Y + (bounds.H-20)/2, W: 20, H: 20}, a.assets.glyph(glyph, box24, iconInk))
		r.Text(fluidui.Rect{X: x + 28, Y: bounds.Y + (bounds.H-th)/2, W: tw + 1, H: th}, label, 14, 500, ink, false)
		if configured {
			r.Fill(fluidui.Rect{X: x + 28 + tw + 8, Y: bounds.Y + (bounds.H-8)/2, W: 8, H: 8}, 4, green500)
		}
		return true
	}
	return b
}

// statusRow is StatusRow: whether something is configured, and what.
func (a *App) statusRow(id, label string, configured fluidui.Ref[bool], value fluidui.Ref[string]) fluidui.Element {
	mark := custom(id+"-mark", 32, 32, func(r *fluidui.Renderer, b fluidui.Rect) {
		if configured.Get() {
			r.Fill(b, 16, alpha(green500, 0.2))
			_ = r.DrawIcon(b.Inset(8), lucide.Check, fluidui.IconOptions{Color: green500, StrokeWidth: 2.5})
			return
		}
		r.Fill(b, 16, pick(r, gray200, gray800))
		_ = r.DrawIcon(b.Inset(8), lucide.X, fluidui.IconOptions{Color: gray400, StrokeWidth: 2})
	})
	return fluidui.FlexRow(mark,
		fluidui.FlexColumn(
			fluidui.Text(label).ID(id+"-label").FontSize(14).Weight(500),
			fluidui.Text("").ID(id+"-value").BindText(value).FontSize(12).Muted(),
		).ID(id+"-text").Grow(1),
	).ID(id).Gap(12).Align(fluidui.AlignCenter).Padding(16).Radius(8).Background(fluidui.Solid(fluidui.ColorMuted))
}

// signingStatusView is the status of the platform chosen, with Configure.
func (a *App) signingStatusView() fluidui.Element {
	s := a.signing
	st := s.status
	on := func(p string) fluidui.Ref[bool] {
		return fluidui.Computed(s.platform, func(v string) bool { return v == p })
	}
	b := func(f func(setupwizard.SigningStatus) bool) fluidui.Ref[bool] { return fluidui.Computed(st, f) }
	t := func(f func(setupwizard.SigningStatus) string) fluidui.Ref[string] { return fluidui.Computed(st, f) }

	darwin := fluidui.FlexColumn(
		a.statusRow("status-darwin-identity", "Code Signing Identity",
			b(func(x setupwizard.SigningStatus) bool { return x.Darwin.HasIdentity }),
			t(func(x setupwizard.SigningStatus) string {
				if !x.Darwin.HasIdentity {
					return "Not configured"
				}
				if x.Darwin.Identity != "" {
					return x.Darwin.Identity
				}
				return "Configured"
			})),
		a.statusRow("status-darwin-notarize", "Notarisation",
			b(func(x setupwizard.SigningStatus) bool { return x.Darwin.HasNotarization }),
			t(func(x setupwizard.SigningStatus) string {
				if !x.Darwin.HasNotarization {
					return "Not configured"
				}
				if x.Darwin.TeamID != "" {
					return "Team ID: " + x.Darwin.TeamID
				}
				return "Team ID: Configured"
			})),
		fluidui.Text("").ID("status-darwin-identities").BindText(t(func(x setupwizard.SigningStatus) string {
			return fmt.Sprintf("%d signing identities found in keychain", len(x.Darwin.Identities))
		})).FontSize(12).Muted().Padding(12).Radius(8).Background(fluidui.Solid(alpha(blue500, 0.12))).Border(1, fluidui.Solid(alpha(blue500, 0.3))).Fluid().
			BindVisible(b(func(x setupwizard.SigningStatus) bool { return len(x.Darwin.Identities) > 1 })),
	).ID("status-darwin").Gap(16).BindVisible(on("darwin"))

	native := b(func(x setupwizard.SigningStatus) bool {
		return x.Windows.CertificateType == "store" || strings.HasPrefix(x.Windows.CertificateType, "cloud:")
	})
	windows := fluidui.FlexColumn(
		a.statusRow("status-windows-cert", "Code Signing Certificate",
			b(func(x setupwizard.SigningStatus) bool { return x.Windows.HasCertificate }),
			t(func(x setupwizard.SigningStatus) string {
				if x.Windows.HasCertificate {
					return "Type: " + x.Windows.CertificateType
				}
				return "Not configured"
			})),
		a.statusRow("status-windows-native", "Native signing",
			b(func(x setupwizard.SigningStatus) bool { return s.host == "windows" && x.Windows.HasSignTool }),
			t(func(x setupwizard.SigningStatus) string {
				switch {
				case s.host != "windows":
					return "Requires Windows with SignTool"
				case x.Windows.HasSignTool:
					return "SignTool available"
				}
				return "Install the Windows SDK signing tools"
			})).BindVisible(native),
		a.statusRow("status-windows-pfx", "Exported PFX signing", fluidui.NewProperty(true),
			fluidui.NewProperty("Built in for RSA AES/3DES PFX; no external signing tool required")).
			BindVisible(fluidui.Computed(native, func(n bool) bool { return !n })),
	).ID("status-windows").Gap(16).BindVisible(on("windows"))

	linux := fluidui.FlexColumn(
		a.statusRow("status-linux-key", "GPG Signing Key",
			b(func(x setupwizard.SigningStatus) bool { return x.Linux.HasGPGKey }),
			t(func(x setupwizard.SigningStatus) string {
				if x.Linux.HasGPGKey {
					return "Key ID: " + x.Linux.GPGKeyID
				}
				return "Not configured"
			})),
	).ID("status-linux").Gap(16).BindVisible(on("linux"))

	configure := button("signing-configure", "Configure macOS Signing", styleOutline).Fluid().Height(fluidui.Px(36)).
		BindText(fluidui.Computed(s.platform, func(p string) string { return "Configure " + platformNames[p] + " Signing" })).
		Do(a.do(s.configure))
	return fluidui.FlexColumn(
		darwin, windows, linux,
		gap("signing-configure-gap", 16),
		configure,
		gap("signing-note-gap", 12),
		smallCentred("signing-note", "This configures signing globally for all projects. Want to configure a single project?").Fluid(),
		fluidui.FlexRow(
			button("signing-note-link", "Use wails3 setup signing ↗", styleTextBlue).
				Do(a.do(func() { a.open(signingDocs + "/#per-project-configuration") })),
		).ID("signing-note-link-row").Justify(fluidui.JustifyCenter),
	).ID("signing-status")
}

// field is a labelled text field: the web's label, input and hint.
func field(id, label, placeholder string, value *fluidui.Property[string], hint string) fluidui.Element {
	children := []fluidui.Element{
		fluidui.Text(label).ID(id + "-label").FontSize(14).Weight(500),
		fluidui.NewInput(fluidui.InputProps{Placeholder: placeholder}).ID(id).BindValue(value).Fluid(),
	}
	if hint != "" {
		children = append(children, fluidui.Text(hint).ID(id+"-hint").FontSize(12).Muted().Fluid())
	}
	return fluidui.FlexColumn(children...).ID(id + "-field").Gap(4).Fluid()
}

// password is a field whose text is hidden.
func password(id, label, placeholder string, value *fluidui.Property[string]) fluidui.Element {
	input := fluidui.NewInput(fluidui.InputProps{Placeholder: placeholder}).ID(id).BindValue(value).Fluid()
	input.Widget.Password = true
	return fluidui.FlexColumn(fluidui.Text(label).ID(id+"-label").FontSize(12).Weight(500), input).ID(id + "-field").Gap(4).Fluid()
}

// note is a coloured box of text: the web's blue, amber, green and red notes.
func note(id string, tone fluidui.Tone, children ...fluidui.Element) fluidui.Element {
	tint := map[fluidui.Tone]struct{ fill, edge float64 }{fluidui.ToneInfo: {0.1, 0.3}, fluidui.ToneWarning: {0.1, 0.35}, fluidui.ToneSuccess: {0.1, 0.3}, fluidui.ToneDestructive: {0.1, 0.3}}[tone]
	base := map[fluidui.Tone]struct{ c [3]uint8 }{fluidui.ToneInfo: {[3]uint8{0x3b, 0x82, 0xf6}}, fluidui.ToneWarning: {[3]uint8{0xf5, 0x9e, 0x0b}}, fluidui.ToneSuccess: {[3]uint8{0x22, 0xc5, 0x5e}}, fluidui.ToneDestructive: {[3]uint8{0xef, 0x44, 0x44}}}[tone].c
	c := rgb(uint32(base[0])<<16 | uint32(base[1])<<8 | uint32(base[2]))
	return fluidui.FlexColumn(children...).ID(id).Gap(4).Padding(12).Radius(8).Fluid().
		Background(fluidui.Solid(alpha(c, tint.fill))).Border(1, fluidui.Solid(alpha(c, tint.edge)))
}

// noteText is text in a note, in the note's colour.
func noteText(id, s string, tone fluidui.Tone, size float64, weight int) fluidui.Element {
	return fluidui.Text(s).ID(id).FontSize(size).Weight(weight).Tone(tone).Fluid()
}

// toolStatus is ToolStatus: whether a signing tool is here, and how to get it.
func (a *App) toolStatus(id, tool string, available fluidui.Ref[bool]) fluidui.Element {
	s := a.signing
	info := tools[tool]
	cmd := info.install[s.host]
	missing := fluidui.Computed(available, func(v bool) bool { return !v })
	mark := custom(id+"-mark", 20, 20, func(r *fluidui.Renderer, b fluidui.Rect) {
		if available.Get() {
			r.Fill(b, 10, alpha(green500, 0.2))
			_ = r.DrawIcon(b.Inset(4), lucide.Check, fluidui.IconOptions{Color: green500, StrokeWidth: 3})
			return
		}
		r.Fill(b, 10, alpha(amber500, 0.2))
		_ = r.DrawIcon(b.Inset(4), lucide.TriangleAlert, fluidui.IconOptions{Color: amber500, StrokeWidth: 2.5})
	})
	state := fluidui.Text("").ID(id + "-state").BindText(fluidui.Computed(available, func(v bool) string {
		if v {
			return "Installed"
		}
		return "Not found"
	})).FontSize(12).Tone(fluidui.ToneSuccess)
	state = state.WithBeforeLayout(func(_ *fluidui.UI, w *fluidui.Widget) {
		if available.Get() {
			w.Tone = fluidui.ToneSuccess
		} else {
			w.Tone = fluidui.ToneWarning
		}
	})
	head := fluidui.FlexRow(mark,
		fluidui.Text(info.label).ID(id+"-label").FontSize(14).Weight(500), state, spacer(id+"-space"),
		button(id+"-docs", "Docs ↗", styleTextBlue).Do(a.do(func() { a.open(info.link) })),
	).ID(id + "-head").Gap(8).Align(fluidui.AlignCenter)
	detail := []fluidui.Element{fluidui.Text(info.desc).ID(id + "-desc").FontSize(12).Muted().Fluid()}
	if cmd != "" {
		detail = append(detail, a.copyable(id+"-cmd", cmd))
	} else {
		detail = append(detail, fluidui.Text("See the docs link for installation on this platform.").ID(id+"-nocmd").FontSize(12).Muted())
	}
	return fluidui.FlexColumn(head, fluidui.FlexColumn(detail...).ID(id+"-detail").Gap(6).Margin(6, 0, 0, 0).BindVisible(missing)).ID(id).
		Padding(12).Radius(8).Background(fluidui.Solid(fluidui.ColorMuted)).Border(1, fluidui.Solid(fluidui.ColorBorder)).Fluid()
}

// copyable is CopyableCommand: a command and a button that copies it.
func (a *App) copyable(id, command string) fluidui.Element {
	copied := fluidui.NewProperty(false)
	return fluidui.FlexRow(
		fluidui.Text(command).ID(id+"-text").FontSize(12).WithFontFamily(fluidui.MonospaceFont).Padding(6, 8).Radius(4).
			Background(fluidui.Solid(fluidui.ColorMuted)).Grow(1),
		a.copyButton(id+"-copy", fluidui.NewProperty(command), copied).Size(28, 28),
	).ID(id).Gap(8).Align(fluidui.AlignCenter).Fluid()
}

// orLine is the web's "— or —" between two ways of doing something.
func orLine(id, s string) fluidui.Element {
	return fluidui.Text(s).ID(id).FontSize(12).Muted().TextAlign(fluidui.TextAlignCenter).Fluid()
}

// signingForm is the identity step: the form of the platform chosen, and Cancel
// with Save, or Next on a Mac, which goes on to notarisation.
func (a *App) signingForm() fluidui.Element {
	s := a.signing
	on := func(p string) fluidui.Ref[bool] {
		return fluidui.Computed(s.platform, func(v string) bool { return v == p })
	}
	nextOnMac := fluidui.Computed(s.platform, func(p string) bool { return p == "darwin" && s.host == "darwin" })
	saveShown := fluidui.Computed(nextOnMac, func(n bool) bool { return !n })
	buttons := fluidui.FlexRow(
		button("signing-cancel", "Cancel", styleOutline).Grow(1).Basis(fluidui.Px(0)).OnClick(func() {
			s.saveError.Set("")
			s.view.Set("status")
		}),
		button("signing-next", "Next", styleSolidRed).Grow(1).Basis(fluidui.Px(0)).BindVisible(nextOnMac).OnClick(func() { s.view.Set("notarize") }),
		button("signing-save", "Save", styleSolidRed).Grow(1).Basis(fluidui.Px(0)).BindVisible(saveShown).Do(a.do(func() {
			if s.save() {
				s.view.Set("status")
				s.load()
			}
		})),
	).ID("signing-form-buttons").Gap(12).Margin(24, 0, 0, 0).Fluid()
	return fluidui.FlexColumn(
		a.darwinForm().BindVisible(on("darwin")),
		a.windowsForm().BindVisible(on("windows")),
		a.linuxForm().BindVisible(on("linux")),
		fluidui.Text("").ID("signing-save-error").BindText(s.saveError).FontSize(14).Tone(fluidui.ToneDestructive).Margin(12, 0, 0, 0).
			BindVisible(fluidui.Computed(s.saveError, func(e string) bool { return e != "" })),
		buttons,
	).ID("signing-form").Fluid()
}

// darwinForm is the macOS signing form.
func (a *App) darwinForm() fluidui.Element {
	s := a.signing
	onMac := s.host == "darwin"
	hostName := map[bool]string{true: "Linux", false: "Windows"}[s.host == "linux"]
	children := []fluidui.Element{}
	if !onMac {
		children = append(children, note("darwin-cross", fluidui.ToneWarning,
			noteText("darwin-cross-title", "Signing macOS from "+hostName, fluidui.ToneWarning, 14, 500),
			noteText("darwin-cross-body", "Use an exported RSA .p12 certificate with AES or 3DES encryption. Wails signs it directly; no external signing tool is required. Notarization uses an App Store Connect team API key.", fluidui.ToneWarning, 12, 400),
		))
	}
	tail := ", then export it as a .p12."
	if onMac {
		tail = ", then it appears in the list below."
	}
	children = append(children, note("darwin-apple", fluidui.ToneInfo,
		noteText("darwin-apple-text", "Apple signing certificates can't be generated locally — they're issued by Apple. Create a Developer ID certificate in your Apple Developer account"+tail, fluidui.ToneInfo, 12, 400),
		button("darwin-apple-link", "Developer ID certificate ↗", styleTextBlue).Do(a.do(func() {
			a.open("https://developer.apple.com/account/resources/certificates/list")
		})),
	))

	identities := fluidui.Computed(s.status, func(st setupwizard.SigningStatus) []string { return st.Darwin.Identities })
	if onMac {
		// One identity in the keychain shows as a fixed label only when it is the
		// one Save will use. A saved identity the keychain no longer has shows the
		// picker instead, unselected, so the user sees it and can choose again.
		onlyChoice := fluidui.Computed2(identities, s.identity, func(ids []string, id string) bool {
			return len(ids) == 1 && (id == "" || id == ids[0])
		})
		many := fluidui.Computed2(identities, onlyChoice, func(ids []string, only bool) bool { return len(ids) > 0 && !only })
		one := onlyChoice
		noneFound := fluidui.Computed(identities, func(ids []string) bool { return len(ids) == 0 })
		selectIdentity := fluidui.Select().ID("darwin-identity-select").Placeholder("Select a signing identity...").BindItems(identities).BindValue(s.identity).Fluid().
			OnChange(func(v string) { s.selectIdentity(v) })
		children = append(children, fluidui.FlexColumn(
			fluidui.Text("Signing Identity").ID("darwin-identity-label").FontSize(14).Weight(500),
			text("darwin-identity-one", identities, func(ids []string) string {
				if len(ids) > 0 {
					return ids[0]
				}
				return ""
			}).FontSize(14).Padding(8, 12).Radius(8).Border(1, fluidui.Solid(fluidui.ColorBorder)).Background(fluidui.Solid(fluidui.ColorMuted)).Fluid().BindVisible(one),
			selectIdentity.BindVisible(many),
			text("darwin-identity-count", identities, func(ids []string) string {
				if len(ids) == 1 {
					return "1 identity detected in keychain"
				}
				return fmt.Sprintf("%d identities detected in keychain", len(ids))
			}).FontSize(12).Muted().BindVisible(fluidui.Computed(noneFound, func(n bool) bool { return !n })),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Developer ID Application: Your Name (TEAMID)", OnChange: s.selectIdentity}).ID("darwin-identity").
				BindValue(s.identity).Fluid().BindVisible(noneFound),
			fluidui.Text("Find with: security find-identity -v -p codesigning").ID("darwin-identity-find").FontSize(12).Muted().BindVisible(noneFound),
		).ID("darwin-identity-field").Gap(4).Fluid())
	} else {
		children = append(children, fluidui.FlexColumn(
			fluidui.Text("Signing Identity").ID("darwin-identity-label").FontSize(14).Weight(500),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Developer ID Application: Your Name (TEAMID)", OnChange: s.selectIdentity}).ID("darwin-identity").
				BindValue(s.identity).Fluid(),
		).ID("darwin-identity-field").Gap(4).Fluid())
	}
	children = append(children, field("darwin-team", "Team ID", "ABCD1234EF", s.teamID,
		"Certificate names supply the Team ID. For a SHA-1 identity, enter the Team ID manually."))
	if !onMac {
		children = append(children,
			field("darwin-p12", "P12 Certificate Path", "/path/to/certificate.p12", s.p12, "Export from Keychain Access on a Mac, or generate via Apple Developer Portal"),
			fluidui.FlexColumn().ID("darwin-api-divider").Height(fluidui.Px(1)).Fluid().Background(fluidui.Solid(fluidui.ColorBorder)).Margin(16, 0, 4, 0),
			fluidui.Text("App Store Connect API (for notarisation from "+hostName+")").ID("darwin-api-heading").FontSize(12).Weight(500).Muted(),
			field("darwin-api-key-id", "API Key ID", "ABC123DEF4", s.apiKeyID, ""),
			field("darwin-api-issuer", "Issuer ID", "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx", s.apiIssuer, ""),
			field("darwin-api-key-path", "API Key Path (.p8 file)", "/path/to/AuthKey_ABC123DEF4.p8", s.apiKeyPath, ""),
			button("darwin-api-link", "Create at App Store Connect → Users and Access → Keys ↗", styleTextBlue).Do(a.do(func() {
				a.open("https://appstoreconnect.apple.com/access/api")
			})),
		)
	}
	return fluidui.FlexColumn(children...).ID("darwin-form").Gap(16).Fluid()
}

// windowsForm is the Windows signing form.
func (a *App) windowsForm() fluidui.Element {
	s := a.signing
	openssl := fluidui.Computed(s.status, func(st setupwizard.SigningStatus) bool { return st.Windows.OpensslAvailable })
	noOpenssl := fluidui.Computed(openssl, func(v bool) bool { return !v })
	signtool := fluidui.Computed2(s.certPath, s.thumbprint, func(path, thumb string) bool {
		return s.host == "windows" && path == "" && thumb != ""
	})
	timestamp := fluidui.NewInput(fluidui.InputProps{}).ID("windows-timestamp").BindValue(s.timestamp).Fluid()
	timestamp = timestamp.WithBeforeLayout(func(_ *fluidui.UI, _ *fluidui.Widget) {
		if s.timestamp.Get() == "" {
			s.timestamp.Set("http://timestamp.digicert.com")
		}
	})
	return fluidui.FlexColumn(
		note("windows-info", fluidui.ToneInfo, noteText("windows-info-text",
			"Wails signs EXE/DLL files and individual MSIX/APPX packages directly on every desktop platform using an exported RSA PFX with AES or 3DES encryption. Certificate-store/provider identities, MSI packages and legacy RC2 exports require Windows SignTool.", fluidui.ToneInfo, 12, 400)),
		a.toolStatus("windows-signtool", "signtool", fluidui.Computed(s.status, func(st setupwizard.SigningStatus) bool { return st.Windows.HasSignTool })).BindVisible(signtool),
		a.certSetup().BindVisible(openssl),
		a.toolStatus("windows-openssl", "openssl", fluidui.NewProperty(false)).BindVisible(noOpenssl),
		orLine("windows-or-existing", "— or use an existing certificate —"),
		field("windows-cert", "Certificate Path (PFX/P12)", "/path/to/certificate.pfx", s.certPath, ""),
		orLine("windows-or", "— or —"),
		field("windows-thumbprint", "Certificate Thumbprint (Windows Store)", "ABC123DEF456...", s.thumbprint, ""),
		fluidui.FlexColumn(fluidui.Text("Timestamp Server").ID("windows-timestamp-label").FontSize(14).Weight(500), timestamp).ID("windows-timestamp-field").Gap(4).Fluid(),
	).ID("windows-form").Gap(16).Fluid()
}

// linuxForm is the Linux signing form.
func (a *App) linuxForm() fluidui.Element {
	s := a.signing
	gpg := fluidui.Computed(s.status, func(st setupwizard.SigningStatus) bool { return st.Linux.GPGAvailable })
	keys := fluidui.Computed(s.status, func(st setupwizard.SigningStatus) []setupwizard.GPGKeyInfo { return st.Linux.GPGKeys })
	labels := fluidui.Computed(keys, func(ks []setupwizard.GPGKeyInfo) []string {
		out := make([]string, len(ks))
		for i, k := range ks {
			out[i] = k.UID + " — " + k.KeyID
		}
		return out
	})
	hasKeys := fluidui.Computed(keys, func(ks []setupwizard.GPGKeyInfo) bool { return len(ks) > 0 })
	noKeys := fluidui.Computed(keys, func(ks []setupwizard.GPGKeyInfo) bool { return len(ks) == 0 })
	chosen := fluidui.NewProperty("")
	selectKey := fluidui.Select().ID("linux-key-select").Placeholder("Select a GPG key...").BindItems(labels).BindValue(chosen).Fluid().OnChange(func(label string) {
		for _, k := range keys.Get() {
			if k.UID+" — "+k.KeyID == label {
				// Clear the exported path when the key changes so it cannot mismatch.
				// A key with no file is exported for builds, as the web's notice does
				// when it appears.
				if s.gpgKeyID.Get() != k.KeyID {
					s.exportPass.Set("") // a passphrase belongs to the key it was typed for
				}
				s.gpgKeyID.Set(k.KeyID)
				s.gpgKeyPath.Set("")
				go s.autoExport()
				return
			}
		}
	})
	selectKey = selectKey.WithBeforeLayout(func(_ *fluidui.UI, _ *fluidui.Widget) {
		for _, k := range keys.Get() {
			if k.KeyID == s.gpgKeyID.Get() && chosen.Get() != k.UID+" — "+k.KeyID {
				chosen.Set(k.UID + " — " + k.KeyID)
			}
		}
	})
	exportShown := fluidui.Computed2(s.gpgKeyID, s.gpgKeyPath, func(id, path string) bool { return id != "" && path == "" && hasKey(s.status.Get(), id) })
	keySection := fluidui.FlexColumn(
		fluidui.Text("GPG Signing Key").ID("linux-key-label").FontSize(14).Weight(500),
		selectKey.BindVisible(hasKeys),
		text("linux-key-count", keys, func(ks []setupwizard.GPGKeyInfo) string {
			if len(ks) == 1 {
				return "1 secret key detected. Need another?"
			}
			return fmt.Sprintf("%d secret keys detected. Need another?", len(ks))
		}).FontSize(12).Muted().BindVisible(hasKeys),
		fluidui.Text("No GPG secret keys found on this machine. Create one below.").ID("linux-no-keys").FontSize(12).Muted().BindVisible(noKeys),
		a.exportNotice().BindVisible(exportShown),
		a.gpgSetup(noKeys),
	).ID("linux-key").Gap(4).Fluid().BindVisible(gpg)
	return fluidui.FlexColumn(
		a.toolStatus("linux-gpg", "gpg", gpg),
		keySection,
		field("linux-key-path", "GPG Key Path (optional)", "~/.gnupg/private-key.asc", s.gpgKeyPath, "Only needed to import a key from a file (e.g. in CI)."),
	).ID("linux-form").Gap(16).Fluid()
}

// export exports the configured key, asking for its passphrase when it has one
// (GPGExportNotice).
func (s *signingState) export(keyID, passphrase string) {
	// One export at a time, in the order they were asked for, so the key chosen
	// last is the one the backend records last.
	s.exportMu.Lock()
	defer s.exportMu.Unlock()
	if s.gpgKeyID.Get() != keyID {
		return // another key was chosen while this one waited
	}
	s.exportState.Set("exporting")
	s.exportError.Set("")
	result := s.a.backend.ExportGPGKey(keyID, passphrase)
	if s.gpgKeyID.Get() != keyID {
		return // the selection moved on: this result is not what the form shows
	}
	if result.Success && s.gpgKeyPath.Get() != "" {
		// The user typed a key file while this ran: theirs stands.
		s.exportState.Set("")
		return
	}
	switch {
	case result.Success:
		// Apply the file it wrote, and leave the rest of the form as the user has it.
		s.exportState.Set("")
		s.gpgKeyPath.Set(result.KeyPath)
		s.status.Set(s.a.backend.SigningStatus())
	case result.NeedsPassphrase:
		s.exportState.Set("needs-passphrase")
	default:
		s.exportError.Set(cmpOr(result.Error, "Failed to export key"))
		s.exportState.Set("error")
	}
}

// triedExport is whether keyID has already been exported automatically.
func (s *signingState) triedExport(keyID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exported == keyID
}

func cmpOr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// exportNotice is GPGExportNotice.
func (a *App) exportNotice() fluidui.Element {
	s := a.signing
	// An idle notice for a key already tried (its path cleared since, say) is
	// not exporting: it offers the export, rather than claim one is running.
	idle := fluidui.Computed2(s.exportState, s.gpgKeyID, func(v, id string) bool { return v == "" && s.triedExport(id) })
	exporting := fluidui.Computed2(s.exportState, idle, func(v string, idle bool) bool { return v == "exporting" || (v == "" && !idle) })
	// After a wrong passphrase (an error) the field stays, so the user can try again.
	asking := fluidui.Computed2(s.exportState, idle, func(v string, idle bool) bool {
		return v == "needs-passphrase" || v == "error" || idle
	})
	trouble := asking
	reason := fluidui.Computed2(s.exportState, s.exportError, func(state, err string) string {
		switch state {
		case "needs-passphrase":
			return "This key is passphrase-protected. Enter its passphrase to export it for builds."
		case "error":
			return "Couldn't export the key: " + err
		}
		return ""
	})
	message := fluidui.Computed2(reason, idle, func(r string, idle bool) string {
		if r == "" && idle {
			return "This key has no file for builds yet. Export it, with its passphrase if it has one."
		}
		return r
	})
	pass := fluidui.NewInput(fluidui.InputProps{Placeholder: "Key passphrase"}).ID("export-passphrase").BindValue(s.exportPass).Grow(1)
	pass.Widget.Password = true
	return note("export-notice", fluidui.ToneWarning,
		noteText("export-progress", "Exporting your GPG key to a file so builds can use it…", fluidui.ToneWarning, 12, 400).BindVisible(exporting),
		fluidui.FlexColumn(
			fluidui.Text("").ID("export-message").BindText(message).FontSize(12).Tone(fluidui.ToneWarning).Fluid(),
			fluidui.FlexRow(pass,
				sized("export-button", "Export", styleSolidRed, 12, 36).
					BindEnabled(fluidui.Computed2(s.exportState, s.exportPass, func(v, p string) bool { return v != "needs-passphrase" || p != "" })).
					Do(a.do(func() { s.export(s.gpgKeyID.Get(), s.exportPass.Get()) })),
			).ID("export-row").Gap(8).BindVisible(asking),
		).ID("export-trouble").Gap(8).BindVisible(trouble),
	).Margin(8, 0, 0, 0)
}

// gpgSetup is GPGKeySetup: a link that opens a form making a new key, open from
// the start when there is no key.
func (a *App) gpgSetup(startOpen fluidui.Ref[bool]) fluidui.Element {
	s := a.signing
	// Open from the start when there is no key (useState(startOpen)), until Cancel.
	opensItself := fluidui.Computed2(startOpen, s.gpgCancelled, func(start, cancelled bool) bool { return start && !cancelled })
	open := fluidui.Computed2(s.gpgOpen, opensItself, func(o, start bool) bool { return o || start })
	done := fluidui.Computed(s.gpgDoneID, func(id string) bool { return id != "" })
	closed := fluidui.Computed2(open, done, func(o, d bool) bool { return !o && !d })
	formShown := fluidui.Computed2(open, done, func(o, d bool) bool { return o && !d })
	doneText := fluidui.Computed(s.gpgDoneID, func(id string) string {
		if id == "created" {
			return "GPG key created and selected."
		}
		return "GPG key created — ID " + id + " and selected."
	})
	donePath := fluidui.Computed(s.gpgDonePath, func(p string) string {
		return "Exported to " + p + ". This file is now used by your global signing defaults. To configure a project-specific override, run wails3 setup signing from that project."
	})
	success := note("gpg-done", fluidui.ToneSuccess,
		fluidui.Text("").ID("gpg-done-text").BindText(doneText).FontSize(14).Tone(fluidui.ToneSuccess).Fluid(),
		fluidui.Text("").ID("gpg-done-path").BindText(donePath).FontSize(12).Tone(fluidui.ToneSuccess).Fluid().
			BindVisible(fluidui.Computed(s.gpgDonePath, func(p string) bool { return p != "" })),
	).Margin(12, 0, 0, 0).BindVisible(done)
	link := fluidui.FlexRow(button("gpg-open", "+ Create a new GPG key", styleTextRed).OnClick(func() { s.gpgOpen.Set(true) })).ID("gpg-open-row").
		Margin(8, 0, 0, 0).BindVisible(closed)
	form := fluidui.FlexColumn(
		fluidui.Text("Generates an RSA 4096 key in your GPG keyring. Leave the passphrase blank for an unattended (CI-friendly) key.").ID("gpg-form-text").FontSize(12).Muted().Fluid(),
		fluidui.FlexColumn(fluidui.Text("Name").ID("gpg-name-label").FontSize(12).Weight(500),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Your Name"}).ID("gpg-name").BindValue(s.gpgName).Fluid()).ID("gpg-name-field").Gap(4).Fluid(),
		fluidui.FlexColumn(fluidui.Text("Email").ID("gpg-email-label").FontSize(12).Weight(500),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "you@example.com"}).ID("gpg-email").BindValue(s.gpgEmail).Fluid()).ID("gpg-email-field").Gap(4).Fluid(),
		password("gpg-passphrase", "Passphrase (optional)", "Leave blank for no passphrase", s.gpgPass),
		fluidui.Text("").ID("gpg-error").BindText(s.gpgError).FontSize(14).Tone(fluidui.ToneDestructive).BindVisible(fluidui.Computed(s.gpgError, func(e string) bool { return e != "" })),
		fluidui.FlexRow(
			sized("gpg-cancel", "Cancel", styleOutline, 12, 32).OnClick(func() { s.gpgOpen.Set(false); s.gpgCancelled.Set(true) }),
			button("gpg-create", "Generate GPG key", styleSolidRed).Height(fluidui.Px(32)).Grow(1).
				BindText(fluidui.Computed(s.gpgCreating, func(c bool) string {
					if c {
						return "Generating…"
					}
					return "Generate GPG key"
				})).
				BindEnabled(fluidui.Computed2(s.gpgCreating, fluidui.Computed2(s.gpgName, s.gpgEmail, func(n, e string) bool { return n != "" && e != "" }),
					func(creating, ready bool) bool { return !creating && ready })).
				Do(a.do(func() {
					s.gpgError.Set("")
					s.gpgCreating.Set(true)
					result := a.backend.CreateGPGKey(s.gpgName.Get(), s.gpgEmail.Get(), s.gpgPass.Get())
					s.gpgCreating.Set(false)
					if !result.Success {
						s.gpgError.Set(cmpOr(result.Error, "Failed to create key"))
						return
					}
					s.gpgDonePath.Set(result.KeyPath)
					s.gpgDoneID.Set(cmpOr(result.KeyID, "created"))
					s.load()
				})),
		).ID("gpg-buttons").Gap(8).Fluid(),
	).ID("gpg-form").Gap(12).Padding(12).Radius(8).Border(1, fluidui.Solid(fluidui.ColorBorder)).Margin(12, 0, 0, 0).Fluid().BindVisible(formShown)
	return fluidui.FlexColumn(success, link, form).ID("gpg-setup").Fluid()
}

// certSetup is WindowsCertSetup: a self-signed certificate for testing.
func (a *App) certSetup() fluidui.Element {
	s := a.signing
	done := fluidui.Computed(s.certDone, func(p string) bool { return p != "" })
	closed := fluidui.Computed2(s.certOpen, done, func(o, d bool) bool { return !o && !d })
	formShown := fluidui.Computed2(s.certOpen, done, func(o, d bool) bool { return o && !d })
	success := note("cert-done", fluidui.ToneSuccess,
		fluidui.Text("").ID("cert-done-text").BindText(fluidui.Computed(s.certDone, func(p string) string {
			return "Self-signed certificate created at " + p + " and selected below."
		})).FontSize(14).Tone(fluidui.ToneSuccess).Fluid(),
	).BindVisible(done)
	link := fluidui.FlexRow(button("cert-open", "+ Generate a self-signed certificate (testing)", styleTextRed).OnClick(func() { s.certOpen.Set(true) })).ID("cert-open-row").BindVisible(closed)
	form := fluidui.FlexColumn(
		note("cert-warning", fluidui.ToneWarning, noteText("cert-warning-text",
			"Self-signed certificates work for testing and internal distribution, but trigger SmartScreen warnings for end users. Production releases need a certificate from a trusted CA.", fluidui.ToneWarning, 12, 400)),
		fluidui.FlexColumn(fluidui.Text("Certificate Name (CN)").ID("cert-name-label").FontSize(12).Weight(500),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "My Company"}).ID("cert-name").BindValue(s.certName).Fluid()).ID("cert-name-field").Gap(4).Fluid(),
		password("cert-password", ".pfx Password", "Protects the generated .pfx", s.certPass),
		fluidui.Text("").ID("cert-error").BindText(s.certError).FontSize(14).Tone(fluidui.ToneDestructive).BindVisible(fluidui.Computed(s.certError, func(e string) bool { return e != "" })),
		fluidui.FlexRow(
			sized("cert-cancel", "Cancel", styleOutline, 12, 32).OnClick(func() { s.certOpen.Set(false) }),
			button("cert-create", "Generate certificate", styleSolidRed).Height(fluidui.Px(32)).Grow(1).
				BindText(fluidui.Computed(s.certCreating, func(c bool) string {
					if c {
						return "Generating…"
					}
					return "Generate certificate"
				})).
				BindEnabled(fluidui.Computed2(s.certCreating, fluidui.Computed2(s.certName, s.certPass, func(n, p string) bool { return n != "" && p != "" }),
					func(creating, ready bool) bool { return !creating && ready })).
				Do(a.do(func() {
					s.certError.Set("")
					s.certCreating.Set(true)
					result := a.backend.CreateWindowsCert(s.certName.Get(), s.certPass.Get())
					s.certCreating.Set(false)
					if !result.Success || result.Path == "" {
						s.certError.Set(cmpOr(result.Error, "Failed to create certificate"))
						return
					}
					s.certDone.Set(result.Path)
					s.certPath.Set(result.Path)
					s.load()
				})),
		).ID("cert-buttons").Gap(8).Fluid(),
	).ID("cert-form").Gap(12).Padding(12).Radius(8).Border(1, fluidui.Solid(fluidui.ColorBorder)).Fluid().BindVisible(formShown)
	return fluidui.FlexColumn(success, link, form).ID("cert-setup").Fluid()
}

// notarizationView is NotarizationSetup: credentials stored by notarytool in a
// terminal window, so the password never reaches the wizard.
func (a *App) notarizationView() fluidui.Element {
	s := a.signing
	waiting := fluidui.Computed(s.command, func(c string) bool { return c != "" })
	form := fluidui.Computed(waiting, func(w bool) bool { return !w })
	errorBox := func(id string) fluidui.Element {
		return note(id, fluidui.ToneDestructive,
			fluidui.Text("").ID(id+"-text").BindText(s.notarizeError).FontSize(14).Tone(fluidui.ToneDestructive).Fluid(),
		).BindVisible(fluidui.Computed(s.notarizeError, func(e string) bool { return e != "" }))
	}
	teamMissing := fluidui.Computed(s.teamID, func(t string) bool { return t == "" })
	canSave := fluidui.Computed2(fluidui.Computed2(s.starting, teamMissing, func(starting, missing bool) bool { return !starting && !missing }),
		fluidui.Computed2(s.profile, s.appleID, func(p, id string) bool { return p != "" && id != "" }),
		func(a, b bool) bool { return a && b })
	waitingView := fluidui.FlexColumn(
		note("notarize-wait", fluidui.ToneInfo,
			fluidui.FlexRow(spinner("notarize-spinner", 16, 2),
				noteText("notarize-wait-title", "Enter your password in the Terminal window", fluidui.ToneInfo, 14, 500)).ID("notarize-wait-head").Gap(8).Align(fluidui.AlignCenter),
			noteText("notarize-wait-body", "A new Terminal window has opened in front of this window. notarytool is asking for your app-specific password there — it isn't shown as you type, and it never passes through the wizard or the command line. This page updates itself when the window is done.", fluidui.ToneInfo, 12, 400),
			noteText("notarize-wait-running", "Running in that window:", fluidui.ToneInfo, 12, 500),
			fluidui.Text("").ID("notarize-command").BindText(s.command).FontSize(12).WithFontFamily(fluidui.MonospaceFont).Padding(6, 8).Radius(4).Background(fluidui.Solid(fluidui.ColorMuted)).Fluid(),
		),
		errorBox("notarize-wait-error"),
		button("notarize-cancel", "Cancel", styleOutline).Fluid().
			BindText(fluidui.Computed(s.cancelling, func(c bool) string {
				if c {
					return "Cancelling…"
				}
				return "Cancel"
			})).BindEnabled(fluidui.Computed(s.cancelling, func(c bool) bool { return !c })).
			Do(a.do(func() {
				s.cancelling.Set(true)
				s.pollMu.Lock()
				s.attempt.Add(1)
				s.pollMu.Unlock()
				a.backend.CancelNotarization()
				s.notarizeError.Set("")
				s.command.Set("")
				s.cancelling.Set(false)
			})),
	).ID("notarize-waiting").Gap(16).BindVisible(waiting)
	formView := fluidui.FlexColumn(
		fluidui.Text("Stores your Apple notarisation credentials securely in the macOS Keychain. Requires an app-specific password.").ID("notarize-intro").FontSize(14).Muted().Fluid(),
		button("notarize-intro-link", "About app-specific passwords ↗", styleTextBlue).Do(a.do(func() { a.open("https://support.apple.com/en-us/102654") })),
		field("notarize-profile", "Profile Name", "wails-notary", s.profile, ""),
		field("notarize-apple-id", "Apple ID", "you@example.com", s.appleID, ""),
		note("notarize-hint", fluidui.ToneWarning,
			noteText("notarize-hint-text", "Generate an app-specific password at appleid.apple.com → Sign-In and Security → App-Specific Passwords. Save opens a Terminal window that asks for it, so the password stays out of this window and out of the process list.", fluidui.ToneWarning, 12, 400),
			button("notarize-hint-link", "appleid.apple.com ↗", styleTextBlue).Do(a.do(func() { a.open("https://appleid.apple.com/account/manage") })),
		),
		errorBox("notarize-form-error"),
		fluidui.Text("Go Back and set your Team ID before storing notarisation credentials — notarytool needs it.").ID("notarize-team").FontSize(12).Tone(fluidui.ToneWarning).Fluid().BindVisible(teamMissing),
		fluidui.FlexRow(
			button("notarize-back", "Back", styleOutline).OnClick(func() { s.view.Set("identity") }),
			button("notarize-skip", "Skip", styleOutline).Grow(1).Do(a.do(func() {
				s.notarizeError.Set("")
				if s.save() {
					s.view.Set("status")
					s.load()
					return
				}
				// save reports on the identity form, which is hidden here.
				s.notarizeError.Set(s.saveError.Get())
			})),
			button("notarize-save", "Save", styleSolidRed).Grow(1).BindEnabled(canSave).
				BindText(fluidui.Computed(s.starting, func(st bool) string {
					if st {
						return "Opening Terminal…"
					}
					return "Save"
				})).
				Do(a.do(a.createNotarization)),
		).ID("notarize-buttons").Gap(12).Margin(8, 0, 0, 0).Fluid(),
	).ID("notarize-form").Gap(16).BindVisible(form)
	return fluidui.FlexColumn(waitingView, formView).ID("notarize").Fluid()
}

// createNotarization opens the Terminal window and follows it until it is done.
func (a *App) createNotarization() {
	s := a.signing
	s.notarizeError.Set("")
	s.starting.Set(true)
	// The backend records the profile and Team ID when the window succeeds, on
	// top of what is saved: save the identity chosen on the form first, or it
	// would be lost when the page reloads.
	if err := a.backend.SaveSigning(s.gather()); err != nil {
		s.starting.Set(false)
		s.notarizeError.Set("Failed to save configuration. Please try again.")
		return
	}
	result := a.backend.CreateNotarizationProfile(s.profile.Get(), s.appleID.Get(), s.teamID.Get())
	s.starting.Set(false)
	if !result.Success || result.Command == "" {
		s.notarizeError.Set(cmpOr(result.Error, "Failed to create profile"))
		return
	}
	s.pollMu.Lock()
	attempt := s.attempt.Add(1)
	s.command.Set(result.Command)
	s.pollMu.Unlock()
	go func() {
		for s.attempt.Load() == attempt {
			time.Sleep(time.Second)
			status := a.backend.NotarizationStatus() // outside the lock: it can be slow
			if status.State == "running" {
				continue
			}
			s.pollMu.Lock()
			if s.attempt.Load() != attempt {
				s.pollMu.Unlock()
				return // cancelled, or another window replaced this one
			}
			s.command.Set("")
			reload := false
			switch status.State {
			case "succeeded":
				s.mu.Lock()
				s.config.Darwin.KeychainProfile = s.profile.Get()
				s.mu.Unlock()
				// Back to the status only from the page that was waiting: a user who
				// has moved to another platform's form keeps what they typed there.
				if s.platform.Get() == "darwin" && s.view.Get() == "notarize" {
					s.view.Set("status")
					reload = true
				}
			case "failed":
				s.notarizeError.Set(cmpOr(status.Error, "Failed to create profile"))
			default:
				s.notarizeError.Set("Lost track of the Terminal window. Close it and try again.")
			}
			s.pollMu.Unlock()
			if reload {
				s.load()
			} else if status.State == "succeeded" {
				s.status.Set(s.a.backend.SigningStatus())
			}
			return
		}
	}()
}

// OpenSigning shows a platform's signing status, form ("identity") or
// notarisation ("notarize"): for a host that opens the wizard partway, to draw it.
func (a *App) OpenSigning(platform, view string) error {
	if _, ok := platformNames[platform]; !ok {
		return fmt.Errorf("no platform %q: darwin, windows or linux", platform)
	}
	switch view {
	case "", "status", "identity", "notarize":
	default:
		return fmt.Errorf("no signing view %q: status, identity or notarize", view)
	}
	a.signing.platform.Set(platform)
	a.signing.view.Set(cmpOr(view, "status"))
	return nil
}
