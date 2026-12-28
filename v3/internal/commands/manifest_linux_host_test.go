package commands

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

func linuxPackageFixture(t testing.TB) (*manifestHandler, pipeline.PackageSpec) {
	t.Helper()
	root := t.TempDir()
	if err := GenerateBuildAssets(&BuildAssetsOptions{Dir: filepath.Join(root, "assets"), Name: "example", BinaryName: "example", ProductName: "Example", ProductVersion: "1.0.0", Silent: true}); err != nil {
		t.Fatal(err)
	}
	for _, directory := range []string{"bin", "dist"} {
		if err := os.MkdirAll(filepath.Join(root, directory), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for name, data := range map[string]string{"example": "primary payload", "helper": "companion payload"} {
		if err := os.WriteFile(filepath.Join(root, "bin", name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	spec := packageTestSpec("linux", "amd64", "deb")
	spec.Assets = "assets"
	spec.Project.Kind = "cli"
	spec.Companions = []pipeline.NamedBinary{{Name: "helper", Path: "bin/helper", Kind: "cli"}}
	return &manifestHandler{root: root}, spec
}

func TestLinuxPackageBinariesExecutableWithWindowsSourceModes(t *testing.T) {
	handler, spec := linuxPackageFixture(t)
	if _, err := handler.packageLinux(t.Context(), spec); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(handler.root, spec.Output))
	if err != nil {
		t.Fatal(err)
	}
	payload := debTarMember(t, data, "data.tar.gz")
	for name, want := range map[string]string{"usr/local/bin/example": "primary payload", "usr/bin/helper": "companion payload"} {
		archive := tar.NewReader(bytes.NewReader(payload))
		found := false
		for {
			entry, err := archive.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimPrefix(entry.Name, "./") != name {
				continue
			}
			found = true
			if entry.Mode&0777 != 0755 {
				t.Errorf("%s mode=%#o, want 0755", name, entry.Mode)
			}
			contents, err := io.ReadAll(archive)
			if err != nil || string(contents) != want {
				t.Errorf("%s payload=%q err=%v", name, contents, err)
			}
			break
		}
		if !found {
			t.Errorf("missing %s", name)
		}
	}
}

func TestLinuxPackagesNameNoLicenseOrHomepageByDefault(t *testing.T) {
	for _, format := range []string{"deb", "rpm"} {
		t.Run(format, func(t *testing.T) {
			handler, spec := linuxPackageFixture(t)
			spec.Format, spec.Output = format, "dist/example."+format
			if _, err := handler.packageLinux(t.Context(), spec); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(handler.root, spec.Output))
			if err != nil {
				t.Fatal(err)
			}
			if format == "rpm" {
				const name, license, url = 1000, 1014, 1020
				tags := rpmHeaderStrings(t, data)
				if tags[name] != "example" {
					t.Fatalf("package name = %q, want example", tags[name])
				}
				if tags[license] != "" || tags[url] != "" {
					t.Errorf("license = %q and homepage = %q, which the project didn't give", tags[license], tags[url])
				}
				return
			}
			metadata := debTarMember(t, data, "control.tar.gz")
			if !bytes.Contains(metadata, []byte("example")) {
				t.Fatal("package metadata not found")
			}
			for _, text := range []string{"wails.io", "Homepage:", "License:"} {
				if bytes.Contains(metadata, []byte(text)) {
					t.Errorf("package metadata contains %q, which the project didn't give", text)
				}
			}
		})
	}
}

// rpmHeaderStrings returns the string tags of an RPM's main header. The file
// starts with a 96-byte lead and a signature header padded to 8 bytes.
func rpmHeaderStrings(t *testing.T, data []byte) map[uint32]string {
	t.Helper()
	header := func(offset int) (entries, store []byte, end int) {
		if len(data) < offset+16 || !bytes.Equal(data[offset:offset+3], []byte{0x8e, 0xad, 0xe8}) {
			t.Fatalf("no RPM header at offset %d", offset)
		}
		storeStart := offset + 16 + 16*int(binary.BigEndian.Uint32(data[offset+8:]))
		end = storeStart + int(binary.BigEndian.Uint32(data[offset+12:]))
		if end > len(data) {
			t.Fatalf("truncated RPM header at offset %d", offset)
		}
		return data[offset+16 : storeStart], data[storeStart:end], end
	}
	_, _, signatureEnd := header(96)
	entries, store, _ := header((signatureEnd + 7) &^ 7)
	tags := map[uint32]string{}
	for ; len(entries) > 0; entries = entries[16:] {
		// Types 6 and 9 are a string and a translatable string.
		if kind := binary.BigEndian.Uint32(entries[4:]); kind == 6 || kind == 9 {
			value, _, _ := bytes.Cut(store[binary.BigEndian.Uint32(entries[8:]):], []byte{0})
			tags[binary.BigEndian.Uint32(entries)] = string(value)
		}
	}
	return tags
}

// DEB's short-named ar members allow an independent stdlib-only payload check.
func debTarMember(t *testing.T, data []byte, member string) []byte {
	t.Helper()
	if !bytes.HasPrefix(data, []byte("!<arch>\n")) {
		t.Fatal("not a DEB ar archive")
	}
	for offset := 8; offset+60 <= len(data); {
		header := data[offset : offset+60]
		size, err := strconv.Atoi(strings.TrimSpace(string(header[48:58])))
		if err != nil || size < 0 || size > len(data)-offset-60 {
			t.Fatal("invalid ar member size")
		}
		name := strings.TrimRight(strings.TrimSpace(string(header[:16])), "/")
		if name == member {
			reader, err := gzip.NewReader(bytes.NewReader(data[offset+60 : offset+60+size]))
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			contents, err := io.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			return contents
		}
		offset += 60 + size + size%2
	}
	t.Fatalf("missing %s", member)
	return nil
}
