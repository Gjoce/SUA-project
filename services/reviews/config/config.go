package config

import "os"

type Config struct {
	Port         string
	DBPath       string
	LoansURL     string
	ServiceToken string
}

func Load() Config {
	return Config{
		Port:         env("PORT", "8086"),
		DBPath:       env("DB_PATH", "../../build/reviews.db"),
		LoansURL:     env("LOANS_URL", "http://localhost:8084"),
		ServiceToken: env("SERVICE_TOKEN", "local-demo-service-token"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
