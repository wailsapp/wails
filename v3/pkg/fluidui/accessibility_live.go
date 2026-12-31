package fluidui

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// Live regions. A notice that appears while the person is busy
// elsewhere, such as Constructor's "Couldn't approve" card when a check
// refuses a row button, was in the accessibility tree but silent: a screen
// reader found it only by exploring. A live region is a node whose words
// are announced when it appears or they change, without moving focus, as
// aria-live does on the web.
//
// A widget is one when its role is AccessibilityAlert (assertive) or
// AccessibilityStatus (polite), or when AccessibilityOptions.Live says so. Every Toast is one: polite, or
// assertive when it is Destructive or its Live says so (toast_live.go).
//
// AccessibilityTree compares each snapshot's live regions with the last one's
// and queues what changed as announcements (AnnounceAccessibility), so every
// host that publishes AccessibilityAnnouncements speaks them: AT-SPI2 on
// Linux, AppKit on macOS, UI Automation on Windows and the mobile hosts.

// AccessibilityLive is how a live region is announced.
type AccessibilityLive string

const (
	// AccessibilityLivePolite waits until the screen reader is idle.
	AccessibilityLivePolite AccessibilityLive = "polite"
	// AccessibilityLiveAssertive interrupts what the reader is saying.
	AccessibilityLiveAssertive AccessibilityLive = "assertive"
)

// accessibilityLive is how w, published as role, is announced: its
// options' Live, else assertive for an alert and polite for a status.
func accessibilityLive(w *Widget, role AccessibilityRole) AccessibilityLive {
	if w.Accessibility != nil {
		switch w.Accessibility.Live {
		case AccessibilityLivePolite, AccessibilityLiveAssertive:
			return w.Accessibility.Live
		}
	}
	switch role {
	case AccessibilityAlert:
		return AccessibilityLiveAssertive
	case AccessibilityStatus:
		return AccessibilityLivePolite
	}
	return ""
}

// accessibilityLiveChange is what a live region asks a screen reader to
// say: Text, read as Live says.
type accessibilityLiveChange struct {
	ID       AccessibilityID
	WidgetID string
	Text     string
	Live     AccessibilityLive
}

// accessibilityLiveChanges is what to announce when the tree goes from
// before to after: each live region of after that is new, or whose words
// changed, in tree order. A region's words are its own name and
// description and the names of the text and links inside it, in order,
// joined into sentences: the whole notice, as aria-atomic reads it.
// Buttons inside (Dismiss) are left out. A region with no words, or one
// whose words are unchanged, says nothing; so does a region inside another
// live region, which speaks for both.
func accessibilityLiveChanges(before map[AccessibilityID]string, after []accessibilityLiveRegion) []accessibilityLiveChange {
	var out []accessibilityLiveChange
	for _, region := range after {
		text := region.words
		if text == "" {
			continue
		}
		if previous, ok := before[region.node.ID]; ok && previous == text {
			continue
		}
		out = append(out, accessibilityLiveChange{ID: region.node.ID, WidgetID: region.node.WidgetID, Text: text, Live: region.node.Live})
	}
	return out
}

// announceLiveRegions queues an announcement for each live region of nodes
// that appeared or whose words changed since the last snapshot.
func (ui *UI) announceLiveRegions(nodes []AccessibilityNode) {
	regions := accessibilityLiveRegions(nodes)
	if ui.accessibility == nil {
		if len(regions) == 0 {
			return
		}
		ui.accessibility = &accessibilityState{}
	}
	s := ui.accessibility
	if len(regions) == 0 && len(s.liveWords) == 0 {
		return
	}
	for _, change := range accessibilityLiveChanges(s.liveWords, regions) {
		ui.AnnounceAccessibility(change.Text, change.Live == AccessibilityLiveAssertive)
	}
	words := make(map[AccessibilityID]string, len(regions))
	for _, region := range regions {
		words[region.node.ID] = region.words
	}
	s.liveWords = words
}

type accessibilityLiveRegion struct {
	node  AccessibilityNode
	words string
}

// accessibilityLiveRegions is the outermost live regions of nodes, in tree
// order, with their words. nodes come parent first, as AccessibilityTree
// returns them.
func accessibilityLiveRegions(nodes []AccessibilityNode) []accessibilityLiveRegion {
	// region is the outermost live region a node is in, or zero.
	region := make(map[AccessibilityID]AccessibilityID, len(nodes))
	index := map[AccessibilityID]int{}
	var regions []accessibilityLiveRegion
	var parts [][]string
	var own []int // how many of a region's parts are its own name and description
	for _, n := range nodes {
		owner := region[n.Parent]
		if owner == 0 && n.Live != "" {
			owner = n.ID
			index[n.ID] = len(regions)
			regions = append(regions, accessibilityLiveRegion{node: n})
			parts = append(parts, nil)
			own = append(own, 0)
		}
		region[n.ID] = owner
		if owner == 0 {
			continue
		}
		at := index[owner]
		if n.ID == owner {
			parts[at] = appendWords(parts[at], n.Name, n.Description)
			own[at] = len(parts[at])
			continue
		}
		switch {
		case n.Live != "": // a region inside speaks through this one
			parts[at] = appendWords(parts[at], n.Name, n.Description)
		case n.Role == AccessibilityText, n.Role == AccessibilityHeading, n.Role == AccessibilityLink:
			// A toast is named by the title it shows: the title is said once.
			if words := appendWords(nil, n.Name); len(words) == 0 || !slices.Contains(parts[at][:own[at]], words[0]) {
				parts[at] = append(parts[at], words...)
			}
		}
	}
	for i := range regions {
		regions[i].words = strings.Join(parts[i], " ")
	}
	return regions
}

// appendWords adds each non-empty text to parts as a sentence: with a full
// stop when it has no closing punctuation, so "Couldn't approve" and
// "Someone in that team is off then." read as two sentences.
func appendWords(parts []string, texts ...string) []string {
	for _, text := range texts {
		text = strings.Join(strings.Fields(text), " ")
		if text == "" {
			continue
		}
		if last, _ := utf8.DecodeLastRuneInString(text); !strings.ContainsRune(".!?:…", last) {
			text += "."
		}
		parts = append(parts, text)
	}
	return parts
}
