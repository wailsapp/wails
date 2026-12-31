package view

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A component's visibleWhen and enabledWhen follow the rows and values they read
// through viewdoc.ConditionRuntime, the same one Preview keeps: the build has already
// applied them to the first frame, and from then on each flush of the UI works them
// out again from the live controls and the rows bound by the names they count.

// mountConditions starts following the view's conditions, in place of any a reload
// replaced.
func (v *View) mountConditions() {
	if v.conditions != nil {
		v.conditions.Close()
		v.conditions = nil
	}
	bindings := v.source.bindings
	runtime := viewdoc.NewConditionRuntime(v.native.UI, v.window, bindings.expressions())
	if runtime.Len() == 0 {
		return
	}
	// A window condition names a view as open: does, settings for settings.view.json
	// beside this one, and the application tracks a window by its view's file.
	self := v.name
	runtime.SetView(viewdoc.ViewOfFile(self))
	runtime.WindowOpen = func(view string) bool {
		file := v.viewFile(view)
		return file == self || bindings.tracked(file) != nil
	}
	v.conditions = runtime
	for _, name := range runtime.Sources() {
		property, ok := bindings.properties[name]
		if !ok || property.rows == nil {
			v.reportOnce(viewdoc.Issue{Property: viewdoc.PropVisibleWhen, Message: "a condition counts the rows of " + name + ", which nothing binds"})
			continue
		}
		unbind, err := property.rows.show(v.native.UI, v.rootID, v.window.Root.ID, func(rows viewdoc.RowReader) error {
			runtime.SetRows(name, rows)
			runtime.Tick()
			return nil
		})
		if err != nil {
			v.report(err)
			continue
		}
		v.scope.Cleanup(unbind)
	}
	if !v.conditionsFlush {
		// Once per UI: a reload hands the same UI to the conditions that replace these.
		v.conditionsFlush = true
		v.native.UI.AddFlush(uihost.Key{}, func() bool { return v.conditions.Tick() })
	}
	runtime.Tick()
}
