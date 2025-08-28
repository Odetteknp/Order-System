package entity

import (
	
   "gorm.io/gorm"
)

type Restaurants struct {
    gorm.Model
    Name                 string `gorm:"size:100"`
    Address              string `gorm:"type:text"`
    Description          string `gorm:"type:text"`
    Picture              string
    RestaurantCategoryID uint
    RestaurantCategory   RestaurantCategory
    RestaurantStatusID   uint
    RestaurantStatus     RestaurantStatus
    UserID               uint
    User                 User
    AdminID              uint
    Admin                Admin
}