package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model

	Title       string `json:"title"`
	Description string `json:"description"`
	Price       uint   `json:"price"`
	Stock       uint   `json:"stock"`
}