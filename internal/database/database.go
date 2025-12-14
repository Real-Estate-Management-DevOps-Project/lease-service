package database

import (
	"fmt"
	"lease-service/internal/models"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect() error {
	log.Printf("[DATABASE] Connecting with host=%s, port=%s, dbname=%s, user=%s, sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_SSLMODE"),
	)
	
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSLMODE"),
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Printf("[DATABASE] ERROR: Failed to connect: %v", err)
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("[DATABASE] ✅ Database connection established")
	
	// Test the connection
	sqlDB, err := DB.DB()
	if err != nil {
		log.Printf("[DATABASE] ERROR: Failed to get underlying DB: %v", err)
		return err
	}
	
	if err := sqlDB.Ping(); err != nil {
		log.Printf("[DATABASE] ERROR: Failed to ping database: %v", err)
		return err
	}
	
	log.Println("[DATABASE] ✅ Database ping successful")
	return nil
}

func Migrate() error {
	log.Println("Running database migrations...")

	err := DB.AutoMigrate(
		&models.LeaseTemplate{},
		&models.Lease{},
		&models.LeaseRenewal{},
		&models.LeaseTermination{},
		&models.PaymentSchedule{},
		&models.RentEscalation{},
	)

	if err != nil {
		return err
	}

	log.Println("✅ Database migrations completed")
	return nil
}

func GetDB() *gorm.DB {
	return DB
}
