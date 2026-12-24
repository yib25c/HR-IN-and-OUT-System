package handlers

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/4040www/NativeCloud_HR/config"
	"github.com/4040www/NativeCloud_HR/internal/metrics"
	"github.com/gin-gonic/gin"
)

var cfg *config.Config

// forwardClient 共用連線池轉送到 Kafka 服務。
// 逾時要比 Kafka 服務等待 ack 的時間（3 秒）長。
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

	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodPost, cfg.MessageQueue.URL, bytes.NewReader(bodyBytes))
	if err != nil {
		internalError(c, err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Device-Key", c.GetHeader("X-Device-Key")) // 由 Kafka 服務驗證
	resp, err := forwardClient.Do(req)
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
	case resp.StatusCode == http.StatusUnauthorized:
		metrics.ClockForwards.WithLabelValues("unauthorized").Inc()
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid device key"})
	case resp.StatusCode == http.StatusServiceUnavailable:
		metrics.ClockForwards.WithLabelValues("busy").Inc()
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Check-in queue is busy, please retry"})
	default:
		metrics.ClockForwards.WithLabelValues("error").Inc()
		c.JSON(http.StatusBadGateway, gin.H{"error": "Clock-in service error"})
	}
}
