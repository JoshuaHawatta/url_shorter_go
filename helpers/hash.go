package helpers

import (
	"fmt"

	"github.com/speps/go-hashids/v2"
)

const base62 = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"

type Hash struct {
	hash *hashids.HashID
}

func (h *Hash) EncodeByInt64(id int64) (*string, error) {
	if id < 0 {
		return nil, fmt.Errorf("Error while generating code.")
	}

	str, err := h.hash.EncodeInt64([]int64{id})

	if err != nil {
		return nil, err
	}

	return &str, nil
}

func (h *Hash) DecodeToInt64(hash string) (int64, error) {
	if hash == "" {
		return 0, fmt.Errorf("Invalid hash")
	}

	ids, err := h.hash.DecodeInt64WithError(hash)

	if err != nil {
		return 0, err
	}

	if len(ids) == 0 {
		return 0, fmt.Errorf("Invalid hash")
	}

	return ids[0], nil
}

func NewHashService(secret string) (*Hash, error) {
	hd := hashids.NewData()

	hd.Salt = secret
	hd.Alphabet = base62
	hd.MinLength = 4

	h, err := hashids.NewWithData(hd)

	if err != nil {
		return nil, err
	}

	return &Hash{hash: h}, nil
}
