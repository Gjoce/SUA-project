package config

import "os"

type Config struct {
	Port      string
	JWTSecret string
	RabbitURL string
	DBPath    string
}

func Load() Config {
	return Config{
		Port:      env("PORT", "8087"),
		JWTSecret: env("JWT_SECRET", "dev-secret-change-me"),
		RabbitURL: env("RABBITMQ_URL", "amqp://library:library@localhost:5672/"),
		DBPath:    env("DB_PATH", "../../build/logs.db"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
