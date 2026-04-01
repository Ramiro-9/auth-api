package models

import (
	"fmt"
	"log"

	"github.com/Ramiro-9/auth-api/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.Cfg.DBHost,
		config.Cfg.DBPort,
		config.Cfg.DBUser,
		config.Cfg.DBPassword,
		config.Cfg.DBName,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Error conectando a la DB:", err)
	}

	DB = db
	log.Println("Conectado a PostgreSQL")
}

func Migrate() {
	DB.AutoMigrate(&User{})
	log.Println("Migraciones completadas")
}
