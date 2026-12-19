package legacyv1_test

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/crypt"

	"app/support/legacyv1"
)

const (
	testHashidsSalt = "sublist-test-salt"
	testHashidsLen  = 21
	testLegacyKey   = "base64:a2tra2tra2tra2tra2tra2tra2tra2tra2tra2tra2s="

	goldenHashid1     = "kKVO8Qo42qabGB0ApwaEn"
	goldenHashid42    = "189REw6zLWN6WpdbmOy0Y"
	goldenHashid99999 = "nOp3Me9WY0pX2GNkrzPlA"

	goldenEncASCII = "eyJpdiI6IkZqSldyMW1GSUlkMlZtWGVrWUVFMkE9PSIsInZhbHVlIjoiYUZVeUtMY0dYeXgyLzhKTUt1Nm40YkZrWnliL0UzTXhlUFRNWE9MRjZmYz0iLCJtYWMiOiJmZTIzYzM5NDI2YTNhNjczNzExMTg2ZmVjMmE0YTY3ZmI1YjZlMzU4YjRjOWJlNDE3YmQ3MjRkNzM4MTM5M2VjIiwidGFnIjoiIn0="
	goldenEncUTF8  = "eyJpdiI6ImoxVm04aDJFVy9saERHcVJkMkgxOWc9PSIsInZhbHVlIjoiSEN6cXpPb1NaNTNvMXF4UTljLzZza0NJWW84Y1JiUzVWb1VFclVmL3IxRT0iLCJtYWMiOiJiZGJjMTMxZDkxZTEyNzcxZmEzNDk2Y2IwZjc4NDM5OGI1NGY2ZjgzOWUwNTQ1NGU1NjRiMDk0YzM4NjgyZWQwIiwidGFnIjoiIn0="
	goldenEncEmpty = "eyJpdiI6IlBaeGZ1TlVmOFU2d3FWMWNBU1JsZ2c9PSIsInZhbHVlIjoiK1l0b3hZeTduVWZCa2FhbHFDUVRTUT09IiwibWFjIjoiM2Y0YWI4ZjM3MjZiYmJjOTI1ZDQ5N2NmOWJlNTUzYjg3OTcwNTM5ZWFmM2MyNGIyMmY3ZDVkZjIxN2FkNDkyMSIsInRhZyI6IiJ9"
	goldenEncNull  = "eyJpdiI6InpYcGFjN3FxdVA0UXJ3MWxWNVpiUmc9PSIsInZhbHVlIjoiYnN1Zmc5NXo5TEhsd0ZUUmszNkJMZz09IiwibWFjIjoiMTUzZGI5NTljYmExMmExNWE5ZTg1NTVhZDgzZjYyMTU2YTY5YTI1NzMwYjY3OWVlYmQ2ZjVkZTlkMTI3MWY5NiIsInRhZyI6IiJ9"
)

func TestHashidsMatchesGoldenPHPVectors(t *testing.T) {
	cases := []struct {
		id   int64
		want string
	}{
		{1, goldenHashid1},
		{42, goldenHashid42},
		{99999, goldenHashid99999},
	}

	for _, tc := range cases {
		got, err := legacyv1.EncodeHashId(testHashidsSalt, testHashidsLen, tc.id)
		if err != nil {
			t.Fatalf("EncodeHashid(%d): %v", tc.id, err)
		}
		if got != tc.want {
			t.Errorf("EncodeHashid(%d) = %q, want %q", tc.id, got, tc.want)
		}

		decoded, ok := legacyv1.DecodeHashId(testHashidsSalt, testHashidsLen, got)
		if !ok || decoded != tc.id {
			t.Errorf("DecodeHashid(%q) = (%d, %v), want (%d, true)", got, decoded, ok, tc.id)
		}
	}

	if _, ok := legacyv1.DecodeHashId("wrong-salt", testHashidsLen, goldenHashid42); ok {
		t.Error("expected wrong salt to fail decoding")
	}
	if _, err := legacyv1.EncodeHashId(testHashidsSalt, testHashidsLen, 0); err == nil {
		t.Error("expected zero id to fail encoding")
	}
}

func TestDecryptSerializedStringMatchesGoldenPHPVectors(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		want    string
		isNull  bool
	}{
		{"ascii", goldenEncASCII, "oauth_tok_123", false},
		{"utf8_and_quotes", goldenEncUTF8, "tok;\"s:5:\"fake\";ü", false},
		{"empty", goldenEncEmpty, "", false},
		{"null", goldenEncNull, "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, isNull, err := legacyv1.DecryptSerializedString(testLegacyKey, tc.payload)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if isNull != tc.isNull {
				t.Fatalf("isNull = %v, want %v", isNull, tc.isNull)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDecryptSerializedStringRejectsTamperedAndWrongKey(t *testing.T) {
	raw, err := base64.StdEncoding.DecodeString(goldenEncASCII)
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(raw), `"mac":"f`, `"mac":"0`, 1)
	tamperedB64 := base64.StdEncoding.EncodeToString([]byte(tampered))

	if _, _, err := legacyv1.DecryptSerializedString(testLegacyKey, tamperedB64); !errors.Is(err, crypt.ErrInvalidMAC) {
		t.Errorf("tampered err = %v, want crypt.ErrInvalidMAC", err)
	}

	wrongKey := "base64:" + base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	if _, _, err := legacyv1.DecryptSerializedString(wrongKey, goldenEncASCII); !errors.Is(err, crypt.ErrInvalidMAC) {
		t.Errorf("wrong key err = %v, want crypt.ErrInvalidMAC", err)
	}

	if _, _, err := legacyv1.DecryptSerializedString(testLegacyKey, "not-base64!!!"); err == nil {
		t.Error("expected malformed payload to fail")
	}
}

func TestUnserializePHPStringRejectsMalformed(t *testing.T) {
	for _, bad := range []string{"", "i:42;", "s:5:\"abc\";", "s:abc:\"xyz\";", "s:3:\"abc\""} {
		if _, _, err := legacyv1.UnserializePHPString(bad); !errors.Is(err, legacyv1.ErrInvalidSerializedString) {
			t.Errorf("UnserializePHPString(%q) err = %v, want ErrInvalidSerializedString", bad, err)
		}
	}
}
