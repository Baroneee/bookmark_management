package utils

import "golang.org/x/crypto/bcrypt"

func HashString(input string) string {
	hashBytes, _ := bcrypt.GenerateFromPassword([]byte(input), bcrypt.DefaultCost)
	return string(hashBytes)
}

func CompareHashWithString(hash, input string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(input))
	return err == nil
}