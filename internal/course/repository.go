package course

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/victor-gastelum/goweb_practice/internal/domain"
	"gorm.io/gorm"
)

type (
	Repository interface {
		CreateCourse(course *domain.Course) error
		GetAllCourses(filters Filters, offset, limit int) ([]domain.Course, error)
		GetCourse(id string) (*domain.Course, error)
		DeleteCourse(id string) error
		UpdateCourse(id string, name *string, startDate, endDate *time.Time) error
		CountCourses(filters Filters) (int, error)
	}

	repo struct {
		db  *gorm.DB
		log *log.Logger
	}
)

func NewRepo(db *gorm.DB, l *log.Logger) Repository {
	return &repo{
		db:  db,
		log: l,
	}
}

func (r *repo) CreateCourse(course *domain.Course) error {

	if err := r.db.Create(course).Error; err != nil {
		r.log.Printf("error: %v", err)
		return err
	}

	r.log.Println("course created with id: ", course.ID)
	return nil
}

func (r *repo) GetAllCourses(filters Filters, offset, limit int) ([]domain.Course, error) {
	var c []domain.Course

	tx := r.db.Model(&c)
	tx = applyFilters(tx, filters)
	tx = tx.Limit(limit).Offset(offset)
	result := tx.Order("created_at desc").Find(&c)

	fmt.Println(c)
	if result.Error != nil {
		return nil, result.Error
	}
	return c, nil
}

func (r *repo) GetCourse(id string) (*domain.Course, error) {
	course := domain.Course{ID: id}
	result := r.db.First(&course)

	if result.Error != nil {
		return nil, result.Error
	}
	return &course, nil
}

func (r *repo) DeleteCourse(id string) error {
	course := domain.Course{ID: id}
	result := r.db.Delete(&course)

	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (r *repo) UpdateCourse(id string, name *string, startDate, endDate *time.Time) error {

	values := make(map[string]interface{})

	if name != nil {
		values["name"] = *name
	}

	if startDate != nil {
		values["start_date"] = *startDate
	}

	if endDate != nil {
		values["end_date"] = *endDate
	}

	if err := r.db.Model(&domain.Course{}).Where("id = ?", id).Updates(values); err.Error != nil {
		return err.Error
	}

	return nil
}

func (r *repo) CountCourses(filters Filters) (int, error) {
	var count int64
	tx := r.db.Model(&domain.Course{})
	tx = applyFilters(tx, filters)
	if err := tx.Count(&count).Error; err != nil {
		return 0, err
	}

	return int(count), nil
}

func applyFilters(tx *gorm.DB, filters Filters) *gorm.DB {

	if filters.Name != "" {
		filters.Name = fmt.Sprintf("%%%s%%", strings.ToLower(filters.Name))
		tx = tx.Where("lower(name) like ?", filters.Name)
	}

	return tx
}
