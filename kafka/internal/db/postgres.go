package db

import (
	"log"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/4040www/NativeCloud_HR/kafka/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitPostgres(cfg config.DatabaseConfig) {
	// 用 URL 組合連線字串，密碼含空白或特殊字元時才不會被誤解析
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:     cfg.Name,
		RawQuery: url.Values{"sslmode": {cfg.SSLMode}}.Encode(),
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn.String()), &gorm.Config{
		// 不把員工 ID 等查詢參數寫進 log
		Logger: logger.New(log.Default(), logger.Config{
			SlowThreshold:        500 * time.Millisecond,
			LogLevel:             logger.Warn,
			ParameterizedQueries: true,
		}),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 每個 partition worker 同時最多用一條連線寫入，留一些餘裕給重試
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("Failed to get database handle: %v", err)
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	log.Println("✅ Connected to PostgreSQL")
}

func GetDB() *gorm.DB {
	return DB
}
