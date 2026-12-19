package main

import (
	"net/http/httptest"
	"testing"
)

func TestHello(t *testing.T) {
	rec := httptest.NewRecorder()
	helloHandler("abc1234")(rec, httptest.NewRequest("GET", "/", nil))
	if got, want := rec.Body.String(), "hello from abc1234\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
