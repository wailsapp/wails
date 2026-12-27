package datasamples

// Logic problem codes. A logic check that knows what is wrong records it in
// the Issue's issueRef; attachFixes turns that into fixes.
const (
	issueMissingTriggerElement = "missing-trigger-element"
	issueMissingActionTarget   = "missing-action-target"
	issueMissingEvent          = "missing-event"
	issueMissingEmitEvent      = "missing-emit-event"
	issueMissingService        = "missing-service"
	issueMissingMethod         = "missing-method"
	issueNodeReference         = "node-reference"    // Name is the ${node.*} token
	issueUnknownIcon           = "unknown-icon"      // Type is the icon property, Name the closest known icon
	issueRenamedIcon           = "renamed-icon"      // Type is the icon property, Name the icon's current name
	issueSampleConstraint      = "sample-constraint" // Table, Column and Row name a sample value its column's constraints refuse
	issueEventReference        = "event-reference"   // Name is the ${event.*} token, Suggestion what it likely meant
	issueNotSelectable         = "not-selectable"    // Name is a List a rule reads the chosen row of, or listens to for a choice, whose items can't be chosen
)

type

// issueRef is what a logic check knows about a problem beyond its message.
issueRef struct {
	Code string
	// Rule is the rule's ID, or its name when it has none. ValidateLogic
	// fills it in for the checks that only know the name.
	Rule string
	// Action and Type are the action at fault: its ID ("" when it has none)
	// and type. Both are empty for a trigger problem.
	Action, Type string
	// Name is the missing element ID, event, service or method name.
	Name string
	// Service is the service a missing method was looked up on.
	Service string
	// Table, Column and Row (an index) locate a sample value.
	Table, Column string
	Row           int
	// Suggestion is the reference an unknown ${event.*} one likely meant.
	Suggestion string
	// Path locates an action in its rule, "2.else.0" (rule_found_names.go).
	Path string
}
