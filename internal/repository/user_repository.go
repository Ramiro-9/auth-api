package repository

import (
	"time"

	"github.com/Ramiro-9/auth-api/internal/models"
)

func CreateUser(user *models.User) error {
	return models.DB.Create(user).Error
}

func FindUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := models.DB.Where("email = ?", email).First(&user).Error
	return &user, err
}

func FindUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := models.DB.Where("username = ?", username).First(&user).Error
	return &user, err
}

func FindUserByID(id uint) (*models.User, error) {
	var user models.User
	err := models.DB.First(&user, id).Error
	return &user, err
}

func FindUserByResetToken(token string) (*models.User, error) {
	var user models.User
	err := models.DB.Where("reset_password_token = ?", token).First(&user).Error
	return &user, err
}

func IncrementFailedAttempts(user *models.User) {
	models.DB.Model(user).Update("failed_attempts", user.FailedAttempts+1)
}

func BlockUser(user *models.User) {
	models.DB.Model(user).Update("is_blocked", true)
}

func UpdateLoginData(user *models.User, refreshToken string, lastLogin time.Time) {
	models.DB.Model(user).Updates(map[string]interface{}{
		"refresh_token":   refreshToken,
		"last_login":      lastLogin,
		"failed_attempts": 0,
	})
}

func UpdatePassword(user *models.User, hashedPassword string) error {
	return models.DB.Model(user).Update("password", hashedPassword).Error
}

func SaveResetToken(user *models.User, token string, expiry time.Time) error {
	return models.DB.Model(user).Updates(map[string]interface{}{
		"reset_password_token":  token,
		"reset_password_expiry": expiry,
	}).Error
}

func ClearResetToken(user *models.User) error {
	return models.DB.Model(user).Updates(map[string]interface{}{
		"reset_password_token":  "",
		"reset_password_expiry": nil,
	}).Error
}

func SaveTOTPSecret(user *models.User, secret string) error {
	return models.DB.Model(user).Update("totp_secret", secret).Error
}

func EnableTOTP(user *models.User) error {
	return models.DB.Model(user).Update("totp_enabled", true).Error
}

func DisableTOTP(user *models.User) error {
	return models.DB.Model(user).Updates(map[string]interface{}{
		"totp_enabled": false,
		"totp_secret":  "",
	}).Error
}
