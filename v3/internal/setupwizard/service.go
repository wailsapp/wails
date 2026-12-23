package setupwizard

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/features"
)

// This file is what the setup wizard does, apart from how it is asked. The HTTP
// handlers in wizard.go answer the browser with these methods, and the native
// wizard calls them in its own process, so both front ends share one backend.

// NewNative prepares a wizard for a front end in this process: it collects the
// system information the web wizard gathers when its server starts, and starts no
// server and opens no browser.
func NewNative() *Wizard {
	w := New()
	w.initSystemInfo()
	return w
}

// State is the wizard's state as the web wizard's /api/state reports it.
func (w *Wizard) State() WizardState {
	w.stateMu.RLock()
	defer w.stateMu.RUnlock()
	state := w.state
	state.WakeEnabled = features.WakeEnabled()
	return state
}

// CheckDependencies checks what a Wails desktop build needs on this machine and
// remembers the answer.
func (w *Wizard) CheckDependencies() []DependencyStatus {
	deps := w.checkAllDependencies()
	w.stateMu.Lock()
	w.state.Dependencies = deps
	w.stateMu.Unlock()
	return deps
}

// CheckMobileDependencies checks the iOS and Android toolchains asked for.
func (w *Wizard) CheckMobileDependencies(ios, android bool) []DependencyStatus {
	return w.checkMobileDependencies(ios, android)
}

// InstallDependency runs an install command from a dependency check. Only a
// command of an approved package-manager shape runs; anything else is refused.
func (w *Wizard) InstallDependency(command string) InstallResponse {
	safeCmd, elevatedCmd, args, ok := getSafeCommand(strings.Fields(command))
	if !ok {
		return InstallResponse{Success: false, Error: "command is not an approved dependency installer command"}
	}
	cmdArgs := args
	if elevatedCmd != "" {
		cmdArgs = append([]string{elevatedCmd}, args...)
	}
	output, err := exec.Command(safeCmd, cmdArgs...).CombinedOutput()
	if err != nil {
		return InstallResponse{Success: false, Output: string(output), Error: err.Error()}
	}
	return InstallResponse{Success: true, Output: string(output)}
}

// Docker reports Docker and the cross-compilation image, keeping the progress of
// a download that is under way.
func (w *Wizard) Docker() DockerStatus {
	fresh := w.checkDocker()
	w.dockerMu.Lock()
	defer w.dockerMu.Unlock()
	switch w.dockerStatus.PullStatus {
	case "pulling", "complete", "error":
		fresh.PullStatus = w.dockerStatus.PullStatus
		fresh.PullProgress = w.dockerStatus.PullProgress
		fresh.PullMessage = w.dockerStatus.PullMessage
		fresh.PullError = w.dockerStatus.PullError
		fresh.BytesTotal = w.dockerStatus.BytesTotal
		fresh.BytesDone = w.dockerStatus.BytesDone
		fresh.LayerCount = w.dockerStatus.LayerCount
		fresh.LayersDone = w.dockerStatus.LayersDone
	}
	w.dockerStatus = fresh
	return fresh
}

// DockerProgress is the download's progress as last recorded, without asking
// Docker again: cheap enough to poll several times a second.
func (w *Wizard) DockerProgress() DockerStatus {
	w.dockerMu.RLock()
	defer w.dockerMu.RUnlock()
	return w.dockerStatus
}

// StartDockerPull downloads the cross-compilation image in the background. It
// does nothing while a download is under way or once the wizard is finishing.
func (w *Wizard) StartDockerPull() {
	w.startDockerPull()
}

// DockerLogs is the output of the last image download.
func (w *Wizard) DockerLogs() string {
	w.dockerMu.RLock()
	defer w.dockerMu.RUnlock()
	return w.dockerBuildLogs
}

// Defaults loads the global project defaults, taking the author's name from Git
// when none is saved.
func (w *Wizard) Defaults() (GlobalDefaults, error) {
	defaults, err := LoadGlobalDefaults()
	if err != nil {
		return defaults, err
	}
	if defaults.Author.Name == "" {
		if name, err := execCommand("git", "config", "--global", "user.name"); err == nil && name != "" {
			defaults.Author.Name = name
		}
	}
	return defaults, nil
}

// SaveDefaults saves the author and project defaults, leaving the rest of the
// saved file (signing, targets) as it is on disk, and returns the file's path.
func (w *Wizard) SaveDefaults(updated GlobalDefaults) (string, error) {
	err := updateDefaults(func(existing *GlobalDefaults) error {
		existing.Author = updated.Author
		existing.Project = updated.Project
		return nil
	})
	if err != nil {
		return "", err
	}
	path, _ := GetDefaultsPath()
	return path, nil
}

// SigningStatus reports what is configured for signing on each platform and
// which signing tools this machine has.
func (w *Wizard) SigningStatus() SigningStatus {
	return checkSigningStatus()
}

// Signing loads the global signing configuration.
func (w *Wizard) Signing() (SigningDefaults, error) {
	defaults, err := LoadGlobalDefaults()
	return defaults.Signing, err
}

// SaveSigning replaces the global signing configuration.
func (w *Wizard) SaveSigning(signing SigningDefaults) error {
	return updateDefaults(func(defaults *GlobalDefaults) error {
		defaults.Signing = signing
		return nil
	})
}

// NotarizeResult answers a request to store notarisation credentials.
type NotarizeResult struct {
	Success bool
	// Pending is true while the terminal window asking for the password is open.
	Pending bool
	// Command is what runs in that window.
	Command string
	Error   string
}

func (r NotarizeResult) wire() map[string]any {
	if !r.Success {
		return map[string]any{"success": false, "error": r.Error}
	}
	return map[string]any{"success": true, "pending": r.Pending, "command": r.Command}
}

// CreateNotarizationProfile opens a terminal window in which notarytool asks for
// the app-specific password, so the password never passes through the wizard.
// NotarizationStatus follows that window.
func (w *Wizard) CreateNotarizationProfile(profileName, appleID, teamID string) NotarizeResult {
	if runtime.GOOS != "darwin" {
		return NotarizeResult{Error: "Notarisation profiles can only be created on macOS"}
	}
	profileName, okProfile := notarizeFieldClean(profileName)
	appleID, okAppleID := notarizeFieldClean(appleID)
	teamID, okTeamID := notarizeFieldClean(teamID)
	if !okProfile || !okAppleID || !okTeamID {
		return NotarizeResult{Error: "Profile name, Apple ID and Team ID are all required"}
	}

	w.notarizeMu.Lock()
	if w.notarizeStarting {
		w.notarizeMu.Unlock()
		return NotarizeResult{Error: "A terminal window is already opening. Check your screen for it."}
	}
	if w.notarizeJob != nil {
		if state, _ := w.notarizeJob.snapshot(); state == notarizeStateRunning {
			running := w.notarizeJob
			w.notarizeMu.Unlock()
			// Answering a create for different credentials with the open window
			// would store the window's profile, not the one just typed.
			if !running.matches(profileName, appleID, teamID) {
				return NotarizeResult{Error: "A terminal window is already open for different credentials. Finish or cancel it first."}
			}
			return NotarizeResult{Success: true, Pending: true, Command: running.command}
		}
	}
	// Spawning the window shells out to `open`, so do it with the lock released:
	// status and cancel have to stay answerable while it happens. The sentinel
	// keeps a second create from racing in behind it, and the generation catches
	// a cancel that lands while the window is still opening.
	w.notarizeStarting = true
	startGen := w.notarizeCancelGen
	w.notarizeMu.Unlock()

	job, err := startNotarizeJob(profileName, appleID, teamID)

	w.notarizeMu.Lock()
	w.notarizeStarting = false
	wanted := err == nil && w.notarizeCancelGen == startGen
	if wanted {
		w.notarizeJob = job
	}
	w.notarizeMu.Unlock()

	if err != nil {
		return NotarizeResult{Error: err.Error()}
	}
	if !wanted {
		job.abandon()
		return NotarizeResult{Error: "Cancelled while the terminal window was opening."}
	}
	go w.watchNotarizeJob(job)
	return NotarizeResult{Success: true, Pending: true, Command: job.command}
}

// NotarizeStatus follows the terminal window CreateNotarizationProfile opened:
// State is idle, running, succeeded or failed.
type NotarizeStatus struct {
	State   string
	Error   string
	Command string
}

// NotarizationStatus reports on the terminal window CreateNotarizationProfile
// opened.
func (w *Wizard) NotarizationStatus() NotarizeStatus {
	w.notarizeMu.Lock()
	job := w.notarizeJob
	w.notarizeMu.Unlock()
	if job == nil {
		return NotarizeStatus{State: notarizeStateIdle}
	}
	state, errMsg := job.snapshot()
	return NotarizeStatus{State: state, Error: errMsg, Command: job.command}
}

// CancelNotarization stops waiting on the terminal window. The window itself is
// left alone: it may still be at notarytool's password prompt.
func (w *Wizard) CancelNotarization() {
	// Finish the old job before the slot is free (lock order notarizeMu, then
	// the job's): a new job cannot start until the old one is cancelled, or,
	// if it was already being recorded, has finished recording.
	w.notarizeMu.Lock()
	defer w.notarizeMu.Unlock()
	if job := w.notarizeJob; job != nil {
		job.finish(notarizeStateFailed, "Cancelled")
	}
	w.notarizeJob = nil
	w.notarizeCancelGen++
}

// KeyResult answers a request to create or export a GPG key.
type KeyResult struct {
	Success bool
	KeyID   string
	KeyPath string
	Error   string
	// NeedsPassphrase is set when an export without a passphrase failed, most
	// likely because the key has one.
	NeedsPassphrase bool
}

func (r KeyResult) wire() map[string]any {
	if !r.Success {
		out := map[string]any{"success": false, "error": r.Error}
		if r.NeedsPassphrase {
			out["needsPassphrase"] = true
		}
		return out
	}
	return map[string]any{"success": true, "keyID": r.KeyID, "keyPath": r.KeyPath}
}

// CreateGPGKey generates an RSA 4096 signing key in the user's keyring, exports
// it to a file a build can use and selects it in the global signing defaults.
func (w *Wizard) CreateGPGKey(name, email, passphrase string) KeyResult {
	gpg := gpgBinary()
	if gpg == "" {
		return KeyResult{Error: "gpg is not installed"}
	}
	name, okName := gpgFieldClean(name)
	email, okEmail := gpgFieldClean(email)
	if !okName || !okEmail || !strings.Contains(email, "@") {
		return KeyResult{Error: "A valid name and email are required"}
	}

	// Build a batch key-parameter file in a private temp dir. The passphrase, if
	// any, lives only inside this 0600 file and is removed immediately after.
	tmpDir, err := os.MkdirTemp("", "wails-gpg-*")
	if err != nil {
		return KeyResult{Error: "Failed to create temp dir: " + err.Error()}
	}
	defer os.RemoveAll(tmpDir)

	var params strings.Builder
	params.WriteString("Key-Type: RSA\nKey-Length: 4096\n")
	params.WriteString("Subkey-Type: RSA\nSubkey-Length: 4096\n")
	params.WriteString("Name-Real: " + name + "\n")
	params.WriteString("Name-Email: " + email + "\n")
	params.WriteString("Expire-Date: 0\n")
	if passphrase == "" {
		params.WriteString("%no-protection\n")
	} else {
		params.WriteString("Passphrase: " + strings.ReplaceAll(strings.Trim(passphrase, "\r\n"), "\n", "") + "\n")
	}
	params.WriteString("%commit\n")

	paramFile := filepath.Join(tmpDir, "keyparams")
	if err := os.WriteFile(paramFile, []byte(params.String()), 0o600); err != nil {
		return KeyResult{Error: "Failed to write key params: " + err.Error()}
	}
	// The keys there already are, so the new one can be told from another with
	// the same email.
	before := listGPGSecretKeys()
	cmd := exec.Command(gpg, "--batch", "--pinentry-mode", "loopback", "--gen-key", paramFile)
	if out, err := cmd.CombinedOutput(); err != nil {
		return KeyResult{Error: cleanToolError(string(out), err)}
	}
	keyID := newKeyID(before, listGPGSecretKeys(), email)

	// Export the key to an armoured file. The build pipeline signs DEB/RPM
	// packages with a key *file path* (the Taskfile's PGP_KEY var → `wails3 tool
	// sign --pgp-key`), not a keyring ID — so generating the key alone wouldn't
	// be usable by a build. Export it and record the path alongside the ID.
	keyPath := ""
	if keyID != "" {
		if p, err := exportGPGSecretKey(gpg, keyID, passphrase); err == nil {
			keyPath = p
		}
		// The ID and the file always name the same key: when the export failed,
		// the new ID is saved with no file (the wizard then offers to export it),
		// never beside the previous key's file.
		err := updateDefaults(func(defs *GlobalDefaults) error {
			defs.Signing.Linux.GPGKeyID = keyID
			defs.Signing.Linux.GPGKeyPath = keyPath
			return nil
		})
		// As before: when the defaults cannot be read the key is still reported,
		// so the form shows it rather than offering to generate another.
		var unreadable loadError
		if err != nil && !errors.As(err, &unreadable) {
			return KeyResult{Error: "Key created but failed to save config: " + err.Error()}
		}
	}
	return KeyResult{Success: true, KeyID: keyID, KeyPath: keyPath}
}

// ExportGPGKey exports a keyring key to a file and records its path in the
// global signing defaults. An empty keyID exports the configured key. A build
// signs with a key file, so a key configured by ID alone is not usable.
func (w *Wizard) ExportGPGKey(keyID, passphrase string) KeyResult {
	gpg := gpgBinary()
	if gpg == "" {
		return KeyResult{Error: "gpg is not installed"}
	}
	keyID = strings.TrimSpace(keyID)
	if keyID == "" {
		if defs, err := LoadGlobalDefaults(); err == nil {
			keyID = defs.Signing.Linux.GPGKeyID
		}
	}
	if keyID == "" {
		return KeyResult{Error: "No GPG key id configured to export"}
	}
	keyPath, err := exportGPGSecretKey(gpg, keyID, passphrase)
	if err != nil {
		// The most common cause of a non-interactive export failure is a
		// passphrase-protected key with no passphrase supplied.
		return KeyResult{Error: cleanToolError("", err), NeedsPassphrase: passphrase == ""}
	}
	err = updateDefaults(func(defs *GlobalDefaults) error {
		defs.Signing.Linux.GPGKeyID = keyID
		defs.Signing.Linux.GPGKeyPath = keyPath
		return nil
	})
	var unreadable loadError
	if err != nil && !errors.As(err, &unreadable) {
		return KeyResult{Error: "Key exported but failed to save config: " + err.Error()}
	}
	return KeyResult{Success: true, KeyID: keyID, KeyPath: keyPath}
}

// CertResult answers a request to create a self-signed Windows certificate.
type CertResult struct {
	Success bool
	Path    string
	Error   string
}

func (r CertResult) wire() map[string]any {
	if !r.Success {
		return map[string]any{"success": false, "error": r.Error}
	}
	return map[string]any{"success": true, "path": r.Path, "selfSign": true}
}

// CreateWindowsCert makes a self-signed code-signing certificate with openssl,
// for testing and internal distribution, and selects it in the global signing
// defaults.
func (w *Wizard) CreateWindowsCert(commonName, password string) CertResult {
	if !toolAvailable("openssl") {
		return CertResult{Error: "openssl is not installed"}
	}
	// CN is passed to openssl -subj. Strip the characters that would let it add
	// extra subject fields or break the arg. Args go via exec (no shell).
	cn := strings.Map(func(r rune) rune {
		if r == '/' || r == '\n' || r == '\r' || r == '=' {
			return -1
		}
		return r
	}, strings.TrimSpace(commonName))
	if cn == "" {
		return CertResult{Error: "A certificate name is required"}
	}
	if password == "" {
		return CertResult{Error: "A password is required to protect the .pfx"}
	}
	outDir, err := signingOutputDir()
	if err != nil {
		return CertResult{Error: err.Error()}
	}
	tmpDir, err := os.MkdirTemp("", "wails-wincert-*")
	if err != nil {
		return CertResult{Error: "Failed to create temp dir: " + err.Error()}
	}
	defer os.RemoveAll(tmpDir)

	keyPEM := filepath.Join(tmpDir, "key.pem")
	certPEM := filepath.Join(tmpDir, "cert.pem")
	pfxPath := filepath.Join(outDir, "wails-codesign-selfsigned.pfx")
	// The bundle is built beside the certificate and moved over it only once
	// openssl has finished, so a failed run leaves the existing certificate alone.
	built := filepath.Join(tmpDir, "bundle.pfx")

	// 1) Self-signed cert + key with the codeSigning EKU.
	reqCmd := exec.Command("openssl", "req", "-x509", "-newkey", "rsa:4096",
		"-keyout", keyPEM, "-out", certPEM, "-days", "3650", "-nodes",
		"-subj", "/CN="+cn, "-addext", "extendedKeyUsage=codeSigning")
	if out, err := reqCmd.CombinedOutput(); err != nil {
		return CertResult{Error: cleanToolError(string(out), err)}
	}

	// 2) Bundle into a password-protected .pfx. Password is passed via env, not
	// argv, so it does not appear in the process list.
	pfxCmd := exec.Command("openssl", "pkcs12", "-export", "-out", built,
		"-inkey", keyPEM, "-in", certPEM, "-name", cn, "-passout", "env:WAILS_PFX_PASS")
	pfxCmd.Env = append(os.Environ(), "WAILS_PFX_PASS="+password)
	if out, err := pfxCmd.CombinedOutput(); err != nil {
		return CertResult{Error: cleanToolError(string(out), err)}
	}

	if err := moveFile(built, pfxPath); err != nil {
		return CertResult{Error: "Failed to write the certificate file: " + err.Error()}
	}

	err = updateDefaults(func(defs *GlobalDefaults) error {
		defs.Signing.Windows.CertificatePath = pfxPath
		return nil
	})
	var unreadable loadError
	if err != nil && !errors.As(err, &unreadable) {
		return CertResult{Error: "Certificate created but failed to save config: " + err.Error()}
	}
	return CertResult{Success: true, Path: pfxPath}
}

// Complete finishes setup. The wizard ends once any image download has finished;
// dockerBuilding says whether one is still running.
func (w *Wizard) Complete() (dockerBuilding bool, duration time.Duration) {
	dockerBuilding = w.stop()
	w.stateMu.RLock()
	duration = time.Since(w.state.StartTime)
	w.stateMu.RUnlock()
	go func() {
		w.buildWg.Wait()
		w.doneOnce.Do(func() { close(w.done) })
	}()
	return dockerBuilding, duration
}

// Close ends the wizard without finishing setup, once any image download has
// finished; dockerBuilding says whether one is still running.
func (w *Wizard) Close() (dockerBuilding bool) {
	dockerBuilding = w.stop()
	go func() {
		w.buildWg.Wait()
		w.shutdownOnce.Do(func() { close(w.shutdown) })
	}()
	return dockerBuilding
}

// stop refuses new image downloads and reports whether one is running.
func (w *Wizard) stop() (dockerBuilding bool) {
	w.dockerMu.Lock()
	defer w.dockerMu.Unlock()
	w.stopping = true
	return w.dockerStatus.PullStatus == "pulling"
}

// ErrClosed is what Wait returns when the wizard was closed before setup was
// finished.
var ErrClosed = errors.New("setup wizard closed")

// Wait blocks until Complete or Close has run and any image download has
// finished. It returns ErrClosed after Close.
func (w *Wizard) Wait() error {
	select {
	case <-w.done:
		return nil
	case <-w.shutdown:
		return ErrClosed
	}
}

// bugReportURL is the issue a bug report from the wizard is added to.
const bugReportURL = "https://github.com/wailsapp/wails/issues/4904#issue-comment-box"

// BugReport is the comment a user pastes into the wizard's issue to report a
// problem at step, and the address of that issue.
func (w *Wizard) BugReport(step string) (url, body string) {
	if step == "" {
		step = "unknown"
	}
	w.stateMu.RLock()
	system := w.state.System
	w.stateMu.RUnlock()

	// A concise comment body: the description first, then a table of details.
	var sb strings.Builder
	sb.WriteString("**What went wrong?**\n\n\n\n")
	sb.WriteString("**What were you doing when the issue occurred?**\n\n\n\n")
	sb.WriteString("---\n\n")
	sb.WriteString("| | |\n")
	sb.WriteString("|--|--|\n")
	sb.WriteString(fmt.Sprintf("| Platform | %s |\n", system.OS))
	sb.WriteString(fmt.Sprintf("| Arch | %s |\n", system.Arch))
	sb.WriteString(fmt.Sprintf("| Wails | %s |\n", system.WailsVersion))
	sb.WriteString(fmt.Sprintf("| Go | %s |\n", system.GoVersion))
	sb.WriteString(fmt.Sprintf("| Step | %s |\n", step))
	return bugReportURL, sb.String()
}

// AppleLicensePDF is the Apple Xcode and SDK licence the cross-compilation image
// needs the user to accept.
func AppleLicensePDF() []byte {
	return appleLicensePDF
}

// FrontendAsset is a file of the web wizard's built frontend, such as
// "logos/react.svg", so the native wizard draws the same pictures. The pattern
// may hold a wildcard for the hash Vite adds to a name:
// "assets/wails-logo-white-text-*.svg".
func FrontendAsset(pattern string) ([]byte, error) {
	matches, err := fs.Glob(frontendFS, "frontend/dist/"+pattern)
	if err != nil {
		return nil, err
	}
	if len(matches) != 1 {
		return nil, fmt.Errorf("frontend asset %s: %d matches", pattern, len(matches))
	}
	return frontendFS.ReadFile(matches[0])
}

// NativeShownEnv names a file the native wizard creates once its window has
// drawn. wails3 setup falls back to the browser wizard only when the window
// never showed: after that, a failure is the window's own to report.
const NativeShownEnv = "WAILS_SETUP_SHOWN"

// newKeyID is the key in after that is not in before and has email in its user
// ID: the key just generated, even when the keyring already holds another with
// the same email. When no key is new (gpg may have reused a key), it is the last
// key with that email, as the web wizard has always chosen.
func newKeyID(before, after []GPGKeyInfo, email string) string {
	known := make(map[string]bool, len(before))
	for _, k := range before {
		known[k.KeyID] = true
	}
	fallback, created := "", ""
	for _, k := range after {
		if !strings.Contains(k.UID, email) {
			continue
		}
		fallback = k.KeyID // last match wins, which is the newest
		if !known[k.KeyID] {
			created = k.KeyID
		}
	}
	if created != "" {
		return created
	}
	return fallback
}

// moveFile puts src at dst, replacing what is there. A rename cannot cross
// file systems (the temporary directory is often another), so it falls back to
// a copy.
func moveFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o600)
}
