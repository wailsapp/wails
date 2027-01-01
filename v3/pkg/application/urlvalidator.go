package application

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func ValidateAndSanitizeURL(rawURL string) (string, error) {
	if strings.Contains(rawURL, "\x00") {
		return "", errors.New("null bytes not allowed in URL")
	}

	for i, r := range rawURL {
		if r < 32 && r != 9 {
			return "", fmt.Errorf("control character at position %d not allowed", i)
		}
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL format: %v", err)
	}

	scheme := strings.ToLower(parsedURL.Scheme)

	if scheme == "javascript" || scheme == "data" || scheme == "file" || scheme == "ftp" || scheme == "" {
		return "", errors.New("scheme not allowed")
	}

	if (scheme == "http" || scheme == "https") && parsedURL.Host == "" {
		return "", fmt.Errorf("missing host for %s URL", scheme)
	}

	allowSemicolon := false
	if scheme == "http" || scheme == "https" {
		if strings.ContainsRune(parsedURL.Scheme, ';') ||
			strings.ContainsRune(parsedURL.Host, ';') ||
			strings.ContainsRune(parsedURL.Opaque, ';') {
			return "", errors.New("shell metacharacters not allowed")
		}
		if user := parsedURL.User; user != nil {
			if strings.ContainsRune(user.Username(), ';') {
				return "", errors.New("shell metacharacters not allowed")
			}
			if pw, ok := user.Password(); ok && strings.ContainsRune(pw, ';') {
				return "", errors.New("shell metacharacters not allowed")
			}
		}
		// RFC 3986 allows ';' in the path, query, and fragment.
		allowSemicolon = true
	}
	if hasShellDangerousChar(rawURL, allowSemicolon) {
		return "", errors.New("shell metacharacters not allowed")
	}

	// U+0085 (NEXT LINE) is a C1 control and is classified as White_Space by Unicode.
	// The loop above only checks C0 controls (r < 32), so it would not catch U+0085.
	if hasDangerousUnicode(rawURL) {
		return "", errors.New("dangerous unicode characters not allowed")
	}

	return parsedURL.String(), nil
}

func hasShellDangerousChar(s string, allowSemicolon bool) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ';':
			if !allowSemicolon {
				return true
			}
		case '|', '`', '$', '\\', '<', '>', ' ', '\t', '\n', '\r':
			return true
		}
	}
	return false
}

func hasDangerousUnicode(s string) bool {
	for _, r := range s {
		if r <= 0x001F || r == 0x007F || r == 0x0085 || r == 0x00A0 || r == 0x1680 ||
			(r >= 0x2000 && r <= 0x200F) ||
			(r >= 0x2028 && r <= 0x202F) ||
			r == 0x205F || r == 0x3000 || r == 0xFEFF ||
			(r >= 0x2060 && r <= 0x2064) ||
			(r >= 0x206A && r <= 0x206F) ||
			(r >= 0xFFF0 && r <= 0xFFFF) {
			return true
		}
	}
	return false
}
