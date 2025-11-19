package db

import (
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var GDB *gorm.DB

func Connection() error {
	// Render provides the full URL in DATABASE_URL
	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		log.Fatal("ERROR: DATABASE_URL no está definida")
	}

	var err error

	GDB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                 logger.Default.LogMode(logger.Info),
		SkipDefaultTransaction: true,
	})

	if err != nil {
		log.Fatalf("ERROR al conectar la BD: %v", err)
		return err
	}

	log.Println("BD conectada correctamente")
	return nil
}
