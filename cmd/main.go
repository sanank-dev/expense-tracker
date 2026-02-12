package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/sanank-dev/expense-tracker/internal/config"
	"github.com/sanank-dev/expense-tracker/internal/database"
	"github.com/sanank-dev/expense-tracker/internal/handler"
	"github.com/sanank-dev/expense-tracker/internal/models"
	"github.com/sanank-dev/expense-tracker/internal/repository"
	"github.com/sanank-dev/expense-tracker/internal/routes"
	"github.com/sanank-dev/expense-tracker/internal/service"
	"github.com/sanank-dev/expense-tracker/pkg/logger"
	"go.uber.org/zap"
)



func main() {

	gin.SetMode(gin.ReleaseMode)
	
	// 1 laod configuration 
	cfg,err := config.Load()
	if err != nil {
		log.Fatal("failed to load config:%w",err)
	}
	 // 2 Initalize logger 
	 logg, err := logger.New("production") 
	 if err != nil { log.Fatal(err) }
	  defer logg.Sync()
	   logg.Info("Application started", zap.String("env", "development"), ) 
	 logg.Error("Something went wrong", zap.String("module", "main"), zap.Int("code", 500), )

	// 3 connect database
	db,err := database.NewConnection(cfg)
	if err != nil {
		logg.Error("Database connection failed",zap.Error(err))
		log.Fatal(err)
	}

	logg.Info("Database connected")

	// run migration 
	if err := db.AutoMigrate(&models.Expense{}); err != nil {
		logg.Error("Migration Failed ",zap.Error(err))
		log.Fatal(err)
	}
	logg.Info("Database Migrated")


	// Repo talk to db 
	expenseRepo := repository.NewExpenseRepository(db)

	// services 
	receiptService := service.NewReceiptService(cfg.StoragePath,cfg.MaxUploadSize)
	expenseService := service.NewExpenseService(expenseRepo,receiptService)

	// Handler http endpoint
	expenseHandler := handler.NewExpenseHandler(expenseService,logg)


	// 6 setup routes
	r := routes.SetUpRouter(expenseHandler,logg)

	// 7 start server
	addr := fmt.Sprintf(":%s",cfg.ServerPort)
	logg.Info("Server starting",zap.String("address",addr))

	if err := r.Run(addr); err != nil {
		logg.Error("Server failed",zap.Error(err))
		log.Fatal(err)
	}


}