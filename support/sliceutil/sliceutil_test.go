package sliceutil_test

import (
	"slices"
	"testing"

	"app/support/sliceutil"
)

func TestUniqueStrings(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{name: "nil input", input: nil, want: []string{}},
		{name: "empty input", input: []string{}, want: []string{}},
		{name: "only whitespace", input: []string{"", "   ", "\t\n"}, want: []string{}},
		{
			name:  "trims and preserves case-sensitive order",
			input: []string{" alpha ", "beta", "alpha", "Alpha", "", "beta ", "gamma"},
			want:  []string{"alpha", "beta", "Alpha", "gamma"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := sliceutil.UniqueStrings(tc.input)
			if got == nil {
				t.Fatal("expected non-nil slice")
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("UniqueStrings(%v) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestUniqueStringsFold(t *testing.T) {
	input := []string{" Notch ", "", "notch", "Jeb_", "  ", "jeb_", "NOTCH", "Alex"}
	want := []string{"Notch", "Jeb_", "Alex"}

	got := sliceutil.UniqueStringsFold(input)
	if !slices.Equal(got, want) {
		t.Fatalf("UniqueStringsFold(%v) = %v, want %v", input, got, want)
	}

	if empty := sliceutil.UniqueStringsFold(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("UniqueStringsFold(nil) = %#v, want empty non-nil slice", empty)
	}
}
