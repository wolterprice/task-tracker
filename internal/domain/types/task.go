package types

import "time"

type Task struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    uint   `gorm:"index;not null"`
	Title     string `gorm:"not null"`
	Done      bool   `gorm:"not null;default:false"`
	CreatedAt time.Time
}
