package hash

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestNewHasher(t *testing.T) {
	testTable := []struct {
		salt     string
		expected string
	}{
		{
			salt:     "1234567",
			expected: "1234567",
		},
		{
			salt:     "",
			expected: "salt cannot be empty",
		},
	}

	for _, testCase := range testTable {
		hasher, err := NewHasher(testCase.salt)

		if err != nil {
			assert.Equal(t, testCase.expected, err.Error(), testCase)
			continue
		}

		assert.Equal(t, testCase.expected, hasher.salt, testCase)
	}
}

func TestHash(t *testing.T) {
	testTable := []struct {
		salt     string
		password string
		expected string
	}{
		{
			salt:     "1234567",
			password: "1234567",
			expected: "3132333435363720eabe5d64b0e216796e834f52d61fd0b70332fc",
		},
		{
			salt:     "1234567",
			password: "",
			expected: "password cannot be empty",
		},
	}

	for _, testCase := range testTable {
		hasher, err := NewHasher(testCase.salt)

		if err != nil {
			t.Errorf("Incorrect result. Expected: %s, got: %s", testCase.expected, err.Error())
			continue
		}

		hashedPassword, err := hasher.Hash(testCase.password)
		if err != nil {
			assert.Equal(t, testCase.expected, err.Error(), testCase)
			continue
		}

		assert.Equal(t, testCase.expected, hashedPassword, testCase)
	}
}
