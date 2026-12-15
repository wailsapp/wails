package commands

import (
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/flags"
)

func TestIdentifierFor(t *testing.T) {
	for _, test := range []struct{ name, email, project, want string }{
		{"Ada Lovelace", "ada@corp.example.org", "my-app", "org.example.corp.myapp"},
		{"Ada Lovelace", "ada@example.org", "notes", "org.example.notes"},
		{"Ada Lovelace", "ada@gmail.com", "notes", "dev.adalovelace.notes"},
		{"Ada Lovelace", "123+ada@users.noreply.github.com", "notes", "dev.adalovelace.notes"},
		{"Ada Lovelace", "", "notes", "dev.adalovelace.notes"},
		{"", "ada@example.org", "3d", "org.example.n3d"},
		{"", "", "notes", ""},
		{"", "ada@localhost", "notes", ""},
	} {
		if got := identifierFor(test.name, test.email, test.project); got != test.want {
			t.Errorf("identifierFor(%q, %q, %q) = %q, want %q", test.name, test.email, test.project, got, test.want)
		}
	}
}

func placeholderOptions() *flags.Init {
	return &flags.Init{ProjectName: "demo", ProductCompany: "My Company", ProductCopyright: "© 2026, My Company", ProductIdentifier: "com.example.demo"}
}

func TestFillPlaceholdersFromGit(t *testing.T) {
	options := placeholderOptions()
	left := fillPlaceholders(options, "Ada Lovelace", "ada@corp.example.org", 2030)
	if options.ProductCompany != "Ada Lovelace" || options.ProductCopyright != "© 2030, Ada Lovelace" || options.ProductIdentifier != "org.example.corp.demo" {
		t.Errorf("got %q, %q, %q", options.ProductCompany, options.ProductCopyright, options.ProductIdentifier)
	}
	if len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

func TestFillPlaceholdersKeepsWhatWasSet(t *testing.T) {
	options := &flags.Init{ProjectName: "demo", ProductCompany: "Acme", ProductCopyright: "(c) Acme", ProductIdentifier: "io.acme.demo"}
	left := fillPlaceholders(options, "Ada Lovelace", "ada@corp.example.org", 2030)
	if options.ProductCompany != "Acme" || options.ProductCopyright != "(c) Acme" || options.ProductIdentifier != "io.acme.demo" || len(left) != 0 {
		t.Errorf("changed: %+v %v", options, left)
	}
}

func TestFillPlaceholdersWithoutGitNamesWhatIsLeft(t *testing.T) {
	options := placeholderOptions()
	left := fillPlaceholders(options, "", "", 2030)
	if want := []string{"company", "copyright", "identifier"}; !reflect.DeepEqual(left, want) {
		t.Errorf("left %v, want %v", left, want)
	}
}

func TestFillPlaceholdersCompanyFlagFixesCopyright(t *testing.T) {
	options := placeholderOptions()
	options.ProductCompany = "Acme"
	fillPlaceholders(options, "Ada Lovelace", "", 2030)
	if options.ProductCompany != "Acme" || options.ProductCopyright != "© 2030, Acme" {
		t.Errorf("got %q, %q", options.ProductCompany, options.ProductCopyright)
	}
}
