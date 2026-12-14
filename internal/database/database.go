package database

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Connect(connString string) (*gorm.DB, error) {
	return gorm.Open(sqlite.Open(connString), &gorm.Config{})
}
