package db

import (
	"log"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/4040www/NativeCloud_HR/config"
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
		// 不把查詢參數（email、員工 ID）寫進 log
		Logger: logger.New(log.Default(), logger.Config{
			SlowThreshold:             500 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
		}),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 不設上限的話，尖峰時會開到超過 Postgres 的 max_connections（預設 100）
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("Failed to get database handle: %v", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	log.Println("✅ Connected to PostgreSQL")
}

func GetDB() *gorm.DB {
	return DB
}
