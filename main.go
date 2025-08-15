package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/victor-gastelum/goweb_practice/internal/course"
	"github.com/victor-gastelum/goweb_practice/internal/enrollment"
	"github.com/victor-gastelum/goweb_practice/internal/user"
	"github.com/victor-gastelum/goweb_practice/pkg/bootstrap"
)

func main() {
	// Cargar variables de entorno desde .env
	if err := godotenv.Load(); err != nil {
		log.Println("No se pudo cargar el archivo .env, usando variables de entorno del sistema")
	}

	l := bootstrap.InitLogger()

	db, errorbd := bootstrap.DBConnection()
	if errorbd != nil {
		l.Fatal("Error al conectar a la base de datos: ", errorbd)
	}

	userRepo := user.NewRepo(l, db)
	userService := user.NewService(l, userRepo)
	userEndpoints := user.MakeEndPoints(userService)

	courseRepo := course.NewRepo(db, l)
	courseService := course.NewService(l, courseRepo)
	courseEndpoints := course.MakeEndpoints(courseService)

	enrollmentRepo := enrollment.NewRepo(db, l)
	enrollmentService := enrollment.NewService(l, userService, courseService, enrollmentRepo)
	enrollmentEndpoints := enrollment.MakeEndpoints(enrollmentService)

	router := mux.NewRouter()
	router.HandleFunc("/users", userEndpoints.CreateUser).Methods("POST")
	router.HandleFunc("/users/{id}", userEndpoints.GetUsers).Methods("GET")
	router.HandleFunc("/users", userEndpoints.GetallUsers).Methods("GET")
	router.HandleFunc("/users/{id}", userEndpoints.UpdateUser).Methods("PATCH")
	router.HandleFunc("/users/{id}", userEndpoints.DeleteUser).Methods("DELETE")

	router.HandleFunc("/courses", courseEndpoints.CreateCourse).Methods("POST")
	router.HandleFunc("/courses/{id}", courseEndpoints.GetCourse).Methods("GET")
	router.HandleFunc("/courses", courseEndpoints.GetAllCourses).Methods("GET")
	router.HandleFunc("/courses/{id}", courseEndpoints.UpdateCourse).Methods("PATCH")
	router.HandleFunc("/courses/{id}", courseEndpoints.DeleteCourse).Methods("DELETE")

	router.HandleFunc("/enrollments", enrollmentEndpoints.Create).Methods("POST")

	srv := &http.Server{
		Handler:      router,
		Addr:         "127.0.0.1:8080",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	errsrv := srv.ListenAndServe()
	if errsrv != nil {
		log.Fatal("Error Fatal XD: ", errsrv)
	}
}
