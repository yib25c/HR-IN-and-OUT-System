package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // 映像檔沒有時區資料時也能載入 Asia/Taipei

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

const (
	defaultTimezone = "Asia/Taipei"
	minDeviceKeyLen = 16
)

type Config struct {
	Server struct {
		Port int `yaml:"port"`
	} `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	// yaml 的 key 有大寫字母，一定要寫 tag，否則 yaml.v3 只會比對全小寫的欄位名稱。
	MessageQueue struct {
		Brokers []string `yaml:"brokers"`
	} `yaml:"messageQueue"`

	DeviceKeys map[string]string `yaml:"-"` // 設備名稱 → 金鑰，只從環境變數讀取
	Location   *time.Location    `yaml:"-"` // 公司所在時區，打卡時間以這個時區的當地時間儲存
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"-"` // 只從環境變數讀取
	Name     string `yaml:"name"`
	SSLMode  string `yaml:"sslmode"`
}

// LoadConfig 讀取 .env 與 config.yaml，環境變數優先。目錄預設為 /app/config，可用 CONFIG_DIR 覆蓋。
func LoadConfig() (*Config, error) {
	dir := os.Getenv("CONFIG_DIR")
	if dir == "" {
		dir = "/app/config"
	}
	if err := godotenv.Load(filepath.Join(dir, ".env")); err != nil {
		log.Printf("未載入 .env，改用現有環境變數: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		return nil, err
	}
	return parse(data)
}

func parse(data []byte) (*Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	override := func(dst *string, key string) {
		if v := os.Getenv(key); v != "" {
			*dst = v
		}
	}
	override(&cfg.Database.Host, "DB_HOST")
	override(&cfg.Database.User, "DB_USER")
	override(&cfg.Database.Password, "DB_PASSWORD")
	override(&cfg.Database.Name, "DB_NAME")
	override(&cfg.Database.SSLMode, "DB_SSLMODE")
	if cfg.Database.SSLMode == "" {
		cfg.Database.SSLMode = "prefer"
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("DB_PORT 不是數字: %q", v)
		}
		cfg.Database.Port = port
	}
	if v := os.Getenv("KAFKA_BROKERS"); v != "" {
		cfg.MessageQueue.Brokers = strings.Split(v, ",")
	}
	if len(cfg.MessageQueue.Brokers) == 0 {
		return nil, errors.New("Kafka broker 未設定（messageQueue.brokers 或 KAFKA_BROKERS）")
	}

	tz := os.Getenv("APP_TIMEZONE")
	if tz == "" {
		tz = defaultTimezone
	}
	var err error
	if cfg.Location, err = time.LoadLocation(tz); err != nil {
		return nil, fmt.Errorf("APP_TIMEZONE 無效: %w", err)
	}
	cfg.DeviceKeys, err = parseDeviceKeys(os.Getenv("DEVICE_API_KEYS"))
	return &cfg, err
}

// parseDeviceKeys 解析 "gate-1:金鑰,gate-2:金鑰"。沒有設定就拒絕啟動，避免打卡接口在無人察覺下公開。
func parseDeviceKeys(s string) (map[string]string, error) {
	keys := map[string]string{}
	for _, item := range strings.Split(s, ",") {
		if strings.TrimSpace(item) == "" {
			continue
		}
		name, key, ok := strings.Cut(strings.TrimSpace(item), ":")
		if !ok || name == "" || len(key) < minDeviceKeyLen {
			return nil, fmt.Errorf("DEVICE_API_KEYS 格式錯誤（%q）：應為 名稱:金鑰，金鑰至少 %d 字元", name, minDeviceKeyLen)
		}
		if _, dup := keys[name]; dup {
			return nil, fmt.Errorf("DEVICE_API_KEYS 的設備名稱重複: %q", name)
		}
		keys[name] = key
	}
	if len(keys) == 0 {
		return nil, errors.New("DEVICE_API_KEYS 未設定；金鑰可用 openssl rand -hex 32 產生")
	}
	return keys, nil
}
