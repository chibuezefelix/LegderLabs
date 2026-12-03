package money

import (
	"testing"
)

func TestAdd(t *testing.T) {
	got, err := New(150050, "NGN").Add(New(-50, "NGN"))
	if err != nil {
		t.Fatalf("Add returned error: %v", err)
	}

	if want := New(150000, "NGN"); got != want {
		t.Errorf("Add = %v, want %v", got, want)
	}
}

func TestCurrencyMisMatch(t *testing.T) {
	if _, err := New(10000, "NGN").Add(New(500, "USD")); err == nil {
		t.Fatalf("mis-match: Adding amount with differenct currencies (conversion needed), want error")
	}
}

func TestCurrencyFormat(t *testing.T) {
	// Create and initialise a slice of  an anonymous object  for table driven test
	pocket := []struct {
		in   int64
		want string
	}{
		{0, "0.00"},
		{5, "0.05"},
		{50, "0.50"},
		{500, "5.00"},
		{-5, "-0.05"},
		{150050, "1,500.50"},
		{123456789, "1,234,567.89"},
	}
	for _, c := range pocket {
		if got := FormatAmount(c.in); got != c.want {
			t.Errorf("FormatAmount(%d) = %v, want %q ", c.in, got, c.want)
		}
	}
}

func TestString(t *testing.T) {
	if got, want := New(150050, "NGN").String(), "NGN 1,500.50"; got != want {
		t.Errorf("ToString() = %v, want %q", got, want)
	}
}
