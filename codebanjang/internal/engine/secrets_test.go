package engine

import "testing"

func TestIsSecret(t *testing.T) {
	pats := Secrets([]string{"config/prod.json", " ", ".env"})
	if n := len(pats); n != len(DefaultSecrets)+1 {
		t.Errorf("extra patterns not deduplicated: %v", pats)
	}
	for rel, want := range map[string]bool{
		".env": true, "sub/.env": true, ".ENV": true, ".env.local": true, "./.env": true,
		"keys/server.pem": true, "id_rsa": true, "config/prod.json": true, `config\prod.json`: true,
		"main.go": false, "env.go": false, "prod.json": false, "config/dev.json": false, "credentials.go": false,
	} {
		if got := IsSecret(pats, rel); got != want {
			t.Errorf("IsSecret(%q) = %v, want %v", rel, got, want)
		}
	}
}
