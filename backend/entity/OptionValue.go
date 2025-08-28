package entity

import (
	"gorm.io/gorm"
)

type OptionValue struct {
    gorm.Model
    ValueName       string `gorm:"size:100"`
    PriceAdjustment float64
    DefaultSelect   bool
    IsAvailable     bool
    SortOrder       int
    OptionsID       uint
    Option          Option
}