package utils

import "golang.org/x/crypto/bcrypt"

// HashString returns a bcrypt hash of input.
func HashString(input string) string {
	hashBytes, _ := bcrypt.GenerateFromPassword([]byte(input), bcrypt.DefaultCost)
	return string(hashBytes)
}

// CompareHashWithString reports whether input matches the bcrypt hash.
func CompareHashWithString(hash, input string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(input))
	return err == nil
}
