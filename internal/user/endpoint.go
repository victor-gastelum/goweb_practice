package user

import (
	"encoding/json"
	"fmt"
	"net/http"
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

	ErrorResponse struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	}
)

func MakeEndPoints() Endpoint {
	return Endpoint{
		CreateUser:  makeCreateUser(),
		GetUsers:    makeGetUser(),
		GetallUsers: makeGetAllUser(),
		UpdateUser:  makeUpdateUser(),
		DeleteUser:  makeDeleteUser(),
	}
}

func makeCreateUser() Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{
				Message: "Invalid request body",
				Code:    http.StatusBadRequest,
			})
			return
		}
		if req.FirstName == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{
				Message: "first name is required",
				Code:    http.StatusBadRequest,
			})
		}

		if req.LastName == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{
				Message: "last name is required",
				Code:    http.StatusBadRequest,
			})
			return
		}
		println("Create User Endpoint Called")
		//json.NewEncoder(w).Encode(req)
	}
}

func makeGetUser() Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Get User Endpoint Called")
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	}
}

func makeGetAllUser() Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("All User Endpoint Called")
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	}
}

func makeUpdateUser() Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Update User Endpoint Called")
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	}
}

func makeDeleteUser() Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Delete User Endpoint Called")
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	}
}
