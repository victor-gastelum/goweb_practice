package user

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/victor-gastelum/goweb_practice/pkg/meta"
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
		Phone     string `json:"phone"`
	}

	UpdateUserRequest struct {
		FirstName *string `json:"first_name"`
		LastName  *string `json:"last_name"`
		Email     *string `json:"email"`
		Phone     *string `json:"phone"`
	}

	Response struct {
		Status int         `json:"status"`
		Data   interface{} `json:"data,omitempty"`
		Err    string      `json:"error,omitempty"`
		Meta   *meta.Meta  `json:"meta,omitempty"`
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
			json.NewEncoder(w).Encode(&Response{
				Err:    "Invalid request body",
				Status: http.StatusBadRequest,
			})
			return
		}
		if req.FirstName == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{
				Err:    "first name is required",
				Status: http.StatusBadRequest,
			})
			return
		}

		if req.LastName == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{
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
		json.NewEncoder(w).Encode(&Response{
			Data:   user,
			Status: http.StatusOK,
		})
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
		json.NewEncoder(w).Encode(&Response{
			Data:   user,
			Status: http.StatusOK,
		})
	}
}

func makeGetAllUser(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		filters := Filters{
			FirstName: query.Get("first_name"),
			LastName:  query.Get("last_name"),
			Email:     query.Get("email"),
			Phone:     query.Get("phone"),
		}

		limit, _ := strconv.Atoi(query.Get("limit"))
		page, _ := strconv.Atoi(query.Get("page"))

		count, err := s.Count(filters)
		if err != nil {
			json.NewEncoder(w).Encode(&Response{
				Err:    err.Error(),
				Status: http.StatusInternalServerError,
			})
			return
		}

		meta, err := meta.NewMeta(page, limit, count) // Assuming page=1 and pageSize=10 for simplicity
		if err != nil {
			json.NewEncoder(w).Encode(&Response{
				Err:    err.Error(),
				Status: http.StatusInternalServerError,
			})
			return
		}

		users, err := s.GetallUsers(filters, meta.Offset(), meta.Limit())
		if err != nil {
			json.NewEncoder(w).Encode(&Response{
				Err:    err.Error(),
				Status: http.StatusBadRequest,
			})
			return
		}
		json.NewEncoder(w).Encode(&Response{
			Data:   users,
			Status: http.StatusOK,
			Meta:   meta,
		})
	}
}

func makeUpdateUser(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		var req UpdateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{
				Err:    "Invalid request body",
				Status: http.StatusBadRequest,
			})
			return
		}

		if req.FirstName != nil && *req.FirstName == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{
				Err:    "first name is required",
				Status: http.StatusBadRequest,
			})
			return
		}

		if req.LastName != nil && *req.LastName == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{
				Err:    "last name is required",
				Status: http.StatusBadRequest,
			})
			return
		}

		path := mux.Vars(r)
		id := path["id"]

		if err := s.UpdateUser(id, req.FirstName, req.LastName, req.Email, req.Phone); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: http.StatusBadRequest, Err: err.Error()})
			return
		}

		json.NewEncoder(w).Encode(&Response{
			Err:    "Success",
			Status: http.StatusAccepted,
		})
	}
}

func makeDeleteUser(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		path := mux.Vars(r)
		id := path["id"]
		user, err := s.DeleteUser(id)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(&Response{Status: http.StatusNotFound, Err: err.Error()})
			return
		}
		json.NewEncoder(w).Encode(&Response{
			Data:   user,
			Status: http.StatusOK,
		})
	}
}
