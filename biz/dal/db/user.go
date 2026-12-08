package db

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"type:varchar(255);not null"`
	Password string `gorm:"type:varchar(255);not null"`
}

func QueryUserByUsername(username string) (*User, error) {
	var user User
	err := DB.Where("username = ?", username).Find(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func QueryUserByID(uid uint64) (*User, error) {
	var user User
	err := DB.Where("id = ?", uid).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func CreatUser(username, password string) (uint, error) {
	var user User
	user = User{
		Username: username,
		Password: password,
	}
	err := DB.Create(&user).Error
	return user.ID, err
}
