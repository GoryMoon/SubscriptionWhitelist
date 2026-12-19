package publicid_test

import (
	"testing"

	"app/support/publicid"
)

func TestSqidsRoundTripAndMinLength(t *testing.T) {
	coder, err := publicid.New("", 10)
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range []int64{1, 2, 42, 1337, 999999, 1_000_000_007} {
		chTok, err := coder.EncodeChannel(id)
		if err != nil {
			t.Fatalf("EncodeChannel(%d): %v", id, err)
		}
		if len(chTok) < 10 {
			t.Errorf("EncodeChannel(%d) = %q len %d, want >= 10", id, chTok, len(chTok))
		}
		got, ok := coder.DecodeChannel(chTok)
		if !ok || got != id {
			t.Errorf("DecodeChannel(%q) = (%d, %v), want (%d, true)", chTok, got, ok, id)
		}

		userTok, err := coder.EncodeUser(id)
		if err != nil {
			t.Fatalf("EncodeUser(%d): %v", id, err)
		}
		got, ok = coder.DecodeUser(userTok)
		if !ok || got != id {
			t.Errorf("DecodeUser(%q) = (%d, %v), want (%d, true)", userTok, got, ok, id)
		}

		entryTok, err := coder.EncodeEntry(id)
		if err != nil {
			t.Fatalf("EncodeEntry(%d): %v", id, err)
		}
		got, ok = coder.DecodeEntry(entryTok)
		if !ok || got != id {
			t.Errorf("DecodeEntry(%q) = (%d, %v), want (%d, true)", entryTok, got, ok, id)
		}

		if chTok == userTok || chTok == entryTok || userTok == entryTok {
			t.Errorf("expected distinct domain tokens for id %d: ch=%q user=%q entry=%q", id, chTok, userTok, entryTok)
		}
	}
}

func TestSqidsDomainSeparationAndCanonicalCheck(t *testing.T) {
	coder, err := publicid.New("", 10)
	if err != nil {
		t.Fatal(err)
	}

	chTok, err := coder.EncodeChannel(42)
	if err != nil {
		t.Fatal(err)
	}

	if got, ok := coder.DecodeUser(chTok); ok && got == 42 {
		t.Errorf("DecodeUser unexpectedly matched channel token %q as 42", chTok)
	}
	if got, ok := coder.DecodeEntry(chTok); ok && got == 42 {
		t.Errorf("DecodeEntry unexpectedly matched channel token %q as 42", chTok)
	}

	// Non-canonical short token or invalid chars must be rejected.
	for _, bad := range []string{"", "a", "not-valid-sqid!", "0000000000"} {
		if _, ok := coder.DecodeChannel(bad); ok {
			t.Errorf("DecodeChannel(%q) succeeded, want false", bad)
		}
	}
	if _, err := coder.EncodeChannel(0); err == nil {
		t.Error("EncodeChannel(0) succeeded, want error")
	}
	if _, err := coder.EncodeChannel(-5); err == nil {
		t.Error("EncodeChannel(-5) succeeded, want error")
	}
}

func TestSqidsMinLengthClamping(t *testing.T) {
	coder, err := publicid.New("", 2)
	if err != nil {
		t.Fatal(err)
	}

	tok, err := coder.EncodeChannel(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(tok) < 6 {
		t.Errorf("expected clamped min length >= 6, got %q (%d)", tok, len(tok))
	}
}
