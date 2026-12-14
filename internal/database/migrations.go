package database

import (
	"log"

	"gorm.io/gorm"
	"oscar00129.github.com/internal/post"
)

func Migrate(db *gorm.DB) {
	if err := db.AutoMigrate(&post.Post{}); err != nil {
		log.Fatal("migration failed: ", err)
	}
}
