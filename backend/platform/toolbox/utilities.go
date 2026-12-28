package toolbox

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"uuid"
)

// SanitizeEmail sanitizes an email address by converting it to lowercase and trimming whitespace
func SanitizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// SecureRandomInt generates a random integer in the range [min, max]
func SecureRandomInt(minValue, maxValue int) int {
	if minValue >= maxValue {
		return minValue
	}

	rangeSize := maxValue - minValue + 1
	n, err := rand.Int(rand.Reader, big.NewInt(int64(rangeSize)))
	if err != nil {
		return minValue // fallback
	}

	return int(n.Int64()) + minValue
}

// SecureRandomOTP generates a 6 digit suitable for one time passwords
func SecureRandomOTP() (string, error) {
	maxValue := big.NewInt(1000000) // upper bound (exclusive): 0 - 999999
	n, err := rand.Int(rand.Reader, maxValue)
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// SecureRandomString generates a random string of the specified length using crypto/rand
func SecureRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[SecureRandomInt(0, len(charset)-1)]
	}
	return string(b)
}

func GenerateID() string {
	return uuid.NewV7().String()
}
