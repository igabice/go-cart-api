package models

import (
	"time"

	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	ID             uint `json:"id" gorm:"primaryKey"`
	CreatedAt      time.Time
	ProductReferer int     `json:"product_id"`
	Product        Product `gorm:"foreignKey:ProductReferer"`
	UserReferer    int     `json:"user_id"`
	User           User    `gorm:"foreignKey:UserReferer"`
}
