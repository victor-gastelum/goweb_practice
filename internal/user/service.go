package user

import (
	"log"
)

type Service interface {
	Create(firstName, lastName, email, phone string) (*User, error)
	GetallUsers() ([]*User, error)
	GetUsers(id string) (*User, error)
}

type service struct {
	log  *log.Logger
	repo Repository
}

func NewService(log *log.Logger, repo Repository) Service {
	return &service{log: log, repo: repo}
}

func (s service) Create(firstName, lastName, email, phone string) (*User, error) {
	// Implement your user creation logic here
	s.log.Println("Creando servicio usuario:")
	user := &User{
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Phone:     phone,
	}

	if err := s.repo.CreateUserRequest(user); err != nil {
		//s.log.Println("Error al crear el usuario:", err)
		return nil, err
	}

	return user, nil
}

func (s service) GetallUsers() ([]*User, error) {
	users, err := s.repo.GetallUsers()
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (s service) GetUsers(id string) (*User, error) {
	user, err := s.repo.GetUsers(id)
	if err != nil {
		return nil, err
	}
	return user, nil
}
