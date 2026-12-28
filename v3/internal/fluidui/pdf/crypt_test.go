package pdf

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptedPDFFixtures(t *testing.T) {
	cases := []struct {
		name      string
		password  string
		owner     bool
		emptyUser bool
	}{
		{name: "rc4-40.pdf", password: "user"},
		{name: "rc4-40.pdf", password: "owner", owner: true},
		{name: "rc4-128.pdf", password: "user"},
		{name: "aes-128.pdf", password: "user"},
		{name: "aes-128.pdf", password: "owner", owner: true},
		{name: "aes-256.pdf", password: "user"},
		{name: "aes-256.pdf", password: "owner", owner: true},
		{name: "aes-256-owner-only.pdf", password: "owner", owner: true},
		{name: "aes-256-r6.pdf", password: "owner4", owner: true},
		{name: "aes-256-r6-empty-user.pdf", emptyUser: true},
		{name: "crypt-filter-aes256.pdf", password: "asdfqwer"},
	}
	for _, tc := range cases {
		t.Run(tc.name+"-"+tc.password, func(t *testing.T) {
			path := filepath.Join("testdata", tc.name)
			var doc *Document
			var err error
			if tc.emptyUser {
				doc, err = Open(path)
			} else {
				doc, err = OpenWithPassword(path, tc.password)
			}
			if err != nil {
				t.Fatal(err)
			}
			defer doc.Close()
			if !doc.Encrypted() {
				t.Fatal("Encrypted() = false")
			}
			wantPages := 1
			if tc.name == "aes-256-r6.pdf" || tc.name == "aes-256-r6-empty-user.pdf" {
				wantPages = 30
			}
			if doc.PageCount() != wantPages {
				t.Fatalf("pages = %d, want %d", doc.PageCount(), wantPages)
			}
			img, err := doc.RenderPage(0, 72)
			if err != nil {
				t.Fatal(err)
			}
			rgba := img.(*image.RGBA)
			if tc.name == "crypt-filter-aes256.pdf" {
				ink := 0
				for y := 0; y < rgba.Bounds().Dy(); y += 4 {
					for x := 0; x < rgba.Bounds().Dx(); x += 4 {
						if r, g, b, _ := rgba.At(x, y).RGBA(); r < 60000 || g < 60000 || b < 60000 {
							ink++
						}
					}
				}
				if ink < 20 {
					t.Fatalf("crypt-filter page rendered too little ink: %d", ink)
				}
				return
			}
			if tc.name == "aes-256-r6.pdf" || tc.name == "aes-256-r6-empty-user.pdf" {
				ink := 0
				for y := 0; y < rgba.Bounds().Dy(); y += 4 {
					for x := 0; x < rgba.Bounds().Dx(); x += 4 {
						if r, g, b, _ := rgba.At(x, y).RGBA(); r < 60000 || g < 60000 || b < 60000 {
							ink++
						}
					}
				}
				if ink < 5 {
					t.Fatalf("R6 page rendered too little ink: %d", ink)
				}
				return
			}
			// The blue rectangle at PDF y=50..90 is at image y=110..150.
			if c := rgba.RGBAAt(100, 130); c.B < 200 || c.R > 40 || c.G > 40 {
				t.Fatalf("decrypted rectangle pixel = %v", c)
			}
		})
	}
}

func TestEncryptedPDFRejectsWrongAndMissingPassword(t *testing.T) {
	path := filepath.Join("testdata", "aes-256.pdf")
	if _, err := Open(path); !errors.Is(err, ErrPasswordRequired) {
		t.Fatalf("Open without password error = %v, want ErrPasswordRequired", err)
	}
	if _, err := OpenWithPassword(path, "wrong"); !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("Open with wrong password error = %v, want ErrInvalidPassword", err)
	}
	if _, err := OpenWithPassword(path, ""); !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("Open with empty explicit password error = %v, want ErrInvalidPassword", err)
	}
	if _, err := OpenBytesWithPassword([]byte("%PDF-1.7\n"), "x"); err == nil {
		t.Fatal("truncated encrypted input accepted")
	}
}

func TestEncryptedPDFBytesAPIs(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "aes-128.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := OpenBytes(data); !errors.Is(err, ErrPasswordRequired) {
		t.Fatalf("OpenBytes error = %v", err)
	}
	doc, err := OpenBytesWithPassword(data, "user")
	if err != nil {
		t.Fatal(err)
	}
	if doc.PageCount() != 1 || !doc.Encrypted() {
		t.Fatalf("bytes doc pages=%d encrypted=%v", doc.PageCount(), doc.Encrypted())
	}
	if _, err := OpenBytesWithPassword(data, "wrong"); !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("wrong bytes password error = %v", err)
	}
}
