package gallery

import (
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"strings"
)

// InputOTPGallery compares grouped, disabled, invalid and focused OTP fields.
func InputOTPGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	for _, sample := range []struct {
		id, value                  string
		x, y                       float64
		grouped, disabled, invalid bool
		pattern                    string
	}{
		{"otp-empty", "", 32, 92, false, false, false, OTPDigits},
		{"otp-grouped", "12", 420, 92, true, false, false, OTPDigits},
		{"otp-filled", "123456", 32, 192, false, false, false, OTPDigits},
		{"otp-alpha", "A7K3M9", 420, 192, true, false, false, OTPAlphanumeric},
		{"otp-disabled", "123", 32, 292, false, true, false, OTPDigits},
		{"otp-paste", "23", 420, 292, true, false, false, OTPDigits},
		{"otp-invalid", "12", 32, 392, false, false, true, OTPDigits},
		{"otp-active", "12", 420, 392, true, false, false, OTPDigits},
	} {
		options := &InputOTPOptions{MaxLength: 6, Pattern: sample.pattern}
		if sample.grouped {
			options.Groups = []int{3, 3}
		}
		if sample.id == "otp-paste" {
			options.PasteTransformer = func(s string) string { return strings.ReplaceAll(s, "-", "") }
		}
		w := &Widget{ID: sample.id, Kind: InputOTPKind, Text: sample.value, Disabled: sample.disabled, Invalid: sample.invalid, InputOTP: options}
		width, height := otpSize(options)
		w.Bounds = Rect{sample.x, sample.y, width, height}
		galleryAdd(app, w)
	}
	focusWidget(app, byID(app, "otp-active"), true)
	status := "Type a code, paste, or use arrow keys to select a slot."
	app.OnEvent = func(e Event) {
		if e.Type == Complete || e.Type == Commit {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Input OTP", 22, 600, r.Theme.Foreground, false)
		for _, label := range []struct {
			text string
			x, y float64
		}{
			{"One-time code", 32, 62}, {"Grouped slots", 420, 62}, {"Complete code", 32, 162}, {"Alphanumeric", 420, 162},
			{"Disabled", 32, 262}, {"Paste a dashed code", 420, 262}, {"Invalid", 32, 362}, {"Active slot", 420, 362},
		} {
			r.Label(Rect{label.x, label.y, 320, 22}, label.text)
		}
		galleryFooter(r, status)
	}
}
