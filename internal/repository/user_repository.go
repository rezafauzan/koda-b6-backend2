package repository

import (
	model "rezafauzan/koda-b6-backend2/internal/models"
)

var users []model.UserModel

func AddUsers(payload model.UserModel) []model.UserModel {
	users = append(users, payload)
	return users
}

func GetAllUsers() []model.UserModel {
	return users
}


func EmailExist(email string) bool {
	for x := range users {
		if users[x].Email == email {
			return true
		}
	}
	return false
}
