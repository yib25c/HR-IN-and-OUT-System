package utils

import (
	"time"

	"github.com/4040www/NativeCloud_HR/config"
	"github.com/4040www/NativeCloud_HR/internal/model"
	"github.com/golang-jwt/jwt/v5"
)

func GenerateJWT(user *model.Employee) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.EmployeeID,
		"email":   user.Email,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(config.JWTSecret) // 與 JWTMiddleware 用同一把金鑰（環境變數 JWT_SECRET）
}
