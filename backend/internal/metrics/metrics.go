// Package metrics 定義後端 API 對 Prometheus 暴露的指標，並提供 Gin 的 HTTP 指標 middleware。
package metrics

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	HTTPRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "hr_http_requests_total",
		Help: "HTTP requests handled, by route, method and status code.",
	}, []string{"route", "method", "code"})

	HTTPDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "hr_http_request_duration_seconds",
		Help:    "HTTP request latency, by route and method.",
		Buckets: prometheus.DefBuckets,
	}, []string{"route", "method"})

	// 打卡請求轉送到 Kafka 服務的結果
	ClockForwards = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "hr_clock_forward_total",
		Help: "Clock-in requests forwarded to the Kafka service, by result.",
	}, []string{"result"})
)

// GinMiddleware 記錄每個請求的次數與延遲。route 用 Gin 的路由樣板，避免 userID 等路徑參數造成高基數。
func GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		HTTPRequests.WithLabelValues(route, c.Request.Method, strconv.Itoa(c.Writer.Status())).Inc()
		HTTPDuration.WithLabelValues(route, c.Request.Method).Observe(time.Since(start).Seconds())
	}
}

// Handler 是給 Prometheus 抓取的 /metrics endpoint。
func Handler() gin.HandlerFunc {
	return gin.WrapH(promhttp.Handler())
}
