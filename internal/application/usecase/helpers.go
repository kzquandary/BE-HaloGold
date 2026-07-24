package usecase

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/halogold/halogold-backend/internal/domain/apperror"
)

// normalizeEmail trims surrounding whitespace and lowercases an email for consistent identity lookup.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// hashToken returns the SHA-256 hexadecimal digest stored for a refresh token instead of persisting its plaintext value.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// isAppCode reports whether an error chain contains the requested application error code.
func isAppCode(err error, code apperror.Code) bool {
	var appErr *apperror.Error
	return errors.As(err, &appErr) && appErr.Code == code
}
