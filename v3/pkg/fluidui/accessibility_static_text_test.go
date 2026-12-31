package fluidui

import "testing"

func TestAccessibilityStaticTextComponents(t *testing.T) {
	tests := []struct {
		id          string
		element     Element
		name        string
		description string
	}{
		{"badge", NewBadge("3 unread", Default), "3 unread", ""},
		{"kbd", NewKbd("Ctrl+K"), "Ctrl+K", ""},
		{"empty", NewEmpty("No projects", EmptyProps{Description: "Create one to begin."}), "No projects", "Create one to begin."},
		{"item", NewItem("Backups", ItemProps{Description: "Last run yesterday."}), "Backups", "Last run yesterday."},
		{"prefix", NewInputGroupText("https://"), "https://", ""},
		{"unit", NewButtonGroupText("Zoom"), "Zoom", ""},
		{"alert", NewAlert("Disk full", AlertProps{Description: "Free some space."}), "Disk full", "Free some space."},
	}
	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			ui := NewUI()
			w := test.element.Widget
			w.ID, w.Bounds = test.id, Rect{0, 0, 200, 60}
			addWidget(t, ui, w)
			n := accessibleNode(t, ui, test.id)
			if n.Name != test.name || n.Description != test.description {
				t.Fatalf("name %q, description %q; want %q, %q", n.Name, n.Description, test.name, test.description)
			}
			if n.Actions != 0 {
				t.Fatalf("static text offers actions: %v", n.Actions)
			}
			w.Accessibility = &AccessibilityOptions{Description: "Chosen by the app"}
			if got := accessibleNode(t, ui, test.id).Description; got != "Chosen by the app" {
				t.Fatalf("explicit description replaced by %q", got)
			}
		})
	}
}
