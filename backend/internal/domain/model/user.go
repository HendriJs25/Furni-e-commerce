package model

import (
	"time"
	"uuid"

	"gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID
	FirstName    string
	LastName     string
	FullName     string
	Email        string
	PasswordHash string
	RoleCode     string `gorm:"default:'customer'"`
	CreatedAt    time.Time
	CreatedBy    *uuid.UUID
	UpdatedAt    *time.Time
	UpdatedBy    *uuid.UUID
	DeletedAt    gorm.DeletedAt
	DeletedBy    *uuid.UUID
}

func (u *User) TableName() string {
	return "users"
}
