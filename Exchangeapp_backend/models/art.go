package models

import "gorm.io/gorm"

type Art struct {
	gorm.Model
	Title   string
	Content string
	Preview string
}
