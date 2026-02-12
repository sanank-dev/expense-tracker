package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)


type Config struct{
	DBHost  string
	DBPort string
	DBUser string
	DBPassword string
	DBName string


	ServerPort string
	AppEnv string
	StoragePath string
	MaxUploadSize int64
}


func Load() (*Config,error) {
	
	_ = godotenv.Load()

	cfg := &Config{
		DBHost: getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "pass"),
		DBName:     getEnv("DB_NAME", "expense_tracker"),
		ServerPort: getEnv("SERVER_PORT", "8080"),
		AppEnv:     getEnv("APP_ENV", "development"),
		StoragePath: getEnv("STORAGE_PATH", "./storage/receipts"),
		MaxUploadSize: getEnvAsInt64("MAX_UPLOAD_SIZE", 10485760),
	}
	if cfg.DBPassword == ""{
		return nil, fmt.Errorf("DBPassword is required")
	}
	return cfg,nil
}


func getEnv(key, defaultValue string) string  {
	if value := os.Getenv(key); value != ""{
		return  value
	}
	return  defaultValue
}

 func getEnvAsInt64(key string, defaultValue int64)  int64 {
	valueStr := os.Getenv(key)
	if value,err := strconv.ParseInt(valueStr,10,64); err != nil{
		return value
	}
	return defaultValue
 }

 func (c *Config) DSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName)
 }