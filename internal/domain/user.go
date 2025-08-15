package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID        string         `json:"id" gorm:"type:varchar(36);not null;primary_key;unique_index"`
	FirstName string         `json:"first_name" gorm:"type:varchar(50);not null"`
	LastName  string         `json:"last_name" gorm:"type:varchar(50);not null"`
	Email     string         `json:"email" gorm:"type:varchar(50);not null;unique"`
	Phone     string         `json:"phone" gorm:"type:varchar(30);not null"`
	CreatedAt *time.Time     `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt *time.Time     `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (user *User) BeforeCreate(tx *gorm.DB) (err error) {
	if user.ID == "" {
		user.ID = uuid.New().String()
	}
	return
}
