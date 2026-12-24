package api

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/4040www/NativeCloud_HR/config"
	handlers "github.com/4040www/NativeCloud_HR/internal/api/handler"
	"github.com/4040www/NativeCloud_HR/internal/repository"
)

// BodyLimit 限制請求大小，避免有人用超大 body 耗盡記憶體。
func BodyLimit(max int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		c.Next()
	}
}

// JWTMiddleware 驗證 Authorization: Bearer <token>，並從資料庫讀出目前的使用者。
// 每次都查資料庫，離職（帳號刪除）或主管身分異動才會立即生效，不必等 token 過期。
func JWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !found {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing or invalid token"})
			return
		}

		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return config.JWTSecret, nil
		}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
		userID, _ := claims["user_id"].(string)
		if err != nil || !token.Valid || !handlers.IsUUID(userID) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		user, err := repository.GetEmployeeByID(userID)
		if err != nil {
			log.Printf("load current user: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		if user == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}
		handlers.SetCurrentUser(c, user)
		c.Next()
	}
}
