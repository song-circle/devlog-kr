package main

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Filling the data/log settings from the project's own config files
// (application*.yml, *.properties, .env). Nothing is saved: the form is
// filled and the developer checks and saves it. The read-only DB account
// is never guessed: config files hold the app's own (writing) account.

// ConfigGuess is what was found; empty fields were not.
type ConfigGuess struct {
	DSN         string   `json:"dsn"` // with a placeholder account
	ViaSSH      bool     `json:"viaSSH"`
	AESKey      string   `json:"aesKey"`
	SSHAddr     string   `json:"sshAddr"`
	SSHUser     string   `json:"sshUser"`
	SSHPassword string   `json:"sshPassword"`
	SSHKey      string   `json:"sshKey"`
	From        []string `json:"from"` // "what ← file" lines
}

// GuessProjectConfig reads the project's config files.
func (a *App) GuessProjectConfig(projectID int64) (*ConfigGuess, error) {
	if err := a.canSetDB(projectID); err != nil {
		return nil, err
	}
	p, err := a.st.Project(projectID)
	if err != nil {
		return nil, err
	}
	return guessConfig(p.Repo), nil
}

var skipDirs = map[string]bool{".git": true, "node_modules": true, "target": true, "build": true, "dist": true, "vendor": true, ".idea": true, "out": true, "bin": true, ".gradle": true}

type confVal struct{ val, file string }

func guessConfig(repo string) *ConfigGuess {
	vals := map[string]confVal{} // lower-case dotted key -> first value seen
	filepath.WalkDir(repo, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(repo, p)
		if d.IsDir() {
			if p != repo && (skipDirs[d.Name()] || strings.Count(rel, string(filepath.Separator)) >= 4) {
				return filepath.SkipDir
			}
			return nil
		}
		n := strings.ToLower(d.Name())
		if !(strings.HasSuffix(n, ".yml") || strings.HasSuffix(n, ".yaml") || strings.HasSuffix(n, ".properties") || strings.HasPrefix(n, ".env")) {
			return nil
		}
		if info, err := d.Info(); err != nil || info.Size() > 200_000 {
			return nil
		}
		for k, v := range readConf(p, strings.HasSuffix(n, ".yml") || strings.HasSuffix(n, ".yaml")) {
			if _, ok := vals[k]; !ok && v != "" {
				vals[k] = confVal{v, filepath.ToSlash(rel)}
			}
		}
		return nil
	})

	g := &ConfigGuess{}
	// find returns the first value whose key matches re (keys sorted for a stable pick).
	find := func(what string, re *regexp.Regexp) string {
		var best string
		for k := range vals {
			if re.MatchString(k) && (best == "" || k < best) {
				best = k
			}
		}
		if best == "" {
			return ""
		}
		g.From = append(g.From, what+" ← "+vals[best].file+" ("+best+")")
		return vals[best].val
	}
	g.AESKey = find("암호화 키", regexp.MustCompile(`(^|[._-])(aes|encrypt)[\w.-]*key$`))
	host := find("SSH 서버", regexp.MustCompile(`(^|\.)ssh\.host$`))
	if host != "" {
		g.SSHAddr = host
		if port := find("SSH 포트", regexp.MustCompile(`(^|\.)ssh\.port$`)); port != "" {
			g.SSHAddr += ":" + port
		}
		g.SSHUser = find("SSH 사용자", regexp.MustCompile(`(^|\.)ssh\.user(name)?$`))
		g.SSHPassword = find("SSH 암호", regexp.MustCompile(`(^|\.)ssh\.(password|passphrase)$`))
		if k := find("SSH 키", regexp.MustCompile(`(^|\.)ssh\.(private-?key|key|identity)(-?(file|path))?$`)); k != "" {
			if strings.HasPrefix(k, "-----BEGIN") {
				g.SSHKey = k
			} else if !filepath.IsAbs(k) {
				k = filepath.Join(repo, k)
			}
			if g.SSHKey == "" {
				if b, err := os.ReadFile(k); err == nil {
					g.SSHKey = string(b)
				}
			}
		}
	}

	// Every MySQL/MariaDB JDBC URL (a project may have several tenants): the
	// first by key is used and the others are listed so the DB name can be changed.
	jdbc := regexp.MustCompile(`(?i)(?:mysql|mariadb)://([^/?]+)/([^?;&]+)`)
	var urlKeys []string
	for k, v := range vals {
		if strings.HasSuffix(k, "url") && jdbc.MatchString(v.val) {
			urlKeys = append(urlKeys, k)
		}
	}
	sort.Strings(urlKeys)
	dbHost, dbName := "", ""
	for i, k := range urlKeys {
		m := jdbc.FindStringSubmatch(vals[k].val)
		if i == 0 {
			dbHost, dbName = m[1], m[2]
		}
		g.From = append(g.From, "DB 이름 후보 "+m[2]+" ← "+vals[k].file+" ("+k+")")
	}
	if rh := find("터널 DB 주소", regexp.MustCompile(`(^|\.)tunnel\.remote-?host$`)); rh != "" && g.SSHAddr != "" {
		dbHost, g.ViaSSH = rh, true
		if rp := find("터널 DB 포트", regexp.MustCompile(`(^|\.)tunnel\.remote-?port$`)); rp != "" {
			dbHost += ":" + rp
		}
	}
	if dbHost != "" && dbName != "" {
		if !strings.Contains(dbHost, ":") {
			dbHost += ":3306"
		}
		g.DSN = "읽기전용계정:암호@tcp(" + dbHost + ")/" + dbName + "?charset=utf8mb4&parseTime=true&loc=Local"
	}
	return g
}

// readConf flattens a YAML (indent-nested "key: value") or properties /
// .env ("key=value") file into lower-case dotted keys.
// shortcut: plain YAML only (no lists, anchors or multi-line values), enough
// for Spring config; use a YAML library if a project needs more.
func readConf(path string, yaml bool) map[string]string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := map[string]string{}
	type level struct {
		indent int
		key    string
	}
	var stack []level
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		raw := strings.TrimRight(sc.Text(), " \t\r")
		line := strings.TrimSpace(raw)
		if line == "" || line[0] == '#' || line[0] == '!' || strings.HasPrefix(line, "---") || strings.HasPrefix(line, "- ") {
			continue
		}
		if !yaml {
			i := strings.IndexAny(line, "=:")
			if i > 0 {
				out[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(line[:i], "export ")))] = unquote(line[i+1:])
			}
			continue
		}
		i := strings.Index(line, ":")
		if i <= 0 {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		key := strings.ToLower(strings.TrimSpace(line[:i]))
		full := key
		if len(stack) > 0 {
			full = stack[len(stack)-1].key + "." + key
		}
		v := line[i+1:]
		if j := strings.Index(v, " #"); j >= 0 {
			v = v[:j]
		}
		if v = unquote(v); v == "" {
			stack = append(stack, level{indent, full})
		} else {
			out[full] = v
		}
	}
	return out
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		s = s[1 : len(s)-1]
	}
	return s
}
