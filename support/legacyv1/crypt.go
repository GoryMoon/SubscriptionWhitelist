package legacyv1

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/crypt"
)

var ErrInvalidSerializedString = errors.New("legacyv1: invalid PHP serialized string")

// DecryptSerializedString decrypts a Laravel PHP v1 encrypt() payload (AES-256-CBC + HMAC-SHA256 + PHP serialize).
func DecryptSerializedString(legacyAppKey, payload string) (string, bool, error) {
	enc, err := crypt.New(legacyAppKey, crypt.AES256CBC)
	if err != nil {
		return "", false, fmt.Errorf("legacyv1: build encrypter: %w", err)
	}

	raw, err := enc.DecryptString(payload)
	if err != nil {
		return "", false, err
	}

	return UnserializePHPString(raw)
}

func UnserializePHPString(raw string) (string, bool, error) {
	if raw == "N;" {
		return "", true, nil
	}

	if !strings.HasPrefix(raw, "s:") {
		return "", false, fmt.Errorf("%w: missing s: prefix", ErrInvalidSerializedString)
	}

	rest := raw[2:]
	colon := strings.IndexByte(rest, ':')
	if colon <= 0 {
		return "", false, fmt.Errorf("%w: missing length separator", ErrInvalidSerializedString)
	}

	length, err := strconv.Atoi(rest[:colon])
	if err != nil || length < 0 {
		return "", false, fmt.Errorf("%w: invalid length", ErrInvalidSerializedString)
	}

	body := rest[colon+1:]
	if len(body) != length+3 || body[0] != '"' || body[length+1] != '"' || body[length+2] != ';' {
		return "", false, fmt.Errorf("%w: length mismatch or malformed framing", ErrInvalidSerializedString)
	}

	return body[1 : 1+length], false, nil
}
