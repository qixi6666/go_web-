package config

import (
	"go_web/global"
	"go_web/models"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var Db *gorm.DB

func ConnectDb() {

	db, err := gorm.Open(mysql.Open(AppConfig.Datebase.Dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	sqlDB, err := db.DB()

	sqlDB.SetMaxIdleConns(AppConfig.Datebase.MaxIdleConns)
	sqlDB.SetMaxOpenConns(AppConfig.Datebase.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Hour)
	if err != nil {
		log.Fatalf("Failed to configure database, got error: %v", err)
	}
	db.AutoMigrate(&models.User{})
	db.AutoMigrate(&models.Art{})
	db.AutoMigrate(&models.ExchangeRate{})
	global.Db = db
}
