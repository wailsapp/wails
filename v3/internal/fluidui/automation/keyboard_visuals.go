package automation

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	keyHold       = 1.2
	keyFall       = .6
	keyEntrance   = .14
	keySettle     = .48
	maxVisualKeys = 18
	keySpacing    = 6.0
)

// Springs are evaluated from app time, never integrated per frame. Retargeting
// samples both position and velocity so rapid typing cannot restart motion.
type keySpring struct{ from, velocity, target, at float64 }

func (s keySpring) sample(now float64) (position, velocity float64) {
	t := max(0, now-s.at)
	if t >= keySettle {
		return s.target, 0
	}
	const frequency = 24.0
	a := s.from - s.target
	b := s.velocity + frequency*a
	decay := math.Exp(-frequency * t)
	return s.target + (a+b*t)*decay, (b - frequency*(a+b*t)) * decay
}

func (s *keySpring) retarget(target, now float64, snap bool) {
	position, velocity := s.sample(now)
	if snap {
		position, velocity = target, 0
	}
	*s = keySpring{from: position, velocity: velocity, target: target, at: now}
}

type visualKeycap struct {
	label    string
	born     float64
	x, width keySpring
}

type keyboardRow struct {
	caps   []visualKeycap
	lastAt float64
}

type keyboardVisuals struct {
	active  keyboardRow
	falling [2]keyboardRow
	width   float64
}

type keycapFrame struct{ x, width, opacity, lift float64 }
type keyboardRowFrame struct {
	opacity, drop float64
	caps          [maxVisualKeys]keycapFrame
}
type keyboardFrame struct{ rows [3]keyboardRowFrame }

func (k *keyboardVisuals) append(labels []string, now float64) {
	if len(labels) == 0 {
		return
	}
	if len(k.active.caps) != 0 && now-k.active.lastAt >= keyHold {
		k.falling[0], k.falling[1] = k.falling[1], k.active
		k.active = keyboardRow{}
	}
	labels = labels[max(0, len(labels)-maxVisualKeys):]
	if keep := maxVisualKeys - len(labels); len(k.active.caps) > keep {
		k.active.caps = append(k.active.caps[:0], k.active.caps[len(k.active.caps)-keep:]...)
	}
	for _, label := range labels {
		k.active.caps = append(k.active.caps, visualKeycap{label: label, born: now})
	}
	k.active.lastAt = now
	k.active.layout(k.availableWidth(), now, false)
}

func (k *keyboardVisuals) availableWidth() float64 {
	if k.width > 0 {
		return k.width
	}
	return 720
}

func (k *keyboardVisuals) resize(width, now float64) {
	width = max(1, width)
	if k.width == width {
		return
	}
	k.width = width
	// A viewport resize changes the coordinate system; fit immediately. Typing
	// never enters this path, and always retargets from the current positions.
	k.active.layout(width, now, true)
	for i := range k.falling {
		k.falling[i].layout(width, now, true)
	}
}

func visualKeyWidth(label string) float64 {
	return max(34, float64(utf8.RuneCountInString(label))*7.5+18)
}

func (row *keyboardRow) layout(available, now float64, snap bool) {
	var total float64
	for _, cap := range row.caps {
		total += visualKeyWidth(cap.label) + keySpacing
	}
	total = max(0, total-keySpacing)
	scale := min(1, available/max(1, total))
	x := -total * scale / 2
	for i := range row.caps {
		cap := &row.caps[i]
		width := visualKeyWidth(cap.label) * scale
		fresh := cap.width.target == 0
		if fresh && i > 0 && !snap {
			// Join the visible edge of the row, then recentre with it. Starting
			// at the final target would overlap the last cap while it slides.
			previous := &row.caps[i-1]
			px, vx := previous.x.sample(now)
			pw, vw := previous.width.sample(now)
			cap.x = keySpring{from: px + pw + keySpacing*scale, velocity: vx + vw, target: x, at: now}
		} else {
			cap.x.retarget(x, now, snap || fresh)
		}
		cap.width.retarget(width, now, snap || fresh)
		x += width + keySpacing*scale
	}
}

func (k *keyboardVisuals) frame(now float64, reduced bool) keyboardFrame {
	return keyboardFrame{rows: [3]keyboardRowFrame{
		k.falling[0].frame(now, reduced), k.falling[1].frame(now, reduced), k.active.frame(now, reduced),
	}}
}

func (row *keyboardRow) frame(now float64, reduced bool) keyboardRowFrame {
	var f keyboardRowFrame
	fall := max(0, now-row.lastAt-keyHold)
	if len(row.caps) == 0 || fall >= keyFall || (reduced && now-row.lastAt >= keyHold) {
		return f
	}
	f.opacity = .5 * (1 - math.Pow(fall/keyFall, 2))
	f.drop = .5 * 1100 * fall * fall
	for i, cap := range row.caps {
		x, _ := cap.x.sample(now)
		width, _ := cap.width.sample(now)
		entrance := min(1, max(0, now-cap.born)/keyEntrance)
		if reduced {
			x, width, entrance = cap.x.target, cap.width.target, 1
		}
		f.caps[i] = keycapFrame{x: x, width: width, opacity: entrance, lift: 4 * math.Pow(1-entrance, 3)}
	}
	return f
}

func (k *keyboardVisuals) draw(r *fluidui.Renderer, viewport fluidui.Rect, f keyboardFrame) {
	rows := [3]*keyboardRow{&k.falling[0], &k.falling[1], &k.active}
	for i, row := range rows {
		if f.rows[i].opacity > 0 {
			row.draw(r, viewport, f.rows[i])
		}
	}
}

func (row *keyboardRow) draw(r *fluidui.Renderer, viewport fluidui.Rect, f keyboardRowFrame) {
	center := viewport.X + viewport.W/2
	baseline := viewport.Y + viewport.H - 68 + f.drop
	bounds := fluidui.Rect{X: viewport.X, Y: baseline - 14, W: viewport.W, H: 72}
	_ = r.WithComposition(bounds, fluidui.Composition{Opacity: f.opacity}, func() {
		for i, cap := range row.caps {
			drawVisualKeycap(r, cap.label, center, baseline, f.caps[i])
		}
	})
}

func drawVisualKeycap(r *fluidui.Renderer, label string, center, baseline float64, f keycapFrame) {
	if f.opacity <= 0 {
		return
	}
	scale := f.width / visualKeyWidth(label)
	b := fluidui.Rect{X: center + f.x, Y: baseline + f.lift, W: f.width, H: 38 * scale}
	_ = r.DrawSurface(b, fluidui.SurfaceStyle{
		Radius: 8 * scale,
		Fill:   fluidui.Paint{Color: feedbackColor(15, 23, 42, f.opacity)},
		Border: fluidui.Paint{Color: feedbackColor(148, 163, 184, f.opacity*.7)}, BorderWidth: 1,
		Shadows: []fluidui.BoxShadow{{Y: 3, Blur: 10, Spread: -2, Color: color.NRGBA{A: uint8(60 * f.opacity)}}},
	})
	r.Text(b, label, 13*scale, 500, feedbackColor(248, 250, 252, f.opacity), true)
}

func inputKeycaps(e InputEvent) []string {
	meta := "Meta"
	if runtime.GOOS == "darwin" {
		meta = "Cmd"
	}
	keys := make([]string, 0, 5)
	for _, modifier := range []struct {
		on   bool
		name string
	}{
		{e.Control, "Ctrl"}, {e.Alt, "Alt"}, {e.Shift, "Shift"}, {e.Meta, meta},
	} {
		if modifier.on {
			keys = append(keys, modifier.name)
		}
	}
	names := map[string]string{
		"left": "←", "right": "→", "up": "↑", "down": "↓",
		"enter": "Enter", "escape": "Esc", "tab": "Tab", "space": "Space",
		"backspace": "Backspace", "delete": "Delete", "home": "Home", "end": "End",
		"page-up": "Page Up", "page-down": "Page Down", "context-menu": "Menu",
	}
	name := names[e.Key]
	if name == "" {
		name = strings.ToUpper(e.Key)
		if utf8.RuneCountInString(name) > 16 {
			name = "Key"
		}
	}
	return append(keys, name)
}

func textKeycaps(text string) []string {
	// Keep the newest characters in a bounded ring without copying a large
	// pasted string. Each value contains at most one Unicode scalar.
	var recent [maxVisualKeys]string
	n := 0
	for _, ch := range text {
		label := string(ch)
		switch ch {
		case ' ':
			label = "Space"
		case '\t':
			label = "Tab"
		case '\n', '\r':
			label = "Enter"
		default:
			if unicode.IsControl(ch) {
				continue
			}
		}
		recent[n%maxVisualKeys] = label
		n++
	}
	keys := make([]string, 0, min(n, maxVisualKeys))
	for i := max(0, n-maxVisualKeys); i < n; i++ {
		keys = append(keys, recent[i%maxVisualKeys])
	}
	return keys
}
