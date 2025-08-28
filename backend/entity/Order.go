package entity

import (
   "time"
   "gorm.io/gorm"
)

type Order struct {
    gorm.Model
    Subtotal      float64
    Discount      float64
    DeliveryFee   float64
    Total         float64
    CreatedAt     time.Time `gorm:"autoCreateTime"`
    Note   		   string    	`gorm:"type:varchar"`
    UserID        uint
    User          User
    RestaurantID  uint
    Restaurants    Restaurants
    OrderStatusID uint
    OrderStatus   OrderStatus



}