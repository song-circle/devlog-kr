// Package dbquery runs read-only data lookups on a project's MySQL/MariaDB
// database for people who do not write SQL: the AI turns a question into
// one SELECT, this package checks it and runs it in a read-only
// transaction. The first fence is the DB account (SELECT rights only,
// enforced by ReadOnlyAccount when it is saved); these checks are the second.
package dbquery

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

// MaxRows is the most rows a lookup returns; more are cut.
const MaxRows = 1000

// QueryTimeout bounds one lookup on the server and here.
const QueryTimeout = 30 * time.Second

// Open connects with a go-sql-driver DSN (user:pass@tcp(host:3306)/db),
// with multi statements and LOAD DATA LOCAL forced off.
func Open(dsn string) (*sql.DB, error) { return OpenVia(dsn, nil) }

// OpenVia is Open with connections made by dial (an SSH tunnel) when set.
func OpenVia(dsn string, dial func(ctx context.Context, network, addr string) (net.Conn, error)) (*sql.DB, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("DB 주소 형식이 틀렸습니다 (예: user:암호@tcp(host:3306)/db이름): %w", err)
	}
	if cfg.DBName == "" {
		return nil, errors.New("DB 주소에 DB 이름이 없습니다 (끝에 /db이름)")
	}
	cfg.MultiStatements = false
	cfg.AllowAllFiles = false
	cfg.Timeout = 10 * time.Second
	if dial != nil {
		cfg.DialFunc = dial
	}
	cfg.ReadTimeout = QueryTimeout + 10*time.Second
	c, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	return sql.OpenDB(c), nil
}

var writeGrant = regexp.MustCompile(`(?i)\b(ALL PRIVILEGES|INSERT|UPDATE|DELETE|CREATE|DROP|ALTER|INDEX|EXECUTE|FILE|SUPER|TRIGGER|EVENT|GRANT OPTION|PROCESS|RELOAD|SHUTDOWN)\b`)

// ReadOnlyAccount fails when the account may do more than read: a lookup
// account must hold SELECT (and SHOW VIEW) only. Rights given through roles
// are not seen here; the read-only transaction still blocks writes.
func ReadOnlyAccount(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "SHOW GRANTS")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var g string
		if err := rows.Scan(&g); err != nil {
			return err
		}
		if strings.HasPrefix(strings.ToUpper(g), "GRANT PROXY") {
			continue
		}
		if m := writeGrant.FindString(g); m != "" {
			return fmt.Errorf("이 계정은 조회 말고도 %s 권한이 있습니다. SELECT 권한만 있는 계정을 만들어 쓰세요: %s", strings.ToUpper(m), g)
		}
	}
	return rows.Err()
}

// Schema describes the tables and columns of the connected database, with
// their comments, as plain text for the AI. Long schemas are cut at maxLen.
func Schema(ctx context.Context, db *sql.DB, maxLen int) (string, error) {
	rows, err := db.QueryContext(ctx, `
SELECT c.TABLE_NAME, IFNULL(t.TABLE_COMMENT,''), c.COLUMN_NAME, c.COLUMN_TYPE, c.COLUMN_KEY, c.COLUMN_COMMENT
FROM information_schema.COLUMNS c
JOIN information_schema.TABLES t ON t.TABLE_SCHEMA = c.TABLE_SCHEMA AND t.TABLE_NAME = c.TABLE_NAME
WHERE c.TABLE_SCHEMA = DATABASE()
ORDER BY c.TABLE_NAME, c.ORDINAL_POSITION`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var b strings.Builder
	last := ""
	for rows.Next() {
		var table, tcomment, col, typ, key, comment string
		if err := rows.Scan(&table, &tcomment, &col, &typ, &key, &comment); err != nil {
			return "", err
		}
		if table != last {
			if b.Len() > maxLen {
				b.WriteString("\n... (테이블이 더 있지만 생략)\n")
				break
			}
			fmt.Fprintf(&b, "\n테이블 %s", table)
			if tcomment != "" {
				fmt.Fprintf(&b, " -- %s", tcomment)
			}
			b.WriteByte('\n')
			last = table
		}
		fmt.Fprintf(&b, "  %s %s", col, typ)
		if key == "PRI" {
			b.WriteString(" PK")
		}
		if comment != "" {
			fmt.Fprintf(&b, " -- %s", comment)
		}
		b.WriteByte('\n')
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if last == "" {
		return "", errors.New("이 DB에서 볼 수 있는 테이블이 없습니다")
	}
	return b.String(), nil
}

// forbidden words outside quotes: writes into files or variables, row
// locks, and functions that stall or read server files.
var forbidden = regexp.MustCompile(`\b(into|update|lock|share|sleep|benchmark|load_file|get_lock|handler)\b`)

// keyUse is the only place a query may name a variable: the decryption key
// as AES_DECRYPT's key, so no query can show the key itself.
var keyUse = regexp.MustCompile(`aes_decrypt\(\s*unhex\([^()@]*\)\s*,\s*@aes_key\s*\)`)

// CheckSelect returns the statement without a trailing ';' when it is a
// single SELECT (or WITH ... SELECT) and fails otherwise. Comments are
// refused because MySQL runs /*! ... */ as code.
func CheckSelect(q string) (string, error) {
	q = strings.TrimSpace(q)
	for strings.HasSuffix(q, ";") {
		q = strings.TrimSpace(strings.TrimSuffix(q, ";"))
	}
	var out strings.Builder // the statement with quoted parts blanked
	for i := 0; i < len(q); i++ {
		c := q[i]
		switch {
		case c == '\'' || c == '"' || c == '`':
			j := i + 1
			for ; j < len(q) && q[j] != c; j++ {
				if q[j] == '\\' {
					j++
				}
			}
			if j >= len(q) {
				return "", errors.New("따옴표가 닫히지 않았습니다")
			}
			i = j
			out.WriteString(" _ ")
		case c == ';':
			return "", errors.New("한 번에 한 문장만 실행합니다")
		case c == '#' || (c == '-' && i+1 < len(q) && q[i+1] == '-') || (c == '/' && i+1 < len(q) && q[i+1] == '*'):
			return "", errors.New("주석이 들어 있는 문장은 실행하지 않습니다")
		default:
			out.WriteByte(c)
		}
	}
	bare := strings.ToLower(out.String())
	first := strings.Fields(bare)
	if len(first) == 0 || (first[0] != "select" && first[0] != "with" && first[0] != "(select") {
		return "", errors.New("조회(SELECT) 문장만 실행합니다")
	}
	if m := forbidden.FindString(bare); m != "" {
		return "", fmt.Errorf("조회 문장에 쓸 수 없는 말이 있습니다: %s", m)
	}
	if strings.Count(bare, "@") != len(keyUse.FindAllString(bare, -1)) {
		return "", errors.New("@변수는 암호 풀기 AES_DECRYPT(UNHEX(열), @aes_key)에만 쓸 수 있습니다 (UNHEX 안에는 함수를 넣지 않음)")
	}
	return q, nil
}

// Result is a lookup's table. A NULL cell is nil.
type Result struct {
	Columns   []string `json:"columns"`
	Rows      [][]any  `json:"rows"`
	Truncated bool     `json:"truncated"` // more than MaxRows rows
}

// Run checks q with CheckSelect and runs it in a read-only transaction
// with a server-side time limit. A non-empty aesKey is set as @aes_key.
func Run(ctx context.Context, db *sql.DB, q, aesKey string) (*Result, error) {
	q, err := CheckSelect(q)
	if err != nil {
		return nil, err
	}
	// The server stops the query first with a clear error; this is the backstop.
	ctx, cancel := context.WithTimeout(ctx, QueryTimeout+5*time.Second)
	defer cancel()
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	// One of these exists: MySQL (ms) or MariaDB (s); the other fails.
	conn.ExecContext(ctx, fmt.Sprintf("SET SESSION max_execution_time=%d", QueryTimeout.Milliseconds()))
	conn.ExecContext(ctx, fmt.Sprintf("SET SESSION max_statement_time=%d", int(QueryTimeout.Seconds())))
	if aesKey != "" {
		if _, err := conn.ExecContext(ctx, "SET @aes_key = ?", aesKey); err != nil {
			return nil, err
		}
	}
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	r := &Result{Rows: [][]any{}}
	if r.Columns, err = rows.Columns(); err != nil {
		return nil, err
	}
	raw := make([]sql.RawBytes, len(r.Columns))
	ptrs := make([]any, len(raw))
	for i := range raw {
		ptrs[i] = &raw[i]
	}
	for rows.Next() {
		if len(r.Rows) == MaxRows {
			r.Truncated = true
			break
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make([]any, len(raw))
		for i, v := range raw {
			if v != nil {
				row[i] = string(v)
			}
		}
		r.Rows = append(r.Rows, row)
	}
	return r, rows.Err()
}
