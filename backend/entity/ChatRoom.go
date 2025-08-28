package entity

import (
	"time"
	"gorm.io/gorm"
)
type ChatRoom struct {
    gorm.Model
    CreatedAt time.Time `gorm:"autoCreateTime"`
    OrderID   uint
    Order     Order
}

