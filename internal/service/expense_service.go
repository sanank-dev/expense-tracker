package service

import (
	"fmt"
	"mime/multipart"
	"time"

	"github.com/google/uuid"
	"github.com/sanank-dev/expense-tracker/internal/models"
	"github.com/sanank-dev/expense-tracker/internal/repository"
)

type ExpenseService struct {
	repo           *repository.ExpenseRepository
	receiptService *ReceiptService
}

func NewExpenseService(repo *repository.ExpenseRepository, receiptService *ReceiptService) *ExpenseService {
	return &ExpenseService{
		repo:           repo,
		receiptService: receiptService,
	}
}

type CreateExpense struct {
	Amount      float64
	Description string
	Merchant    string
	Date        time.Time
	Notes       string
}

func (s *ExpenseService) Create(input CreateExpense, receiptFile *multipart.FileHeader) (*models.Expense, error) {


	expense := &models.Expense{
		Amount:      input.Amount,
		Description: input.Description,
		Merchant:    input.Merchant,
		Date:        input.Date,
		Notes:       input.Notes,
	}

	if err := expense.Validate(); err != nil {
		return nil, err
	}

	// Handle Receipt Upload
	if receiptFile != nil {
		receiptInfo, err := s.receiptService.SaveReceipt(receiptFile)
		if err != nil {
			return nil, fmt.Errorf("failed to save receipt: %w", err)
		}
		expense.ReceiptPath = receiptInfo.Path
		expense.ReceiptFilename = receiptInfo.FileName
	}

	// save to db
	if err := s.repo.Create(expense); err != nil {
		if expense.ReceiptPath != "" {
			s.receiptService.DeleteReceipt(expense.ReceiptPath)
		}
		return nil, err
	}
	return expense, nil
}


// Get By ID 


func (s *ExpenseService) GetByID(id uuid.UUID) (*models.Expense,error)  {
	return s.repo.GetByID(id)
}

// list all 

func (s *ExpenseService) List(page, pageSize int) ([]models.Expense,int64,error)  {
	if page <= 0{
		page=1
	}
	if pageSize <= 0{
		pageSize = 20
	}

	return s.repo.List(page,pageSize)
}


func (s *ExpenseService) Delete(id uuid.UUID) error  {
	expense ,err := s.repo.GetByID(id)
	if err != nil {
	return  err
	}

	if expense.ReceiptPath != ""{
		s.receiptService.DeleteReceipt(expense.ReceiptPath)
	}
	return s.repo.Delete(id)
}