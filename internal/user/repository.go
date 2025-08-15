package user

import (
	"fmt"
	"log"
	"strings"

	"github.com/victor-gastelum/goweb_practice/internal/domain"
	"gorm.io/gorm"
)

type Repository interface {
	CreateUserRequest(user *domain.User) error
	GetallUsers(filters Filters, offset, limit int) ([]*domain.User, error)
	GetUsers(id string) (*domain.User, error)
	DeleteUser(id string) (*domain.User, error)
	Update(id string, firstName *string, lastName *string, email *string, phone *string) error
	Count(filter Filters) (int, error)
}

type repo struct {
	log *log.Logger
	db  *gorm.DB
}

func NewRepo(log *log.Logger, db *gorm.DB) Repository {
	return &repo{log: log, db: db}

}

func (repo *repo) CreateUserRequest(user *domain.User) error {

	if err := repo.db.Create(user).Error; err != nil {
		repo.log.Println("Error al crear el usuario:", err)
		return err
	}
	repo.log.Println("Usuario creado con el Id:", user.ID)
	return nil
}

func (repo *repo) GetallUsers(filters Filters, offset, limit int) ([]*domain.User, error) {
	var users []*domain.User

	tx := applyFilters(repo.db.Model(&users), filters)

	if err := tx.Order("created_at DESC").Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		repo.log.Println("Error al obtener todos los usuarios:", err)
		return nil, err
	}
	return users, nil
}

func (repo *repo) GetUsers(id string) (*domain.User, error) {
	user := domain.User{ID: id}

	if err := repo.db.First(&user).Error; err != nil {
		repo.log.Println("Error al obtener el usuario:", err)
		return nil, err
	}
	return &user, nil
}

func (repo *repo) DeleteUser(id string) (*domain.User, error) {
	user := domain.User{ID: id}
	if err := repo.db.Delete(&user).Error; err != nil {
		repo.log.Println("Error al eliminar el usuario:", err)
		return nil, err
	}
	repo.log.Println("Usuario eliminado con el Id:", user.ID)
	return &user, nil
}

func (repo *repo) Update(id string, firstName *string, lastName *string, email *string, phone *string) error {
	values := make(map[string]interface{})

	if firstName != nil {
		values["first_name"] = *firstName
	}
	if lastName != nil {
		values["last_name"] = *lastName
	}
	if email != nil {
		values["email"] = *email
	}
	if phone != nil {
		values["phone"] = *phone
	}

	if len(values) == 0 {
		return nil
	}

	if err := repo.db.Model(&domain.User{ID: id}).Updates(values).Error; err != nil {
		repo.log.Println("Error al actualizar el usuario:", err)
		return err
	}
	repo.log.Println("Usuario actualizado con el Id:", id)
	return nil
}

func applyFilters(query *gorm.DB, filters Filters) *gorm.DB {
	if filters.FirstName != "" {
		filters.FirstName = fmt.Sprintf("%%%s%%", strings.ToLower(filters.FirstName))
		query = query.Where("LOWER(first_name) LIKE ?", "%"+filters.FirstName+"%")
	}
	if filters.LastName != "" {
		filters.LastName = fmt.Sprintf("%%%s%%", strings.ToLower(filters.LastName))
		query = query.Where("LOWER(last_name) LIKE ?", "%"+filters.LastName+"%")
	}
	if filters.Email != "" {
		query = query.Where("lower(email) = ?", strings.ToLower(filters.Email))
	}
	if filters.Phone != "" {
		filters.Phone = fmt.Sprintf("%%%s%%", strings.ToLower(filters.Phone))
		query = query.Where("LOWER(phone) LIKE ?", "%"+filters.Phone+"%")
	}
	return query
}

func (repo *repo) Count(filters Filters) (int, error) {
	var count int64
	tx := applyFilters(repo.db.Model(&domain.User{}), filters)
	if err := tx.Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}
