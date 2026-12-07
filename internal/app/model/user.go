package model

import (
	"uuid"

	"gorm.io/gorm"
)

type User struct {
	ID          string `gorm:"type:uuid;primaryKey;column:id" json:"id"`
	Username    string `gorm:"unique" json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
	Email       string `gorm:"unique" json:"email"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}
