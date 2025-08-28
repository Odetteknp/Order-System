package entity

import (
	"time"
	"gorm.io/gorm"
)

type Review struct {
    gorm.Model
    Rating       int
    Comments     string `gorm:"type:text"`
    ReviewDate   time.Time
    UserID       uint
    User         User
    RestaurantID uint
    Restaurant   Restaurants
    OrderID      uint
    Order        Order
}