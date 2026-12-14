package config

import "os"

type Config struct {
	Port       string
	JWTSecret  string
	RabbitURL  string
	DBPath     string
	CatalogURL string
}

func Load() Config {
	return Config{
		Port:       env("PORT", "8083"),
		JWTSecret:  env("JWT_SECRET", "dev-secret-change-me"),
		RabbitURL:  env("RABBITMQ_URL", "amqp://library:library@localhost:5672/"),
		DBPath:     env("DB_PATH", "../../build/inventory.db"),
		CatalogURL: env("CATALOG_URL", "http://localhost:8082"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
