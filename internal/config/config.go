package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	// 서버
	Port string
	Env  string

	// DB
	DBHost    string
	DBPort    string
	DBUser    string
	DBPass    string
	DBName    string
	DBMaxOpen int
	DBMaxIdle int

	// JWT
	JWTSecret      string
	JWTExpireHours int

	// 업로드
	ImageMaxMB int64
	UploadDir  string

	// CORS
	CORSOrigins []string

	// 초기 관리자
	AdminEmail    string
	AdminPassword string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("[config] .env 없음 — 시스템 환경변수 사용")
	}

	cfg := &Config{
		Port:           getEnv("SERVER_PORT", "8080"),
		Env:            getEnv("ENV", "development"),
		DBHost:         getEnv("DB_HOST", "localhost"),
		DBPort:         getEnv("DB_PORT", "3306"),
		DBUser:         getEnv("DB_USER", "ogunwoo"),
		DBPass:         getEnv("DB_PASSWORD", "ogunwoo_pw"),
		DBName:         getEnv("DB_NAME", "ogunwoo_db"),
		DBMaxOpen:      getEnvInt("DB_MAX_OPEN", 25),
		DBMaxIdle:      getEnvInt("DB_MAX_IDLE", 10),
		JWTSecret:      mustEnv("JWT_SECRET", "ogunwoo-marine-super-secret-2025"),
		JWTExpireHours: getEnvInt("JWT_EXPIRE_HOURS", 24),
		ImageMaxMB:     getEnvInt64("IMAGE_MAX_MB", 20),
		UploadDir:      getEnv("UPLOAD_DIR", "./uploads"),
		CORSOrigins:    getEnvSlice("CORS_ORIGINS", []string{"*"}),
		AdminEmail:     getEnv("ADMIN_EMAIL", "admin@ogunwoo.com"),
		AdminPassword:  getEnv("ADMIN_PASSWORD", "admin1234"),
	}

	log.Printf("[config] port=%s db=%s@%s/%s", cfg.Port, cfg.DBUser, cfg.DBHost, cfg.DBName)
	return cfg
}

// DSN MySQL 연결 문자열
func (c *Config) DSN() string {
	return c.DBUser + ":" + c.DBPass +
		"@tcp(" + c.DBHost + ":" + c.DBPort + ")/" +
		c.DBName + "?charset=utf8mb4&parseTime=True&loc=Asia%2FSeoul"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func mustEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	log.Printf("[config] %s 미설정 — 기본값 사용", key)
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvSlice(key string, fallback []string) []string {
	if v := os.Getenv(key); v != "" {
		parts := strings.Split(v, ",")
		result := make([]string, 0, len(parts))
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				result = append(result, t)
			}
		}
		return result
	}
	return fallback
}
