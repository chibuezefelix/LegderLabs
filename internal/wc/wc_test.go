package wc

import (
	"strings"
	"testing"
)

func TestCount(t *testing.T) {
	got, err := Count(strings.NewReader("hello world\nI am African\nfrom Nigeria"))
	// got, err := Count(strings.NewReader("hello world\ngo is fun\n"))
	if err != nil {
		t.Fatalf("Count returned error:%v", err)
	}
	// want := Counts{Lines: 2, Words: 7, Bytes: 37}
	want := Counts{Lines: 2, Words: 5, Bytes: 22}
	if got != want {
		t.Errorf("Count() =%v, want %+v", got, want)
	}
}

func TestCountUnicode(t *testing.T) {
	// "ė" is 2 bytes and "N" is 3 bytes in UTF-8: bytes are not characters

	got, err := Count(strings.NewReader("Café ₦500"))
	if err != nil {
		t.Fatalf("Count returned errorL: %v", err)
	}
	want := Counts{Lines: 0, Words: 2, Bytes: 12}
	if got != want {
		t.Errorf("Count() = %v, want %+v", got, want)
	}
}
