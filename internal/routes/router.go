package routes

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sanank-dev/expense-tracker/internal/handler"
	"github.com/sanank-dev/expense-tracker/pkg/logger"
	"go.uber.org/zap"
)

func SetUpRouter(expenseHandler *handler.ExpenseHandler, log *logger.Logger) *gin.Engine {
	router := gin.New()

	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// API v1 route
	v1 := router.Group("/api/v1")
	{
		// Expense endpoint
		expense := v1.Group("/expenses")
		{
			expense.POST("", expenseHandler.Create)
			expense.GET("", expenseHandler.List)
			expense.GET("/:id", expenseHandler.GetByID)
			expense.DELETE("/:id", expenseHandler.Delete)
		}
	}
	return router
}

// ADD THIS FUNCTION at the bottom of file
func LoggingMiddleware(log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()
log.Info("HTTP request",
    zap.String("method", method),
    zap.String("path", path),
    zap.Int("status", statusCode),
    zap.String("latency", latency.String()),
)

	}
}
