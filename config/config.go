package config

import (
    "log"
    "os"
    "strconv"

    "github.com/joho/godotenv"
)

type Config struct {
    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string

    JWTSecret            string
    JWTExpiryHours       int
    RefreshTokenExpiryDays int

    ServerPort string
}

var Cfg Config

func Load() {
    if err := godotenv.Load(); err != nil {
        log.Fatal("Error cargando .env")
    }

    Cfg = Config{
        DBHost:     os.Getenv("DB_HOST"),
        DBPort:     os.Getenv("DB_PORT"),
        DBUser:     os.Getenv("DB_USER"),
        DBPassword: os.Getenv("DB_PASSWORD"),
        DBName:     os.Getenv("DB_NAME"),

        JWTSecret:  os.Getenv("JWT_SECRET"),
        ServerPort: os.Getenv("SERVER_PORT"),
    }

    jwtHours, _ := strconv.Atoi(os.Getenv("JWT_EXPIRY_HOURS"))
    Cfg.JWTExpiryHours = jwtHours

    refreshDays, _ := strconv.Atoi(os.Getenv("REFRESH_TOKEN_EXPIRY_DAYS"))
    Cfg.RefreshTokenExpiryDays = refreshDays
}