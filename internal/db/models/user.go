package database

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Email        string `gorm:"uniqueIndex" json:"email"`
	PasswordHash string `json:"-"`
	Provider     string `json:"provider"`
	ProviderID   string `json:"provider_id"`
}

