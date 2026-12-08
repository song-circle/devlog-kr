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
