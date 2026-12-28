package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const syncBranch = "automation/v3-release-sync"

// syncRepo runs the workflow's real sync script, release tool and changelog
// script against a local remote whose master rejects pushes. Only gh is faked.
type syncRepo struct {
	t                         *testing.T
	root, work, remote, ghLog string
	env                       []string
}

func newSyncRepo(t *testing.T) *syncRepo {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the release job runs on Linux")
	}
	for _, tool := range []string{"bash", "git", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed", tool)
		}
	}
	root := t.TempDir()
	r := &syncRepo{t: t, root: root, work: filepath.Join(root, "work"), remote: filepath.Join(root, "remote.git"), ghLog: filepath.Join(root, "gh.log")}

	bin := filepath.Join(root, "bin")
	r.write(filepath.Join(bin, ".keep"), "")
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "release"), "release.go").CombinedOutput(); err != nil {
		t.Fatalf("build release command: %v\n%s", err, out)
	}
	// "go run release.go ARGS" runs the command built above.
	r.script(filepath.Join(bin, "go"), "#!/bin/sh\nshift 2\n[ \"$FAIL_GO\" != \"$1\" ] || exit 1\nexec release \"$@\"\n")
	r.script(filepath.Join(bin, "gh"), `#!/bin/sh
echo "$1 $2 $3" >> "$GH_LOG"
case "$1 $2" in
  "pr list") echo "$OPEN_PR" ;;
  "pr create") [ -z "$FAIL_CREATE" ] || exit 1; echo https://example.invalid/pull/7 ;;
esac
`)
	r.env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid",
		"GH_LOG="+r.ghLog, "GITHUB_REPOSITORY=wailsapp/wails", "GITHUB_STEP_SUMMARY=", "PYTHONDONTWRITEBYTECODE=1")

	for _, rel := range []string{".github/scripts/sync-release-to-master.sh", "v3/scripts/generate-release-changelog.py"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", rel))
		if err != nil {
			t.Fatal(err)
		}
		r.write(filepath.Join(r.work, rel), string(data))
	}
	r.write(filepath.Join(r.work, "v3/tasks/release/.keep"), "")
	r.write(filepath.Join(r.work, "app.go"), "tested\n")
	r.write(filepath.Join(r.work, changelogPath), "# Changelog\n\n## [Unreleased]\n\n## v3.2.0 - 2026-12-24\n\n- old\n")
	r.version("3.2.0", "1.0.0")
	r.git("init", "-q", "-b", "master")
	r.git("add", ".")
	r.git("commit", "-qm", "tested")
	r.git("init", "-q", "--bare", r.remote)
	r.git("remote", "add", "origin", r.remote)
	r.git("push", "-q", "origin", "master")
	r.script(filepath.Join(r.remote, "hooks", "pre-receive"), `#!/bin/sh
while read -r _ _ ref; do
  if [ "$ref" = refs/heads/master ] && [ -z "$MERGE_QUEUE" ]; then echo GH013; exit 1; fi
done
`)
	return r
}

const (
	changelogPath = "docs/mpress/content/changelog.md"
	packagePath   = "v3/internal/runtime/desktop/@wailsio/runtime/"
	versionPath   = "v3/internal/version/version.txt"
)

func (r *syncRepo) write(path, data string) {
	r.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *syncRepo) script(path, data string) {
	r.t.Helper()
	r.write(path, data)
	if err := os.Chmod(path, 0o755); err != nil {
		r.t.Fatal(err)
	}
}

func (r *syncRepo) version(version, dependency string) {
	r.write(filepath.Join(r.work, versionPath), "v"+version)
	r.write(filepath.Join(r.work, packagePath, "package.json"),
		"{\n  \"name\": \"@wailsio/runtime\",\n  \"version\": \""+version+"\",\n  \"dependencies\": {\"example\": \""+dependency+"\"}\n}\n")
	r.write(filepath.Join(r.work, packagePath, "package-lock.json"),
		"{\n  \"version\": \""+version+"\",\n  \"packages\": {\n    \"\": {\n      \"version\": \""+version+"\"\n    }\n  }\n}\n")
}

func (r *syncRepo) git(args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = r.work, append(r.env, "MERGE_QUEUE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// release tags a bump commit on top of from, as release.go --tag-only does.
func (r *syncRepo) release(version, from string) string {
	r.git("checkout", "-q", "--detach", from)
	r.version(version, "1.0.0")
	path := filepath.Join(r.work, changelogPath)
	data, err := os.ReadFile(path)
	if err != nil {
		r.t.Fatal(err)
	}
	r.write(path, strings.Replace(string(data), "## [Unreleased]\n", "## [Unreleased]\n\n## v"+version+" - 2026-12-27\n\n- change in "+version+"\n", 1))
	r.git("commit", "-qam", "chore(v3): bump to v"+version+" and update changelog")
	r.git("tag", "-a", "v"+version, "-m", "Release")
	return "v" + version
}

// mergeToMaster lands a commit on master, as the merge queue would.
func (r *syncRepo) mergeToMaster(ref string) {
	r.git("push", "-q", "origin", ref+":refs/heads/master")
	r.git("fetch", "-q", "origin", "master")
}

func (r *syncRepo) sync(tag string, env ...string) (string, error) {
	os.Remove(r.ghLog)
	cmd := exec.Command("bash", ".github/scripts/sync-release-to-master.sh")
	cmd.Dir = r.work
	cmd.Env = append(append(r.env, "TAG="+tag, "GH_TOKEN=token"), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (r *syncRepo) mustSync(tag string, env ...string) {
	r.t.Helper()
	if out, err := r.sync(tag, env...); err != nil {
		r.t.Fatalf("sync %s: %v\n%s", tag, err, out)
	}
}

func (r *syncRepo) pushed(path string) string {
	r.t.Helper()
	r.git("fetch", "-q", "origin", syncBranch)
	return r.git("show", "FETCH_HEAD:"+path)
}

func (r *syncRepo) gh() string {
	data, _ := os.ReadFile(r.ghLog)
	return string(data)
}

func TestSyncOpensAndQueuesPullRequest(t *testing.T) {
	r := newSyncRepo(t)
	master := r.git("rev-parse", "origin/master")
	tag := r.release("3.3.0-nightly.20261227", "origin/master")

	// master moves after the tested commit, including a dependency update.
	r.git("checkout", "-q", "--detach", "origin/master")
	r.version("3.2.0", "2.0.0")
	r.write(filepath.Join(r.work, "app.go"), "newer\n")
	r.git("commit", "-qam", "newer change")
	r.mergeToMaster("HEAD")
	r.git("checkout", "-q", tag)

	r.mustSync(tag)

	if got := r.pushed(versionPath); got != tag {
		t.Errorf("version.txt = %q, want %q", got, tag)
	}
	if got := r.pushed(packagePath + "package.json"); !strings.Contains(got, `"version": "3.3.0-nightly.20261227"`) || !strings.Contains(got, `"example": "2.0.0"`) {
		t.Errorf("package.json lost the version or the newer dependency:\n%s", got)
	}
	if got := r.pushed(changelogPath); !strings.Contains(got, "change in 3.3.0-nightly.20261227") || !strings.Contains(got, "- old") {
		t.Errorf("changelog:\n%s", got)
	}
	if got := r.pushed("app.go"); got != "newer" {
		t.Errorf("app.go = %q: the sync reverted a newer change", got)
	}
	if got := r.gh(); !strings.Contains(got, "pr create") || !strings.Contains(got, "pr merge https://example.invalid/pull/7") {
		t.Errorf("gh calls:\n%s", got)
	}
	// Only the simulated merge moved master.
	if got := r.git("rev-parse", "origin/master^"); got != master {
		t.Errorf("master's parent = %s, want %s", got, master)
	}
}

func TestSyncAddsLaterReleaseToOpenPullRequest(t *testing.T) {
	r := newSyncRepo(t)
	first := r.release("3.3.0-nightly.20261227", "origin/master")
	r.mustSync(first)
	second := r.release("3.3.0-nightly.20261228", "origin/master")
	r.mustSync(second, "OPEN_PR=7")

	if got := r.pushed(versionPath); got != second {
		t.Errorf("version.txt = %q, want %q", got, second)
	}
	got := r.pushed(changelogPath)
	for _, version := range []string{first, second} {
		if strings.Count(got, "## "+version+" - ") != 1 {
			t.Errorf("changelog should have %s once:\n%s", version, got)
		}
	}
	if calls := r.gh(); strings.Contains(calls, "pr create") || !strings.Contains(calls, "pr merge 7") {
		t.Errorf("want the open pull request reused, got:\n%s", calls)
	}
}

// The first release's branch was pushed but never got a pull request.
func TestSyncRecoversReleaseWhosePullRequestFailed(t *testing.T) {
	r := newSyncRepo(t)
	first := r.release("3.3.0", "origin/master")
	if out, err := r.sync(first, "FAIL_CREATE=1"); err == nil {
		t.Fatalf("want a failure\n%s", out)
	}
	second := r.release("3.4.0-nightly.20261228", "origin/master")
	r.mustSync(second)
	if got := r.pushed(versionPath); got != second {
		t.Errorf("version.txt = %q, want %q", got, second)
	}
	got := r.pushed(changelogPath)
	newer, older := strings.Index(got, "## "+second), strings.Index(got, "## "+first+" - ")
	if newer < 0 || older < newer {
		t.Errorf("want %s above %s:\n%s", second, first, got)
	}
}

func TestSyncSurvivesChangelogEditOnMasterWhilePullRequestIsOpen(t *testing.T) {
	r := newSyncRepo(t)
	first := r.release("3.3.0-nightly.20261227", "origin/master")
	r.mustSync(first)

	r.git("checkout", "-q", "--detach", "origin/master")
	r.write(filepath.Join(r.work, changelogPath), "# Changelog\n\n## [Unreleased]\n\n## v3.2.0 - 2026-12-25\n\n- old, edited\n")
	r.git("commit", "-qam", "docs: edit the changelog")
	r.mergeToMaster("HEAD")

	second := r.release("3.3.0-nightly.20261228", "origin/master")
	r.mustSync(second, "OPEN_PR=7")
	got := r.pushed(changelogPath)
	for _, want := range []string{"## " + first + " - ", "## " + second + " - ", "## v3.2.0 - 2026-12-25"} {
		if strings.Count(got, want) != 1 {
			t.Errorf("changelog should have %q once:\n%s", want, got)
		}
	}
}

func TestSyncIgnoresOtherTagsWithoutASection(t *testing.T) {
	r := newSyncRepo(t)
	r.git("tag", "v3.0.0-beta.1", "origin/master")
	r.git("tag", "v3.1.5", "origin/master")
	r.git("tag", "v3.9.0-tui", "origin/master")
	out, err := r.sync(r.release("3.3.0", "origin/master"))
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out, "::warning::could not copy the changelog section of v3.1.5") || strings.Contains(out, "section of v3.0.0-beta.1") || strings.Contains(out, "section of v3.9.0-tui") {
		t.Errorf("output:\n%s", out)
	}
	if got := r.pushed(versionPath); got != "v3.3.0" {
		t.Errorf("version.txt = %q", got)
	}
}

func TestSyncHandlesRequestedReleaseCandidate(t *testing.T) {
	r := newSyncRepo(t)
	tag := r.release("3.3.0-rc.1", "origin/master")
	r.mustSync(tag)
	if got := r.pushed(versionPath); got != tag {
		t.Errorf("version.txt = %q, want %q", got, tag)
	}
	if got := r.pushed(changelogPath); !strings.Contains(got, "## "+tag+" - ") {
		t.Errorf("changelog:\n%s", got)
	}
}

func TestSyncIsNotFooledByAHeadingInsideAnEntry(t *testing.T) {
	r := newSyncRepo(t)
	first := r.release("3.3.0", "origin/master") // never synced
	r.git("checkout", "-q", "--detach", "origin/master")
	r.write(filepath.Join(r.work, changelogPath), "# Changelog\n\n## [Unreleased]\n\n## v3.2.0 - 2026-12-24\n\n- parse `## v3.3.0 - ` headings\n")
	r.git("commit", "-qam", "docs: mention a heading")
	r.mergeToMaster("HEAD")
	r.mustSync(r.release("3.4.0-nightly.20261228", "origin/master"))
	if got := r.pushed(changelogPath); !strings.Contains(got, "\n## "+first+" - 2026-12-27\n") {
		t.Errorf("%s was skipped:\n%s", first, got)
	}
}

func TestSyncReplacesLeftoverBranch(t *testing.T) {
	r := newSyncRepo(t)
	r.write(filepath.Join(r.work, "leftover"), "x")
	r.git("add", ".")
	r.git("commit", "-qm", "leftover from a closed pull request")
	r.git("push", "-q", "origin", "HEAD:refs/heads/"+syncBranch)
	r.mustSync(r.release("3.3.0-nightly.20261227", "origin/master"))
	r.pushed(versionPath)
	if got := r.git("ls-tree", "--name-only", "FETCH_HEAD"); strings.Contains(got, "leftover") {
		t.Errorf("leftover work was queued:\n%s", got)
	}
}

func TestSyncHotfixDoesNotLowerVersion(t *testing.T) {
	r := newSyncRepo(t)
	old := r.git("rev-parse", "origin/master")
	r.mustSync(r.release("3.3.0", "origin/master"))
	r.pushed(versionPath)
	r.mergeToMaster("FETCH_HEAD")

	r.mustSync(r.release("3.2.1", old))
	if got := r.pushed(versionPath); got != "v3.3.0" {
		t.Errorf("version.txt = %q, want v3.3.0", got)
	}
	if got := r.pushed(packagePath + "package.json"); !strings.Contains(got, `"version": "3.3.0"`) {
		t.Errorf("package.json:\n%s", got)
	}
	if got := r.pushed(changelogPath); !strings.Contains(got, "change in 3.2.1") {
		t.Errorf("changelog:\n%s", got)
	}
}

func TestSyncDoesNothingWhenMasterIsUpToDate(t *testing.T) {
	r := newSyncRepo(t)
	tag := r.release("3.3.0", "origin/master")
	r.mustSync(tag)
	r.pushed(versionPath)
	r.mergeToMaster("FETCH_HEAD")
	r.mustSync(tag)
	if got := r.gh(); strings.Contains(got, "pr create") || strings.Contains(got, "pr merge") {
		t.Errorf("gh calls:\n%s", got)
	}
}

func TestSyncFailureIsReported(t *testing.T) {
	r := newSyncRepo(t)
	tag := r.release("3.3.0", "origin/master")
	for _, env := range []string{"GH_TOKEN=", "FAIL_CREATE=1", "FAIL_GO=--compare-versions"} {
		out, err := r.sync(tag, env)
		if err == nil || !strings.Contains(out, "::error::v3.3.0 is published, but master was not updated") {
			t.Errorf("%s: err=%v\n%s", env, err, out)
		}
	}
}
