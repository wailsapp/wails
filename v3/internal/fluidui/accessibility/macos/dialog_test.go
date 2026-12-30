package macos

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"slices"
	"testing"
)

func TestEmbeddedDialogSubrole(t *testing.T) {
	dialog := fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityDialog}
	if nativeRole(dialog) != "AXGroup" || nativeSubrole(dialog) != "AXApplicationDialog" {
		t.Fatal("embedded dialog must expose the application-dialog group contract")
	}
	group := dialog
	group.Role = fluidui.AccessibilityGroup
	if nativeSubrole(group) != "" {
		t.Fatal("ordinary group acquired dialog semantics")
	}
	group.Modal = true
	if nativeSubrole(group) != "AXApplicationDialog" {
		t.Fatal("modal group omitted dialog semantics")
	}
	plain := group
	plain.Modal = false
	if !slices.Contains(notificationNames(plain, group), "AXLayoutChanged") {
		t.Fatal("subrole change must notify readers")
	}
	group.Text = &fluidui.AccessibilityTextSnapshot{Protected: true}
	if nativeSubrole(group) != "AXSecureTextField" {
		t.Fatal("dialog mapping overrode protected text")
	}
}
