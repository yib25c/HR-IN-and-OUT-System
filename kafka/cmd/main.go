package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/4040www/NativeCloud_HR/kafka/config"
	"github.com/4040www/NativeCloud_HR/kafka/internal/api"
	"github.com/4040www/NativeCloud_HR/kafka/internal/db"
	messagequeue "github.com/4040www/NativeCloud_HR/kafka/internal/messageQueue"
	"github.com/4040www/NativeCloud_HR/kafka/internal/metrics"

	"github.com/gin-gonic/gin"
)

func main() {
	// 映像檔是 distroless，沒有 curl，所以由程式自己當健康檢查的用戶端
	healthURL := flag.String("healthcheck", "", "檢查指定的 URL 是否回 200，然後結束")
	flag.Parse()
	if *healthURL != "" {
		os.Exit(healthcheck(*healthURL))
	}

	// 初始化設定
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("設定加載失敗: %v", err)
	}

	// 連接資料庫
	db.InitPostgres(cfg.Database)

	// message queue 相關
	// 初始化 Kafka
	brokers := cfg.MessageQueue.Brokers
	if err := messagequeue.InitKafka(brokers); err != nil {
		log.Fatalf("failed to init kafka: %v", err)
	}
	if err := messagequeue.StartConsumer(brokers, "checkin-consumer-group", cfg.Location); err != nil {
		log.Fatalf("failed to start consumer: %v", err)
	}

	// 設置 API 路由
	router := gin.Default()

	router.Use(metrics.GinMiddleware())

	router.GET("/metrics", metrics.Handler())
	router.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	api.SetupRoutes(router, cfg.DeviceKeys, cfg.Location)

	serverAddr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:              serverAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second, // 比後端連線池的 90 秒長，避免重用到剛被關閉的連線
	}

	go func() {
		log.Printf("伺服器啟動於 %s", serverAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("伺服器啟動失敗: %v", err)
		}
	}()

	// 優雅關機：先停止接新請求，再停止 consumer 並提交 offset，最後才關 producer（consumer 寫 DLQ 會用到）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("收到關機訊號，開始優雅關機")

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second) // docker 預設 10 秒後強制終止
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown: %v", err)
	}
	messagequeue.StopConsumer()
	messagequeue.CloseProducer()
	log.Println("已關機")
}

func healthcheck(url string) int {
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, resp.Status)
		return 1
	}
	return 0
}
