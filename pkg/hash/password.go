package hash

import (
	"crypto/sha1"
	"errors"
	"fmt"
)

type PasswordHasher interface {
	Hash(password string) string
}

type Manager struct {
	salt string `yaml:"salt" env:"salt"`
}

func NewHasher(salt string) (*Manager, error) {
	if len(salt) == 0 {
		return nil, errors.New("salt cannot be empty")
	}

	return &Manager{salt: salt}, nil
}

func (h *Manager) Hash(password string) (string, error) {
	if len(password) == 0 {
		return "", errors.New("password cannot be empty")
	}

	hash := sha1.New()
	hash.Write([]byte(password))

	return fmt.Sprintf("%x", hash.Sum([]byte(h.salt))), nil
}
