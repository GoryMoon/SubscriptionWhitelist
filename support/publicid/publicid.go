package publicid

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/sqids/sqids-go"
)

const DefaultAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const DefaultMinLength uint8 = 10

type Coder struct {
	channel *sqids.Sqids
	user    *sqids.Sqids
	entry   *sqids.Sqids
}

func New(baseAlphabet string, minLength int) (*Coder, error) {
	if baseAlphabet == "" {
		baseAlphabet = DefaultAlphabet
	}

	effectiveMin := DefaultMinLength
	if minLength > 0 {
		if minLength < 6 {
			minLength = 6
		}
		if minLength > 255 {
			minLength = 255
		}
		effectiveMin = uint8(minLength)
	}

	channelCoder, err := newDomainCoder(baseAlphabet, "channel", effectiveMin)
	if err != nil {
		return nil, err
	}

	userCoder, err := newDomainCoder(baseAlphabet, "user", effectiveMin)
	if err != nil {
		return nil, err
	}

	entryCoder, err := newDomainCoder(baseAlphabet, "entry", effectiveMin)
	if err != nil {
		return nil, err
	}

	return &Coder{
		channel: channelCoder,
		user:    userCoder,
		entry:   entryCoder,
	}, nil
}

func (c *Coder) EncodeChannel(id int64) (string, error) {
	return encodePositive(c.channel, id)
}

func (c *Coder) DecodeChannel(token string) (int64, bool) {
	return decodeCanonical(c.channel, token)
}

func (c *Coder) EncodeUser(id int64) (string, error) {
	return encodePositive(c.user, id)
}

func (c *Coder) DecodeUser(token string) (int64, bool) {
	return decodeCanonical(c.user, token)
}

func (c *Coder) EncodeEntry(id int64) (string, error) {
	return encodePositive(c.entry, id)
}

func (c *Coder) DecodeEntry(token string) (int64, bool) {
	return decodeCanonical(c.entry, token)
}

func newDomainCoder(baseAlphabet, domain string, minLength uint8) (*sqids.Sqids, error) {
	c, err := sqids.New(sqids.Options{
		Alphabet:  deriveAlphabet(baseAlphabet, "sublist:"+domain),
		MinLength: minLength,
	})
	if err != nil {
		return nil, fmt.Errorf("publicid: build %s coder: %w", domain, err)
	}

	return c, nil
}

func encodePositive(s *sqids.Sqids, id int64) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("publicid: id must be positive, got %d", id)
	}

	return s.Encode([]uint64{uint64(id)})
}

func decodeCanonical(s *sqids.Sqids, token string) (int64, bool) {
	if token == "" {
		return 0, false
	}

	nums := s.Decode(token)
	if len(nums) != 1 || nums[0] == 0 || nums[0] > math.MaxInt64 {
		return 0, false
	}

	encoded, err := s.Encode(nums)
	if err != nil || encoded != token {
		return 0, false
	}

	return int64(nums[0]), true
}

func deriveAlphabet(base, domain string) string {
	sum := sha256.Sum256([]byte(domain + ":" + base))
	seed1 := binary.LittleEndian.Uint64(sum[0:8])
	seed2 := binary.LittleEndian.Uint64(sum[8:16])
	rng := rand.New(rand.NewPCG(seed1, seed2))

	runes := []rune(base)
	for i := len(runes) - 1; i > 0; i-- {
		j := rng.IntN(i + 1)
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}
