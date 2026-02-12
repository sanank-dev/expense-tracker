package database

import (
	"fmt"

	"github.com/sanank-dev/expense-tracker/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)


func NewConnection(cfg *config.Config) (*gorm.DB,error)  {
	
	gormConfig := &gorm.Config{
		Logger: gormLogger.Default.LogMode(gormLogger.Error),
	}

	db,err := gorm.Open(postgres.Open(cfg.DSN()),gormConfig)
	if err != nil{
		return nil,fmt.Errorf("Failed to connect to database: %w",err)
	}
	return db,nil
}