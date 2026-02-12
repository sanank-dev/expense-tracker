package repository

import "gorm.io/gorm"


type Repositories struct{
	Expense *ExpenseRepository
}

func NewRepository(db *gorm.DB) *Repositories  {
	return  &Repositories{Expense: NewExpenseRepository(db)}
}