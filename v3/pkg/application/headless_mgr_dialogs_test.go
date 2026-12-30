//go:build !ios && !android

package application

import (
	"errors"
	"slices"
	"testing"
)

// mgrOpenDialogState exposes the unexported configuration of an open dialog.
func mgrOpenDialogState(d *OpenFileDialogStruct) map[string]any {
	window := ""
	if d.window != nil {
		window = d.window.Name()
	}
	return map[string]any{
		"canChooseDirectories":            d.canChooseDirectories,
		"canChooseFiles":                  d.canChooseFiles,
		"canCreateDirectories":            d.canCreateDirectories,
		"showHiddenFiles":                 d.showHiddenFiles,
		"resolvesAliases":                 d.resolvesAliases,
		"allowsMultipleSelection":         d.allowsMultipleSelection,
		"hideExtension":                   d.hideExtension,
		"canSelectHiddenExtension":        d.canSelectHiddenExtension,
		"treatsFilePackagesAsDirectories": d.treatsFilePackagesAsDirectories,
		"allowsOtherFileTypes":            d.allowsOtherFileTypes,
		"filters":                         d.filters,
		"title":                           d.title,
		"message":                         d.message,
		"buttonText":                      d.buttonText,
		"directory":                       d.directory,
		"window":                          window,
	}
}

func mgrSaveDialogState(d *SaveFileDialogStruct) map[string]any {
	window := ""
	if d.window != nil {
		window = d.window.Name()
	}
	return map[string]any{
		"canCreateDirectories":            d.canCreateDirectories,
		"showHiddenFiles":                 d.showHiddenFiles,
		"canSelectHiddenExtension":        d.canSelectHiddenExtension,
		"allowOtherFileTypes":             d.allowOtherFileTypes,
		"hideExtension":                   d.hideExtension,
		"treatsFilePackagesAsDirectories": d.treatsFilePackagesAsDirectories,
		"filters":                         d.filters,
		"title":                           d.title,
		"message":                         d.message,
		"buttonText":                      d.buttonText,
		"directory":                       d.directory,
		"filename":                        d.filename,
		"window":                          window,
	}
}

func TestHeadlessMgrFileDialogBuilders(t *testing.T) {
	h := newHarness(t)
	w := h.window(WebviewWindowOptions{Name: "main"})
	dm := h.app.Dialog

	states := map[string]any{
		"openDefault": mgrOpenDialogState(dm.OpenFile()),
		"saveDefault": mgrSaveDialogState(dm.SaveFile()),
		"openBuilt": mgrOpenDialogState(dm.OpenFile().
			CanChooseFiles(false).CanChooseDirectories(true).CanCreateDirectories(false).
			AllowsOtherFileTypes(true).ShowHiddenFiles(true).HideExtension(true).
			TreatsFilePackagesAsDirectories(true).AttachToWindow(w).ResolvesAliases(true).
			SetTitle("title").SetMessage("message").SetButtonText("ok").SetDirectory("/dir").
			CanSelectHiddenExtension(true).AddFilter(" Images ", " *.png;*.jpg ")),
		"saveBuilt": mgrSaveDialogState(dm.SaveFile().
			CanCreateDirectories(false).CanSelectHiddenExtension(true).ShowHiddenFiles(true).
			SetMessage("message").SetDirectory("/dir").AttachToWindow(w).SetButtonText("ok").
			SetFilename("a.txt").AllowsOtherFileTypes(true).HideExtension(true).
			TreatsFilePackagesAsDirectories(true).AddFilter(" Text ", " *.txt ")),
		// Options replace the constructor defaults, including with zero values.
		"openEmptyOptions": mgrOpenDialogState(dm.OpenFileWithOptions(&OpenFileDialogOptions{})),
		"saveEmptyOptions": mgrSaveDialogState(dm.SaveFileWithOptions(&SaveFileDialogOptions{})),
		"openOptions": mgrOpenDialogState(dm.OpenFileWithOptions(&OpenFileDialogOptions{
			CanChooseDirectories: true, CanCreateDirectories: true, ShowHiddenFiles: true,
			ResolvesAliases: true, AllowsMultipleSelection: true, HideExtension: true,
			CanSelectHiddenExtension: true, TreatsFilePackagesAsDirectories: true,
			AllowsOtherFileTypes: true, Filters: []FileFilter{{"A", "*.a"}}, Window: w,
			Title: "t", Message: "m", ButtonText: "b", Directory: "d",
		})),
		"saveOptions": mgrSaveDialogState(dm.SaveFileWithOptions(&SaveFileDialogOptions{
			CanCreateDirectories: true, ShowHiddenFiles: true, CanSelectHiddenExtension: true,
			AllowOtherFileTypes: true, HideExtension: true, TreatsFilePackagesAsDirectories: true,
			Title: "t", Message: "m", Directory: "d", Filename: "f", ButtonText: "b",
			Filters: []FileFilter{{"A", "*.a"}}, Window: w,
		})),
	}
	h.snapshot("manager/file_dialog_builders", states)
}

func TestHeadlessMgrFileDialogPrompts(t *testing.T) {
	h := newHarness(t)
	results := map[string]any{}
	record := func(name string, value any, err error) {
		message := ""
		if err != nil {
			message = err.Error()
		}
		results[name] = map[string]any{"value": value, "error": message}
	}

	open := h.app.Dialog.OpenFile().SetTitle("open").AddFilter("All", "*")
	save := h.app.Dialog.SaveFile().SetFilename("out")

	h.plat.DialogSelections = []string{"/a", "/b"}
	one, err := open.PromptForSingleSelection()
	record("openSingle", one, err)
	many, err := open.PromptForMultipleSelection()
	record("openMultiple", many, err)
	saved, err := save.PromptForSingleSelection()
	record("save", saved, err)

	// A cancelled dialog yields nothing and no error.
	h.plat.DialogSelections = nil
	one, err = open.PromptForSingleSelection()
	record("openSingleCancelled", one, err)
	many, err = open.PromptForMultipleSelection()
	record("openMultipleCancelled", many, err)
	saved, err = save.PromptForSingleSelection()
	record("saveCancelled", saved, err)

	h.plat.DialogSelections = []string{"/ignored"}
	h.plat.DialogErr = errors.New("boom")
	one, err = open.PromptForSingleSelection()
	record("openSingleError", one, err)
	many, err = open.PromptForMultipleSelection()
	record("openMultipleError", many, err)
	saved, err = save.PromptForSingleSelection()
	record("saveError", saved, err)

	h.snapshot("manager/file_dialog_prompts", map[string]any{
		"calls":   h.rec.Calls(),
		"results": results,
	})
}

func TestHeadlessMgrMessageDialogs(t *testing.T) {
	h := newHarness(t)
	w := h.window(WebviewWindowOptions{Name: "main"})
	dm := h.app.Dialog
	pressed := &mgrLog{}

	dialogs := []*MessageDialog{dm.Info(), dm.Question(), dm.Warning(), dm.Error()}
	types := []DialogType{}
	for _, d := range dialogs {
		types = append(types, d.DialogType)
	}
	if !slices.Equal(types, []DialogType{InfoDialogType, QuestionDialogType, WarningDialogType, ErrorDialogType}) {
		t.Errorf("types = %v", types)
	}

	d := dm.Question().SetTitle("T").SetMessage("M").SetIcon([]byte{1}).AttachToWindow(w)
	yes := d.AddButton("Yes").SetAsDefault()
	yes.OnClick(func() { pressed.add("yes") })
	no := d.AddButton("No").SetAsCancel()
	d.SetDefaultButton(no).SetCancelButton(yes)
	flags := []bool{yes.IsDefault, yes.IsCancel, no.IsDefault, no.IsCancel}

	h.plat.DialogButton = "Yes"
	d.Show()
	d.Show()

	replaced := dm.Info().AddButtons([]*Button{{Label: "Only"}})
	replaced.Show()

	h.snapshot("manager/message_dialogs", map[string]any{
		"calls":         h.rec.Calls(),
		"pressed":       pressed.all(),
		"defaultCancel": flags,
		"defaultTitles": defaultTitles,
		"icon":          len(d.Icon),
		"window":        d.window.Name(),
	})
}
