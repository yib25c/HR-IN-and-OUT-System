package main

import (
	"context"
	"errors"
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

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化設定
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("設定加載失敗: %v", err)
	}

	// 連接資料庫
	db.InitPostgres()

	// message queue 相關
	// 初始化 Kafka
	brokers := "kafka:9092"
	if err := messagequeue.InitKafka(brokers); err != nil {
		log.Fatalf("failed to init kafka: %v", err)
	}
	if err := messagequeue.StartConsumer(brokers, "checkin-consumer-group"); err != nil {
		log.Fatalf("failed to start consumer: %v", err)
	}

	// 設置 API 路由
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:8000", "http://localhost:8080"}, // 修正這裡
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	router.Use(metrics.GinMiddleware())

	router.GET("/metrics", metrics.Handler())
	router.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	api.SetupRoutes(router)

	serverAddr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{Addr: serverAddr, Handler: router}

	go func() {
		log.Printf("伺服器啟動於 %s", serverAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("伺服器啟動失敗: %v", err)
		}
	}()

	// 優雅關機：先停止接新請求，再把 producer buffer 內的訊息送完，最後停止 consumer 並提交 offset
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("收到關機訊號，開始優雅關機")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown: %v", err)
	}
	messagequeue.CloseProducer()
	messagequeue.StopConsumer()
	log.Println("已關機")
}
