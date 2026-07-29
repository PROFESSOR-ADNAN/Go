package database

import (
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "project/models"   // 👈 Changed from chirp-api to project
)

var DB *gorm.DB

func Connect() {
    var err error
    DB, err = gorm.Open(sqlite.Open("chirps.db"), &gorm.Config{})
    if err != nil {
        panic("Failed to connect to database")
    }

    // Auto migrate (like Laravel migrations)
    DB.AutoMigrate(&models.User{}, &models.Chirp{})
}
