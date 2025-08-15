package user

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

type (
	Controller func(w http.ResponseWriter, r *http.Request)

	Endpoint struct {
		CreateUser  Controller
		GetUsers    Controller
		GetallUsers Controller
		UpdateUser  Controller
		DeleteUser  Controller
	}

	CreateUserRequest struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		Phone     string `json:"Phone"`
	}

	Response struct {
		Status int         `json:"status"`
		Data   interface{} `json:"data,omitempty"`
		Err    string      `json:"error,omitempty"`
		//Meta   *meta.Meta  `json:"meta,omitempty"`
	}
)

func MakeEndPoints(s Service) Endpoint {
	return Endpoint{
		CreateUser:  makeCreateUser(s),
		GetUsers:    makeGetUser(s),
		GetallUsers: makeGetAllUser(s),
		UpdateUser:  makeUpdateUser(s),
		DeleteUser:  makeDeleteUser(s),
	}
}

func makeCreateUser(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Err:    "Invalid request body",
				Status: http.StatusBadRequest,
			})
			return
		}
		if req.FirstName == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Err:    "first name is required",
				Status: http.StatusBadRequest,
			})
		}

		if req.LastName == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Err:    "last name is required",
				Status: http.StatusBadRequest,
			})
			return
		}

		user, err := s.Create(req.FirstName, req.LastName, req.Email, req.Phone)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: http.StatusBadRequest, Err: err.Error()})
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(user)
	}
}

func makeGetUser(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		path := mux.Vars(r)
		id := path["id"]

		user, err := s.GetUsers(id)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(&Response{Status: http.StatusNotFound, Err: err.Error()})
			return
		}
		json.NewEncoder(w).Encode(user)
	}
}

func makeGetAllUser(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		users, err := s.GetallUsers()
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Err:    err.Error(),
				Status: http.StatusBadRequest,
			})
			return
		}
		json.NewEncoder(w).Encode(users)
	}
}

func makeUpdateUser(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Update User Endpoint Called")
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	}
}

func makeDeleteUser(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Delete User Endpoint Called")
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	}
}
