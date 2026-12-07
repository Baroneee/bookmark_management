package utils

import "testing"

func TestHashStringAndCompareHashWithString(t *testing.T) {
	const password = "correct horse battery staple"
	hash := HashString(password)
	if hash == "" || hash == password {
		t.Fatal("HashString() did not return a password hash")
	}
	if !CompareHashWithString(hash, password) {
		t.Error("CompareHashWithString() rejected the original input")
	}
	if CompareHashWithString(hash, "wrong password") {
		t.Error("CompareHashWithString() accepted an incorrect input")
	}
}