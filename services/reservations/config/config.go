package config

import "os"

type Config struct {
	Port         string
	DBPath       string
	CatalogURL   string
	InventoryURL string
	JWTSecret    string
	RabbitURL    string
}

func Load() Config {
	return Config{
		Port:         env("PORT", "8085"),
		DBPath:       env("DB_PATH", "../../build/reservations.db"),
		CatalogURL:   env("CATALOG_URL", "http://localhost:8082"),
		InventoryURL: env("INVENTORY_URL", "http://localhost:8083"),
		JWTSecret:    env("JWT_SECRET", "dev-secret-change-me"),
		RabbitURL:    env("RABBITMQ_URL", "amqp://library:library@localhost:5672/"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
