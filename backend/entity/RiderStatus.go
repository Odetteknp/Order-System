package entity

import (
	"gorm.io/gorm"
)

type RiderStatus struct {
    gorm.Model
    StatusName string `gorm:"size:50"`
}
