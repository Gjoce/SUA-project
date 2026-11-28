package config

import "library/common/httpx"

type Config struct {
	Port         string
	DBPath       string
	CatalogURL   string
	InventoryURL string
}

func Load() Config {
	return Config{
		Port:         httpx.Env("PORT", "8085"),
		DBPath:       httpx.Env("DB_PATH", "../../build/reservations.db"),
		CatalogURL:   httpx.Env("CATALOG_URL", "http://localhost:8082"),
		InventoryURL: httpx.Env("INVENTORY_URL", "http://localhost:8083"),
	}
}
