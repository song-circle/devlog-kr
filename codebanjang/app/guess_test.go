package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGuessConfig(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, s string) {
		p := filepath.Join(dir, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("src/main/resources/application.yml", "spring:\n  datasource:\n    url: jdbc:mysql://db.local:3306/shop?useSSL=false # dev\n    username: app\n# x\naes:\n  encrypt:\n    key: 'k3y'\n")
	write("config/dev-tunnel.properties", "ssh.host=1.2.3.4\nssh.port=2222\nssh.user=ncloud\nssh.password=pw\ntunnel.local-port=13307\ntunnel.remote-host=db-x.vpc\ntunnel.remote-port=3306\n")
	write("node_modules/x/application.yml", "aes:\n  key: wrong\n")
	g := guessConfig(dir)
	want := ConfigGuess{DSN: "읽기전용계정:암호@tcp(db-x.vpc:3306)/shop?charset=utf8mb4&parseTime=true&loc=Local", ViaSSH: true, AESKey: "k3y", SSHAddr: "1.2.3.4:2222", SSHUser: "ncloud", SSHPassword: "pw"}
	if g.DSN != want.DSN || g.ViaSSH != want.ViaSSH || g.AESKey != want.AESKey || g.SSHAddr != want.SSHAddr || g.SSHUser != want.SSHUser || g.SSHPassword != want.SSHPassword {
		t.Fatalf("got %+v", g)
	}

	// Without a tunnel the DB address comes from the datasource URL.
	os.Remove(filepath.Join(dir, "config/dev-tunnel.properties"))
	if g := guessConfig(dir); g.DSN != "읽기전용계정:암호@tcp(db.local:3306)/shop?charset=utf8mb4&parseTime=true&loc=Local" || g.ViaSSH {
		t.Fatalf("no tunnel: %+v", g)
	}
}
