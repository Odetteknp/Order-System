package entity

import "gorm.io/gorm"

type User struct {
    gorm.Model
    Email       string `gorm:"size:100;unique;not null"`
    Password    string `gorm:"size:255;not null"`
    FirstName   string `gorm:"size:50"`
    LastName    string `gorm:"size:50"`
    PhoneNumber string `gorm:"size:20"`
    Role        string `gorm:"size:20"`
}
