package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/victor-gastelum/goweb_practice/internal/user"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Cargar variables de entorno desde .env
	if err := godotenv.Load(); err != nil {
		log.Println("No se pudo cargar el archivo .env, usando variables de entorno del sistema")
	}

	l := log.New(os.Stdout, "El api dice: ", log.LstdFlags|log.Lshortfile)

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
	fmt.Println("Conectado a la base de datos: ", dsn)
	db = db.Debug()

	_ = db.AutoMigrate(&user.User{})

	userRepo := user.NewRepo(l, db)
	userService := user.NewService(l, userRepo)
	userEndpoints := user.MakeEndPoints(userService)

	router := mux.NewRouter()
	router.HandleFunc("/users", userEndpoints.CreateUser).Methods("POST")
	router.HandleFunc("/users/{id}", userEndpoints.GetUsers).Methods("GET")
	router.HandleFunc("/users", userEndpoints.GetallUsers).Methods("GET")
	router.HandleFunc("/users/{id}", userEndpoints.UpdateUser).Methods("PATCH")
	router.HandleFunc("/users/{id}", userEndpoints.DeleteUser).Methods("DELETE")

	//router.HandleFunc("/courses", getCourses).Methods("GET")

	srv := &http.Server{
		Handler:      router,
		Addr:         "127.0.0.1:8080",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	err := srv.ListenAndServe()
	if err != nil {
		log.Fatal("Error Fatal XD: ", err)
	}
}
