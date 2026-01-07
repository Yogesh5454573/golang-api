package models

import "gorm.io/gorm"

type Users struct {
	gorm.Model
	Name  string `json:"name"`
	Email string `json:"email" gorm:"unique"`
	Password  string  `json:"password"`
	Mobile   string    `json:"mobile"`
}
