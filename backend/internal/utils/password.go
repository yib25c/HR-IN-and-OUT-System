package utils

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"

	"golang.org/x/crypto/bcrypt"
)

var dummyHash, _ = HashPassword("no-such-user")

// bcrypt 只接受 72 bytes 以內的輸入，較長的密碼先做 SHA-256，避免無法登入或被截斷。
func prepare(password string) []byte {
	if len(password) <= 72 {
		return []byte(password)
	}
	sum := sha256.Sum256([]byte(password))
	return []byte(base64.StdEncoding.EncodeToString(sum[:]))
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(prepare(password), bcrypt.DefaultCost)
	return string(hash), err
}

func IsPasswordHash(stored string) bool {
	_, err := bcrypt.Cost([]byte(stored))
	return err == nil && len(stored) == 60
}

// CheckPassword 比對密碼。stored 還是舊的明文時 needsRehash 為 true，呼叫端應立刻改存雜湊。
func CheckPassword(stored, password string) (ok, needsRehash bool) {
	if IsPasswordHash(stored) {
		return bcrypt.CompareHashAndPassword([]byte(stored), prepare(password)) == nil, false
	}
	a, b := sha256.Sum256([]byte(stored)), sha256.Sum256([]byte(password))
	ok = stored != "" && subtle.ConstantTimeCompare(a[:], b[:]) == 1
	return ok, ok
}

// BurnPasswordCheck 在帳號不存在時花費相同的時間，避免從回應時間猜出哪些 email 有註冊。
func BurnPasswordCheck(password string) {
	_ = bcrypt.CompareHashAndPassword([]byte(dummyHash), prepare(password))
}
