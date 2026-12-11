package sshlog

import (
	"strings"
	"testing"
)

func TestErrors(t *testing.T) {
	log := strings.Join([]string{
		"2026-12-09 16:00:00.001 [http-1] INFO  c.h.Foo - ok",
		"2026-12-09 16:00:01.002 [http-2] ERROR c.h.ExceptionAdvice - Exception occured -",
		"java.lang.NullPointerException: x",
		"\tat com.healingsam.A.b(A.java:10)",
		"\tat com.healingsam.C.d(C.java:20)",
		"2026-12-09 16:00:02.003 [http-3] WARN  c.h.Foo - slow",
		"\tat not.part.of.an.error(X.java:1)",
		"2026-12-09 16:00:03.004 [http-4] ERROR c.h.ExceptionAdvice - second",
	}, "\r\n")
	got := Errors(log, 10, 3)
	if len(got) != 2 || !strings.Contains(got[0], "NullPointerException") || strings.Contains(got[0], "C.java") || !strings.Contains(got[0], "1줄 생략") || !strings.Contains(got[1], "second") {
		t.Fatalf("Errors = %q", got)
	}
	if got := Errors(log, 1, 50); len(got) != 1 || !strings.Contains(got[0], "second") {
		t.Fatalf("last only = %q", got)
	}
}

// %highlight in logback's file appender leaves color codes around the level.
func TestErrorsColored(t *testing.T) {
	log := "2026-09-28 08:55:00.933 [main] \x1b[1;31mERROR\x1b[0;39m o.s.boot.SpringApplication - Application run failed\r\n" +
		"java.lang.IllegalStateException: x\r\n" +
		"2026-09-28 08:55:01.000 [main] \x1b[34mINFO \x1b[0;39m c.h.Foo - ok\r\n"
	got := Errors(log, 10, 40)
	if len(got) != 1 || strings.Contains(got[0], "\x1b") || !strings.Contains(got[0], "IllegalStateException") {
		t.Fatalf("Errors = %q", got)
	}
}

func TestMask(t *testing.T) {
	in := "tel=010-1234-5678 900101-1234567 a.b@c.co.kr Bearer eyJhbGc.eyJzdWI.sig password=hunter2 name: 홍길동 val 3A9F00112233445566778899AABBCCDD at com.healingsam.A.b(A.java:10)"
	out := Mask(in)
	for _, leak := range []string{"1234-5678", "1234567", "a.b@c", "eyJhbGc", "hunter2", "홍길동", "3A9F0011"} {
		if strings.Contains(out, leak) {
			t.Errorf("leaked %q in %q", leak, out)
		}
	}
	if !strings.Contains(out, "A.java:10") {
		t.Errorf("stack location lost: %q", out)
	}
}

func TestQuote(t *testing.T) {
	if got := quote(`/logs/a'b.log`); got != `'/logs/a'\''b.log'` {
		t.Fatal(got)
	}
}
