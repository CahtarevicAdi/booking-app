package repository

import (
	"booking-app/internal/domain"
	"booking-app/internal/ports"
	"fmt"
	"sync"
)

type MemoryUserRepository struct {
	users []domain.UserData
	mu    sync.Mutex
}

func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{
		users: []domain.UserData{},
	}
}

func (r *MemoryUserRepository) Save(user domain.UserData) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users = append(r.users, user)
	return nil
}

func (r *MemoryUserRepository) FindAll() []domain.UserData {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]domain.UserData(nil), r.users...)
}

func (r *MemoryUserRepository) FindByEmail(email string) (*domain.UserData, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, user := range r.users {
		if user.Email == email {
			return &user, nil
		}
	}
	return nil, fmt.Errorf("user not found")
}

func (r *MemoryUserRepository) HealthCheck() error {
	return nil
}

var _ ports.UserRepository = (*MemoryUserRepository)(nil)
