package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"log"
	"net/http"
	"time"

	messagequeue "github.com/4040www/NativeCloud_HR/kafka/internal/messageQueue"
	"github.com/4040www/NativeCloud_HR/kafka/model"
	"github.com/gin-gonic/gin"
)

const maxBodyBytes = 16 << 10

// 測試時會替換
var sendCheckIn = messagequeue.SendCheckIn

// DeviceAuth 只接受已註冊設備的請求（X-Device-Key）。
// 驗證放在這裡而不是後端，這樣直接呼叫 Kafka 服務也繞不過去。
func DeviceAuth(keys map[string]string) gin.HandlerFunc {
	hashes := make([][32]byte, 0, len(keys))
	for _, key := range keys {
		hashes = append(hashes, sha256.Sum256([]byte(key)))
	}
	return func(c *gin.Context) {
		given := sha256.Sum256([]byte(c.GetHeader("X-Device-Key")))
		match := 0
		for i := range hashes { // 每把都比對，回應時間不會透露比到哪一把
			match |= subtle.ConstantTimeCompare(given[:], hashes[i][:])
		}
		if match != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid device key"})
			return
		}
		c.Next()
	}
}

func CheckIn(loc *time.Location) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
		var req model.CheckInRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
			return
		}
		if err := req.Normalize(loc); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 等 Kafka 確認收下才回應成功。用戶端中途斷線也繼續等，結果才會正確計入 metrics。
		if err := sendCheckIn(context.WithoutCancel(c.Request.Context()), &req); err != nil {
			log.Printf("check-in not queued: %v", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Check-in could not be saved, please retry"})
			return
		}

		// 202：Kafka 已保存，資料庫會稍後寫入
		c.JSON(http.StatusAccepted, gin.H{"message": "Check-in accepted"})
	}
}
