package models

import "gorm.io/gorm"

type User struct {
	gorm.Model

	NationalCode string `json:"national_code" gorm:"unique;not null"`
	Password     string `json:"-"`
}