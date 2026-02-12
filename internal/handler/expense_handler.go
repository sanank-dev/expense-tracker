package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sanank-dev/expense-tracker/internal/models"
	"github.com/sanank-dev/expense-tracker/internal/service"
	"github.com/sanank-dev/expense-tracker/pkg/logger"
	"go.uber.org/zap"
)

type ExpenseHandler struct {
	service *service.ExpenseService
	logger  *logger.Logger
}

func NewExpenseHandler(ser *service.ExpenseService, loge *logger.Logger) *ExpenseHandler {
	return &ExpenseHandler{
		service: ser,
		logger:  loge,
	}
}

// Create POST handler

func (h *ExpenseHandler) Create(c *gin.Context) {

	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		h.logger.Error("failed to parse form", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invlaid form data"})
		return
	}

	amountStr := c.PostForm("amount")
	descriptionStr := c.PostForm("description")
	notesStr := c.PostForm("notes")
	dateStr := c.PostForm("date")
	merchantStr := c.PostForm("merchant")

	// parse float
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid amount"})
		return
	}

	// parse date
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format"})
		return
	}

	input := service.CreateExpense{
		Amount:      amount,
		Description: descriptionStr,
		Merchant:    merchantStr,
		Date:        date,
		Notes:       notesStr,
	}

	file, _ := c.FormFile("receipt")

	expense, err := h.service.Create(input, file)
	if err != nil {
		h.logger.Error("failed to create expense", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.logger.Info("Expense Created", zap.String("id", expense.ID.String()))
	c.JSON(http.StatusOK, expense)
}

func (h *ExpenseHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID formate"})
		return
	}
	expense, err := h.service.GetByID(id)
	if err != nil {
		if err == models.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Expense not found "})
			return
		}
		h.logger.Error("failed to get expense",zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": " Internal Server error"})
		return
	}
	c.JSON(http.StatusOK, expense)
}

func (h *ExpenseHandler) List(c *gin.Context) {

	pageStr := c.DefaultQuery("page", "1")
	page_sizeStr := c.DefaultQuery("page_size", "20")

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(page_sizeStr)

	expense, total, err := h.service.List(page, pageSize)
	if err != nil {
		h.logger.Error("failed to list expenses", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}
	totalPages := (total + int64(pageSize) - 1) / int64(pageSize)

	c.JSON(http.StatusOK, gin.H{
		"data": expense,
		"pagination": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total_item":  total,
			"total_pages": totalPages,
		},
	})

}


func (h *ExpenseHandler) Delete(c *gin.Context)  {
	idStr := c.Param("id")

	id ,err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest,gin.H{"error":"Invalid ID format"})
		return
	}

	err = h.service.Delete(id)
	if err != nil {
		if err == models.ErrNotFound{
			c.JSON(http.StatusNotFound,gin.H{"error":"Expense Not found "})
		}
		h.logger.Error("Failed to delete expense",zap.Error(err))
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Internal error"})
		return
	}

	h.logger.Info("Expense Deleted",zap.String("id",id.String()))
	c.JSON(http.StatusOK,gin.H{"message":"Expense Deleted sucessfully "})
}