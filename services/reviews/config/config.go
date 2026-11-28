package config

import "library/common/httpx"

type Config struct {
	Port         string
	DBPath       string
	LoansURL     string
	ServiceToken string
}

func Load() Config {
	return Config{
		Port:         httpx.Env("PORT", "8086"),
		DBPath:       httpx.Env("DB_PATH", "../../build/reviews.db"),
		LoansURL:     httpx.Env("LOANS_URL", "http://localhost:8084"),
		ServiceToken: httpx.Env("SERVICE_TOKEN", "local-demo-service-token"),
	}
}
