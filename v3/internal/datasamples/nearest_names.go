package datasamples

import (
	"slices"
	"sort"
	"strings"
)

// nearestNames returns up to three of candidates near name: aliases[name]
// first, then candidates within a small edit distance, nearest first, then
// candidates that contain name or that name contains. name itself is never
// returned.
func nearestNames(name string, candidates []string, aliases map[string]string) []string {
	normal := func(s string) string {
		return strings.NewReplacer("_", "-", " ", "-").Replace(strings.ToLower(strings.TrimSpace(s)))
	}
	key := normal(name)
	if key == "" {
		return nil
	}
	var out []string
	add := func(candidate string) {
		if candidate != "" && normal(candidate) != key && !slices.Contains(out, candidate) && len(out) < 3 {
			out = append(out, candidate)
		}
	}
	if alias, ok := aliases[key]; ok && slices.Contains(candidates, alias) {
		add(alias)
	}
	limit := max(2, len([]rune(key))/3)
	type near struct {
		name     string
		distance int
	}
	var nearby []near
	for _, candidate := range candidates {
		if d := editDistance(key, normal(candidate)); d <= limit && 2*d < len([]rune(key)) {
			nearby = append(nearby, near{candidate, d})
		}
	}
	sort.SliceStable(nearby, func(i, j int) bool { return nearby[i].distance < nearby[j].distance })
	for _, c := range nearby {
		add(c.name)
	}
	for _, candidate := range candidates {
		c := normal(candidate)
		if len(c) >= 3 && (strings.Contains(key, c) || strings.Contains(c, key) && len(key) >= 3) {
			add(candidate)
		}
	}
	return out
}
