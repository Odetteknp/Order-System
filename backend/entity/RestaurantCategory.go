package entity

import (
    "gorm.io/gorm"
)

type RestaurantCategory struct {
    gorm.Model
    CategoryName string `gorm:"size:50"`
}