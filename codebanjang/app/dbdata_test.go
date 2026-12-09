package main

import "testing"

func TestDPAPIRoundTrip(t *testing.T) {
	enc, err := dpapi(true, []byte("ro:pw@tcp(db:3306)/shop"))
	if err != nil {
		t.Fatal(err)
	}
	dec, err := dpapi(false, enc)
	if err != nil || string(dec) != "ro:pw@tcp(db:3306)/shop" {
		t.Fatalf("got %q, %v", dec, err)
	}
}

func TestBundleRoundTrip(t *testing.T) {
	in := bundle{Name: "p", Remote: "git@github.com:o/p.git", Branch: "main", DSN: "ro:pw@tcp(db:3306)/x", AESKey: "k"}
	raw, err := sealBundle(in, "password1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := openBundle(raw, "wrong-pass"); err == nil {
		t.Fatal("wrong password opened the file")
	}
	out, err := openBundle(raw, "password1")
	if err != nil || out.DSN != in.DSN || out.Remote != in.Remote || out.AESKey != in.AESKey {
		t.Fatalf("got %+v, %v", out, err)
	}
}
