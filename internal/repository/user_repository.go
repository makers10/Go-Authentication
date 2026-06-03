package repository

import (
	"go-auth-service/internal/config"
	"go-auth-service/internal/models"
)

func CreateUser(user *models.User) error {
	result := config.DB.Create(user)
	return result.Error
}

func FindUserByEmail(email string) (*models.User, error) {
	var user models.User
	result := config.DB.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func FindUserByID(id uint) (*models.User, error) {
	var user models.User
	result := config.DB.First(&user, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func DeleteUser(id uint) error {
	result := config.DB.Delete(&models.User{}, id)
	return result.Error
}
