package config

import "os"

type Config struct {
	Port          string
	JWTSecret     string
	RabbitURL     string
	DBPath        string
	AdminEmail    string
	AdminPassword string
}

func Load() Config {
	return Config{
		Port:          env("PORT", "8081"),
		JWTSecret:     env("JWT_SECRET", "dev-secret-change-me"),
		RabbitURL:     env("RABBITMQ_URL", "amqp://library:library@localhost:5672/"),
		DBPath:        env("DB_PATH", "../../build/members.db"),
		AdminEmail:    env("ADMIN_EMAIL", "admin@library.si"),
		AdminPassword: env("ADMIN_PASSWORD", "admin12345"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
