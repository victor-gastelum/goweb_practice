package user

import (
	"log"

	"github.com/victor-gastelum/goweb_practice/internal/domain"
)

type (
	Service interface {
		Create(firstName, lastName, email, phone string) (*domain.User, error)
		GetallUsers(filters Filters, offset, limit int) ([]*domain.User, error)
		GetUsers(id string) (*domain.User, error)
		DeleteUser(id string) (*domain.User, error)
		UpdateUser(id string, firstName *string, lastName *string, email *string, phone *string) error
		Count(filter Filters) (int, error)
	}

	service struct {
		log  *log.Logger
		repo Repository
	}

	Filters struct {
		FirstName string
		LastName  string
		Email     string
		Phone     string
	}
)

func NewService(log *log.Logger, repo Repository) Service {
	return &service{log: log, repo: repo}
}

func (s service) Create(firstName, lastName, email, phone string) (*domain.User, error) {
	// Implement your user creation logic here
	s.log.Println("Creando servicio usuario:")
	user := &domain.User{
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

func (s service) GetallUsers(filters Filters, offset, limit int) ([]*domain.User, error) {
	users, err := s.repo.GetallUsers(filters, offset, limit)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (s service) GetUsers(id string) (*domain.User, error) {
	user, err := s.repo.GetUsers(id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s service) DeleteUser(id string) (*domain.User, error) {
	deletedUser, err := s.repo.DeleteUser(id)
	if err != nil {
		return nil, err
	}
	return deletedUser, nil
}

func (s service) UpdateUser(id string, firstName *string, lastName *string, email *string, phone *string) error {
	return s.repo.Update(id, firstName, lastName, email, phone)

}

func (s service) Count(filter Filters) (int, error) {
	count, err := s.repo.Count(filter)
	if err != nil {
		return 0, err
	}
	return count, nil
}
