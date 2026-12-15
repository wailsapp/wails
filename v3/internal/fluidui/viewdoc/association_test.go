package viewdoc

import (
	"strings"
	"testing"
)

func TestAssociationDiagnostics(t *testing.T) {
	settings := ProjectSettings{Identity: AppIdentity{
		FileAssociations: []string{".TXT", "txt", ".bad ext", ".txt", ""},
		URLSchemes:       []string{"Notes", "1bad", "bad scheme", "notes:"},
	}}
	issues := strings.Join(settings.Diagnostics(), "\n")
	for _, want := range []string{"config.fileAssociations[1]", "config.fileAssociations[2]", "config.fileAssociations[3]", "config.urlSchemes[1]", "config.urlSchemes[2]"} {
		if !strings.Contains(issues, want) {
			t.Errorf("diagnostics %q missing %q", issues, want)
		}
	}
}

func TestValidateLogicReportsAssociationRuleReferences(t *testing.T) {
	project := NewProject()
	if err := project.SetSettings(ProjectSettings{Identity: AppIdentity{
		FileAssociations: []string{".txt"},
		URLSchemes:       []string{"notes"},
	}}); err != nil {
		t.Fatal(err)
	}
	rules := []LogicRule{
		{ID: "file-ok", Name: "Open text", Enabled: true, Trigger: LogicTrigger{Type: "file", Params: RawParams(map[string]any{"extension": ".TXT"})}},
		{ID: "file-missing", Name: "Open markdown", Enabled: true, Trigger: LogicTrigger{Type: "file", Params: RawParams(map[string]any{"extension": ".md"})}},
		{ID: "file-malformed", Name: "Bad extension", Enabled: true, Trigger: LogicTrigger{Type: "file", Params: RawParams(map[string]any{"extension": "txt"})}},
		{ID: "url-ok", Name: "Open note", Enabled: true, Trigger: LogicTrigger{Type: "url", Params: RawParams(map[string]any{"scheme": "NOTES"})}},
		{ID: "url-missing", Name: "Open other", Enabled: true, Trigger: LogicTrigger{Type: "url", Params: RawParams(map[string]any{"scheme": "other"})}},
		{ID: "url-malformed", Name: "Bad scheme", Enabled: true, Trigger: LogicTrigger{Type: "url", Params: RawParams(map[string]any{"scheme": "1bad"})}},
	}
	if err := project.SetLogic(nil, nil, rules); err != nil {
		t.Fatal(err)
	}
	issues := project.ValidateLogic()
	messages := make([]string, len(issues))
	for i, issue := range issues {
		messages[i] = issue.Message
	}
	joined := strings.Join(messages, "\n")
	for _, want := range []string{
		`Rule "Open markdown" references undeclared file association ".md"`,
		`Rule "Bad extension" has a malformed file extension "txt"`,
		`Rule "Open other" references undeclared URL scheme "other"`,
		`Rule "Bad scheme" has a malformed URL scheme "1bad"`,
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("validation issues missing %q:\n%s", want, joined)
		}
	}
	for _, unwanted := range []string{`"Open text"`, `"Open note"`} {
		if strings.Contains(joined, unwanted) {
			t.Errorf("valid association rule %s was reported:\n%s", unwanted, joined)
		}
	}
}
