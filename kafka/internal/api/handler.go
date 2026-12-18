package api

import (
	"errors"
	"net/http"

	messagequeue "github.com/4040www/NativeCloud_HR/kafka/internal/messageQueue"
	"github.com/4040www/NativeCloud_HR/kafka/model"
	"github.com/gin-gonic/gin"
)

func CheckIn(c *gin.Context) {
	var req model.CheckInRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	// 放進非同步 producer 就回應，不等 Kafka ack
	if err := messagequeue.SendCheckIn(&req); err != nil {
		if errors.Is(err, messagequeue.ErrQueueFull) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Check-in queue is busy, please retry"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to enqueue check-in"})
		return
	}

	// 202：已接受，會非同步寫入
	c.JSON(http.StatusAccepted, gin.H{
		"message": "Check-in accepted",
	})
}
