// Package sshlog reads the end of a production log file over SSH (one fixed
// tail command, never a shell the user types into), keeps the error entries
// and hides personal data before anything is shown or sent to an AI.
package sshlog

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// Target is where and how to read the log. HostKey is the server key seen
// when the settings were saved ("" only while saving).
type Target struct {
	Addr     string `json:"addr"` // host:port
	User     string `json:"user"`
	Key      string `json:"key"`      // private key text (OpenSSH/PEM), optional
	Password string `json:"password"` // login password, or the key's passphrase
	Path     string `json:"path"`
	HostKey  string `json:"hostKey"`
}

// Lines is how much of the file end is read.
const Lines = 3000

// Tail runs `tail -n Lines -- path` and returns the output and the server's
// host key (authorized_keys form). With t.HostKey set, any other key fails.
func Tail(ctx context.Context, t Target) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	client, seen, err := Connect(ctx, t)
	if err != nil {
		return "", seen, err
	}
	defer client.Close()
	go func() { <-ctx.Done(); client.Close() }()
	s, err := client.NewSession()
	if err != nil {
		return "", seen, err
	}
	defer s.Close()
	var out, errOut bytes.Buffer
	s.Stdout, s.Stderr = &out, &errOut
	if err := s.Run(fmt.Sprintf("tail -n %d -- %s", Lines, quote(t.Path))); err != nil {
		return "", seen, fmt.Errorf("로그를 읽지 못했습니다(경로나 읽기 권한 확인): %s", strings.TrimSpace(errOut.String()))
	}
	return out.String(), seen, nil
}

// Connect logs in and returns the client (for a command or as a tunnel
// with client.DialContext) and the server's host key. With t.HostKey set,
// any other key fails. ctx bounds only the login.
func Connect(ctx context.Context, t Target) (*ssh.Client, string, error) {
	var auth []ssh.AuthMethod
	if strings.TrimSpace(t.Key) != "" {
		signer, err := ssh.ParsePrivateKey([]byte(t.Key))
		var missing *ssh.PassphraseMissingError
		if errors.As(err, &missing) && t.Password != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(t.Key), []byte(t.Password))
		}
		if err != nil {
			return nil, "", fmt.Errorf("개인 키를 읽지 못했습니다: %w", err)
		}
		auth = append(auth, ssh.PublicKeys(signer))
	} else if t.Password != "" {
		auth = append(auth, ssh.Password(t.Password))
	} else {
		return nil, "", errors.New("개인 키나 암호가 필요합니다")
	}
	var seen string
	cfg := &ssh.ClientConfig{
		User: t.User, Auth: auth, Timeout: 10 * time.Second,
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			seen = strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key)))
			if t.HostKey != "" && seen != t.HostKey {
				return errors.New("서버 키가 저장할 때와 다릅니다(서버가 바뀌었거나 다른 서버로 연결됨). 설정을 다시 저장하세요")
			}
			return nil
		},
	}
	addr := t.Addr
	if !strings.Contains(addr, ":") {
		addr += ":22"
	}
	conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, "", fmt.Errorf("서버에 연결하지 못했습니다: %w", err)
	}
	if d, ok := ctx.Deadline(); ok {
		conn.SetDeadline(d)
	}
	c, chans, reqs, err := ssh.NewClientConn(conn, addr, cfg)
	if err != nil {
		conn.Close()
		return nil, seen, fmt.Errorf("SSH 로그인 실패: %w", err)
	}
	conn.SetDeadline(time.Time{}) // the login deadline must not cut a tunnel
	return ssh.NewClient(c, chans, reqs), seen, nil
}

// quote makes a POSIX shell single-quoted word.
func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// entryStart is a logback line: "2026-12-09 16:02:11.123 [thread] LEVEL ...".
var entryStart = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}:\d{2}`)
var errorEntry = regexp.MustCompile(`^\S+ \S+ \[[^\]]*\] ERROR `)

// ansi is a terminal color code: %highlight in a file appender writes them
// into the log ("\x1b[1;31mERROR\x1b[0;39m").
var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// Errors keeps the last max ERROR entries (each with its stack lines, cut
// to maxLines) in file order.
func Errors(log string, max, maxLines int) []string {
	var all []string
	var cur []string
	flush := func() {
		if cur != nil {
			if len(cur) > maxLines {
				cur = append(cur[:maxLines], fmt.Sprintf("    ... (%d줄 생략)", len(cur)-maxLines))
			}
			all = append(all, strings.Join(cur, "\n"))
		}
		cur = nil
	}
	for _, ln := range strings.Split(strings.ReplaceAll(ansi.ReplaceAllString(log, ""), "\r\n", "\n"), "\n") {
		if entryStart.MatchString(ln) {
			flush()
			if errorEntry.MatchString(ln) {
				cur = []string{ln}
			}
		} else if cur != nil && ln != "" {
			cur = append(cur, ln)
		}
	}
	flush()
	if len(all) > max {
		all = all[len(all)-max:]
	}
	return all
}

// shortcut: pattern masking only (phone, resident number, email, tokens, long
// hex such as encrypted columns, name/tel-like key=value); a free-standing
// Korean name in a message is not caught. Upgrade with a name dictionary if
// logs start carrying names.
var masks = []struct {
	re   *regexp.Regexp
	with string
}{
	{regexp.MustCompile(`\d{6}-?[1-8]\d{6}`), "[주민번호]"},
	{regexp.MustCompile(`01[016789][- .]?\d{3,4}[- .]?\d{4}`), "[전화]"},
	{regexp.MustCompile(`[\w.+-]+@[\w-]+(\.[\w-]+)+`), "[이메일]"},
	{regexp.MustCompile(`eyJ[\w-]+\.[\w-]+\.[\w-]+`), "[토큰]"},
	{regexp.MustCompile(`(?i)(bearer|token|password|passwd|pwd|secret|authorization)(["']?\s*[=:]\s*["']?)[^\s,"'&}]+`), "$1$2[가림]"},
	{regexp.MustCompile(`(?i)\b(name|member_name|std_no|tel|phone|mobile|birth|addr|address|이름|전화|생년월일|주소)(["']?\s*[=:]\s*["']?)[^\s,"'&})]+`), "$1$2[가림]"},
	{regexp.MustCompile(`\b[0-9A-Fa-f]{32,}\b`), "[암호값]"},
}

// Mask hides personal data in s.
func Mask(s string) string {
	for _, m := range masks {
		s = m.re.ReplaceAllString(s, m.with)
	}
	return s
}
