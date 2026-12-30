package commands

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGenerateSysoReadableByFileVersionInfo(t *testing.T) {
	previous := DisableFooter
	t.Cleanup(func() { DisableFooter = previous })

	type versionInfo struct {
		ProductName     string
		FileDescription string
		CompanyName     string
		ProductVersion  string
		FileVersion     string
	}

	const infoJSON = `{
		"fixed": {
			"file_version": "0.1.0"
		},
		"info": {
			"0409": {
				"ProductVersion": "0.1.0",
				"CompanyName": "My Company",
				"FileDescription": "My Product Description",
				"LegalCopyright": "© now, My Company",
				"ProductName": "My Product",
				"Comments": "This is a comment"
			}
		}
	}`

	options := sysoTestOptions(t)
	appDir := t.TempDir()
	infoPath := filepath.Join(appDir, "info.json")
	if err := os.WriteFile(infoPath, []byte(infoJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "go.mod"), []byte("module example.com/syso6313\n\ngo 1.25.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "main.go"), []byte("package main\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	options.Info = infoPath
	options.Out = filepath.Join(appDir, "wails_windows_amd64.syso")
	if err := GenerateSyso(options); err != nil {
		t.Fatal(err)
	}

	exePath := filepath.Join(appDir, "app.exe")
	build := exec.Command("go", "build", "-tags", "production", "-trimpath", "-buildvcs=false", "-ldflags=-w -s -H windowsgui", "-o", exePath, ".")
	build.Dir = appDir
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=windows", "GOARCH=amd64")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, output)
	}

	const script = `
[System.Diagnostics.FileVersionInfo]::GetVersionInfo($env:WAILS_TEST_EXE) |
	Select-Object ProductName, FileDescription, CompanyName, ProductVersion, FileVersion |
	ConvertTo-Json -Compress
`
	query := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	query.Env = append(os.Environ(), "WAILS_TEST_EXE="+exePath)
	output, err := query.CombinedOutput()
	if err != nil {
		t.Fatalf("FileVersionInfo query failed: %v\n%s", err, output)
	}

	var got versionInfo
	if err := json.Unmarshal(output, &got); err != nil {
		t.Fatalf("failed to decode FileVersionInfo JSON %q: %v", output, err)
	}
	want := versionInfo{
		ProductName:     "My Product",
		FileDescription: "My Product Description",
		CompanyName:     "My Company",
		ProductVersion:  "0.1.0",
		FileVersion:     "0.1.0",
	}
	if got != want {
		t.Errorf("FileVersionInfo = %+v, want %+v", got, want)
	}
}
