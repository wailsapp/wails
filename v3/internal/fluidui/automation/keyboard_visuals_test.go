package automation

import (
	"math"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func keyLabels(row keyboardRow) []string {
	labels := make([]string, 0, len(row.caps))
	for _, cap := range row.caps {
		labels = append(labels, cap.label)
	}
	return labels
}

func TestKeyboardVisualsAccumulateAndResetLinger(t *testing.T) {
	var v InputVisuals
	v.Observe(InputEvent{Type: "text", Text: "Q"}, 0)
	v.Observe(InputEvent{Type: "text", Text: "u"}, .3)
	v.Observe(InputEvent{Type: "key", Key: "tab"}, 1.4)
	if got := keyLabels(v.keyboard.active); !reflect.DeepEqual(got, []string{"Q", "u", "Tab"}) {
		t.Fatalf("keys replaced rather than accumulated: %q", got)
	}
	f := v.keyboard.frame(2.59, false).rows[2]
	if f.opacity != .5 || f.drop != 0 {
		t.Fatal("latest key did not reset linger at half transparency")
	}
	if v.keyboard.frame(2.7, false).rows[2].drop <= 0 {
		t.Fatal("row never starts falling after the last key")
	}
	if !reflect.DeepEqual(v.keyboard.active.caps[0].born, 0.0) {
		t.Fatal("existing cap entrance restarted")
	}
	v.Observe(InputEvent{Type: "scroll", DeltaY: 5}, 2.7)
	if len(v.keyboard.active.caps) != 3 || v.keyboard.active.lastAt != 1.4 {
		t.Fatal("scroll mixed into or extended key row")
	}
}

func TestKeyboardVisualsRecenterContinuouslyDuringFastRepeatedKeys(t *testing.T) {
	var k keyboardVisuals
	k.resize(720, 0)
	k.append([]string{"a"}, 0)
	for i := 1; i < 12; i++ {
		now := float64(i) * .08
		x, velocity := k.active.caps[0].x.sample(now)
		born := k.active.caps[0].born
		k.append([]string{"a"}, now)
		next, nextVelocity := k.active.caps[0].x.sample(now)
		if math.Abs(x-next) > 1e-9 || math.Abs(velocity-nextVelocity) > 1e-9 {
			t.Fatalf("append %d reset position/velocity: %.4f/%.4f -> %.4f/%.4f", i, x, velocity, next, nextVelocity)
		}
		if k.active.caps[0].born != born {
			t.Fatal("repeated keys restart existing entrance")
		}
	}
	f := k.active.frame(1.4, false)
	left := f.caps[0].x
	right := f.caps[11].x + f.caps[11].width
	if math.Abs(left+right) > 1e-9 {
		t.Fatalf("complete row is not centered: [%f,%f]", left, right)
	}
	if len(k.active.caps) != 12 {
		t.Fatal("repeated keys should append individually")
	}
}

func TestKeyboardVisualsGravityAndNewRowDuringFall(t *testing.T) {
	var k keyboardVisuals
	k.append([]string{"a", "b"}, 0)
	a := k.active.frame(keyHold+.1, false)
	b := k.active.frame(keyHold+.2, false)
	if math.Abs(b.drop/a.drop-4) > 1e-8 {
		t.Fatalf("gravity displacement must grow as time squared: %.3f %.3f", a.drop, b.drop)
	}
	if !(b.opacity < a.opacity && a.opacity < .5) {
		t.Fatal("fall should fade from half opacity")
	}
	k.append([]string{"c"}, keyHold+.25)
	if got := keyLabels(k.active); !reflect.DeepEqual(got, []string{"c"}) {
		t.Fatalf("new key resurrected falling row: %q", got)
	}
	if got := keyLabels(k.falling[1]); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("old row did not finish its fall: %q", got)
	}
	f := k.frame(keyHold+.3, false)
	if f.rows[1].drop <= b.drop || f.rows[2].drop != 0 || f.rows[2].opacity != .5 {
		t.Fatal("old and new rows did not animate independently")
	}
	if k.frame(keyHold+keyFall+.01, false).rows[1].opacity != 0 {
		t.Fatal("fallen row never expires")
	}
}

func TestKeyboardVisualsNewCapsNeverOverlapDuringRecenter(t *testing.T) {
	var k keyboardVisuals
	k.resize(720, 0)
	k.append([]string{"a"}, 0)
	for i := 1; i < 12; i++ {
		now := float64(i) * .08
		k.append([]string{"b"}, now)
		for frame := range 8 {
			f := k.active.frame(now+float64(frame)*.01, false)
			for j := 1; j <= i; j++ {
				gap := f.caps[j].x - f.caps[j-1].x - f.caps[j-1].width
				if gap < keySpacing-1e-8 {
					t.Fatalf("append %d frame %d caps %d/%d overlap: gap %.4f", i, frame, j-1, j, gap)
				}
			}
		}
	}
}

func TestKeyboardVisualsFrameRateIndependentAndReducedMotion(t *testing.T) {
	var k keyboardVisuals
	k.append([]string{"A"}, 0)
	k.append([]string{"B"}, .1)
	want := k.frame(.25, false)
	for i := range 240 {
		k.frame(float64(i)/1000, false)
	}
	if got := k.frame(.25, false); got != want {
		t.Fatal("animation depends on draw cadence")
	}
	f := k.frame(.11, true).rows[2]
	if f.opacity != .5 || f.drop != 0 || f.caps[0].x != k.active.caps[0].x.target || f.caps[1].lift != 0 || f.caps[1].opacity != 1 {
		t.Fatal("reduced motion retained spring, entrance, or missing key feedback")
	}
	if k.frame(1.31, true).rows[2].opacity != 0 {
		t.Fatal("reduced motion must erase after linger without falling")
	}
}

func TestKeyboardVisualsUnicodeShortcutsAndBoundedHistory(t *testing.T) {
	meta := "Meta"
	if runtime.GOOS == "darwin" {
		meta = "Cmd"
	}
	if got := inputKeycaps(InputEvent{Key: "a", Control: true, Alt: true, Shift: true, Meta: true}); !reflect.DeepEqual(got, []string{"Ctrl", "Alt", "Shift", meta, "A"}) {
		t.Fatalf("modifier chord = %q", got)
	}
	if got := textKeycaps("Café 😀\n"); !reflect.DeepEqual(got, []string{"C", "a", "f", "é", "Space", "😀", "Enter"}) {
		t.Fatalf("actual text keys = %q", got)
	}
	var k keyboardVisuals
	k.append(textKeycaps(strings.Repeat("秘", 65536)+"Z"), 0)
	if len(k.active.caps) != maxVisualKeys || k.active.caps[maxVisualKeys-1].label != "Z" {
		t.Fatal("pasted text must retain only bounded recent characters")
	}
	for i := range 100 {
		k.append([]string{"A"}, float64(i)*.01)
	}
	if len(k.active.caps) != maxVisualKeys {
		t.Fatal("long running typing grew unbounded history")
	}
	k.resize(96, 1)
	f := k.frame(1, true).rows[2]
	if f.caps[0].x < -48.001 || f.caps[maxVisualKeys-1].x+f.caps[maxVisualKeys-1].width > 48.001 {
		t.Fatal("small viewport does not fit entire row")
	}
}

func TestKeyboardVisualsFinalEraseAndIdle(t *testing.T) {
	var v InputVisuals
	v.Observe(InputEvent{Type: "text", Text: "hello"}, 0)
	if !v.Step(.1, false) || !v.Step(.5, false) || v.Step(.8, false) {
		t.Fatal("settled row must stop repainting during linger")
	}
	if !v.Step(1.4, false) || !v.Step(1.9, false) || v.Step(2, false) {
		t.Fatal("gravity animation must invalidate through its erase frame, then sleep")
	}
	v.Observe(InputEvent{Type: "text", Text: "again"}, 3)
	if !v.Step(3, true) || v.Step(3.5, true) || !v.Step(4.3, true) || v.Step(4.4, true) {
		t.Fatal("reduced motion must repaint once and erase once")
	}
}
