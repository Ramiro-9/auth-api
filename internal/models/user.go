package models

import (
	"time"

	"gorm.io/gorm"
)

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type User struct {
	gorm.Model
	Username            string     `gorm:"uniqueIndex;not null" json:"username"`
	Email               string     `gorm:"uniqueIndex;not null" json:"email"`
	Password            string     `gorm:"not null" json:"-"`
	Role                Role       `gorm:"default:user" json:"role"`
	IsVerified          bool       `gorm:"default:false" json:"is_verified"`
	IsBlocked           bool       `gorm:"default:false" json:"is_blocked"`
	FailedAttempts      int        `gorm:"default:0" json:"-"`
	LastLogin           *time.Time `json:"last_login"`
	RefreshToken        string     `json:"-"`
	ResetPasswordToken  string     `json:"-"`
	ResetPasswordExpiry *time.Time `json:"-"`
	TOTPSecret          string     `json:"-"`
	TOTPEnabled         bool       `gorm:"default:false" json:"totp_enabled"`
}
