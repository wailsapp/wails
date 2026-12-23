package manifest

import "testing"

// A sign: true with no signing set up asks for the signing, not for notarisation.
func TestSigningHintSaysWhatIsMissing(t *testing.T) {
	missing := validationSuggestion(&ValidationError{Field: `profiles["appstore"].targets["ios/arm64"].sign`, Detail: "signing is not enabled for ios"})
	if missing != "add a signing block for this platform to wails.yaml, or set sign: false" {
		t.Fatalf("got %q", missing)
	}
	notarise := validationSuggestion(&ValidationError{Field: `targets["darwin/arm64"].sign`, Detail: "must be signed before notarization"})
	if notarise != "enable signing before requesting notarization" {
		t.Fatalf("got %q", notarise)
	}
}
