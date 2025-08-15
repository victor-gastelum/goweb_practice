package bootstrap

import (
	"log"
	"os"

	"github.com/victor-gastelum/goweb_practice/internal/domain"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitLogger() *log.Logger {
	// Initialize the logger here
	return log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
}

func DBConnection() (*gorm.DB, error) {
	// Initialize the database connection here
	dbHost := os.Getenv("DATABASE_HOST")
	dbUser := os.Getenv("DATABASE_USER")
	dbPassword := os.Getenv("DATABASE_PASSWORD")
	dbName := os.Getenv("DATABASE_NAME")
	dbPort := os.Getenv("DATABASE_PORT")

	dsn := "host=" + dbHost +
		" user=" + dbUser +
		" password=" + dbPassword +
		" dbname=" + dbName +
		" port=" + dbPort +
		" sslmode=disable"

	db, error := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if error != nil {
		panic("failed to connect database")
	}

	//fmt.Println("Conectado a la base de datos: ", dsn)
	if os.Getenv("DATABASE_MODE_DEBUG") == "true" {
		db = db.Debug()
	}

	if os.Getenv("DATABASE_AUTO_MIGRATE") == "true" {
		if err := db.AutoMigrate(&domain.User{}); err != nil {
			return nil, err
		}

		if err := db.AutoMigrate(&domain.Course{}); err != nil {
			return nil, err
		}

		if err := db.AutoMigrate(&domain.Enrollment{}); err != nil {
			return nil, err
		}
	}

	return db, nil
}
