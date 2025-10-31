package repository

import (
	"booking-app/internal/domain"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func OpenSQLite(dbPath string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&domain.UserData{}, &domain.Conference{}); err != nil {
		return nil, err
	}
	return db, nil
}
