package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)


type User struct{
	ID uuid.UUID   		`grom:"type:uuid;primaryKey" json:"id"`
	Name string			`gorm:"size:100;not null" json:"name"`
	Email string		`gorm:"size:200; not null;uniqueIndex"  json:"email"`
	Password string		`gorm:"size:255; not null"  json:"-"`
	CreatedAt  time.Time		`json:"creatd_at"`
	UpdatedAt time.Time		`json:"updated_at"`
	DeletdAt gorm.DeletedAt		`gorm:"index" json:"-"`
}


func (u *User)BeforeCreate(tx *gorm.DB) error  {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}


func (User) TableName()string  {
	return "users"
}