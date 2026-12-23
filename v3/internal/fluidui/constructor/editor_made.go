package constructor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	consoleMadeList = "editor:console-made"
	consoleMadeRows = consoleMadeList + ":rows"
	madeRowHeight   = 28.
)

// madeFile is one thing a Package left in its folder.
type madeFile struct {
	name, path string
	runnable   bool
	rank       int
	phone      bool // nothing on this computer opens it
}

// madeSince lists what a command left beside path, the likeliest to hand over or try
// first. A command only knows what it meant to make: this is what is there, so a step
// that failed is not claimed and a later step is not missed. What Run left there is
// not what was packaged.
func madeSince(path string, started time.Time) []madeFile {
	folder := path
	if info, err := os.Stat(path); err != nil || !info.IsDir() || filepath.Ext(path) == ".app" {
		folder = filepath.Dir(path)
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil
	}
	started = started.Truncate(time.Second) // what the coarsest file systems record
	var files []madeFile
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || info.ModTime().Before(started) {
			continue
		}
		if rank, keep := madeRank(entry.Name(), info); keep {
			files = append(files, madeFile{name: entry.Name(), path: filepath.Join(folder, entry.Name()), runnable: rank < madeNotRun, rank: rank})
		}
	}
	slices.SortStableFunc(files, func(a, b madeFile) int { return a.rank - b.rank })
	return files
}

// madeFiles is madeSince for a build that said what it published, which is better
// than the clock: what was already up to date is as made as anything else.
func madeFiles(directory string, published []string) []madeFile {
	var files []madeFile
	// Android's library is published under the program's name, and is not one.
	android := slices.ContainsFunc(published, func(output string) bool { return strings.Contains(output, ".aab") })
	for _, output := range published {
		if strings.HasPrefix(filepath.ToSlash(output), ".wails/") {
			continue // the build's own record, such as its receipt, and not for handing over
		}
		path := filepath.Join(directory, filepath.FromSlash(output))
		info, err := os.Stat(path)
		if err != nil || android && filepath.Ext(output) == "" {
			continue
		}
		if rank, keep := madeRank(filepath.Base(path), info); keep {
			file := madeFile{name: filepath.Base(path), path: path, runnable: rank < madeNotRun, rank: rank}
			if _, file.phone = phoneResultNote(path); file.phone {
				file.runnable, file.rank = false, madeNotRun
				if iosApplication(path) {
					file.rank++ // what the .ipa was made from
				}
			}
			files = append(files, file)
		}
	}
	slices.SortStableFunc(files, func(a, b madeFile) int { return a.rank - b.rank })
	return files
}

// madeNotRun is the first rank that is opened with what the system has for it, as a
// package is, rather than run.
const madeNotRun = 5

func madeRank(name string, info os.FileInfo) (int, bool) {
	base := strings.TrimSuffix(name, ".exe")
	switch {
	case strings.HasPrefix(name, "."), strings.HasSuffix(base, "-dev"):
		return 0, false
	case strings.HasSuffix(name, ".app"):
		return 1, true
	case info.IsDir():
		return 0, false
	case strings.HasSuffix(name, ".AppImage"):
		return 0, true
	case strings.Contains(name, "installer"):
		return 4, true
	case strings.HasSuffix(name, ".exe"):
		return 2, true
	case filepath.Ext(name) == "" && info.Mode()&0o111 != 0:
		return 3, true
	}
	return madeNotRun, true
}

func madeNames(files []madeFile) []string {
	names := make([]string, len(files))
	for i, file := range files {
		names[i] = file.name
	}
	return names
}

// madeFolder is the folder a command's result is in, or the result if it is one.
func madeFolder(made string) string {
	if filepath.Ext(made) == "" && !strings.Contains(made, "/") {
		return made
	}
	return filepath.Dir(made)
}

// ErrAppStayedBehind is an application that answered, on a system that would not let
// it come forward.
var ErrAppStayedBehind = errors.New("the app stayed behind")

// showApp is the toolbar's Show app.
func (e *Editor) showApp() {
	if e.OnShowApp == nil {
		return
	}
	if e.shownApp == nil {
		e.shownApp = make(chan error, 4)
	}
	shown, show := e.shownApp, e.OnShowApp
	go func() { shown <- show() }()
}

// showAppStatusFor is how long what Show app said stays in the status bar.
const showAppStatusFor = 6 * time.Second

// tickShownApp says how that went, for a while. Asking is all that is known where the
// system gives no word of whether the window came forward: KDE on Wayland refuses and
// only marks it as wanting attention.
func (e *Editor) tickShownApp() {
	select {
	case err := <-e.shownApp:
		switch {
		case errors.Is(err, ErrAppStayedBehind):
			e.Status = "Windows kept the app behind: its taskbar button is flashing"
		case err != nil:
			e.Status = "The app did not answer: it may still be starting"
		default:
			e.Status = "Asked the app to come forward"
		}
		e.shownAppSaid, e.shownAppAt = e.Status, time.Now()
	default:
	}
	// Only if it is still what the bar says: anything newer is not for this to take away.
	if e.shownAppSaid != "" && time.Since(e.shownAppAt) > showAppStatusFor {
		if e.Status == e.shownAppSaid {
			e.Status = stageHint(e.stage)
		}
		e.shownAppSaid = ""
	}
}

func (e *Editor) mountMade(host string) error {
	if err := e.add(&fluidui.Widget{ID: consoleMadeList, Parent: host, Kind: fluidui.ScrollAreaKind, Hidden: true, Bounds: fluidui.Rect{W: 4, H: 4}, Flex: absolute(0, 0, 4, 4)}); err != nil {
		return err
	}
	return e.add(&fluidui.Widget{ID: consoleMadeRows, Parent: consoleMadeList, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Px(1)}})
}

// layoutMade fits the list under the banner, and returns where the output starts.
// What was made is what the panel is for at that moment, so the list comes first and
// the output has what is left.
func (e *Editor) layoutMade(b fluidui.Rect, y float64) float64 {
	list := e.widgets[consoleMadeList]
	files := e.console.made
	// A problem or an offer takes the banner, and the list goes with what it headed.
	if len(files) < 2 || e.console.banner.kind != resultBanner {
		list.Hidden = true
		e.showMade(nil)
		return y
	}
	list.Hidden = false
	height := max(madeRowHeight, min(float64(len(files))*madeRowHeight, b.H-y-6))
	place(list, 0, y, b.W, height)
	e.showMade(files)
	return y + height + 4
}

// showMade builds the list's rows when what it shows has changed. This runs from Tick
// or a layout, not from the press of a button in it.
func (e *Editor) showMade(files []madeFile) {
	shown := strings.Join(madeNames(files), "\x00")
	if shown == e.console.madeShown {
		return
	}
	e.console.madeShown = shown
	rows := consoleMadeRows
	defs := []*fluidui.Widget{{ID: rows, Parent: consoleMadeList, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Px(max(1, float64(len(files))*madeRowHeight))}}}
	for i, file := range files {
		row := fmt.Sprintf("%s:%d", rows, i)
		button := func(suffix, text string, action func()) *fluidui.Widget {
			return &fluidui.Widget{ID: row + ":" + suffix, Parent: row, Kind: fluidui.ButtonKind, Text: text, Variant: fluidui.Outline, Tooltip: text + " " + file.name, Flex: &fluidui.FlexStyle{Width: fluidui.Px(consoleButton), Height: fluidui.Px(consoleRowHeight), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					action()
				}
			}}
		}
		defs = append(defs,
			&fluidui.Widget{ID: row, Parent: rows, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 6, Height: fluidui.Px(madeRowHeight), NoShrink: true, AlignItems: fluidui.AlignCenter, Padding: fluidui.Edges{Left: consoleInset + 10, Right: consoleInset}}},
			&fluidui.Widget{ID: row + ":name", Parent: row, Kind: fluidui.TextKind, Text: file.name, Size: consoleBannerSize, Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)}},
		)
		if !file.phone {
			defs = append(defs, button("open", "Open", func() { e.openMade(file) }))
		}
		defs = append(defs, button("reveal", "Reveal", func() { e.revealMade(file) }))
	}
	e.reportBuild(e.UI.Replace(rows, defs...))
	for _, def := range defs {
		e.widgets[def.ID] = def
	}
}

// openMade runs what can be run, and hands a package to whatever the system installs
// it with.
func (e *Editor) openMade(file madeFile) {
	switch {
	case file.runnable && e.OnOpenBuilt != nil:
		e.Status = "Opening " + file.name
		e.OnOpenBuilt(file.path)
	case e.OnOpenFile != nil:
		e.Status = "Opening " + file.name
		e.OnOpenFile(file.path)
	}
}

func (e *Editor) revealMade(file madeFile) {
	if e.OnReveal != nil {
		e.OnReveal(file.path)
	}
}
