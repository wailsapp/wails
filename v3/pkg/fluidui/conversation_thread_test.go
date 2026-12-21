package fluidui

import (
	"reflect"
	"strings"
	"testing"
)

func conversationTestUI(t *testing.T, options ConversationOptions) (*UI, *Conversation) {
	t.Helper()
	view := NewUI()
	if err := view.AddTree(idNewFlex("root", FlexStyle{Direction: Column, Gap: 8})); err != nil {
		t.Fatal(err)
	}
	options.Parent = "root"
	conversation, err := view.AddConversation(options)
	if err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 520, H: 640}); err != nil {
		t.Fatal(err)
	}
	return view, conversation
}

func TestConversationCompositionActivitiesAndHistory(t *testing.T) {
	messages := []ConversationMessage{
		{ID: "user", Role: MessageUser, Text: "Review the current UI.", Author: "You", Initials: "ME", Status: "Delivered"},
		{ID: "assistant", Role: MessageAssistant, Text: "The native primitives are retained.", Author: "FluidUI", Initials: "AU",
			Activities: []ConversationActivity{
				{Label: "Read component catalogue", Detail: "12 files", Status: ConversationActivityComplete},
				{ID: "tool-search", Label: "Search messages", Status: ConversationActivityRunning},
			}},
	}
	view, conversation := conversationTestUI(t, ConversationOptions{ID: "chat", Follow: true, Label: "Project conversation", Messages: messages})

	for id, want := range map[string]string{
		"user::message::bubble::text":      "Review the current UI.",
		"assistant::message::bubble::text": "The native primitives are retained.",
		"assistant::activity:0::label":     "Read component catalogue",
		"assistant::activity:0::detail":    "12 files",
		"tool-search::label":               "Search messages",
	} {
		w, ok := view.Lookup(id)
		if !ok || w.Text != want {
			t.Fatalf("%s: %+v", id, w)
		}
	}
	if got := conversation.State().MessageIDs; !reflect.DeepEqual(got, []string{"user", "assistant"}) {
		t.Fatalf("history: %v", got)
	}
	if err := conversation.Append(ConversationMessage{ID: "follow-up", Role: MessageUser, Text: "Append this."}); err != nil {
		t.Fatal(err)
	}
	if err := conversation.Prepend(ConversationMessage{ID: "earlier", Role: MessageAssistant, Text: "Earlier context."}); err != nil {
		t.Fatal(err)
	}
	if got := conversation.State().MessageIDs; !reflect.DeepEqual(got, []string{"earlier", "user", "assistant", "follow-up"}) {
		t.Fatalf("history after append/prepend: %v", got)
	}
	if err := view.Layout(Rect{W: 520, H: 640}); err != nil {
		t.Fatal(err)
	}
	if w, _ := view.Lookup("follow-up::message::bubble::text"); w.Text != "Append this." {
		t.Fatalf("appended text: %q", w.Text)
	}

	var group AccessibilityNode
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID == "chat" {
			group = node
		}
	}
	if group.Role != AccessibilityGroup || group.Name != "Project conversation" {
		t.Fatalf("conversation semantics: %+v", group)
	}

	messages[0].Text = "mutated after mount"
	if w, _ := view.Lookup("user::message::bubble::text"); w.Text != "Review the current UI." {
		t.Fatal("conversation aliased application message data")
	}
}

func TestConversationValidationIsTransactional(t *testing.T) {
	view := NewUI()
	if err := view.AddTree(idNewFlex("root", FlexStyle{})); err != nil {
		t.Fatal(err)
	}
	for _, options := range []ConversationOptions{
		{ID: ""},
		{ID: "chat", Messages: []ConversationMessage{{Role: MessageUser, Text: "No ID"}}},
		{ID: "chat", Messages: []ConversationMessage{{ID: "bad", Role: "bogus"}}},
		{ID: "chat", Messages: []ConversationMessage{{ID: "bad", Role: MessageUser, Activities: []ConversationActivity{{Label: "Run", Status: "bogus"}}}}},
		{ID: "chat", Messages: []ConversationMessage{{ID: "bad", Role: MessageUser, Activities: []ConversationActivity{{}}}}},
	} {
		if _, err := view.AddConversation(options); err == nil {
			t.Fatalf("accepted invalid conversation %+v", options)
		}
		if _, ok := view.Lookup("chat"); ok {
			t.Fatal("invalid conversation added widgets")
		}
	}
	conversation, err := view.AddConversation(ConversationOptions{ID: "chat", Parent: "root"})
	if err != nil {
		t.Fatal(err)
	}
	if err := conversation.Append(ConversationMessage{ID: "bad", Role: MessageUser, Activities: []ConversationActivity{{Label: "Run", Status: "bogus"}}}); err == nil {
		t.Fatal("append accepted invalid activity")
	}
	if len(conversation.State().MessageIDs) != 0 {
		t.Fatal("invalid append changed history")
	}
}

func composerTestUI(t *testing.T, props ComposerProps) (*UI, *Composer) {
	t.Helper()
	var composer *Composer
	composerElement := idNewComposer("composer", props).Into(&composer)
	view := testUI(t, composerElement)
	return view, composer
}

func accessibleComposerNode(t *testing.T, view *UI, id string) AccessibilityNode {
	t.Helper()
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID == id {
			return node
		}
	}
	t.Fatalf("no accessible node for %s", id)
	return AccessibilityNode{}
}

func TestComposerSubmitKeyboardAndBusy(t *testing.T) {
	var submitted, changed []string
	var composer *Composer
	composerElement := idNewComposer("composer", ComposerProps{
		Label: "Conversation composer",
		OnSubmit: func(text string) {
			submitted = append(submitted, text)
		},
		OnChange: func(text string) {
			changed = append(changed, text)
		},
	}).Into(&composer)
	view := testUI(t, composerElement)
	if err := view.Focus(composer.InputID()); err != nil {
		t.Fatal(err)
	}

	composer.SetValue("Hello there")
	if len(changed) != 0 {
		t.Fatalf("SetValue emitted OnChange: %v", changed)
	}
	view.KeyDown(KeyEnter, false)
	if !reflect.DeepEqual(submitted, []string{"Hello there"}) {
		t.Fatalf("Enter submit: %v", submitted)
	}
	if composer.Value() != "Hello there" {
		t.Fatal("component cleared an application-owned draft")
	}

	composer.SetValue("")
	view.TextInput("first line")
	view.KeyDown(KeyEnter, true)
	if w, _ := view.Lookup(composer.InputID()); w.Text != "first line\n" {
		t.Fatalf("Shift+Enter did not insert a newline: %q", w.Text)
	}
	view.KeyDown(KeyEnter, false)
	if !reflect.DeepEqual(submitted, []string{"Hello there", "first line"}) {
		t.Fatalf("submit after newline: %v", submitted)
	}

	composer.SetValue("   ")
	view.KeyDown(KeyEnter, false)
	if len(submitted) != 2 {
		t.Fatal("empty draft submitted")
	}
	composer.SetValue("")
	view.TextInput("changed")
	if !reflect.DeepEqual(changed, []string{"first line", "first line\n", "changed"}) {
		t.Fatalf("draft changes: %v", changed)
	}

	composer.SetBusy(true)
	submit, _ := view.Lookup(composer.SubmitID())
	if !submit.Disabled || submit.Text != "Sending…" {
		t.Fatalf("busy submit: %+v", submit)
	}
	composer.SetValue("While busy")
	view.KeyDown(KeyEnter, false)
	if len(submitted) != 2 {
		t.Fatal("busy composer submitted")
	}
	node := accessibleComposerNode(t, view, composer.SubmitID())
	if !node.Busy || !node.Disabled || node.Name != "Send message" || node.Actions != 0 {
		t.Fatalf("busy semantics: %+v", node)
	}
	composer.SetBusy(false)
	if node := accessibleComposerNode(t, view, composer.SubmitID()); node.Busy {
		t.Fatal("busy semantics were not cleared")
	}
	view.KeyDown(KeyEnter, false)
	if len(submitted) != 3 || submitted[2] != "While busy" {
		t.Fatalf("submit after busy: %v", submitted)
	}
}

func TestComposerDisabledKeyboardHookAndAccessibility(t *testing.T) {
	hook := 0
	var composer *Composer
	composerElement := idNewComposer("composer", ComposerProps{Disabled: true, Label: "Reply composer",
		OnKey: func(key Key, modifiers Modifiers) bool {
			if key == KeyEscape {
				hook++
				return true
			}
			return false
		}}).Into(&composer)
	view := testUI(t, composerElement)
	submit, _ := view.Lookup(composer.SubmitID())
	if !submit.Disabled {
		t.Fatal("disabled composer left submit enabled")
	}
	group := accessibleComposerNode(t, view, "composer")
	if group.Role != AccessibilityGroup || group.Name != "Reply composer" {
		t.Fatalf("composer group semantics: %+v", group)
	}
	if node := accessibleComposerNode(t, view, composer.SubmitID()); !node.Disabled || node.Name != "Send message" {
		t.Fatalf("submit semantics: %+v", node)
	}

	composer.SetDisabled(false)
	composer.SetValue("ready")
	if node := accessibleComposerNode(t, view, composer.SubmitID()); node.Disabled || node.Name != "Send message" || node.Actions&AccessibilityActivate == 0 {
		t.Fatalf("enabled submit semantics: %+v", node)
	}
	if err := view.Focus(composer.InputID()); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(KeyEscape, false)
	if hook != 1 || view.Focused() != composer.InputID() {
		t.Fatalf("keyboard hook=%d focus=%q", hook, view.Focused())
	}

	composer.SetDisabled(true)
	composer.SetValue("blocked")
	view.KeyDown(KeyEnter, false)
	if composer.Submit() || composer.Value() != "blocked" {
		t.Fatal("disabled composer submitted")
	}
	if !strings.Contains(composerElement.Widget.ID, "composer") {
		t.Fatal("composer root ID lost")
	}
}
