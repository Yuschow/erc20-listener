package dto

import "erc20-listener/models"

type UserDTO struct {
	ID       uint   `json:"id"`
	UserName string `json:"username"`
}

type CreateUserRequest struct {
	UserName string `json:"username" binding:"required"`
}

func FromUserModel(m models.User) UserDTO {
	return UserDTO{
		ID:       m.ID,
		UserName: m.Username,
	}
}

func ToUserModelCreate(r CreateUserRequest) models.User {
	return models.User{
		Username: r.UserName,
	}
}
