package domain

import "time"

// User represents a user entity
type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserRepository defines the interface for user data operations
type UserRepository interface {
	GetByID(id string) (*User, error)
	Save(user *User) error
	Delete(id string) error
	GetAll() ([]*User, error)
}

// UserUseCase defines the interface for user business logic
type UserUseCase interface {
	GetUser(id string) (*User, error)
	CreateUser(name, email string) (*User, error)
	DeleteUser(id string) error
	ListUsers() ([]*User, error)
}
