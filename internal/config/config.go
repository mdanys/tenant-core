package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	App   AppConfig
	MySQL MySQLConfig
	Redis RedisConfig
	JWT   JWTConfig
	Email EmailConfig
	Rate  RateLimitConfig
}

type AppConfig struct {
	Name           string
	Env            string
	HTTPPort       string
	BaseURL        string
	InviteTokenTTL time.Duration
}

type MySQLConfig struct {
	Host            string
	Port            string
	Database        string
	User            string
	Password        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

func (c MySQLConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true",
		c.User, c.Password, c.Host, c.Port, c.Database)
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type JWTConfig struct {
	Issuer        string
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

type EmailConfig struct {
	From string
}

type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		App: AppConfig{
			Name:           getEnv("APP_NAME", "tenantcore-api"),
			Env:            getEnv("APP_ENV", "development"),
			HTTPPort:       getEnv("HTTP_PORT", "8080"),
			BaseURL:        getEnv("APP_BASE_URL", "http://localhost:8080"),
			InviteTokenTTL: mustDuration("INVITE_TOKEN_TTL", "168h"),
		},
		MySQL: MySQLConfig{
			Host:            getEnv("MYSQL_HOST", "localhost"),
			Port:            getEnv("MYSQL_PORT", "3306"),
			Database:        getEnv("MYSQL_DATABASE", "tenantcore"),
			User:            getEnv("MYSQL_USER", "tenantcore"),
			Password:        getEnv("MYSQL_PASSWORD", "tenantcore"),
			MaxOpenConns:    mustInt("MYSQL_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    mustInt("MYSQL_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: mustDuration("MYSQL_CONN_MAX_LIFETIME", "5m"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       mustInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			Issuer:        getEnv("JWT_ISSUER", "tenantcore"),
			AccessSecret:  getEnv("JWT_ACCESS_SECRET", "change-me-access"),
			RefreshSecret: getEnv("JWT_REFRESH_SECRET", "change-me-refresh"),
			AccessTTL:     mustDuration("JWT_ACCESS_TTL", "15m"),
			RefreshTTL:    mustDuration("JWT_REFRESH_TTL", "720h"),
		},
		Email: EmailConfig{
			From: getEnv("EMAIL_FROM", "no-reply@tenantcore.local"),
		},
		Rate: RateLimitConfig{
			Requests: mustInt("RATE_LIMIT_REQUESTS", 300),
			Window:   time.Duration(mustInt("RATE_LIMIT_WINDOW", 60)) * time.Second,
		},
	}

	if cfg.JWT.AccessSecret == "" || cfg.JWT.RefreshSecret == "" {
		return Config{}, fmt.Errorf("jwt secrets must be configured")
	}

	fmt.Println(cfg)

	return cfg, nil
}

func getEnv(key, fallback string) string {
	fmt.Println("key", key)
	if value, ok := os.LookupEnv(key); ok {
		fmt.Println("value", value)
		return value
	}
	fmt.Println("fallback", fallback)
	return fallback
}

func mustInt(key string, fallback int) int {
	raw := getEnv(key, strconv.Itoa(fallback))
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

func mustDuration(key, fallback string) time.Duration {
	raw := getEnv(key, fallback)
	value, err := time.ParseDuration(raw)
	if err != nil {
		value, _ = time.ParseDuration(fallback)
	}
	return value
}
