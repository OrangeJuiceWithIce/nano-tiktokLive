package model

import "time"

type User struct {
	ID int64 `gorm:"primaryKey;autoIncrement"`

	Username string `gorm:"type:varchar(32);not null;uniqueIndex:uk_username"`

	PasswordHash string `gorm:"type:varchar(255);not null" json:"-"`

	CreatedAt time.Time

	UpdatedAt time.Time
}

func (User) TableName() string {
	return "users"
}
