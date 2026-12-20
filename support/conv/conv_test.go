package conv

import (
	"testing"
	"unicode/utf8"
)

func TestBoolInt(t *testing.T) {
	if got := BoolInt(true); got != 1 {
		t.Errorf("BoolInt(true) = %d, want 1", got)
	}
	if got := BoolInt(false); got != 0 {
		t.Errorf("BoolInt(false) = %d, want 0", got)
	}
}

func TestParseIntDefault(t *testing.T) {
	cases := []struct {
		raw      string
		fallback int
		want     int
	}{
		{"", -1, -1},
		{"   ", 42, 42},
		{"0", -1, 0},
		{" 500 ", -1, 500},
		{"-25", 10, -25},
		{"abc", -1, -1},
	}
	for _, tc := range cases {
		if got := ParseIntDefault(tc.raw, tc.fallback); got != tc.want {
			t.Errorf("ParseIntDefault(%q, %d) = %d, want %d", tc.raw, tc.fallback, got, tc.want)
		}
	}
}

func TestParseNonZeroInt(t *testing.T) {
	cases := []struct {
		raw  string
		want bool
	}{
		{"", false},
		{"   ", false},
		{"0", false},
		{" 0 ", false},
		{"1", true},
		{"-2", true},
		{"abc", false},
	}
	for _, tc := range cases {
		if got := ParseNonZeroInt(tc.raw); got != tc.want {
			t.Errorf("ParseNonZeroInt(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func TestOptionalString(t *testing.T) {
	if got := OptionalString("", 64); got != nil {
		t.Errorf("OptionalString empty = %v, want nil", *got)
	}
	if got := OptionalString("   \t\n ", 64); got != nil {
		t.Errorf("OptionalString whitespace = %v, want nil", *got)
	}
	if got := OptionalString("  hello  ", 0); got == nil || *got != "hello" {
		t.Errorf("OptionalString untruncated = %v, want %q", got, "hello")
	}
	if got := OptionalString("  abcdef  ", 4); got == nil || *got != "abcd" {
		t.Errorf("OptionalString truncated = %v, want %q", got, "abcd")
	}
	if got := OptionalString("abc", 10); got == nil || *got != "abc" {
		t.Errorf("OptionalString shorter than max = %v, want %q", got, "abc")
	}

	// Multi-byte UTF-8 truncation must stay on rune boundaries.
	if got := OptionalString("héllo", 2); got == nil || *got != "h" || !utf8.ValidString(*got) {
		t.Errorf("OptionalString utf8 boundary = %v, want %q", got, "h")
	}
	if got := OptionalString("é", 1); got != nil {
		t.Errorf("OptionalString utf8 smaller than first rune = %v, want nil", *got)
	}
	if got := OptionalString("a😀b", 5); got == nil || *got != "a😀" || !utf8.ValidString(*got) {
		t.Errorf("OptionalString emoji boundary = %v, want %q", got, "a😀")
	}
}
