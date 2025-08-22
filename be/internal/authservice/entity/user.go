package entity

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID       uuid.UUID `gorm:"column:id;type:uuid;primaryKey"`
	Username string    `gorm:"column:username;type:varchar(255);not null;unique"`
	Password string    `gorm:"column:password;type:varchar(255);not null"`
}

func (e *User) TableName() string {
	return "tbl_users"
}

func (e *User) BeforeCreate(tx *gorm.DB) (err error) {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}

	return nil
}
