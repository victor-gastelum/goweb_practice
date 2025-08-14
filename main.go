package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/victor-gastelum/goweb_practice/internal/user"
)

func main() {

	router := mux.NewRouter()
	userEndpoints := user.MakeEndPoints()

	router.HandleFunc("/users", userEndpoints.CreateUser).Methods("POST")
	router.HandleFunc("/users", userEndpoints.GetUsers).Methods("GET")
	router.HandleFunc("/users", userEndpoints.GetallUsers).Methods("GET")
	router.HandleFunc("/users", userEndpoints.UpdateUser).Methods("PATCH")
	router.HandleFunc("/users", userEndpoints.DeleteUser).Methods("DELETE")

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
