package repository

import "somat_be/model"

type UserRepository interface {
	Create(user *model.User) error
	FindByEmail(email string) (*model.User, error)
	FindByID(id uint) (*model.User, error)
	Update(user *model.User) error
}

type PredictionRepository interface {
	Create(prediction *model.PredictionHistory) error
	FindByUserID(userID uint) ([]model.PredictionHistory, error)
	FindByIDAndUserID(id uint, userID uint) (*model.PredictionHistory, error)
	Delete(id uint, userID uint) error
}
