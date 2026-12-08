package models

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDataBase() {
	var err error

	DbDriver := os.Getenv("DB_DRIVER")
	DbHost := os.Getenv("DB_HOST")
	DbUser := os.Getenv("DB_USER")
	DbPassword := os.Getenv("DB_PASSWORD")
	DbName := os.Getenv("DB_NAME")
	DbPort := os.Getenv("DB_PORT")

	DbSSLMode := os.Getenv("DB_SSLMODE")
	if DbSSLMode == "" {
		DbSSLMode = "disable"
	}

	dsn := (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(DbUser, DbPassword),
		Host:     net.JoinHostPort(DbHost, DbPort),
		Path:     DbName,
		RawQuery: url.Values{"sslmode": {DbSSLMode}}.Encode(),
	}).String()

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		fmt.Println("Cannot connect to database ", DbDriver)
		log.Fatal("connection error:", err)
	} else {
		fmt.Println("We are connected to the database ", DbDriver)
	}
}
