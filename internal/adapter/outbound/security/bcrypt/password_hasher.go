package bcrypt

import "golang.org/x/crypto/bcrypt"

// PasswordHasher adapts bcrypt to the application's PasswordHasher port.
type PasswordHasher struct {
	cost int
}

// New creates a bcrypt password hasher. Invalid costs fall back to bcrypt's
// safe default rather than allowing an unusable configuration.
func New(cost int) *PasswordHasher {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = bcrypt.DefaultCost
	}
	return &PasswordHasher{cost: cost}
}

// Hash derives a one-way bcrypt hash from a plaintext password.
func (h *PasswordHasher) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	return string(hash), err
}

// Compare verifies a plaintext password against its stored bcrypt hash.
func (h *PasswordHasher) Compare(passwordHash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))
}
