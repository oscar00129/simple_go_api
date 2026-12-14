package post

import "gorm.io/gorm"

type Post struct {
	gorm.Model
	Title string `gorm:"unique;not null"`
	Body  string `gorm:"not null"`
}
