package api

import (
	"time"

	"github.com/4040www/NativeCloud_HR/internal/api/routes"
	"github.com/gin-gonic/gin"
)

// modularized api router
func SetupRoutes(r *gin.Engine) {
	apiGroup := r.Group("/api")
	apiGroup.Use(BodyLimit(64 << 10)) // 所有請求都是小型 JSON

	apiGroup.GET("/status", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "online",
			"timestamp": time.Now(),
			"version":   "1.0.0",
		})
	})

	// 公開：登入 / 登出
	routes.RegisterAuthRoutes(apiGroup.Group("/auth"))
	// 打卡由門禁設備呼叫，沒有使用者 JWT；設備金鑰（X-Device-Key）由 Kafka 服務驗證
	routes.RegisterClockRoutes(apiGroup.Group("/clock"))

	// 需要登入：報表與通知
	protected := apiGroup.Group("/")
	protected.Use(JWTMiddleware())
	routes.RegisterNotifyRoutes(protected.Group("/notify"))
	routes.RegisterReportRoutes(protected.Group("/report"))
}
