package models

import (
	"backend/utils"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `json:"username" gorm:"unique"`
	Password string `json:"password"`
	Email    string `json:"email" gorm:"unique"`
}

type RegisterInput struct {
	Username        string `json:"username"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

type LoginInput struct {
	Username string `json:"username" binding""required"`
	Password string `json:"password" binding:"required"`
}

// CreateUser without passing db
func CreateUser(user *User) error {
	return utils.DB.Create(user).Error
}

// Check if username or email exists
func IsInputExists(username, email string) (bool, error) {
	var user User
	if err := utils.DB.Where("username = ? OR email = ?", username, email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
