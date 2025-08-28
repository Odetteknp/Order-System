package entity

import (
	"gorm.io/gorm"
)

type PaymentMethod struct {
    gorm.Model
    MethodName string `gorm:"size:50"`
}