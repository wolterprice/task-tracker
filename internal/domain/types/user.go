package types

import "time"

type User struct {
	ID    uint   `gorm:"primaryKey"`
	Email string `gorm:"uniqueIndex;not null"`

	CreatedAt time.Time

	Tasks []Task `gorm:"foreignKey:UserID"`
}
