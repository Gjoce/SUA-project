package config

import "library/common/httpx"

type Config struct {
	Port         string
	DBPath       string
	MembersURL   string
	InventoryURL string
	ServiceToken string
}

func Load() Config {
	return Config{
		Port:         httpx.Env("PORT", "8084"),
		DBPath:       httpx.Env("DB_PATH", "../../build/loans.db"),
		MembersURL:   httpx.Env("MEMBERS_URL", "http://localhost:8081"),
		InventoryURL: httpx.Env("INVENTORY_URL", "http://localhost:8083"),
		ServiceToken: httpx.Env("SERVICE_TOKEN", "local-demo-service-token"),
	}
}
