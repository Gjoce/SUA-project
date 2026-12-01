package config

import "os"

type Config struct {
	Port         string
	DBPath       string
	MembersURL   string
	InventoryURL string
	ServiceToken string
}

func Load() Config {
	return Config{
		Port:         env("PORT", "8084"),
		DBPath:       env("DB_PATH", "../../build/loans.db"),
		MembersURL:   env("MEMBERS_URL", "http://localhost:8081"),
		InventoryURL: env("INVENTORY_URL", "http://localhost:8083"),
		ServiceToken: env("SERVICE_TOKEN", "local-demo-service-token"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
