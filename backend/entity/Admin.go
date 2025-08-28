package entity

import "gorm.io/gorm"

type Admin struct {
    gorm.Model
    Name   string `gorm:"size:100"`
    UserID uint
    User   User `gorm:"foreignKey:UserID;references:ID"`
}