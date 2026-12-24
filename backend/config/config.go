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

const defaultTimezone = "Asia/Taipei"

var JWTSecret []byte

// 這些金鑰曾經出現在 repo 或文件裡，等同公開，不可再使用。
var leakedJWTSecrets = map[string]bool{
	"your-secret-key":               true,
	"sdgrlgrwi875e54reg54rwr45gwrg": true,
}

type Config struct {
	Server struct {
		Port int `yaml:"port"`
		// 只有列在這裡的反向代理，其 X-Forwarded-For 才會被採信（登入限流依來源 IP 計算）
		TrustedProxies []string `yaml:"trustedProxies"`
		CORSOrigins    []string `yaml:"corsOrigins"`
	} `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	// 打卡轉送目標。yaml 的 key 有大寫字母，一定要寫 tag，否則 yaml.v3 只會比對全小寫的欄位名稱。
	MessageQueue struct {
		URL string `yaml:"url"`
	} `yaml:"messageQueue"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"-"` // 只從環境變數讀取
	Name     string `yaml:"name"`
	SSLMode  string `yaml:"sslmode"`
}

// LoadConfig 讀取 .env 與 config.yaml（環境變數優先），並設定出勤計算使用的時區。
// 目錄預設為 /app/config，可用 CONFIG_DIR 覆蓋。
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
	cfg, err := parse(data)
	if err != nil {
		return nil, err
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, errors.New("JWT_SECRET 未設定")
	}
	if leakedJWTSecrets[secret] {
		return nil, errors.New("JWT_SECRET 是曾經公開過的值，請重新產生（openssl rand -hex 32）")
	}
	JWTSecret = []byte(secret)

	if err := setTimezone(os.Getenv("APP_TIMEZONE")); err != nil {
		return nil, err
	}
	return cfg, nil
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
	override(&cfg.MessageQueue.URL, "CLOCK_SERVICE_URL")
	if v := os.Getenv("DB_PORT"); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("DB_PORT 不是數字: %q", v)
		}
		cfg.Database.Port = port
	}
	if v := os.Getenv("TRUSTED_PROXIES"); v != "" {
		cfg.Server.TrustedProxies = splitList(v)
	}
	if v := os.Getenv("CORS_ALLOWED_ORIGINS"); v != "" {
		cfg.Server.CORSOrigins = splitList(v)
	}

	if cfg.Database.SSLMode == "" {
		cfg.Database.SSLMode = "prefer"
	}
	if len(cfg.Server.CORSOrigins) == 0 {
		cfg.Server.CORSOrigins = []string{"*"}
	}
	if cfg.MessageQueue.URL == "" {
		return nil, errors.New("打卡服務網址未設定（messageQueue.url 或 CLOCK_SERVICE_URL）")
	}
	return &cfg, nil
}

func splitList(s string) []string {
	var out []string
	for _, item := range strings.Split(s, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// setTimezone 固定「今天」「本月」的計算時區。access_log.access_time 存的是當地時間（不含時區），
// 容器預設是 UTC，不設定的話台北早上 8 點前會查到昨天。
func setTimezone(name string) error {
	if name == "" {
		name = defaultTimezone
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return fmt.Errorf("APP_TIMEZONE 無效: %w", err)
	}
	time.Local = loc
	return nil
}
