package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const Version = "1.0.0"

type Config struct {
	AppEnv                  string
	Host                    string
	Port                    int
	DataDir                 string
	DBPath                  string
	ImagesDir               string
	LogDir                  string
	PublicDir               string
	CORSAllowAll            bool
	CORSAllowedOrigins      []string
	AllowedNewAPIHosts      []string
	AllowAnyNewAPIHost      bool
	AppSecret               string
	TaskTimeout             time.Duration
	TaskTTL                 time.Duration
	ImageTTL                time.Duration
	WorkerConcurrency       int
	RateLimitTasksPerMinute int
	MaxInputImages          int
	MaxImageBytes           int64
	MaxBodyBytes            int64
	DefaultMaxTokens        int
	MaxMaxTokens            int
	SaveUpstreamResponse    bool
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:                  stringEnv("APP_ENV", "production"),
		Host:                    stringEnv("HOST", "0.0.0.0"),
		Port:                    intEnv("PORT", 18080),
		DataDir:                 stringEnv("DATA_DIR", "./data"),
		CORSAllowAll:            boolEnv("CORS_ALLOW_ALL", true),
		CORSAllowedOrigins:      csvEnv("CORS_ALLOWED_ORIGINS"),
		AllowedNewAPIHosts:      csvEnvDefault("ALLOWED_NEWAPI_HOSTS", "api2.opcl.cloud"),
		AllowAnyNewAPIHost:      boolEnv("ALLOW_ANY_NEWAPI_HOST", false),
		AppSecret:               stringEnv("APP_SECRET", ""),
		TaskTimeout:             secondsEnv("TASK_TIMEOUT_SECONDS", 900),
		TaskTTL:                 secondsEnv("TASK_TTL_SECONDS", 86400),
		ImageTTL:                secondsEnv("IMAGE_TTL_SECONDS", 86400),
		WorkerConcurrency:       intEnv("WORKER_CONCURRENCY", 2),
		RateLimitTasksPerMinute: intEnv("RATE_LIMIT_TASKS_PER_MINUTE", 20),
		MaxInputImages:          intEnv("MAX_INPUT_IMAGES", 8),
		MaxImageBytes:           mbEnv("MAX_IMAGE_MB", 15),
		MaxBodyBytes:            mbEnv("MAX_BODY_MB", 80),
		DefaultMaxTokens:        intEnv("DEFAULT_MAX_TOKENS", 12000),
		MaxMaxTokens:            intEnv("MAX_MAX_TOKENS", 65536),
		SaveUpstreamResponse:    boolEnv("SAVE_UPSTREAM_RESPONSE", false),
	}
	fillPaths(&cfg)
	return cfg, validate(cfg)
}

func (c Config) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func fillPaths(cfg *Config) {
	cfg.DBPath = stringEnv("DB_PATH", cfg.DataDir+"/db/tasks.sqlite")
	cfg.ImagesDir = stringEnv("IMAGES_DIR", cfg.DataDir+"/images")
	cfg.LogDir = stringEnv("LOG_DIR", cfg.DataDir+"/logs")
	cfg.PublicDir = stringEnv("PUBLIC_DIR", "./public")
}

func validate(cfg Config) error {
	if len(cfg.AppSecret) < 32 {
		return fmt.Errorf("APP_SECRET must be at least 32 characters")
	}
	if cfg.WorkerConcurrency < 1 {
		return fmt.Errorf("WORKER_CONCURRENCY must be >= 1")
	}
	if cfg.RateLimitTasksPerMinute < 1 {
		return fmt.Errorf("RATE_LIMIT_TASKS_PER_MINUTE must be >= 1")
	}
	return nil
}

func stringEnv(key string, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func intEnv(key string, defaultValue int) int {
	value, err := strconv.Atoi(stringEnv(key, ""))
	if err != nil {
		return defaultValue
	}
	return value
}

func boolEnv(key string, defaultValue bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if value == "" {
		return defaultValue
	}
	return value == "true" || value == "1" || value == "yes"
}

func secondsEnv(key string, defaultValue int) time.Duration {
	return time.Duration(intEnv(key, defaultValue)) * time.Second
}

func mbEnv(key string, defaultValue int) int64 {
	return int64(intEnv(key, defaultValue)) * 1024 * 1024
}

func csvEnvDefault(key string, defaultValue string) []string {
	value := stringEnv(key, defaultValue)
	return splitCSV(value)
}

func csvEnv(key string) []string {
	return splitCSV(os.Getenv(key))
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
