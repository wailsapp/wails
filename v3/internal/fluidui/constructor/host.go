package constructor

import (
	"reflect"

	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Host is what the program running the editor gives it: how to build, run and
// package the project, show files, drive the window, and reach the running app.
// Every field is optional. What a host leaves nil is turned off in the editor, as
// each field says, and Missing lists them. The editor embeds a Host, so a host can
// set the fields one at a time or assign a whole Host.
type Host struct {
	ResolveImage           func(string) (*fluidui.Bitmap, error)
	OnBuild, OnRun, OnStop func()
	OnPackage              func()
	// OnDebug runs the app under the debugger and says where the debugger listens.
	// DebugConnect reaches it there, and InstallDebugger installs Delve, which
	// OnDebug says is not installed when it is not.
	OnDebug         func() (address string, err error)
	DebugConnect    DebugConnect
	InstallDebugger func() error
	// OnShowApp brings the running application forward. It talks to another
	// process, so it runs off the UI goroutine.
	OnShowApp func() error
	// AppAddress says where the running app's automation listens, or "" when there is
	// none, and ConnectState reaches it there for the State panel.
	AppAddress   func() string
	ConnectState func(address string) (AppState, error)
	// OnStartScreen says the host can show the Start screen in place of the project,
	// which it does once the window has closed: StartAfterClose says whether to.
	OnStartScreen bool
	// OnOpenBuilt runs what a finished Build or Package made, without a file manager.
	OnOpenBuilt     func(path string)
	OnAnalyze       func(string)
	OnProjectChange func(string)
	// OnOpenFile shows a file in the system's default app, and OnReveal selects a
	// file or folder in the system's file manager.
	OnOpenFile, OnReveal func(string)
	// OnPlan asks what Build or Package would do in a Wake project, off the UI
	// goroutine. With formats it is Package, and without them Build.
	OnPlan func(directory string, formats []string) ([]PlannedStep, error)
	// OnPlanProfile is OnPlan for a profile of wails.yaml, which names its own formats.
	OnPlanProfile func(directory, profile string) ([]PlannedStep, error)
	// DescribeResult adds what a person should know about something just made.
	DescribeResult func(path string) string
	// OpenFolder opens a project kept as its folder, for a host that decides how.
	OpenFolder func(string)
	// MorphTheme eases the display to a theme and calls ShowTheme for each blend.
	// Without it a theme change is immediate.
	MorphTheme func(fluidui.Theme) error
	// ShowThemeNow shows a theme at once, without easing to it, for one that follows
	// the pointer. Without it MorphTheme shows it.
	ShowThemeNow func(fluidui.Theme)
	// OpenWindow opens a small window of Constructor's own beside the main one, such
	// as the one a light is changed in. Without it those open inside the main window.
	OpenWindow func(ToolWindowOptions) (ToolWindow, error)
	// Wake has the main window take up what changed from another window: the main
	// window sleeps until its own input, or this.
	Wake func()
	// Agents is how a coding agent reaches this Constructor. A host sets it.
	Agents AgentLink
	// FollowFiles reloads the project's files when other tools change them.
	FollowFiles bool
	// ToolHost stands in for this computer when looking for tools, for a test.
	ToolHost *deploytargets.Host
	// OnPackageTarget packages for another platform: wails3 package --targets --formats.
	OnPackageTarget func(target string, formats []string)
	// OnPackageProfile builds a profile of wails.yaml, which is how an .ipa gets made.
	OnPackageProfile func(profile string)
	// OnBuildTarget builds one target: wails3 build --targets.
	OnBuildTarget func(target string)
	// OnSignTarget packages and signs for one target: wails3 sign --targets --formats.
	OnSignTarget func(target string, formats []string)
	// OnChooseImage asks for an image, and passes on its path. Without it the icon
	// and pictures in Deploy cannot be chosen.
	OnChooseImage func(func(string))
	// OnFullScreen is the host's way of going full screen and back, and FullScreen where
	// it is. Without OnFullScreen the menu's command is off.
	OnFullScreen func()
	// OnWindowControl carries out a window control the navbar has, for a window
	// without a frame of the desktop's: see TopBar.Controls.
	OnWindowControl func(WindowControl)
	// OnTourProject makes the tour's practice project, which only a host can do. It
	// reports through TourProgress, TourProjectMade and TourProjectFailed. Without it
	// there is no tour.
	OnTourProject func(ProjectRequest)
}

// Missing names the hooks a host has left nil, each of which turns something off in
// the editor. A host can log them while it is being written, to see what it has not
// wired up yet. ToolHost, a stand-in for tests, is not a hook and is never listed.
func (h Host) Missing() []string {
	var missing []string
	value, kind := reflect.ValueOf(h), reflect.TypeOf(h)
	for i := range kind.NumField() {
		field := kind.Field(i)
		switch field.Type.Kind() {
		case reflect.Func, reflect.Interface:
			if value.Field(i).IsNil() {
				missing = append(missing, field.Name)
			}
		}
	}
	return missing
}
