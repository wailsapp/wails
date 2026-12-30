package commands

import (
	"bytes"
	"debug/pe"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tc-hib/winres/version"
	"github.com/wailsapp/wails/v3/internal/iconfile"
)

func TestGenerateSysoWithGeneratedIcon(t *testing.T) {
	previous := DisableFooter
	t.Cleanup(func() { DisableFooter = previous })
	options := sysoTestOptions(t)
	artwork, err := buildAssets.ReadFile("build_assets/appicon.png")
	if err != nil {
		t.Fatal(err)
	}
	var icon bytes.Buffer
	if err := iconfile.Encode(&icon, bytes.NewReader(artwork), []int{16, 256, 48, 16}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(options.Icon, icon.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if err := GenerateSyso(options); err != nil {
		t.Fatal(err)
	}
	object, err := pe.Open(options.Out)
	if err != nil {
		t.Fatal(err)
	}
	defer object.Close()
	if object.Machine != pe.IMAGE_FILE_MACHINE_AMD64 {
		t.Errorf("COFF machine = %#x, want amd64", object.Machine)
	}
}

func sysoTestOptions(t *testing.T) *SysoOptions {
	t.Helper()
	root := t.TempDir()
	icon, err := buildAssets.ReadFile("build_assets/windows/icon.ico")
	if err != nil {
		t.Fatal(err)
	}
	iconPath, manifestPath := filepath.Join(root, "icon.ico"), filepath.Join(root, "app.manifest")
	if err := os.WriteFile(iconPath, icon, 0600); err != nil {
		t.Fatal(err)
	}
	manifest := `<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0"><assemblyIdentity name="Example" version="1.0.0.0" type="win32" processorArchitecture="*"/></assembly>`
	if err := os.WriteFile(manifestPath, []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	return &SysoOptions{Icon: iconPath, Manifest: manifestPath, Out: filepath.Join(root, "output.syso"), Arch: "amd64"}
}

func TestGenerateSysoArchitectures(t *testing.T) {
	previous := DisableFooter
	t.Cleanup(func() { DisableFooter = previous })
	for _, tc := range []struct {
		arch    string
		machine uint16
	}{
		{"amd64", pe.IMAGE_FILE_MACHINE_AMD64},
		{"arm64", pe.IMAGE_FILE_MACHINE_ARM64},
		{"386", pe.IMAGE_FILE_MACHINE_I386},
		{"unsupported", 0},
	} {
		t.Run(tc.arch, func(t *testing.T) {
			options := sysoTestOptions(t)
			options.Arch = tc.arch
			if err := os.WriteFile(options.Out, []byte("previous object"), 0600); err != nil {
				t.Fatal(err)
			}
			err := GenerateSyso(options)
			if tc.machine == 0 {
				if err == nil || !strings.Contains(err.Error(), "not supported") {
					t.Errorf("error=%v, want unsupported architecture", err)
				}
				got, err := os.ReadFile(options.Out)
				if err != nil || string(got) != "previous object" {
					t.Errorf("previous output=%q, error=%v", got, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			object, err := pe.Open(options.Out)
			if err != nil {
				t.Fatal(err)
			}
			defer object.Close()
			if object.Machine != tc.machine {
				t.Errorf("COFF machine=%#x, want %#x", object.Machine, tc.machine)
			}
		})
	}
}

func TestEnsureFileVersionString(t *testing.T) {
	t.Run("missing FileVersion prefers fixed.file_version over ProductVersion", func(t *testing.T) {
		infoJSON := []byte(`{
			"fixed": {"file_version": "0.1.0"},
			"info": {
				"0409": {
					"ProductVersion": "1.2.3",
					"ProductName": "My Product"
				}
			}
		}`)
		var v version.Info
		if err := v.UnmarshalJSON(infoJSON); err != nil {
			t.Fatal(err)
		}
		if err := ensureFileVersionString(&v, infoJSON); err != nil {
			t.Fatal(err)
		}
		table := *v.Table()[0x0409]
		if got := table[version.FileVersion]; got != "0.1.0" {
			t.Errorf("FileVersion = %q, want %q", got, "0.1.0")
		}
		if got := table[version.ProductVersion]; got != "1.2.3" {
			t.Errorf("ProductVersion = %q, want %q", got, "1.2.3")
		}
	})

	t.Run("empty FileVersion falls back to ProductVersion", func(t *testing.T) {
		infoJSON := []byte(`{
			"info": {
				"0409": {
					"FileVersion": "",
					"ProductVersion": "1.2.3",
					"ProductName": "My Product"
				}
			}
		}`)
		var v version.Info
		if err := v.UnmarshalJSON(infoJSON); err != nil {
			t.Fatal(err)
		}
		if err := ensureFileVersionString(&v, infoJSON); err != nil {
			t.Fatal(err)
		}
		if got := (*v.Table()[0x0409])[version.FileVersion]; got != "1.2.3" {
			t.Errorf("FileVersion = %q, want %q", got, "1.2.3")
		}
	})

	t.Run("explicit FileVersion is preserved", func(t *testing.T) {
		infoJSON := []byte(`{
			"fixed": {"file_version": "0.1.0"},
			"info": {
				"0409": {
					"FileVersion": "2.3.4",
					"ProductVersion": "1.2.3"
				}
			}
		}`)
		var v version.Info
		if err := v.UnmarshalJSON(infoJSON); err != nil {
			t.Fatal(err)
		}
		if err := ensureFileVersionString(&v, infoJSON); err != nil {
			t.Fatal(err)
		}
		if got := (*v.Table()[0x0409])[version.FileVersion]; got != "2.3.4" {
			t.Errorf("FileVersion = %q, want %q", got, "2.3.4")
		}
	})

	t.Run("multiple languages fill only missing entries", func(t *testing.T) {
		infoJSON := []byte(`{
			"info": {
				"0409": {"ProductVersion": "1.2.3"},
				"040c": {"FileVersion": "9.9.9", "ProductVersion": "1.2.3"},
				"0411": {"FileVersion": "", "ProductVersion": "3.4.5"}
			}
		}`)
		var v version.Info
		if err := v.UnmarshalJSON(infoJSON); err != nil {
			t.Fatal(err)
		}
		if err := ensureFileVersionString(&v, infoJSON); err != nil {
			t.Fatal(err)
		}
		tables := v.Table()
		want := map[uint16]string{
			0x0409: "1.2.3",
			0x040c: "9.9.9",
			0x0411: "3.4.5",
		}
		for langID, wantVer := range want {
			if got := (*tables[langID])[version.FileVersion]; got != wantVer {
				t.Errorf("lang %04x FileVersion = %q, want %q", langID, got, wantVer)
			}
		}
	})

	t.Run("empty and nil tables are left unchanged", func(t *testing.T) {
		infoJSON := []byte(`{
			"fixed": {"file_version": "0.1.0"},
			"info": {
				"0409": {},
				"040c": null
			}
		}`)
		var v version.Info
		if err := v.UnmarshalJSON(infoJSON); err != nil {
			t.Fatal(err)
		}
		if err := ensureFileVersionString(&v, infoJSON); err != nil {
			t.Fatal(err)
		}
		tables := v.Table()
		if tables[0x0409] == nil || len(*tables[0x0409]) != 0 {
			t.Errorf("lang 0409 table = %v, want empty", tables[0x0409])
		}
		if tables[0x040c] != nil {
			t.Errorf("lang 040c table = %v, want nil", tables[0x040c])
		}
	})

	t.Run("missing fixed.file_version and ProductVersion leaves table unchanged", func(t *testing.T) {
		infoJSON := []byte(`{
			"info": {
				"0409": {"ProductName": "My Product"}
			}
		}`)
		var v version.Info
		if err := v.UnmarshalJSON(infoJSON); err != nil {
			t.Fatal(err)
		}
		if err := ensureFileVersionString(&v, infoJSON); err != nil {
			t.Fatal(err)
		}
		table := *v.Table()[0x0409]
		if got, ok := table[version.FileVersion]; ok {
			t.Errorf("FileVersion = %q (present), want absent", got)
		}
		if got := table[version.ProductName]; got != "My Product" {
			t.Errorf("ProductName = %q, want %q", got, "My Product")
		}
	})

	t.Run("invalid JSON returns error", func(t *testing.T) {
		var v version.Info
		if err := ensureFileVersionString(&v, []byte("{")); err == nil {
			t.Fatal("expected error for invalid JSON, got nil")
		}
	})

	t.Run("NUL character in fallback version returns error", func(t *testing.T) {
		infoJSON := []byte(`{
			"fixed": {"file_version": "1.0\u0000.0"},
			"info": {
				"0409": {"ProductName": "My Product"}
			}
		}`)
		var v version.Info
		if err := v.UnmarshalJSON(infoJSON); err != nil {
			t.Fatal(err)
		}
		if err := ensureFileVersionString(&v, infoJSON); err == nil {
			t.Fatal("expected error for NUL character in file_version, got nil")
		}
	})
}
