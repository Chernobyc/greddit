package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	minPasswordChars = 15
	maxPasswordChars = 128
	argon2HashPrefix = "$argon2id$v=19$m=19456,t=2,p=1$"
	passwordSaltSize = 16
	passwordKeySize  = 32
)

func validPassword(password string) bool {
	if len(password) > maxPasswordChars*utf8.UTFMax || !utf8.ValidString(password) {
		return false
	}
	length := utf8.RuneCountInString(password)
	return length >= minPasswordChars && length <= maxPasswordChars
}

// HashPassword derives a salted Argon2id hash using the current password profile.
func HashPassword(password string) string {
	var salt [passwordSaltSize]byte
	rand.Read(salt[:])
	key := derivePassword(password, salt[:])
	return argon2HashPrefix + base64.RawStdEncoding.EncodeToString(salt[:]) + "$" + base64.RawStdEncoding.EncodeToString(key)
}

// VerifyPassword checks a password against the current stored hash format.
func VerifyPassword(hash, password string) bool {
	encoded, ok := strings.CutPrefix(hash, argon2HashPrefix)
	if !ok || !validPassword(password) {
		return false
	}
	encodedSalt, encodedKey, ok := strings.Cut(encoded, "$")
	if !ok {
		return false
	}
	salt, saltErr := base64.RawStdEncoding.DecodeString(encodedSalt)
	key, keyErr := base64.RawStdEncoding.DecodeString(encodedKey)
	if saltErr != nil || len(salt) != passwordSaltSize || keyErr != nil || len(key) != passwordKeySize {
		return false
	}
	return subtle.ConstantTimeCompare(key, derivePassword(password, salt)) == 1
}

func derivePassword(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, passwordKeySize)
}
