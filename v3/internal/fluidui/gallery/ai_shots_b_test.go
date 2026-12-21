package gallery

import (
	"strings"
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// TestApprovalRequestShots draws an agent's approval requests: one of each
// kind waiting, busy and settled, a long command that scrolls, the keyboard on
// a button and on the detail, and a narrow timeline.
func TestApprovalRequestShots(t *testing.T) {
	var busy, approved, declined, allowed *ApprovalRequest
	var busyChange, busyRead, busyPermission, denied, approvedCommand *ApprovalRequest
	script := strings.TrimSpace(`
set -euo pipefail
for pkg in config server client cli; do
  go test "./pkg/$pkg/..." -count=1 -race -timeout 10m \
    -coverprofile="cover-$pkg.out" 2>&1 | tee "test-$pkg.log"
done
go tool cover -func=cover-config.out | tail -n 1
rm -rf ./build && mkdir -p ./build
GOOS=linux GOARCH=amd64 go build -trimpath -o ./build/app ./cmd/app
docker build -t registry.example.com/app:$(git rev-parse --short HEAD) .
docker push registry.example.com/app:$(git rev-parse --short HEAD)`)
	drawAgentShots(t, []agentShot{
		{name: "approval-kinds", width: 640, height: 600, build: func() Element {
			return FlexColumn(
				NewToolCall(ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: ToolCallSucceeded}).ID("read"),
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalCommand, Detail: "go test ./pkg/config/... -run TestParseConfig -count=1", DetailLanguage: syntax.Shell,
					Reason: "Run the config tests to check the fix"}).ID("command"),
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalFileChange, Detail: "pkg/config/config.go",
					Options: []ApprovalOption{{Value: "decline", Label: "Decline"}, {Value: "approve", Label: "Apply edit", Primary: true}}}).ID("change"),
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalFileRead, Detail: "~/.ssh/config", App: "Claude Code",
					Reason: "Look up the host alias for the deploy target"}).ID("read-file"),
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalPermission, Detail: "Allow the GitHub tool to open pull requests in wailsapp/wails",
					App: "GitHub MCP", Options: []ApprovalOption{
						{Value: "decline", Label: "Decline"},
						{Value: "always-allow", Label: "Always allow", Warning: "Allows every pull request until you quit"},
						{Value: "once", Label: "Allow once"},
						{Value: "approve", Label: "Approve", Primary: true}}}).ID("permission"),
				NewToolCall(ToolCallProps{Name: "Bash", Summary: "go vet ./..."}).ID("bash"),
			).ID("approvals").Gap(8).Grow(1)
		}},
		{name: "approval-states", width: 640, height: 480, build: func() Element {
			return FlexColumn(
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalCommand, Detail: "npm install --save-dev vitest", DetailLanguage: syntax.Shell}).ID("busy").Into(&busy),
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalCommand, Detail: "go test ./...", DetailLanguage: syntax.Shell,
					Reason: "Run the whole test suite"}).ID("approved").Into(&approved),
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalFileChange, Detail: "go.mod"}).ID("declined").Into(&declined),
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalFileRead, Detail: "README.md"}).ID("allowed").Into(&allowed),
				NewToolCall(ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: ToolCallSucceeded}).ID("next"),
			).ID("approvals").Gap(8).Grow(1)
		}, after: func(t *testing.T, app *UI) {
			busy.SetBusy(true)
			approved.SetDecision(ApprovalOptionApprove, "")
			declined.SetDecision(ApprovalOptionDecline, "")
			allowed.SetDecision(ApprovalOptionAlwaysAllow, "")
		}},
		{name: "approval-states-more", width: 640, height: 480, build: func() Element {
			return FlexColumn(
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalFileChange, Detail: "pkg/config/config.go"}).ID("change-busy").Into(&busyChange),
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalFileRead, Detail: "~/.netrc", Reason: "Find the registry credentials"}).ID("read-busy").Into(&busyRead),
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalPermission, Detail: "Use the browser tool", App: "Playwright MCP"}).ID("permission-busy").Into(&busyPermission),
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalPermission, Detail: "Open pull requests in wailsapp/wails", App: "GitHub MCP"}).ID("permission-denied").Into(&denied),
				NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalCommand, Detail: "go vet ./...", DetailLanguage: syntax.Shell}).ID("command-approved").Into(&approvedCommand),
			).ID("approvals").Gap(8).Grow(1)
		}, after: func(t *testing.T, app *UI) {
			busyChange.SetBusy(true)
			busyRead.SetBusy(true)
			busyPermission.SetBusy(true)
			denied.SetDecision("deny", "Denied by your organisation's policy")
			approvedCommand.SetDecision(ApprovalOptionApprove, "")
		}},
		{name: "approval-long", width: 640, height: 320, build: func() Element {
			return NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalCommand, Detail: script, DetailLanguage: syntax.Shell,
				Reason: "Test every package, then build and push the release image"}).ID("script")
		}},
		{name: "approval-focus", width: 640, height: 160, build: func() Element {
			return NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalCommand, Detail: "git push --force-with-lease origin main", DetailLanguage: syntax.Shell}).ID("focus")
		}, after: func(t *testing.T, app *UI) {
			app.KeyDown(KeyTab, false) // the detail
			app.KeyDown(KeyTab, false) // Decline
		}},
		{name: "approval-detail-focus", width: 640, height: 160, build: func() Element {
			return NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalFileRead, Detail: "~/.config/gh/hosts.yml", App: "Claude Code"}).ID("focus")
		}, after: func(t *testing.T, app *UI) {
			app.KeyDown(KeyTab, false) // the detail
			if err := app.SetSelection("focus::detail", 2, 9); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "approval-narrow", width: 340, height: 300, build: func() Element {
			return NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalCommand,
				Detail: "curl -fsSL https://example.com/install.sh | sh -s -- --prefix=/usr/local", DetailLanguage: syntax.Shell,
				App: "Codex", Reason: "Install the release tool the build expects"}).ID("narrow")
		}},
	})
}

// demoPlan is a plan as Claude proposes one on leaving plan mode: long enough
// to start collapsed.
const demoPlan = "# Fix config defaults being ignored\n\n" +
	"The loader reads the file before it applies defaults, so an empty field in the file wins over the default.\n\n" +
	"## Steps\n\n" +
	"1. Apply `defaultConfig()` first, then decode the file over it in `Load`.\n" +
	"2. Treat a missing file as an empty one, so defaults still apply.\n" +
	"3. Keep the defaults in one place: move them from `cmd/app/main.go` into `pkg/config`.\n" +
	"4. Add `TestLoadKeepsDefaults` for an empty path and a partial file.\n" +
	"5. Run `go test ./pkg/config/...` and `go vet ./...`.\n\n" +
	"## Files\n\n" +
	"- `pkg/config/config.go`: reorder `Load`, add `defaultConfig`\n" +
	"- `pkg/config/config_test.go`: the new test\n" +
	"- `cmd/app/main.go`: drop the duplicated defaults\n\n" +
	"## Example\n\n" +
	"```go\nfunc Load(path string) (Config, error) {\n\tcfg := defaultConfig()\n\tdata, err := os.ReadFile(path)\n\tif errors.Is(err, fs.ErrNotExist) {\n\t\treturn cfg, nil\n\t}\n\treturn cfg, json.Unmarshal(data, &cfg)\n}\n```\n\n" +
	"## Risks\n\n" +
	"- A config that relied on zero values overriding defaults changes behaviour. None in this repository does.\n"

// TestPlanCardShots draws proposed plans: a short one with its actions, a long
// one collapsed and then expanded, and one without a heading in a narrow
// timeline.
func TestPlanCardShots(t *testing.T) {
	actions := []SelectOption{{Value: "copy", Label: "Copy to clipboard"}, {Value: "download", Label: "Download as Markdown"}}
	buttons := []PlanAction{{Value: "revise", Label: "Keep planning"}, {Value: "implement", Label: "Implement plan", Primary: true}}
	drawAgentShots(t, []agentShot{
		{name: "plan-short", width: 640, height: 360, build: func() Element {
			return FlexColumn(
				NewToolCall(ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: ToolCallSucceeded}).ID("read"),
				NewPlanCard(PlanCardProps{Text: "## Rename the flag\n\n1. Rename `--cfg` to `--config` in `cmd/app`.\n2. Keep `--cfg` as a hidden alias for one release.\n3. Update the README.",
					Actions: actions, Buttons: buttons}).ID("plan"),
			).ID("timeline").Gap(8).Grow(1)
		}},
		{name: "plan-collapsed", width: 640, height: 560, build: func() Element {
			return NewPlanCard(PlanCardProps{Text: demoPlan, Actions: actions, Buttons: buttons}).ID("plan")
		}},
		{name: "plan-expanded", width: 640, height: 980, build: func() Element {
			return NewPlanCard(PlanCardProps{Text: demoPlan, Actions: actions, Buttons: buttons, Expanded: true}).ID("plan")
		}, after: func(t *testing.T, app *UI) {
			if err := app.Focus("plan::toggle"); err != nil {
				t.Fatal(err)
			}
			app.KeyDown(KeyTab, false) // Keep planning, with the keyboard
		}},
		{name: "plan-narrow", width: 360, height: 420, build: func() Element {
			return NewPlanCard(PlanCardProps{Text: "Before changing anything I'd like to confirm the approach.\n\n- Move the defaults into `pkg/config`\n- Apply them before decoding the file\n- Add a regression test for an empty path",
				Buttons: buttons}).ID("plan")
		}},
	})
}
