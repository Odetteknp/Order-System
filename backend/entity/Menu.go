package entity

import (
	"gorm.io/gorm"
)

type Menu struct {
    gorm.Model
    MenuName     string `gorm:"size:100"`
    Detail       string `gorm:"type:text"`
    Price        float64
    Picture      string
    MenuTypeID   uint
    MenuType     MenuType
    RestaurantID uint
    Restaurant   Restaurants
    MenuStatusID uint
    MenuStatus   MenuStatus
}