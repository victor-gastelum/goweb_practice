package course

import (
	"log"
	"time"

	"github.com/victor-gastelum/goweb_practice/internal/domain"
)

type (
	Filters struct {
		Name string
	}

	Service interface {
		CreateCourse(name, startDate, endDate string) (*domain.Course, error)
		GetCourse(id string) (*domain.Course, error)
		GetAllCourses(filters Filters, offset, limit int) ([]domain.Course, error)
		DeleteCourse(id string) error
		UpdateCourse(id string, name, startDate, endDate *string) error
		CountCourses(filters Filters) (int, error)
	}

	service struct {
		log  *log.Logger
		repo Repository
	}
)

func NewService(l *log.Logger, repo Repository) Service {
	return &service{
		log:  l,
		repo: repo,
	}
}

func (s service) CreateCourse(name, startDate, endDate string) (*domain.Course, error) {

	startDateParsed, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		s.log.Println(err)
		return nil, err
	}

	endDateParsed, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		s.log.Println(err)
		return nil, err
	}

	course := &domain.Course{
		Name:      name,
		StartDate: startDateParsed,
		EndDate:   endDateParsed,
	}

	if err := s.repo.CreateCourse(course); err != nil {
		s.log.Println(err)
		return nil, err
	}

	return course, nil
}

func (s service) GetAllCourses(filters Filters, offset, limit int) ([]domain.Course, error) {

	courses, err := s.repo.GetAllCourses(filters, offset, limit)
	if err != nil {
		s.log.Println(err)
		return nil, err
	}
	return courses, nil
}

func (s service) GetCourse(id string) (*domain.Course, error) {
	course, err := s.repo.GetCourse(id)
	if err != nil {
		s.log.Println(err)
		return nil, err
	}
	return course, nil
}

func (s service) DeleteCourse(id string) error {
	return s.repo.DeleteCourse(id)
}

func (s service) UpdateCourse(id string, name, startDate, endDate *string) error {

	var startDateParsed, endDateParsed *time.Time

	if startDate != nil {
		date, err := time.Parse("2006-01-02", *startDate)
		if err != nil {
			s.log.Println(err)
			return err
		}
		startDateParsed = &date
	}

	if endDate != nil {
		date, err := time.Parse("2006-01-02", *endDate)
		if err != nil {
			s.log.Println(err)
			return err
		}
		endDateParsed = &date
	}

	return s.repo.UpdateCourse(id, name, startDateParsed, endDateParsed)
}

func (s service) CountCourses(filters Filters) (int, error) {
	return s.repo.CountCourses(filters)
}
