package entity

import (
	"gorm.io/gorm"
)

type Option struct {
    gorm.Model
    OptionName   string `gorm:"size:100"`
    OptionType   string `gorm:"size:50"`
    MinSelect    int
    MaxSelect    int
    IsRequired   bool
    SortOrder    int
    OptionValues []OptionValue `gorm:"foreignKey:OptionsID"`
}