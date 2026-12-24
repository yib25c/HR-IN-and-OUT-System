package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/4040www/NativeCloud_HR/internal/service"
	"github.com/gin-gonic/gin"
)

// 登入的請求格式
type LoginRequest struct {
	Email    string `json:"email" binding:"required,max=255"`
	Password string `json:"password" binding:"required,max=1024"`
}

var (
	// 同一來源對同一帳號：擋單一帳號的暴力破解
	accountLimiter = newFailureLimiter(5, 15*time.Minute)
	// 同一來源對所有帳號：擋撞庫。值較寬，因為整間辦公室可能共用一個對外 IP
	sourceLimiter = newFailureLimiter(100, 15*time.Minute)
)

// 登入邏輯
func LoginHandler(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	ip := c.ClientIP()
	account := ip + "|" + strings.ToLower(req.Email)
	if !sourceLimiter.reserve(ip) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many failed attempts, please try again later"})
		return
	}
	if !accountLimiter.reserve(account) {
		sourceLimiter.release(ip)
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many failed attempts, please try again later"})
		return
	}

	user, token, err := service.AuthenticateUser(req.Email, req.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	// 只有密碼錯誤才計入失敗次數
	sourceLimiter.release(ip)
	if err != nil {
		accountLimiter.release(account)
		internalError(c, err)
		return
	}
	accountLimiter.reset(account)

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
		"user":    user,
	})
}

// 登出邏輯
func LogoutHandler(c *gin.Context) {
	// JWT 由前端刪除
	c.JSON(http.StatusOK, gin.H{
		"message": "Logout successful",
	})
}
