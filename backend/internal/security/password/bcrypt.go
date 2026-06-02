package password

import (
	"golang.org/x/crypto/bcrypt"
)

const cost = 12

// Hasher implements the auth.PasswordHasher interface.
type Hasher struct{}

// Hash returns a bcrypt hash of the given password.
func (Hasher) Hash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// Verify checks whether a plain-text password matches a bcrypt hash.
func (Hasher) Verify(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
