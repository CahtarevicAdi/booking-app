package repository

import (
	"booking-app/internal/domain"
	"booking-app/internal/ports"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type SQLiteUserRepository struct {
	db *gorm.DB
}

func NewSQLiteUserRepository(dbPath string) (*SQLiteUserRepository, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(&domain.UserData{})
	if err != nil {
		return nil, err
	}

	return &SQLiteUserRepository{db: db}, nil
}

func (r *SQLiteUserRepository) Save(user domain.UserData) error {
	return r.db.Create(&user).Error
}

func (r *SQLiteUserRepository) FindAll() []domain.UserData {
	var users []domain.UserData
	r.db.Find(&users)
	return users
}

func (r *SQLiteUserRepository) FindByEmail(email string) (*domain.UserData, error) {
	var user domain.UserData
	result := r.db.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (r *SQLiteUserRepository) HealthCheck() error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

var _ ports.UserRepository = (*SQLiteUserRepository)(nil)
