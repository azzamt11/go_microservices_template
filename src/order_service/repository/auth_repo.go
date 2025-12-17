package repository

import (
	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/order_service/model"
	"gorm.io/gorm"
)

type AuthRepository interface {
	CreateUser(user *model.User) error
	GetUserByEmail(email string) (*model.User, error)
}

type authRepo struct {
	DB *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepo{DB: db}
}

func (r *authRepo) CreateUser(user *model.User) error {
	return r.DB.Create(user).Error
}

func (r *authRepo) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	if err := r.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
