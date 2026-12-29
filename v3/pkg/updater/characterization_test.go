package updater

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha512"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordingHost struct{ log []string }

func (h *recordingHost) Emit(name string, data ...any) bool {
	line := name
	for _, d := range data {
		switch v := d.(type) {
		case Meta:
			line += fmt.Sprintf(" current=%s skipped=%s", v.CurrentVersion, v.SkippedVersion)
		case *Release:
			line += " release=" + v.Version
		default:
			line += fmt.Sprintf(" %T", v)
		}
	}
	h.log = append(h.log, line)
	return false
}
func (h *recordingHost) OnEvent(name string, _ func(any)) func() {
	h.log = append(h.log, "on "+name)
	return func() { h.log = append(h.log, "off "+name) }
}
func (h *recordingHost) OpenWindow(WindowOptions) WindowHandle { return &sizedWindow{h} }
func (h *recordingHost) Quit()                                 {}

type sizedWindow struct{ h *recordingHost }

func (*sizedWindow) EmitEvent(string, ...any) bool { return false }
func (*sizedWindow) Show()                         {}
func (w *sizedWindow) Close()                      { w.h.log = append(w.h.log, "close window") }
func (w *sizedWindow) SetSize(x, y int)            { w.h.log = append(w.h.log, fmt.Sprintf("size %dx%d", x, y)) }

func TestStateReplayAndWindowSizeSnapshot(t *testing.T) {
	host := &recordingHost{}
	u := &Updater{host: host, cfg: &Config{CurrentVersion: "1.0.0"}, pending: &Release{Version: "2.0.0"}, underway: &Release{Version: "2.0.0"}}
	u.session = &windowSession{handle: &sizedWindow{host}}
	for _, state := range []State{
		StateUnconfigured, StateIdle, StateChecking, StateUpToDate, StateAvailable,
		StateDownloading, StateVerifying, StateInstalling, StateReady, StateError,
	} {
		host.log = append(host.log, "# "+string(state))
		u.transition(state)
		u.replayStateSnapshot()
	}
	u.handleSkip()
	u.transition(StateReady)
	u.replayStateSnapshot()
	assert.Equal(t, "2.0.0", u.SkippedVersion())
	assert.True(t, u.shouldSkip("2.0.0"))
	assert.False(t, u.shouldSkip(""))
	assert.False(t, u.shouldSkip("3"))
	assertGolden(t, "state-replay.txt", strings.Join(host.log, "\n")+"\n")
}

// A check that finds an update makes room for its notes, before the window hears of it.
func TestCheckGrowsTheOpenWindow(t *testing.T) {
	host := &recordingHost{}
	u := New(host)
	require.NoError(t, u.Init(Config{CurrentVersion: "1.0.0", Providers: []Provider{oneRelease{}}}))
	u.session = &windowSession{handle: &sizedWindow{host}}
	_, err := u.Check(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"size 348x161", EventCheckStarted, "size 520x540", EventUpdateAvailable + " release=2.0.0"}, host.log)
}

// The page goes on showing a download while a check beside it finds nothing or fails, so
// the window keeps its size, too.
func TestCheckBesideADownloadKeepsTheWindowsSize(t *testing.T) {
	host := &recordingHost{}
	failure := EventError + " updater.ErrorInfo"
	for _, test := range []struct {
		during State
		fails  error
		want   []string
	}{
		{StateDownloading, nil, []string{EventCheckStarted, EventNoUpdate}},
		{StateDownloading, io.ErrUnexpectedEOF, []string{EventCheckStarted, failure}},
		{StateReady, nil, []string{EventCheckStarted, EventNoUpdate}},
		{StateReady, io.ErrUnexpectedEOF, []string{EventCheckStarted, failure}},
		{StateError, nil, []string{"size 348x161", EventCheckStarted, "size 348x161", EventNoUpdate}},
		{StateError, io.ErrUnexpectedEOF, []string{"size 348x161", EventCheckStarted, "size 420x290", failure}},
	} {
		u := New(host)
		require.NoError(t, u.Init(Config{CurrentVersion: "1.0.0", Providers: []Provider{nothingNew{err: test.fails}}}))
		u.session = &windowSession{handle: &sizedWindow{host}}
		u.transition(test.during)
		host.log = nil
		_, err := u.Check(t.Context())
		assert.Equal(t, test.fails != nil, err != nil, err)
		assert.Equal(t, test.want, host.log, "%s, %v", test.during, test.fails)
	}
}

type nothingNew struct {
	oneRelease
	err error
}

func (p nothingNew) Check(context.Context, CheckRequest) (*Release, error) { return nil, p.err }

// The own page starts with "Checking for Updates…". Told of the check again, it would wait
// for another result. Other pages may start with anything.
func TestReplayOfACheckIsForOtherPages(t *testing.T) {
	assert.Contains(t, defaultWindowHTML, `id="root" data-state="checking"`)
	for page, want := range map[*BuiltinWindow][]string{
		nil:                     {EventMeta + " current=1.0.0 skipped="},
		{CSS: "body{}"}:         {EventMeta + " current=1.0.0 skipped="},
		{HTML: "<html></html>"}: {EventMeta + " current=1.0.0 skipped=", EventCheckStarted},
	} {
		host := &recordingHost{}
		u := &Updater{host: host, cfg: &Config{CurrentVersion: "1.0.0"}, state: StateChecking}
		if page != nil {
			u.cfg.Window = page
		}
		u.session = u.openSession(t.Context())
		host.log = nil
		u.replayStateSnapshot()
		assert.Equal(t, want, host.log)
	}
}

type oneRelease struct{}

func (oneRelease) Name() string { return "one" }
func (oneRelease) Check(context.Context, CheckRequest) (*Release, error) {
	return &Release{Version: "2.0.0"}, nil
}
func (oneRelease) Download(context.Context, *Release, io.Writer, func(int64, int64)) error {
	return nil
}

func TestSessionWiringSnapshot(t *testing.T) {
	host := &recordingHost{}
	u := &Updater{host: host}
	none := u.openSession(t.Context())
	assert.Equal(t, windowModeNone, none.mode)
	assert.Empty(t, host.log, "an unconfigured updater wires nothing")

	u.cfg = &Config{Window: BYOWindow(&sizedWindow{host})}
	session := u.openSession(t.Context())
	session.close()
	session.close()
	(*windowSession)(nil).close()
	assertGolden(t, "session-wiring.txt", strings.Join(host.log, "\n")+"\n")
}

func TestHelperModeRejections(t *testing.T) {
	if os.Getenv("WAILS_TEST_HELPER_CHILD") == "1" {
		HandleHelperMode()
		os.Exit(0)
	}
	dir := t.TempDir()
	present := filepath.Join(dir, "present")
	require.NoError(t, os.WriteFile(present, []byte("x"), 0o600))
	for _, tc := range []struct {
		name, target, staged, ready string
		code                        int
		status                      string
	}{
		{"missing variables", "", "", "status", 2, "error: missing helper target or staged artifact"},
		{"missing target", filepath.Join(dir, "no"), present, "status", 10, "error: target is unavailable: "},
		{"missing payload", present, filepath.Join(dir, "no"), "status", 11, "error: staged artifact is unavailable: "},
		{"unwritable status", present, present, filepath.Join("no", "status"), 3, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ready := filepath.Join(t.TempDir(), tc.ready)
			cmd := exec.Command(os.Args[0], "-test.run=^TestHelperModeRejections$")
			cmd.Env = append(os.Environ(), "WAILS_TEST_HELPER_CHILD=1", envHelperMode+"=1",
				envHelperTarget+"="+tc.target, envHelperNew+"="+tc.staged, envHelperReady+"="+ready)
			err := cmd.Run()
			var exit *exec.ExitError
			require.ErrorAs(t, err, &exit)
			assert.Equal(t, tc.code, exit.ExitCode())
			if tc.status != "" {
				data, err := os.ReadFile(ready)
				require.NoError(t, err)
				assert.True(t, strings.HasPrefix(string(data), tc.status), string(data))
			}
		})
	}
	t.Setenv(envHelperMode, "0")
	HandleHelperMode() // returns: not a helper
	assert.NoError(t, signalHelperStatus("", "ignored"))
}

func TestCopyHelpers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks")
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	require.NoError(t, os.MkdirAll(filepath.Join(source, "a", "b"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(source, "a", "b", "f"), []byte("data"), 0o640))
	require.NoError(t, os.Symlink("a/b/f", filepath.Join(source, "link")))

	copied := filepath.Join(dir, "copy")
	require.NoError(t, copyAny(source, copied))
	data, err := os.ReadFile(filepath.Join(copied, "link"))
	require.NoError(t, err)
	assert.Equal(t, "data", string(data))
	link, err := os.Readlink(filepath.Join(copied, "link"))
	require.NoError(t, err)
	assert.Equal(t, "a/b/f", link)

	single := filepath.Join(dir, "single")
	require.NoError(t, copyAny(filepath.Join(source, "a", "b", "f"), single))
	assert.ErrorIs(t, copyAny(filepath.Join(dir, "absent"), single), os.ErrNotExist)
	assert.Error(t, copyFile(single, filepath.Join(dir, "absent", "x"), 0o600))
	assert.Error(t, copyFile(filepath.Join(dir, "absent"), single, 0o600))
	assert.Error(t, copyTree(source, single), "destination is a file")

	broken := filepath.Join(dir, "broken")
	launched := &launchRecorder{}
	require.NoError(t, restoreFromBackup(copied, broken, launched))
	assert.DirExists(t, broken)
	assert.ErrorContains(t, restoreFromBackup(filepath.Join(dir, "absent"), broken, launched), "restore: ")
}

type launchRecorder struct{ paths []string }

func (l *launchRecorder) launch(path string) error { l.paths = append(l.paths, path); return nil }

func TestProcessProbes(t *testing.T) {
	assert.False(t, isAlive(0))
	assert.False(t, isAlive(-1))
	assert.True(t, isAlive(os.Getpid()))
	assert.NoError(t, waitForPID(0, 150000000))
	// With no time budget even a dead pid is reported as alive.
	assert.EqualError(t, waitForPID(0, 0), "pid 0 still alive after 0s")
	assert.EqualError(t, waitForPID(os.Getpid(), 0), fmt.Sprintf("pid %d still alive after 0s", os.Getpid()))
	assert.ErrorContains(t, waitForPID(os.Getpid(), 150000000), "still alive after 150ms")
}

func TestHelperLogFallsBackToStderr(t *testing.T) {
	log := openHelperLog(filepath.Join(t.TempDir(), "absent", "log"))
	assert.Equal(t, os.Stderr, log.w)
	log.Close()
}

func TestVerifierInputs(t *testing.T) {
	for algo, size := range map[string]int{"": 32, "sha256": 32, "sha512": 64} {
		h, err := digestHasher(algo)
		require.NoError(t, err)
		assert.Equal(t, size, h.Size())
	}
	_, err := digestHasher("md5")
	assert.EqualError(t, err, `updater: unknown digest algorithm "md5"`)
	v, err := verifierFor("")
	assert.Nil(t, v)
	assert.NoError(t, err)
	_, err = verifierFor("rsa")
	assert.EqualError(t, err, `updater: unsupported signature algorithm "rsa"`)

	edPublic, edPrivate, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	edDER, err := x509.MarshalPKIXPublicKey(edPublic)
	require.NoError(t, err)
	p384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	p384DER, err := x509.MarshalPKIXPublicKey(&p384.PublicKey)
	require.NoError(t, err)

	for _, encoded := range [][]byte{edPublic, edDER, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: edDER})} {
		got, err := parseEd25519Public(encoded)
		require.NoError(t, err)
		assert.Equal(t, edPublic, got)
	}
	_, err = parseEd25519Public([]byte("junk"))
	assert.ErrorContains(t, err, "updater: ed25519 public key parse: ")
	_, err = parseEd25519Public(p384DER)
	assert.EqualError(t, err, "updater: ed25519 public key has wrong type *ecdsa.PublicKey")
	_, err = parseECDSAPublic([]byte("junk"))
	assert.ErrorContains(t, err, "updater: ecdsa public key parse: ")
	_, err = parseECDSAPublic(edDER)
	assert.EqualError(t, err, "updater: ecdsa public key has wrong type ed25519.PublicKey")

	digest := sha512.Sum512([]byte("artifact"))
	signature, err := edPrivate.Sign(nil, digest[:], &ed25519.Options{Hash: 7}) // crypto.SHA512
	require.NoError(t, err)
	ph := ed25519phVerifier{}
	assert.NoError(t, ph.verify(digest[:], &Verification{Signature: signature}, edPublic))
	assert.EqualError(t, ph.verify(digest[:32], &Verification{Signature: signature}, edPublic), "updater: ed25519ph requires sha512 digest, got 32 bytes")
	assert.ErrorContains(t, ph.verify(digest[:], &Verification{Signature: make([]byte, 64)}, edPublic), "updater: ed25519ph signature did not verify: ")
	assert.Error(t, ph.verify(digest[:], &Verification{}, []byte("junk")))

	ec := ecdsaP256Verifier{}
	assert.EqualError(t, ec.verify(digest[:32], &Verification{}, p384DER), "updater: ecdsa-p256 requires P-256 key, got P-384")
	assert.Error(t, ec.verify(digest[:32], &Verification{}, []byte("junk")))

	_, _, err = splitECDSASig([]byte("junk"))
	assert.ErrorContains(t, err, "updater: ecdsa signature format unrecognised: ")
	_, _, err = splitECDSASig([]byte{0x30, 6, 2, 1, 1, 2, 1, 2, 0})
	assert.EqualError(t, err, "updater: ecdsa signature has trailing data")
	r, s, err := splitECDSASig([]byte{0x30, 6, 2, 1, 1, 2, 1, 2})
	require.NoError(t, err)
	assert.Equal(t, "1 2", r.String()+" "+s.String())
}

func TestExtractionFailures(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, data, 0o600))
		return path
	}
	bad := write("bad.zip", []byte("not a zip"))
	assert.ErrorContains(t, extractZip(bad, t.TempDir()), "updater: zip open: ")
	_, extracted, err := maybeExtractInto(write("bad2.zip", []byte("PK\x03\x04broken")))
	assert.False(t, extracted)
	assert.Error(t, err)
	assert.ErrorContains(t, extractTarGz(filepath.Join(dir, "absent"), dir), "updater: tar.gz open: ")
	assert.ErrorContains(t, extractTarGz(bad, t.TempDir()), "updater: gzip: ")
	var compressed bytes.Buffer
	gz := gzip.NewWriter(&compressed)
	_, _ = gz.Write(bytes.Repeat([]byte("junk"), 300))
	require.NoError(t, gz.Close())
	assert.ErrorContains(t, extractTarGz(write("junk.tar.gz", compressed.Bytes()), t.TempDir()), "updater: tar: ")

	// A file entry that collides with a directory, for each format.
	compressed.Reset()
	gz = gzip.NewWriter(&compressed)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "x/", Typeflag: tar.TypeDir, Mode: 0o755}))
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "x", Typeflag: tar.TypeReg, Mode: 0o644}))
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	assert.ErrorContains(t, extractTarGz(write("clash.tar.gz", compressed.Bytes()), t.TempDir()), "updater: tar create: ")

	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	_, err = zw.Create("x/")
	require.NoError(t, err)
	_, err = zw.Create("x")
	require.NoError(t, err)
	require.NoError(t, zw.Close())
	assert.ErrorContains(t, extractZip(write("clash.zip", archive.Bytes()), t.TempDir()), "updater: zip create: ")

	for mode, want := range map[os.FileMode]os.FileMode{0: 0o644, 0o700: 0o700, os.ModeSetuid | 0o750: 0o750} {
		assert.Equal(t, want, fileModeFrom(mode), mode)
	}
	assert.Equal(t, os.FileMode(0o755), dirModeFrom(0))
}

func TestSmallHelpers(t *testing.T) {
	assert.EqualError(t, joinErrors("p", nil), "p")
	_, err := findProvider(nil, "gone")
	assert.EqualError(t, err, `updater: provider "gone" is no longer registered`)
	for _, name := range []string{"", ".", "..", "/"} {
		tmp := filepath.Join(t.TempDir(), "partial")
		require.NoError(t, os.WriteFile(tmp, nil, 0o600))
		final, err := finaliseDownload(tmp, name)
		require.NoError(t, err)
		assert.Equal(t, "wails-update.bin", filepath.Base(final), name)
	}
	_, err = finaliseDownload(filepath.Join(t.TempDir(), "absent"), "x")
	assert.ErrorContains(t, err, "updater: finalise: ")
}
