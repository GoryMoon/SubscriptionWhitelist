package legacyv1

import (
	"fmt"

	"github.com/speps/go-hashids/v2"
)

const DefaultHashidsLength = 21

func EncodeHashId(salt string, minLength int, id int64) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("legacyv1: hashid requires positive id, got %d", id)
	}

	h, err := newHashIds(salt, minLength)
	if err != nil {
		return "", err
	}

	encoded, err := h.EncodeInt64([]int64{id})
	if err != nil {
		return "", fmt.Errorf("legacyv1: encode hashid: %w", err)
	}

	return encoded, nil
}

func DecodeHashId(salt string, minLength int, token string) (int64, bool) {
	if token == "" {
		return 0, false
	}

	h, err := newHashIds(salt, minLength)
	if err != nil {
		return 0, false
	}

	ids, err := h.DecodeInt64WithError(token)
	if err != nil || len(ids) != 1 || ids[0] <= 0 {
		return 0, false
	}

	return ids[0], true
}

func newHashIds(salt string, minLength int) (*hashids.HashID, error) {
	if minLength < 0 {
		minLength = 0
	}

	data := hashids.NewData()
	data.Salt = salt
	data.MinLength = minLength

	h, err := hashids.NewWithData(data)
	if err != nil {
		return nil, fmt.Errorf("legacyv1: build hashids: %w", err)
	}

	return h, nil
}
