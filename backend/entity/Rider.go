package entity

import (
	"gorm.io/gorm"
)

type Rider struct {
    gorm.Model
    CarPlate     string `gorm:"size:20"`
    License      string `gorm:"size:50"`
    DriveCar     bool
    RiderStatusID uint
    RiderStatus   RiderStatus
    AdminID       uint
    Admin         Admin
    UserID        uint
    User          User
}
