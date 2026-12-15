package setupwizard

import "testing"

func TestCreatedKeyIDComesFromTheStatusLine(t *testing.T) {
	cases := map[string]string{
		"[GNUPG:] KEY_CONSIDERED 1 0\n[GNUPG:] KEY_CREATED B 5F3A9C21D4E8B7A6C1F0E2D34AEE18F83AFDEB23\n": "4AEE18F83AFDEB23",
		"[GNUPG:] KEY_CREATED P 4aee18f83afdeb23aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n":      "4AEE18F83AFDEB23",
		"gpg: key created\n":                        "",
		"[GNUPG:] KEY_CREATED B ../../etc/passwd\n": "",
	}
	for status, want := range cases {
		if got := createdKeyID(status); got != want {
			t.Errorf("createdKeyID(%q) = %q, want %q", status, got, want)
		}
	}
}
