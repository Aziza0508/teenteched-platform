package config

import "os"

// Config — конфигурация сервиса из переменных окружения.
type Config struct {
	Port        string
	DatabaseURL string
	RedisAddr   string // пусто — работаем без Redis (внутрипроцессный hub)
	JWTSecret   string
	CredSecret  string // ключ pgp_sym_encrypt для учётных данных вузов
	UploadDir   string
	StaticDir   string // каталог собранного фронтенда (single-app деплой); пусто — статику не отдаём
	Seed        bool   // засеять демо-данные при пустой БД
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Load() Config {
	return Config{
		Port:        get("PORT", "8080"),
		DatabaseURL: get("DATABASE_URL", "postgres://teenteched:teenteched@localhost:5433/teenteched?sslmode=disable"),
		RedisAddr:   get("REDIS_ADDR", ""),
		JWTSecret:   get("JWT_SECRET", "dev-jwt-secret-change-me"),
		CredSecret:  get("CRED_SECRET", "dev-cred-secret-change-me"),
		UploadDir:   get("UPLOAD_DIR", "./data/uploads"),
		StaticDir:   get("STATIC_DIR", ""),
		Seed:        get("SEED", "true") == "true",
	}
}
