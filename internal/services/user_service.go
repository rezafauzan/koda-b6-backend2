package service

import (
	"errors"
	model "rezafauzan/koda-b6-backend2/internal/models"
	"rezafauzan/koda-b6-backend2/internal/repository"
	"strings"

	"github.com/matthewhartstonge/argon2"
)

func RegisterValidation(payload model.UserModel) (model.UserModel, error){
	if repository.EmailExist(payload.Email) == true{
			payload.Id = len(repository.GetAllUsers())
			if len(payload.Firstname) < 4 {
				return model.UserModel{}, errors.New("Firstname minimal 4 characters!")
			}

			if len(payload.Lastname) < 4 {
				return model.UserModel{}, errors.New("Lastname minimal 4 characters!")
			}

			if len(payload.Email) < 4 || strings.Contains(payload.Email, "@") != true {
				return model.UserModel{}, errors.New("Email minimal 4 characters and must be a valid email!")
			}

			if len(payload.Phone) < 10 {
				return model.UserModel{}, errors.New("Phone numbers minimal 10 digits")
			}

			if len(payload.Address) < 10 {
				return model.UserModel{}, errors.New("Address minimal 10 characters")
			}

			if len(payload.Password) < 8 {
				return model.UserModel{}, errors.New("Password too weak minimal 8 characters!")
			} else {
				argon := argon2.DefaultConfig()
				hash, err := argon.HashEncoded([]byte(payload.Password))
				if err != nil {
					return model.UserModel{}, errors.New("System fail to proses password!")
				} else {
					payload.Password = string(hash)
				}
			}
			payload.Avatar = "https://i.pravatar.cc/400?img=54"
			payload.Role = "Member"
			repository.AddUsers(payload)
	}
	return model.UserModel{}, nil
}