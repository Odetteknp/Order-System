package entity

import "gorm.io/gorm"

type MessageType struct {
    gorm.Model
    TypeName string `gorm:"size:50"`
}

