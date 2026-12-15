package fluidui

import (
	"context"
	"math/rand"
	"strings"
	"testing"
)

func TestCompareTextRoundTrip(t *testing.T) {
	cases := [][2]string{{"", ""}, {"", "a\n"}, {"a\n", ""}, {"a\n", "a"}, {"a\r\n", "a\n"}, {"a\nb\nc\n", "a\nx\nc\n"}, {"é\n猫\n", "猫\né\n"}}
	random := rand.New(rand.NewSource(7))
	for range 300 {
		a, b := "", ""
		for range random.Intn(30) {
			a += string(rune('a'+random.Intn(5))) + "\n"
		}
		for range random.Intn(30) {
			b += string(rune('a'+random.Intn(5))) + "\n"
		}
		cases = append(cases, [2]string{a, b})
	}
	for _, test := range cases {
		diff, err := CompareText(context.Background(), test[0], test[1])
		if err != nil {
			t.Fatal(err)
		}
		var a, b strings.Builder
		left, right, inserted, deleted := 0, 0, 0, 0
		for _, line := range diff.Lines {
			if line.Kind != DiffInsert {
				left++
				a.WriteString(line.Text)
				if line.Before != left {
					t.Fatal("old line numbers")
				}
			}
			if line.Kind != DiffDelete {
				right++
				b.WriteString(line.Text)
				if line.After != right {
					t.Fatal("new line numbers")
				}
			}
			if line.Kind == DiffInsert {
				inserted++
			}
			if line.Kind == DiffDelete {
				deleted++
			}
		}
		if a.String() != test[0] || b.String() != test[1] || inserted != diff.Insertions || deleted != diff.Deletions {
			t.Fatalf("invalid diff of %q / %q", test[0], test[1])
		}
	}
}

func TestCompareTextChangesAndBounds(t *testing.T) {
	diff, err := CompareText(context.Background(), "a\nb\nc\n", "a\nx\nc\n")
	if err != nil {
		t.Fatal(err)
	}
	if diff.Insertions != 1 || diff.Deletions != 1 || len(diff.Lines) != 4 {
		t.Fatal(diff)
	}
	large, err := CompareText(context.Background(), strings.Repeat("a\n", 2500), strings.Repeat("b\n", 2500))
	if err != nil {
		t.Fatal(err)
	}
	if !large.Coarse || large.Insertions != 2500 || large.Deletions != 2500 {
		t.Fatal("unbounded large replacement")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = CompareText(ctx, "a", "b"); err == nil {
		t.Fatal("cancelled diff succeeded")
	}
}

func TestDiffViewNavigation(t *testing.T) {
	ui := NewUI()
	diff, err := CompareText(context.Background(), "a\nb\nc\nd\ne\nf\n", "x\nb\nc\nd\ne\nz\n")
	if err != nil {
		t.Fatal(err)
	}
	view, err := ui.AddDiffView(DiffViewOptions{ID: "diff", Diff: diff, Bounds: Rect{W: 220, H: 60}})
	if err != nil {
		t.Fatal(err)
	}
	if view.ChangeCount() != 2 {
		t.Fatal(view.ChangeRows())
	}
	if err = ui.Layout(Rect{W: 300, H: 100}); err != nil {
		t.Fatal(err)
	}
	if err = view.ScrollToChange(1); err != nil {
		t.Fatal(err)
	}
	if view.Root().ScrollY <= 0 {
		t.Fatal("change navigation did not scroll")
	}
	before := view.view.Text()
	if err = view.SetDiff(TextDiff{Lines: []DiffLine{{Kind: 99, Text: "bad"}}}); err == nil || view.view.Text() != before {
		t.Fatal("invalid diff changed document")
	}
	diff.Lines[0].Text = "mutated"
	if view.view.Text() != before {
		t.Fatal("view borrowed diff data")
	}
}
