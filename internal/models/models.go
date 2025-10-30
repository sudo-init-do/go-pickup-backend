package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey"`
	Name      string         `gorm:"size:100;not null"`
	Email     string         `gorm:"uniqueIndex;not null"`
	Password  string         `gorm:"not null"`
	Role      string         `gorm:"type:varchar(20);default:user"` // user, seller, admin
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Wallet    Wallet
}

type Resource struct {
	ID          uint           `gorm:"primaryKey"`
	Name        string         `gorm:"size:100;not null"`
	Description string         `gorm:"type:text"`
	Price       float64        `gorm:"not null"`
	Available   bool           `gorm:"default:true"`
	OwnerID     uint           `gorm:"not null"`
	Owner       User           `gorm:"foreignKey:OwnerID"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

type Booking struct {
	ID          uint           `gorm:"primaryKey"`
	UserID      uint           `gorm:"not null"`
	ResourceID  uint           `gorm:"not null"`
	Status      string         `gorm:"size:20;default:pending"` // pending, confirmed, completed, cancelled
	TotalAmount float64        `gorm:"not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

type Wallet struct {
	ID        uint           `gorm:"primaryKey"`
	UserID    uint           `gorm:"uniqueIndex"`
	Balance   float64        `gorm:"default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type Transaction struct {
	ID        uint           `gorm:"primaryKey"`
	WalletID  uint           `gorm:"not null"`
	Amount    float64        `gorm:"not null"`
	Type      string         `gorm:"size:20;not null"` // credit or debit
	CreatedAt time.Time
}

type ChatMessage struct {
	ID        uint      `gorm:"primaryKey"`
	SenderID  uint      `gorm:"not null"`
	ReceiverID uint     `gorm:"not null"`
	Message   string    `gorm:"type:text;not null"`
	CreatedAt time.Time
}
