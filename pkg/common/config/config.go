package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppName       string
	HTTPPort      string
	MongoURI      string
	MongoDB       string
	RedisAddr     string
	RabbitURL     string
	JWTSecret     string
	JWTExpiresMin int64
	AuthUpstream  string // gateway only
	UserUpstream  string // gateway only
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func New() *Config {
	expMin, _ := strconv.ParseInt(getEnv("JWT_EXPIRES_MIN", "60"), 10, 64)
	return &Config{
		AppName:       getEnv("APP_NAME", "service"),
		HTTPPort:      getEnv("HTTP_PORT", "8080"),
		MongoURI:      getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:       getEnv("MONGO_DB", "appdb"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RabbitURL:     getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		JWTSecret:     getEnv("JWT_SECRET", "changeme"),
		JWTExpiresMin: expMin,
		AuthUpstream:  getEnv("AUTH_UPSTREAM", "http://localhost:8081"),
		UserUpstream:  getEnv("USER_UPSTREAM", "http://localhost:8082"),
	}
}
