package view

import (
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
	view, scope, ok := v.native.UI, v.scope, true
	for _, event := range v.events {
		if event.name != "submit" || event.node.ID != form {
			continue
		}
		if event.actionName != "" {
			action := event.action
			action.Done = func(err error) { ok = ok && err == nil }
			view.Enqueue(action)
		}
		for _, raised := range event.emits {
			view.Enqueue(fluidui.Action{Run: v.raising(raised)})
		}
	}
	// Each action's Done is ahead of this, and so is any error it posted, so done
	// sees them. A reload may have taken the form away by then.
	view.Enqueue(fluidui.Action{Done: func(error) {
		if !scope.Closed() {
			v.finishForm(inside, done, ok)
		}
	}})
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
func (v *View) finishForm(inside map[string]bool, done func(ok bool) (reset bool), ok bool) {
	v.native.UI.Quietly(func() {
		reset := done(ok)
		for _, binding := range v.bindings {
			if !inside[binding.node.ID] {
				continue
			}
			switch {
			case binding.target == "enabled":
				v.native.UI.ShowBound(uihost.Key{}, v.control(binding.node.ID).ID, "enabled")
			case reset && binding.twoWay && (binding.target == "value" || binding.target == "checked"):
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
