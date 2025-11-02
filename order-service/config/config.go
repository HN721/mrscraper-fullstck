package config

import (
	"os"
)

type Config struct {
	Port          string
	DBDSN         string
	RedisAddr     string
	RedisPass     string
	RabbitURL     string
	ProductSvcURL string
}

func Load() *Config {
	return &Config{
		Port:          getEnv("PORT", "8080"),
		DBDSN:         getEnv("DB_DSN", "user:password@tcp(mysql_order:3306)/orders_db?parseTime=true"),
		RedisAddr:     getEnv("REDIS_ADDR", "redis:6379"),
		RedisPass:     getEnv("REDIS_PASS", ""),
		RabbitURL:     getEnv("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/"),
		ProductSvcURL: getEnv("PRODUCT_SERVICE_URL", "http://product-service:8001"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
