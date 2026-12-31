package fluidui

import (
	"slices"
	"testing"
)

// Chinese and Japanese are written without spaces, so a whole clause counted as
// one word: Ctrl+Backspace deleted all of it.
func TestWordBoundarySplitsChineseAndJapanese(t *testing.T) {
	for name, tc := range map[string]struct {
		text string
		want []int // every stop after 0, in runes
	}{
		"Chinese, one ideograph at a time": {"我喜欢", []int{1, 2, 3}},
		"Chinese punctuation":              {"好。好", []int{1, 2, 3}},
		"Japanese by script":               {"私はカメラを買う", []int{1, 2, 5, 6, 7, 8}},
		"long vowel mark in katakana":      {"コーヒーを", []int{4, 5}},
		"long vowel mark in hiragana":      {"らーめん屋", []int{4, 5}},
		"halfwidth katakana":               {"ｺｰﾋｰだ", []int{4, 5}},
		"iteration mark":                   {"人々は", []int{2, 3}},
		"Latin and digits beside Chinese":  {"用iPhone15拍", []int{1, 9, 10}},
		"spaces beside Chinese":            {"中 文", []int{2, 3}},
		"Korean keeps its spaced words":    {"한국어 사전", []int{4, 6}},
	} {
		t.Run(name, func(t *testing.T) {
			b := segmentText(tc.text)
			end := len(b.runes)
			var forward []int
			for at := 0; at < end; {
				at = wordBoundary(b, at, true)
				forward = append(forward, at)
			}
			if !slices.Equal(forward, tc.want) {
				t.Errorf("forward through %q stopped at %v, want %v", tc.text, forward, tc.want)
			}
			// Back again: the same words, though a space now stays with the word before it.
			var backward []int
			for at := end; at > 0; {
				at = wordBoundary(b, at, false)
				backward = append(backward, at)
			}
			slices.Reverse(backward)
			want := append([]int{0}, tc.want[:len(tc.want)-1]...)
			if !slices.Equal(backward, want) {
				t.Errorf("backward through %q stopped at %v, want %v", tc.text, backward, want)
			}
		})
	}
}

func TestInputWordDeletionInChineseTakesOneIdeograph(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "我喜欢")
	if err := ui.SetSelection("edit", 3, 3); err != nil {
		t.Fatal(err)
	}
	ui.deleteText(w, KeyBackspace, Modifiers{Control: true})
	if w.Text != "我喜" {
		t.Fatalf("Ctrl+Backspace left %q, want %q", w.Text, "我喜")
	}
}
