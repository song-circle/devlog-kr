package dbquery

import "testing"

func TestCheckSelect(t *testing.T) {
	ok := map[string]string{
		"SELECT * FROM orders;":                         "SELECT * FROM orders",
		"  with t as (select 1) select * from t ; ; ":   "with t as (select 1) select * from t",
		"select name from m where memo like '%#;--%'":   "select name from m where memo like '%#;--%'",
		"select 'it''s', \"a\\\"b\", `update` from x":   "select 'it''s', \"a\\\"b\", `update` from x",
		"select update_date, replace(a,'x','y') from t": "select update_date, replace(a,'x','y') from t",
		"(select 1)": "(select 1)",
	}
	for in, want := range ok {
		got, err := CheckSelect(in)
		if err != nil || got != want {
			t.Errorf("CheckSelect(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	bad := []string{
		"",
		"DELETE FROM orders",
		"update orders set a=1",
		"select 1; drop table x",
		"select * from t into outfile '/tmp/x'",
		"select * from t for update",
		"select * from t lock in share mode",
		"select sleep(100)",
		"select /*! 1; drop table x */ 1",
		"select 1 -- x",
		"select 1 # x",
		"select 'unclosed",
		"show tables",
		"select load_file('/etc/passwd')",
	}
	for _, in := range bad {
		if got, err := CheckSelect(in); err == nil {
			t.Errorf("CheckSelect(%q) = %q, want error", in, got)
		}
	}
}
