package repository

import (
	"errors"

	"github.com/google/uuid"
	"github.com/sanank-dev/expense-tracker/internal/models"
	"gorm.io/gorm"
)



type ExpenseRepository struct{
	db *gorm.DB
}

func NewExpenseRepository(db *gorm.DB) *ExpenseRepository{
	return &ExpenseRepository{db: db}
}



func (r *ExpenseRepository) Create(expense *models.Expense) error  {
	return r.db.Create(expense).Error
}

func (r *ExpenseRepository) GetByID(id uuid.UUID) (*models.Expense,error)  {
	var expense models.Expense
	err := r.db.First(&expense,"id = ?" ,id).Error
	if errors.Is(err,gorm.ErrRecordNotFound){
		return nil,models.ErrNotFound
	}
	return &expense,nil
}


//List ALL 

func (r *ExpenseRepository) List(page,pagesize int)([]models.Expense,int64,error)  {
	var expenses []models.Expense
	var total int64

	if err := r.db.Model(&models.Expense{}).Count(&total).Error;err != nil{
		return nil,0,err
	}

	// get paginated result
	offset := (page-1)* pagesize

	err := r.db.Offset(offset).Limit(pagesize).
			Order("date DESC").
			Find(&expenses).Error
	
	return expenses,total,err			
}

func (r *ExpenseRepository) Update( expense *models.Expense) error  {
	result := r.db.Save(expense)
	if result.Error != nil{
		return  result.Error
	}
	if result.RowsAffected == 0 {
		return  models.ErrNotFound
	}
	return  nil
}



func (r *ExpenseRepository) Delete(id uuid.UUID) error  {
	result := r.db.Delete(&models.Expense{},"id = ?",id)
	if result.Error != nil{
		return  result.Error
	}
	if result.RowsAffected == 0 {
		return  models.ErrNotFound
	}
	return  nil
}

