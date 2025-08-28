package entity

import (
	"gorm.io/gorm"
)

type OrderItem struct {
    gorm.Model
    Qty          int
    UnitPrice    float64
    Total        float64
    OrderID      uint
    Order        Order
    MenuID       uint
    Menu         Menu
    MenuOptionID uint
    MenuOption   MenuOption
}