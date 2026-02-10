package config

import "os"

type Config struct {
	Port  string
	DBDsn string
	Env   string
}

func Load() Config {
	return Config{
		Port:  get("PORT", "3000"),
		DBDsn: get("DB_DSN", ""),
		Env:   get("APP_ENV", "local"),
	}
}

func get(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
