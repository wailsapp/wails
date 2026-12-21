package setupwizard

import "testing"

func TestNewKeyIDPrefersTheKeyThatIsNew(t *testing.T) {
	old := GPGKeyInfo{KeyID: "AAAAAAAAAAAAAAAA", UID: "Old <a@b.c>"}
	other := GPGKeyInfo{KeyID: "CCCCCCCCCCCCCCCC", UID: "Other <x@y.z>"}
	fresh := GPGKeyInfo{KeyID: "BBBBBBBBBBBBBBBB", UID: "New <a@b.c>"}
	cases := []struct {
		name          string
		before, after []GPGKeyInfo
		want          string
	}{
		{"new key", []GPGKeyInfo{old}, []GPGKeyInfo{old, fresh}, "BBBBBBBBBBBBBBBB"},
		{"new key listed first", []GPGKeyInfo{old}, []GPGKeyInfo{fresh, old}, "BBBBBBBBBBBBBBBB"},
		{"another email is ignored", []GPGKeyInfo{old}, []GPGKeyInfo{old, other, fresh}, "BBBBBBBBBBBBBBBB"},
		{"nothing new: last match", []GPGKeyInfo{old, fresh}, []GPGKeyInfo{old, fresh}, "BBBBBBBBBBBBBBBB"},
		{"no match", nil, []GPGKeyInfo{other}, ""},
	}
	for _, c := range cases {
		if got := newKeyID(c.before, c.after, "a@b.c"); got != c.want {
			t.Errorf("%s: newKeyID = %q, want %q", c.name, got, c.want)
		}
	}
}
