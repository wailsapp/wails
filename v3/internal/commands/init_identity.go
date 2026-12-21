package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/git"
)

const (
	placeholderCompany = "My Company"
	placeholderPrefix  = "com.example."
)

// publicMailDomains are addresses that say nothing about who owns a domain, so an
// identifier is not made from them.
var publicMailDomains = map[string]bool{
	"gmail.com": true, "googlemail.com": true, "outlook.com": true, "hotmail.com": true,
	"live.com": true, "msn.com": true, "yahoo.com": true, "ymail.com": true,
	"icloud.com": true, "me.com": true, "mac.com": true, "aol.com": true,
	"proton.me": true, "protonmail.com": true, "pm.me": true, "fastmail.com": true,
	"hey.com": true, "gmx.com": true, "gmx.net": true, "gmx.de": true, "web.de": true,
	"mail.com": true, "zoho.com": true, "yandex.com": true, "qq.com": true,
	"163.com": true, "126.com": true, "duck.com": true, "tutanota.com": true,
	"users.noreply.github.com": true, "noreply.github.com": true,
}

// identitySegment keeps what a bundle identifier segment allows. A segment may not start
// with a digit, which Android refuses.
func identitySegment(text string) string {
	var out []byte
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c >= 'A' && c <= 'Z':
			out = append(out, c+32)
		case (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9'):
			out = append(out, c)
		}
	}
	if len(out) > 0 && out[0] >= '0' && out[0] <= '9' {
		return "n" + string(out)
	}
	return string(out)
}

// identifierFor makes a reverse-DNS identifier for a project: from the domain of the
// person's address when it belongs to an organisation, and otherwise from their name
// under "dev.". It is empty when there is nothing personal to build it from.
func identifierFor(userName, email, project string) string {
	app := identitySegment(project)
	if app == "" {
		app = "app"
	}
	if at := strings.LastIndex(email, "@"); at >= 0 {
		domain := strings.ToLower(strings.TrimSpace(email[at+1:]))
		if domain != "" && strings.Contains(domain, ".") && !publicMailDomains[domain] {
			labels := strings.Split(domain, ".")
			var parts []string
			for i := len(labels) - 1; i >= 0; i-- {
				if segment := identitySegment(labels[i]); segment != "" {
					parts = append(parts, segment)
				}
			}
			if len(parts) >= 2 {
				return strings.Join(append(parts, app), ".")
			}
		}
	}
	if person := identitySegment(userName); person != "" {
		return "dev." + person + "." + app
	}
	return ""
}

// gitSettingNear reads a Git setting as seen from the nearest folder that exists at or
// above dir, as a new project's own folder is not made yet.
func gitSettingNear(dir, key string) string {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	for {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return git.ConfigValue(dir, key)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// fillPlaceholders replaces the company, copyright and identifier that init would
// otherwise leave as examples with ones taken from the person's Git identity. A value
// someone set, by flag or in their defaults, is never touched. It returns what is still
// an example afterwards.
func fillPlaceholders(options *flags.Init, userName, email string, year int) []string {
	if options.ProductCompany == placeholderCompany && userName != "" {
		options.ProductCompany = userName
	}
	company := options.ProductCompany
	if company != placeholderCompany && (options.ProductCopyright == "© now, "+placeholderCompany ||
		strings.Contains(options.ProductCopyright, placeholderCompany)) {
		options.ProductCopyright = fmt.Sprintf("© %d, %s", year, company)
	}
	generated := placeholderPrefix + identitySegment(options.ProjectName)
	if options.ProductIdentifier == "" || options.ProductIdentifier == generated {
		if id := identifierFor(userName, email, options.ProjectName); id != "" {
			options.ProductIdentifier = id
		}
	}

	var left []string
	if options.ProductCompany == placeholderCompany {
		left = append(left, "company")
	}
	if strings.Contains(options.ProductCopyright, placeholderCompany) {
		left = append(left, "copyright")
	}
	if options.ProductIdentifier == "" || strings.HasPrefix(options.ProductIdentifier, placeholderPrefix) {
		left = append(left, "identifier")
	}
	return left
}

// fillInitPlaceholders runs fillPlaceholders with the person's Git identity.
func fillInitPlaceholders(options *flags.Init) []string {
	return fillPlaceholders(options,
		gitSettingNear(options.ProjectDir, "user.name"),
		gitSettingNear(options.ProjectDir, "user.email"),
		time.Now().Year())
}

// reportPlaceholders says which example values a new project still has and where to
// change them. The notice is kept for main to print as a warning after the footer,
// where the sponsor and docs lines cannot bury it. It writes nothing when there are none.
func reportPlaceholders(options *flags.Init, left []string) {
	if len(left) == 0 || options.Quiet {
		return
	}
	file := "wails.yaml"
	if _, err := os.Stat(filepath.Join(options.ProjectDir, file)); err != nil {
		file = filepath.Join("build", "config.yml")
	}
	FooterNotice = fmt.Sprintf("The %s are still examples: change them in %s before you publish.", strings.Join(left, ", "), filepath.ToSlash(file))
}
