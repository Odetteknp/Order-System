package entity

import (
	"time"
   "gorm.io/gorm"
)

type Message struct {
    gorm.Model
    Body          string `gorm:"type:text"`
    CreatedAt     time.Time `gorm:"autoCreateTime"`
    MessageTypeID uint
    MessageType   MessageType
    UserSenderID  uint
    User          User `gorm:"foreignKey:UserSenderID"`
    RoomID        uint
    ChatRoom      ChatRoom
}

