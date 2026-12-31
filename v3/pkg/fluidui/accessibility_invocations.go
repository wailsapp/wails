package fluidui

// AccessibilityInvocation records a completed action, independently of property
// changes. Sequence distinguishes repeated activations of a stateless control.
// Hosts publish these before replacing the native tree, so a source removed by
// its own action can still supply the event's cached native identity.
type AccessibilityInvocation struct {
	Sequence uint64
	ID       AccessibilityID
}

// Sources use a nonzero identity that is stable for the journal's lifetime and
// unique among streams attached to the same native adapter.
type AccessibilityInvocationSource interface {
	AccessibilityInvocationSourceID() uint64
	AccessibilityInvocations(after uint64) []AccessibilityInvocation
}

func (ui *UI) AccessibilityInvocationSourceID() uint64 {
	if ui.accessibility == nil {
		ui.accessibility = &accessibilityState{}
	}
	if ui.accessibility.invocationSource == 0 {
		ui.accessibility.invocationSource = accessibilitySequence.Add(1)
	}
	return ui.accessibility.invocationSource
}

func (ui *UI) recordAccessibilityInvocation(id AccessibilityID) {
	if id == 0 {
		return
	}
	if ui.accessibility == nil {
		ui.accessibility = &accessibilityState{}
	}
	s := ui.accessibility
	for stage := s.invocationStage; stage != nil; stage = stage.parent {
		if stage.id == id {
			stage.completed++
			return
		}
	}
	s.invocationSequence++
	if len(s.invocations) == 128 {
		copy(s.invocations, s.invocations[1:])
		s.invocations = s.invocations[:127]
	}
	s.invocations = append(s.invocations, AccessibilityInvocation{Sequence: s.invocationSequence, ID: id})
}
func (ui *UI) AccessibilityInvocations(after uint64) []AccessibilityInvocation {
	if ui.accessibility == nil {
		return nil
	}
	var result []AccessibilityInvocation
	for _, event := range ui.accessibility.invocations {
		if event.Sequence > after {
			result = append(result, event)
		}
	}
	return result
}

// A completion scope waits for the action's accepted result. Ordinary Click
// events inside it count once; failed/panicking requests cannot leak a tentative
// completion. Nested commands retain completion order and their own identities.
type accessibilityInvocationStage struct {
	id, owner AccessibilityID
	completed int
	parent    *accessibilityInvocationStage
}

func (ui *UI) completeAccessibilityInvocation(id AccessibilityID, invoke func() bool) bool {
	return ui.runAccessibilityInvocation(id, 0, invoke)
}
func (ui *UI) runAccessibilityInvocation(id, owner AccessibilityID, invoke func() bool) bool {
	if id == 0 && owner == 0 {
		return invoke()
	}
	if ui.accessibility == nil {
		ui.accessibility = &accessibilityState{}
	}
	s := ui.accessibility
	stage := &accessibilityInvocationStage{id: id, owner: owner, parent: s.invocationStage}
	s.invocationStage = stage
	defer func() { s.invocationStage = stage.parent }()
	if !invoke() {
		return false
	}
	s.invocationStage = stage.parent
	for range max(1, stage.completed) {
		ui.recordAccessibilityInvocation(id)
	}
	return true
}
func (ui *UI) accessibilityClickSource(w *Widget) AccessibilityID {
	if ui.accessibility != nil {
		for stage := ui.accessibility.invocationStage; stage != nil; stage = stage.parent {
			if stage.owner == w.accessibilityID {
				return stage.id
			}
		}
	}
	return w.accessibilityID
}

// InvokeAccessibilityChild observes a custom controller's ordinary command.
// The callback retains responsibility for validating its logical target and
// returns false when rejected. Semantic hiding or an unpublished part must not
// disable ordinary input; only an advertised, published part produces an event.
// Removed or unavailable owners are rejected. Call on the UI goroutine.
func (ui *UI) InvokeAccessibilityChild(ownerID, key string, invoke func() bool) bool {
	owner := ui.byID[ownerID]
	if owner == nil || invoke == nil || !ui.available(owner) {
		return false
	}
	for _, part := range ui.accessibilityParts(owner) {
		if part.Key == key {
			if part.Node.Disabled {
				return false
			}
			if part.Node.Actions&AccessibilityActivate != 0 {
				return ui.invokeAccessibilityPart(owner, key, invoke)
			}
			break
		}
	}
	return ui.runAccessibilityInvocation(0, owner.accessibilityID, invoke)
}

// Controller input already validates its live model. A part not yet exposed to
// any semantic subscriber has no native source; its action still runs normally.
func (ui *UI) invokeAccessibilityPart(owner *Widget, key string, invoke func() bool) bool {
	var id AccessibilityID
	role := accessibilityRole(owner)
	if !ui.accessibilityVisible(owner) || role == "" || role == AccessibilityPresentation {
		return ui.runAccessibilityInvocation(0, owner.accessibilityID, invoke)
	}
	if ui.accessibility != nil {
		id = ui.accessibility.children[accessibilityChildKey{owner.accessibilityID, key}].id
	}
	return ui.runAccessibilityInvocation(id, owner.accessibilityID, invoke)
}

// Invoke performs a custom primitive's completed command. Use this from both
// ordinary input and custom accessibility handling; nested routes deduplicate.
func (c CustomElementContext) Invoke(invoke func() bool) bool {
	if !c.valid() || invoke == nil || !c.ui.available(c.widget) {
		return false
	}
	node, ok := c.ui.accessibilityNode(c.widget)
	if !ok || node.Actions&AccessibilityActivate == 0 || !c.ui.accessibilityVisible(c.widget) {
		return c.ui.runAccessibilityInvocation(0, c.incarnation, invoke)
	}
	return c.ui.completeAccessibilityInvocation(c.incarnation, invoke)
}
