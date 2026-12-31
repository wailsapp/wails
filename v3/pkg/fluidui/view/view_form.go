package view

import (
	"sync/atomic"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// submitForm queues what a valid form's submit event is connected to, as any action
// is. The form holds its buttons until done is called. Errors Go set last time go
// first, so that setting the same one again shows it.
func (v *View) submitForm(form string, done func(ok bool) (reset bool)) {
	inside := v.formNodes(form)
	for _, binding := range v.bindings {
		if binding.target == "error" && inside[binding.node.ID] && !binding.property.readOnly {
			binding.property.set("")
		}
	}
	fields := v.formFields(form, inside)
	v.showFieldProblems(form, fields, nil)
	view, scope, ok := v.native.UI, v.scope, true
	var problems []*fluidui.FieldError
	var renew *fluidui.Action
	var failed atomic.Bool
	closes := ""
	for _, event := range v.events {
		if event.name != "submit" || event.node.ID != form {
			continue
		}
		if event.actionName != "" {
			action := event.action
			if len(fields) > 0 {
				action = catchFieldErrors(action, fields, &problems)
			}
			action = noteFailure(action, &failed)
			action.Done = func(err error) { ok = ok && err == nil }
			view.Enqueue(action)
			if event.renew != nil && event.renew.Run != nil {
				renew = event.renew
			}
			if event.savesData && closes == "" {
				closes = v.formDialog(form)
			}
		}
		for _, raised := range event.emits {
			view.Enqueue(fluidui.Action{Run: v.raising(raised)})
		}
	}
	// A form on a data-source that clears starts a new record once the save has
	// worked, in the queue behind it, so the form is ready for the next one before
	// it takes the person's typing again.
	renewed := renew != nil && v.formResets(form)
	if renewed {
		run := renew.Run
		view.Enqueue(fluidui.Action{Run: func() error {
			if failed.Load() || len(problems) > 0 {
				return nil
			}
			return run()
		}})
	}
	// Each action's Done is ahead of this, and so is any error it posted, so done
	// sees them. A reload may have taken the form away by then.
	view.Enqueue(fluidui.Action{Done: func(error) {
		if !scope.Closed() {
			v.showFieldProblems(form, fields, problems)
			saved := ok && len(problems) == 0 && !failed.Load()
			v.finishForm(inside, done, saved, renewed)
			if saved && closes != "" {
				// Not quietly: what binds the dialog's open hears that it closed.
				_ = view.CloseOverlay(closes)
			}
		}
	}})
}

// formResets reports whether a form clears after it submits.
func (v *View) formResets(form string) bool {
	resets := false
	v.window.Root.Walk(func(node *viewdoc.Node) bool {
		if node.ID == form {
			resets, _ = viewdoc.NodeProps(node)["reset"].(bool)
			return false
		}
		return true
	})
	return resets
}

// noteFailure has an action record that it failed, on its own goroutine, for the
// actions queued behind it.
func noteFailure(action fluidui.Action, failed *atomic.Bool) fluidui.Action {
	note := func(err error) error {
		if err != nil {
			failed.Store(true)
		}
		return err
	}
	if action.Run != nil {
		run := action.Run
		action.Run = func() error { return note(run()) }
	}
	action.With = action.With.Filtered(note)
	return action
}

// formNodes lists the IDs of a form and everything in it.
func (v *View) formNodes(form string) map[string]bool {
	inside := map[string]bool{}
	v.window.Root.Walk(func(node *viewdoc.Node) bool {
		if node.ID != form {
			return true
		}
		node.Walk(func(child *viewdoc.Node) bool {
			inside[child.ID] = true
			return true
		})
		return false
	})
	return inside
}

// finishForm ends a submit. Clearing a field is not the user changing it, so it
// raises no change event, and enabled goes back to what the application last said.
//
// A form on a data-source that clears has started a new record instead, when renewed
// is set: see dataFormRenew.
func (v *View) finishForm(inside map[string]bool, done func(ok bool) (reset bool), ok bool, renewed bool) {
	v.native.UI.Quietly(func() {
		reset := done(ok)
		for _, binding := range v.bindings {
			if !inside[binding.node.ID] {
				continue
			}
			switch {
			case binding.target == "enabled":
				v.native.UI.ShowBound(uihost.Key{}, v.control(binding.node.ID).ID, "enabled")
			case reset && !renewed && binding.twoWay && (binding.target == "value" || binding.target == "checked"):
				binding.property.set(emptyValue(binding.property.kind))
			}
		}
	})
}

func emptyValue(kind valueKind) any {
	switch kind {
	case boolValue:
		return false
	case numberValue:
		return 0.
	}
	return ""
}
