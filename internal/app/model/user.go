package model

import (
	"uuid"

	"gorm.io/gorm"
)

// User is an account stored in the application database.
type User struct {
	ID          string `gorm:"type:uuid;primaryKey;column:id" json:"id"`
	Username    string `gorm:"unique" json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
	Email       string `gorm:"unique" json:"email"`
}

// BeforeCreate assigns a UUID when the user does not already have an ID.
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}
