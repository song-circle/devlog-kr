package dbquery

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"
)

// Against a real MySQL/MariaDB, only when these are set:
// CB_TEST_DSN_RO (SELECT-only account) and CB_TEST_DSN_RW (an account that
// may also write), both on a database with an `orders` table of 5 rows and
// a `big` table of more than MaxRows rows.
func TestLive(t *testing.T) {
	ro, rw := os.Getenv("CB_TEST_DSN_RO"), os.Getenv("CB_TEST_DSN_RW")
	if ro == "" || rw == "" {
		t.Skip("CB_TEST_DSN_RO / CB_TEST_DSN_RW not set")
	}
	ctx := context.Background()
	db, err := Open(ro)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := ReadOnlyAccount(ctx, db); err != nil {
		t.Errorf("read-only account refused: %v", err)
	}
	wdb, err := Open(rw)
	if err != nil {
		t.Fatal(err)
	}
	defer wdb.Close()
	if err := ReadOnlyAccount(ctx, wdb); err == nil {
		t.Error("writable account accepted")
	}

	s, err := Schema(ctx, db, 60000)
	if err != nil || !strings.Contains(s, "테이블 orders -- 주문") || !strings.Contains(s, "id int(11) PK") && !strings.Contains(s, "id int PK") {
		t.Errorf("schema:\n%s\n%v", s, err)
	}

	r, err := Run(ctx, db, "select id, memo from orders order by id;", "")
	if err != nil || len(r.Rows) != 5 || r.Truncated || r.Columns[1] != "memo" {
		t.Fatalf("run: %+v %v", r, err)
	}
	if r.Rows[1][1] != nil || r.Rows[0][1] != "문 앞" {
		t.Errorf("NULL/text cells: %v %v", r.Rows[0], r.Rows[1])
	}
	if r, err := Run(ctx, db, "select n from big", ""); err != nil || len(r.Rows) != MaxRows || !r.Truncated {
		t.Errorf("big: %d rows, truncated=%v, %v", len(r.Rows), r.Truncated, err)
	}
	// A runaway query ends at QueryTimeout (takes that long).
	start := time.Now()
	if _, err := Run(ctx, db, "select count(*) from big a, big b, big c", ""); err == nil || time.Since(start) > QueryTimeout+2*time.Second {
		t.Errorf("slow query: %v after %s", err, time.Since(start))
	} else {
		t.Logf("slow query stopped after %s: %v", time.Since(start).Round(time.Second), err)
	}
	// The writable account still cannot write through Run: the read-only
	// transaction stops a write that slipped past CheckSelect.
	conn, _ := wdb.Conn(ctx)
	defer conn.Close()
	rtx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rtx.ExecContext(ctx, "update orders set amount=amount where id=1"); err == nil {
		t.Error("write inside read-only transaction succeeded")
	}
	rtx.Rollback()
}
