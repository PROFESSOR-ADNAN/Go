package models

import (
    "time"
    // Remove this import since it's not used
    // "gorm.io/gorm"
)

type User struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    Username  string    `json:"username" gorm:"unique"`
    Email     string    `json:"email" gorm:"unique"`
    Chirps    []Chirp   `json:"chirps"`
}

type Chirp struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    Message   string    `json:"message"`
    UserID    uint      `json:"user_id"`
    User      User      `json:"user" gorm:"foreignKey:UserID"`
    CreatedAt time.Time `json:"created_at"`
}
