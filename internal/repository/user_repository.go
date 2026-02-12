package repository

import (
	"embed"
	"errors"

	"github.com/sanank-dev/expense-tracker/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct{
	db *gorm.DB
}


func NewUserRepository(db *gorm.DB) *UserRepository  {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error  {
	return r.db.Create(user).Error
}

func (r *UserRepository) GetByEmail(email string) (*models.User,error)  {
	var user models.User

	err := r.db.Where("email = ?",email).First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound){
			return nil,models.ErrNotFound
		}
		return nil,err
	}
	return &user,nil
}


func (r *UserRepository) EmailExists(email string) (bool,error)  {
	var count int64

	err := r.db.Model(&models.User{}).Where("email = ?",email).Count(&count).Error
	return count > 0,err
}