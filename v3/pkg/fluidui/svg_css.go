package fluidui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// An SVG's <style> is read for what an image needs: rules whose selectors name an
// element, a class or an id (or several together, such as path.trail), their
// declarations, @keyframes, and the rules inside @media (prefers-reduced-motion:
// reduce), which apply when motion is reduced. Other @-rules and selectors with
// combinators are skipped, as a browser skips what it does not understand.

type cssDecls map[string]string

type cssSelector struct {
	tag, id string
	classes []string
}

func (s cssSelector) specificity() int {
	n := len(s.classes) * 10
	if s.id != "" {
		n += 100
	}
	if s.tag != "" && s.tag != "*" {
		n++
	}
	return n
}

func (s cssSelector) matches(tag, id string, classes []string) bool {
	if s.tag != "" && s.tag != "*" && s.tag != tag || s.id != "" && s.id != id {
		return false
	}
	for _, want := range s.classes {
		found := false
		for _, class := range classes {
			if class == want {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

type cssRule struct {
	selectors []cssSelector
	decls     cssDecls
	reduced   bool // only when motion is reduced
}

type cssKeyframe struct {
	offset float64
	decls  cssDecls
}

type cssSheet struct {
	rules     []cssRule
	keyframes map[string][]cssKeyframe
}

// parseCSS reads a style sheet.
func parseCSS(source string) (cssSheet, error) {
	sheet := cssSheet{keyframes: map[string][]cssKeyframe{}}
	err := sheet.read(stripCSSComments(source), false)
	return sheet, err
}

func stripCSSComments(s string) string {
	for {
		start := strings.Index(s, "/*")
		if start < 0 {
			return s
		}
		end := strings.Index(s[start+2:], "*/")
		if end < 0 {
			return s[:start]
		}
		s = s[:start] + " " + s[start+2+end+2:]
	}
}

// cssBlock splits s at its first top-level block: what comes before the brace, what is
// inside it, and what follows.
func cssBlock(s string) (head, body, rest string, ok bool) {
	open := strings.IndexByte(s, '{')
	if open < 0 {
		return "", "", "", false
	}
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				return strings.TrimSpace(s[:open]), s[open+1 : i], s[i+1:], true
			}
		}
	}
	return "", "", "", false
}

func (sheet *cssSheet) read(s string, reduced bool) error {
	for {
		head, body, rest, ok := cssBlock(s)
		if !ok {
			return nil
		}
		s = rest
		switch {
		case strings.HasPrefix(head, "@keyframes"), strings.HasPrefix(head, "@-webkit-keyframes"):
			name := strings.TrimSpace(head[strings.IndexByte(head, 's')+1:])
			frames, err := parseKeyframes(body)
			if err != nil {
				return fmt.Errorf("@keyframes %s: %w", name, err)
			}
			sheet.keyframes[name] = frames
		case strings.HasPrefix(head, "@media"):
			query := strings.ReplaceAll(strings.ToLower(head), " ", "")
			if strings.Contains(query, "prefers-reduced-motion:reduce") {
				if err := sheet.read(body, true); err != nil {
					return err
				}
			}
		case strings.HasPrefix(head, "@"):
			// Not for an image.
		default:
			var selectors []cssSelector
			for _, text := range strings.Split(head, ",") {
				if selector, ok := parseCSSSelector(strings.TrimSpace(text)); ok {
					selectors = append(selectors, selector)
				}
			}
			if len(selectors) > 0 {
				sheet.rules = append(sheet.rules, cssRule{selectors: selectors, decls: parseCSSDecls(body), reduced: reduced})
			}
		}
	}
}

// parseCSSSelector reads a compound selector: a tag, an id and classes. Anything else,
// such as a combinator or a pseudo-class, is not one.
func parseCSSSelector(s string) (cssSelector, bool) {
	var selector cssSelector
	if s == "" || strings.ContainsAny(s, " >+~:[") {
		return selector, false
	}
	for len(s) > 0 {
		end := strings.IndexAny(s[1:], ".#") + 1
		if end == 0 {
			end = len(s)
		}
		part := s[:end]
		s = s[end:]
		switch part[0] {
		case '.':
			selector.classes = append(selector.classes, part[1:])
		case '#':
			selector.id = part[1:]
		default:
			selector.tag = part
		}
	}
	return selector, true
}

func parseCSSDecls(body string) cssDecls {
	decls := cssDecls{}
	for _, declaration := range strings.Split(body, ";") {
		name, value, ok := strings.Cut(declaration, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(value), "!important"))
		decls.set(strings.ToLower(strings.TrimSpace(name)), value)
	}
	return decls
}

func parseKeyframes(s string) ([]cssKeyframe, error) {
	var frames []cssKeyframe
	for {
		head, body, rest, ok := cssBlock(s)
		if !ok {
			break
		}
		s = rest
		decls := parseCSSDecls(body)
		for _, at := range strings.Split(head, ",") {
			at = strings.TrimSpace(at)
			var offset float64
			switch at {
			case "from":
			case "to":
				offset = 1
			default:
				value, err := strconv.ParseFloat(strings.TrimSuffix(at, "%"), 64)
				if err != nil || !strings.HasSuffix(at, "%") {
					return nil, fmt.Errorf("keyframe %q", at)
				}
				offset = value / 100
			}
			frames = append(frames, cssKeyframe{offset: offset, decls: decls})
		}
	}
	// Keyframes are used in order of their offsets, and a later one at the same offset
	// takes over from an earlier.
	for i := 1; i < len(frames); i++ {
		for j := i; j > 0 && frames[j].offset < frames[j-1].offset; j-- {
			frames[j], frames[j-1] = frames[j-1], frames[j]
		}
	}
	return frames, nil
}

// style cascades the declarations that apply to an element, lowest priority first:
// what its rules say, in order of specificity and then of the sheet, then its own
// style attribute. Presentation attributes rank below all of these and are the
// caller's to apply first.
func (sheet cssSheet) style(tag, id string, classes []string, reduced bool, inline cssDecls) cssDecls {
	type match struct {
		specificity, order int
		decls              cssDecls
	}
	var matched []match
	for i, rule := range sheet.rules {
		if rule.reduced && !reduced {
			continue
		}
		best := -1
		for _, selector := range rule.selectors {
			if selector.matches(tag, id, classes) {
				best = max(best, selector.specificity())
			}
		}
		if best >= 0 {
			matched = append(matched, match{best, i, rule.decls})
		}
	}
	for i := 1; i < len(matched); i++ {
		for j := i; j > 0 && (matched[j].specificity < matched[j-1].specificity); j-- {
			matched[j], matched[j-1] = matched[j-1], matched[j]
		}
	}
	out := cssDecls{}
	for _, m := range matched {
		out.apply(m.decls)
	}
	out.apply(inline)
	return out
}

// apply lays a block's declarations over d: its shorthand first, so that the
// block's own longhands, which a shorthand they followed has already given way
// to, are kept.
func (d cssDecls) apply(block cssDecls) {
	if v, ok := block["animation"]; ok {
		d.set("animation", v)
	}
	for name, value := range block {
		if name != "animation" {
			d[name] = value
		}
	}
}

// set stores a declaration, so that a shorthand replaces the longhands set before it.
func (d cssDecls) set(name, value string) {
	if name == "animation" {
		for key := range d {
			if strings.HasPrefix(key, "animation-") {
				delete(d, key)
			}
		}
	}
	d[name] = value
}

// cssAnimation is one animation an element runs.
type cssAnimation struct {
	name                string
	duration, delay     float64
	timing              func(float64) float64
	iterations          float64 // may be infinite
	alternate, reverse  bool
	backwards, forwards bool
	frames              []cssKeyframe
}

// animations reads the animations an element's style names, with their keyframes.
func (sheet cssSheet) animations(decls cssDecls) ([]cssAnimation, error) {
	var list []cssAnimation
	if shorthand, ok := decls["animation"]; ok {
		for _, one := range splitCSSList(shorthand) {
			a, err := parseCSSAnimation(one)
			if err != nil {
				return nil, err
			}
			list = append(list, a)
		}
	}
	if names, ok := decls["animation-name"]; ok {
		list = nil
		for _, name := range splitCSSList(names) {
			list = append(list, cssAnimation{name: strings.TrimSpace(name), timing: cssEase, iterations: 1})
		}
	}
	longhand := func(name string, apply func(*cssAnimation, string) error) error {
		values, ok := decls[name]
		if !ok {
			return nil
		}
		parts := splitCSSList(values)
		for i := range list {
			if err := apply(&list[i], strings.TrimSpace(parts[i%len(parts)])); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		return nil
	}
	for name, apply := range map[string]func(*cssAnimation, string) error{
		"animation-duration":        func(a *cssAnimation, v string) (err error) { a.duration, err = parseCSSTime(v); return },
		"animation-delay":           func(a *cssAnimation, v string) (err error) { a.delay, err = parseCSSTime(v); return },
		"animation-timing-function": func(a *cssAnimation, v string) (err error) { a.timing, err = parseCSSTiming(v); return },
		"animation-iteration-count": func(a *cssAnimation, v string) (err error) { a.iterations, err = parseCSSIterations(v); return },
		"animation-direction":       func(a *cssAnimation, v string) error { a.setDirection(v); return nil },
		"animation-fill-mode":       func(a *cssAnimation, v string) error { a.setFill(v); return nil },
	} {
		if err := longhand(name, apply); err != nil {
			return nil, err
		}
	}
	kept := list[:0]
	for _, a := range list {
		if a.name == "none" || a.name == "" {
			continue
		}
		frames, ok := sheet.keyframes[a.name]
		if !ok {
			continue // as a browser does with an animation it has no keyframes for
		}
		a.frames = frames
		kept = append(kept, a)
	}
	return kept, nil
}

// splitCSSList splits at the commas that are not inside brackets.
func splitCSSList(s string) []string {
	var parts []string
	depth, start := 0, 0
	for i, c := range s {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, s[start:])
}

// cssFields splits at the spaces that are not inside brackets.
func cssFields(s string) []string {
	var fields []string
	depth, start := 0, -1
	for i, c := range s {
		switch {
		case c == '(':
			depth++
		case c == ')':
			depth--
		case (c == ' ' || c == '\t' || c == '\n') && depth == 0:
			if start >= 0 {
				fields = append(fields, s[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		fields = append(fields, s[start:])
	}
	return fields
}

func parseCSSAnimation(s string) (cssAnimation, error) {
	a := cssAnimation{timing: cssEase, iterations: 1}
	times := 0
	for _, field := range cssFields(strings.TrimSpace(s)) {
		lower := strings.ToLower(field)
		if t, err := parseCSSTime(lower); err == nil {
			if times == 0 {
				a.duration = t
			} else {
				a.delay = t
			}
			times++
			continue
		}
		if timing, err := parseCSSTiming(lower); err == nil {
			a.timing = timing
			continue
		}
		switch lower {
		case "infinite":
			a.iterations = math.Inf(1)
			continue
		case "normal", "reverse", "alternate", "alternate-reverse":
			a.setDirection(lower)
			continue
		case "none", "forwards", "backwards", "both":
			if lower != "none" || a.name != "" {
				a.setFill(lower)
				continue
			}
		case "running", "paused":
			continue
		}
		if n, err := strconv.ParseFloat(lower, 64); err == nil {
			a.iterations = n
			continue
		}
		a.name = field
	}
	return a, nil
}

func (a *cssAnimation) setDirection(v string) {
	a.alternate = strings.HasPrefix(v, "alternate")
	a.reverse = strings.HasSuffix(v, "reverse")
}

func (a *cssAnimation) setFill(v string) {
	a.backwards = v == "backwards" || v == "both"
	a.forwards = v == "forwards" || v == "both"
}

func parseCSSTime(v string) (float64, error) {
	v = strings.TrimSpace(v)
	scale := 1.
	switch {
	case strings.HasSuffix(v, "ms"):
		v, scale = v[:len(v)-2], .001
	case strings.HasSuffix(v, "s"):
		v = v[:len(v)-1]
	default:
		return 0, fmt.Errorf("time %q", v)
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0, fmt.Errorf("time %q", v)
	}
	return n * scale, nil
}

func parseCSSIterations(v string) (float64, error) {
	if v == "infinite" {
		return math.Inf(1), nil
	}
	return strconv.ParseFloat(v, 64)
}

var (
	cssEase      = cssCubicBezier(.25, .1, .25, 1)
	cssEaseIn    = cssCubicBezier(.42, 0, 1, 1)
	cssEaseOut   = cssCubicBezier(0, 0, .58, 1)
	cssEaseInOut = cssCubicBezier(.42, 0, .58, 1)
)

func cssLinear(x float64) float64 { return x }

// parseCSSTiming reads a timing function: a keyword, cubic-bezier() or steps().
func parseCSSTiming(v string) (func(float64) float64, error) {
	v = strings.ReplaceAll(strings.TrimSpace(strings.ToLower(v)), " ", "")
	switch v {
	case "linear":
		return cssLinear, nil
	case "ease":
		return cssEase, nil
	case "ease-in":
		return cssEaseIn, nil
	case "ease-out":
		return cssEaseOut, nil
	case "ease-in-out":
		return cssEaseInOut, nil
	case "step-start":
		return cssSteps(1, true), nil
	case "step-end":
		return cssSteps(1, false), nil
	}
	if args, ok := strings.CutPrefix(v, "cubic-bezier("); ok && strings.HasSuffix(args, ")") {
		parts := strings.Split(strings.TrimSuffix(args, ")"), ",")
		if len(parts) == 4 {
			var n [4]float64
			for i, part := range parts {
				value, err := strconv.ParseFloat(part, 64)
				if err != nil {
					return nil, fmt.Errorf("timing function %q", v)
				}
				n[i] = value
			}
			return cssCubicBezier(n[0], n[1], n[2], n[3]), nil
		}
	}
	if args, ok := strings.CutPrefix(v, "steps("); ok && strings.HasSuffix(args, ")") {
		count, position, _ := strings.Cut(strings.TrimSuffix(args, ")"), ",")
		n, err := strconv.Atoi(count)
		if err == nil && n > 0 {
			return cssSteps(n, position == "start" || position == "jump-start"), nil
		}
	}
	return nil, fmt.Errorf("timing function %q", v)
}

func cssSteps(n int, start bool) func(float64) float64 {
	return func(x float64) float64 {
		step := math.Floor(x * float64(n))
		if start {
			step++
		}
		return min(1, max(0, step/float64(n)))
	}
}

// cssCubicBezier is CSS's cubic-bezier(x1, y1, x2, y2), as a function of time from 0
// to 1.
func cssCubicBezier(x1, y1, x2, y2 float64) func(float64) float64 {
	curve := func(a, b, t float64) float64 {
		u := 1 - t
		return 3*u*u*t*a + 3*u*t*t*b + t*t*t
	}
	return func(x float64) float64 {
		if x <= 0 {
			return 0
		}
		if x >= 1 {
			return 1
		}
		low, high := 0., 1.
		for range 24 {
			t := (low + high) / 2
			if curve(x1, x2, t) < x {
				low = t
			} else {
				high = t
			}
		}
		return curve(y1, y2, (low+high)/2)
	}
}

// at is where the animation is at t seconds after it started: how far through an
// iteration, from 0 to 1, before any timing function, and whether it applies at all.
// It does not apply before its delay unless it fills backwards, nor after it ends
// unless it fills forwards.
func (a cssAnimation) at(t float64) (progress float64, active bool) {
	local := t - a.delay
	total := a.duration * a.iterations
	var iteration, fraction float64
	switch {
	case local < 0:
		if !a.backwards {
			return 0, false
		}
	case a.duration <= 0 || local >= total:
		if !a.forwards {
			return 0, false
		}
		iteration = a.iterations
		if !math.IsInf(iteration, 1) && iteration > 0 {
			fraction = iteration - math.Floor(iteration)
			iteration = math.Floor(iteration)
			if fraction == 0 {
				iteration--
				fraction = 1
			}
		}
	default:
		iteration = math.Floor(local / a.duration)
		fraction = local/a.duration - iteration
	}
	if a.alternate && int(iteration)%2 == 1 {
		fraction = 1 - fraction
	}
	if a.reverse {
		fraction = 1 - fraction
	}
	return fraction, true
}

// end is when the animation stops changing, which is never for one that repeats
// for ever.
func (a cssAnimation) end() float64 { return a.delay + a.duration*a.iterations }

// value is what the animation makes a property at t, given the value it has without
// it. ok is false when the animation does not set the property at t.
func (a cssAnimation) value(property string, t float64, base string, mix func(from, to string, f float64) string) (string, bool) {
	progress, active := a.at(t)
	if !active {
		return "", false
	}
	var keyed []cssKeyframe
	for _, frame := range a.frames {
		if v, ok := frame.decls[property]; ok {
			keyed = append(keyed, cssKeyframe{offset: frame.offset, decls: cssDecls{property: v, "animation-timing-function": frame.decls["animation-timing-function"]}})
		}
	}
	if len(keyed) == 0 {
		return "", false
	}
	// A property missing from the first or last keyframe takes its own value there.
	if keyed[0].offset > 0 {
		keyed = append([]cssKeyframe{{offset: 0, decls: cssDecls{property: base}}}, keyed...)
	}
	if keyed[len(keyed)-1].offset < 1 {
		keyed = append(keyed, cssKeyframe{offset: 1, decls: cssDecls{property: base}})
	}
	i := 0
	for i+2 < len(keyed) && progress >= keyed[i+1].offset {
		i++
	}
	from, to := keyed[i], keyed[i+1]
	f := 0.
	if span := to.offset - from.offset; span > 0 {
		f = (progress - from.offset) / span
	} else {
		f = 1
	}
	timing := a.timing
	if named := from.decls["animation-timing-function"]; named != "" {
		if own, err := parseCSSTiming(named); err == nil {
			timing = own
		}
	}
	return mix(from.decls[property], to.decls[property], timing(min(1, max(0, f)))), true
}
