package api

import (
	"time"

	"github.com/gin-gonic/gin"
)

// 註冊 API 所有路由
func SetupRoutes(r *gin.Engine, deviceKeys map[string]string, loc *time.Location) {
	apiGroup := r.Group("/api")

	apiGroup.GET("/status", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "online",
			"timestamp": time.Now(),
			"version":   "1.0.0",
		})
	})

	clock := apiGroup.Group("/clock", DeviceAuth(deviceKeys))
	clock.POST("/", CheckIn(loc)) // POST /api/clock/
}
