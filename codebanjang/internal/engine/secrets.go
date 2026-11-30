package engine

import (
	"path"
	"strings"
)

// DefaultSecrets are file name patterns no agent may read, in every project.
// Project settings can add more. .env.* also covers .env.example: the
// engine's rules cannot make exceptions, so a template is blocked too.
var DefaultSecrets = []string{
	".env", ".env.*",
	"*.pem", "*.key", "*.pfx", "*.p12", "*.jks", "*.keystore",
	"id_rsa*", "id_ecdsa*", "id_ed25519*",
	"credentials.json", "service-account*.json",
}

// Secrets returns the default patterns plus extra ones, without duplicates.
func Secrets(extra []string) []string {
	out := append([]string{}, DefaultSecrets...)
	seen := map[string]bool{}
	for _, p := range out {
		seen[p] = true
	}
	for _, p := range extra {
		p = strings.TrimSpace(strings.ReplaceAll(p, "\\", "/"))
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// IsSecret reports whether rel (relative, slash-separated) matches a
// pattern, by its full path or by its file name, ignoring case (Windows
// file names are case-insensitive).
func IsSecret(patterns []string, rel string) bool {
	rel = strings.ToLower(strings.TrimPrefix(strings.ReplaceAll(rel, "\\", "/"), "./"))
	base := path.Base(rel)
	for _, p := range patterns {
		p = strings.ToLower(p)
		if ok, _ := path.Match(p, rel); ok {
			return true
		}
		if ok, _ := path.Match(p, base); ok {
			return true
		}
	}
	return false
}
