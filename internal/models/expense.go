package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Expense struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Amount      float64   `gorm:"type:decimal(10,2);not null" json:"amount"`
	Description string    `grom:"size:500" json:"description"`
	Merchant    string    `gorm:"size:200;index" json:"merchant"`
	Date        time.Time `gorm:"not null;index" json:"date"`
	Notes       string    `gorm:"type:text" json:"notes"`

	// Recipt file info
	ReceiptPath     string	`gorm:"size:500" json:"receipt_path,omitempty"`
	ReceiptFilename string	`gorm:"size"500" json:""receipt_filename,omitempty`

	// Time Stamp

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `gorm:"idnex" json:"-"`
}


// BeforeCreate hook to create uuid

func (e *Expense) BeforeCreate(tx *gorm.DB) error  {
	if e.ID == uuid.Nil{
		e.ID = uuid.New()
	}
	return nil
}

// TableName specifies table name 
func (Expense) TableName()string  {
	return "expenses"
}

func (e *Expense) Validate() error  {
	if e.Amount <= 0{
		return errors.New("amount must be greater than zero")
	}
	if e.Date.IsZero(){
		return  errors.New("date is required")
	}
	return nil
}