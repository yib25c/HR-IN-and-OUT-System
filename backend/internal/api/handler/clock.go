package handlers

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/4040www/NativeCloud_HR/config"
	"github.com/4040www/NativeCloud_HR/internal/metrics"
	"github.com/gin-gonic/gin"
)

var cfg *config.Config

// forwardClient 共用連線池轉送到 Kafka 服務。
// http.DefaultClient 每個 host 只保留 2 條閒置連線，高併發時會不斷重開 TCP 連線，而且沒有逾時。
var forwardClient = &http.Client{
	Timeout: 5 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        200,
		MaxIdleConnsPerHost: 200,
		IdleConnTimeout:     90 * time.Second,
	},
}

func Init(c *config.Config) {
	cfg = c
}

func CheckIn(c *gin.Context) {
	bodyBytes, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	url := cfg.MessageQueue.URL
	resp, err := forwardClient.Post(url, "application/json", bytes.NewBuffer(bodyBytes))
	if err != nil {
		metrics.ClockForwards.WithLabelValues("error").Inc()
		c.JSON(http.StatusBadGateway, gin.H{"error": "Clock-in service unreachable"})
		return
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body) // 讀完 body 連線才能回到連線池重用

	switch {
	case resp.StatusCode == http.StatusAccepted || resp.StatusCode == http.StatusOK:
		metrics.ClockForwards.WithLabelValues("accepted").Inc()
		c.JSON(http.StatusAccepted, gin.H{"message": "Check-in accepted"})
	case resp.StatusCode == http.StatusBadRequest:
		metrics.ClockForwards.WithLabelValues("rejected").Inc()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
	case resp.StatusCode == http.StatusServiceUnavailable:
		metrics.ClockForwards.WithLabelValues("busy").Inc()
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Check-in queue is busy, please retry"})
	default:
		metrics.ClockForwards.WithLabelValues("error").Inc()
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("Remote service returned status: %s", resp.Status)})
	}
}
