package usecase

import (
	"time"

	"github.com/apipatb/go-clean-atigetech/internal/domain"
	"github.com/google/uuid"
)

// UserUseCaseImpl implements the UserUseCase interface
type UserUseCaseImpl struct {
	userRepo domain.UserRepository
}

// NewUserUseCase creates a new user use case instance
func NewUserUseCase(userRepo domain.UserRepository) domain.UserUseCase {
	return &UserUseCaseImpl{
		userRepo: userRepo,
	}
}

// GetUser retrieves a user by ID
func (u *UserUseCaseImpl) GetUser(id string) (*domain.User, error) {
	return u.userRepo.GetByID(id)
}

// CreateUser creates a new user
func (u *UserUseCaseImpl) CreateUser(name, email string) (*domain.User, error) {
	user := &domain.User{
		ID:        uuid.New().String(),
		Name:      name,
		Email:     email,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := u.userRepo.Save(user); err != nil {
		return nil, err
	}

	return user, nil
}

// DeleteUser deletes a user by ID
func (u *UserUseCaseImpl) DeleteUser(id string) error {
	return u.userRepo.Delete(id)
}

// ListUsers retrieves all users
func (u *UserUseCaseImpl) ListUsers() ([]*domain.User, error) {
	return u.userRepo.GetAll()
}
