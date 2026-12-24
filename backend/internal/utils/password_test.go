package utils

import (
	"strings"
	"testing"
)

func TestPassword(t *testing.T) {
	for _, pw := range []string{"secret", strings.Repeat("長", 60)} {
		hash, err := HashPassword(pw)
		if err != nil {
			t.Fatal(err)
		}
		if !IsPasswordHash(hash) || IsPasswordHash(pw) {
			t.Fatal("hash detection wrong")
		}
		if ok, rehash := CheckPassword(hash, pw); !ok || rehash {
			t.Fatal("correct password rejected")
		}
		if ok, _ := CheckPassword(hash, pw+"x"); ok {
			t.Fatal("wrong password accepted")
		}
		if ok, _ := CheckPassword(hash, hash); ok {
			t.Fatal("hash itself accepted as password")
		}
		if ok, rehash := CheckPassword(pw, pw); !ok || !rehash {
			t.Fatal("legacy plaintext should pass and ask for rehash")
		}
	}
	if ok, _ := CheckPassword("", ""); ok {
		t.Fatal("empty password accepted")
	}
}
