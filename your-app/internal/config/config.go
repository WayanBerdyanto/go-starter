package config

import (
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
    Port       string
    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string
}

func Load() Config {
    _ = godotenv.Load()
    return Config{
        Port:       envOr("PORT", "8080"),
        DBHost:     envOr("DB_HOST", "127.0.0.1"),
        DBPort:     envOr("DB_PORT", "3306"),
        DBUser:     envOr("DB_USER", "root"),
        DBPassword: envOr("DB_PASSWORD", ""),
        DBName:     envOr("DB_NAME", "yourapp"),
    }
}

func envOr(key, def string) string {
    v := os.Getenv(key)
    if v == "" {
        return def
    }
    return v
}

