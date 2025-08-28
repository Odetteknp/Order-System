package entity

import (
	"gorm.io/gorm"
)

type MenuOption struct {
    gorm.Model
    MenuID    uint
    Menu      Menu
    OptionsID uint
    Option    Option
}