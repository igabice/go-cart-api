package models

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	ID            uint `json:"id" gorm:"primaryKey"`
	CreatedAt     time.Time
	Name          string `json:"name"`
	SelrialNumber string `json:"serial_number"`
}
