package fluidui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// shownPages reads a pagination as it is laid out, with "…" for pages left out.
func shownPages(t *testing.T, view *UI, id string) string {
	t.Helper()
	settleLayout(t, view)
	var shown []*Widget
	for _, w := range view.widgets {
		if w.Parent == id && !w.Hidden {
			shown = append(shown, w)
		}
	}
	slices.SortStableFunc(shown, func(a, b *Widget) int { return int(a.Bounds.X - b.Bounds.X) })
	text := make([]string, len(shown))
	for i, w := range shown {
		text[i] = w.Text
	}
	return strings.Join(text, " ")
}

func TestALongPaginationShowsAWindowOfPages(t *testing.T) {
	for _, c := range []struct {
		pages, page int
		want        string
	}{
		{1, 1, "1"},
		{7, 4, "1 2 3 4 5 6 7"},
		{8, 1, "1 2 3 4 5 … 8"},
		{8, 5, "1 … 4 5 6 7 8"},
		{20, 4, "1 2 3 4 5 … 20"},
		{20, 5, "1 … 4 5 6 … 20"},
		{20, 16, "1 … 15 16 17 … 20"},
		{20, 17, "1 … 16 17 18 19 20"},
		{500, 250, "1 … 249 250 251 … 500"},
	} {
		view := testUI(t, idNewPagination("p", PaginationProps{Pages: c.pages, Page: c.page}))
		if got := shownPages(t, view, "p"); got != c.want {
			t.Errorf("page %d of %d shows %q, want %q", c.page, c.pages, got, c.want)
		}
	}
}

func TestAPaginationWindowFollowsThePage(t *testing.T) {
	var picked int
	view := testUI(t, idNewPagination("p", PaginationProps{Pages: 20, OnChange: func(page int) { picked = page }}))
	click(t, view, "p::5")
	if picked != 5 {
		t.Fatalf("a click picked %d", picked)
	}
	if got := shownPages(t, view, "p"); got != "1 … 4 5 6 … 20" {
		t.Fatalf("after a click it shows %q", got)
	}
	click(t, view, "p::20")
	if got := shownPages(t, view, "p"); got != "1 … 16 17 18 19 20" {
		t.Fatalf("the last page shows %q", got)
	}
}

func TestAPaginationWindowFollowsABoundPage(t *testing.T) {
	page := NewProperty("1")
	view := mountTree(t, idNewPagination("p", PaginationProps{Pages: 20}).BindValue(page))
	laidOut(t, view)
	if err := view.Focus("p::2"); err != nil {
		t.Fatal(err)
	}
	page.Set("10")
	view.Flush()
	if got := shownPages(t, view, "p"); got != "1 … 9 10 11 … 20" {
		t.Fatalf("a bound page shows %q", got)
	}
	// The focused page has left the window, so focus is on the current one.
	if got := view.Focused(); got != "p::10" {
		t.Fatalf("focus is on %q", got)
	}
}

func TestAPaginationGapIsNotRead(t *testing.T) {
	view := testUI(t, idNewPagination("p", PaginationProps{Pages: 20, Page: 10}))
	nodes := fmt.Sprintf("%+v", view.AccessibilityTree())
	if strings.Contains(nodes, "…") {
		t.Fatalf("the gaps are read aloud: %s", nodes)
	}
}
