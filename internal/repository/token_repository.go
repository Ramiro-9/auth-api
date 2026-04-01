package repository

import "github.com/Ramiro-9/auth-api/internal/models"

func FindUserByRefreshToken(token string) (*models.User, error) {
	var user models.User
	err := models.DB.Where("refresh_token = ?", token).First(&user).Error
	return &user, err
}

func ClearRefreshToken(user *models.User) error {
	return models.DB.Model(user).Update("refresh_token", "").Error
}
