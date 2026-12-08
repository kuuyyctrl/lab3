package utils

import (
	"lab3/biz/dal/db"

	"golang.org/x/crypto/bcrypt"
)

func SetPassword(password string) (string, error) {
	cost := 5

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	return string(hashedPassword), err
}

func CheckPassword(user *db.User, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	return err == nil
}
