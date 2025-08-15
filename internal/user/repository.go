package user

import (
	"log"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	CreateUserRequest(user *User) error
	GetallUsers() ([]*User, error)
	GetUsers(id string) (*User, error)
}

type repo struct {
	log *log.Logger
	db  *gorm.DB
}

func NewRepo(log *log.Logger, db *gorm.DB) Repository {
	return &repo{log: log, db: db}

}

func (repo *repo) CreateUserRequest(user *User) error {
	user.ID = uuid.New().String()

	if err := repo.db.Create(user).Error; err != nil {
		repo.log.Println("Error al crear el usuario:", err)
		return err
	}
	repo.log.Println("Usuario creado con el Id:", user.ID)
	return nil
}

func (repo *repo) GetallUsers() ([]*User, error) {
	var users []*User

	if err := repo.db.Model(&users).Order("created_at DESC").Find(&users).Error; err != nil {
		repo.log.Println("Error al obtener todos los usuarios:", err)
		return nil, err
	}
	return users, nil
}

func (repo *repo) GetUsers(id string) (*User, error) {
	user := User{ID: id}

	if err := repo.db.First(&user).Error; err != nil {
		repo.log.Println("Error al obtener el usuario:", err)
		return nil, err
	}
	return &user, nil
}
