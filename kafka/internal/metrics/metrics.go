// Package metrics 定義 Kafka 服務對 Prometheus 暴露的指標，並提供 Gin 的 HTTP 指標 middleware。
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

	// Producer：handler 把訊息放進 AsyncProducer 後，由背景 goroutine 依 broker 回報計數。
	ProducerMessages = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "hr_kafka_producer_messages_total",
		Help: "Messages acknowledged by Kafka (result=success) or failed after retries (result=error).",
	}, []string{"result"})

	// Consumer：批次寫入 DB 的情況。
	ConsumerBatchSize = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "hr_consumer_batch_size",
		Help:    "Number of records in each batch written to PostgreSQL.",
		Buckets: []float64{1, 10, 50, 100, 250, 500, 1000},
	})

	ConsumerFlushDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "hr_consumer_flush_duration_seconds",
		Help:    "Time to write one batch to PostgreSQL, retries included.",
		Buckets: prometheus.DefBuckets,
	})

	ConsumerRecords = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "hr_consumer_records_total",
		Help: "Records processed by the consumer: inserted, or moved to the dead letter topic as malformed or rejected.",
	}, []string{"result"})

	ConsumerFlushRetries = promauto.NewCounter(prometheus.CounterOpts{
		Name: "hr_consumer_flush_retries_total",
		Help: "Batch writes to PostgreSQL that failed and were retried.",
	})
)

// GinMiddleware 記錄每個請求的次數與延遲。route 用 Gin 的路由樣板，避免路徑參數造成高基數。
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
