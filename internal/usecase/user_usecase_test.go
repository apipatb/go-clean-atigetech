package usecase

import (
	"testing"

	"github.com/apipatb/go-clean-atigetech/internal/domain"
	"github.com/apipatb/go-clean-atigetech/internal/repository"
)

func TestCreateUser(t *testing.T) {
	// Arrange
	repo := repository.NewInMemoryUserRepository()
	useCase := NewUserUseCase(repo)

	// Act
	user, err := useCase.CreateUser("John Doe", "john@example.com")

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if user.Name != "John Doe" {
		t.Errorf("Expected name 'John Doe', got '%s'", user.Name)
	}

	if user.Email != "john@example.com" {
		t.Errorf("Expected email 'john@example.com', got '%s'", user.Email)
	}

	if user.ID == "" {
		t.Error("Expected non-empty ID")
	}
}

func TestGetUser(t *testing.T) {
	// Arrange
	repo := repository.NewInMemoryUserRepository()
	useCase := NewUserUseCase(repo)

	createdUser, _ := useCase.CreateUser("Jane Doe", "jane@example.com")

	// Act
	retrievedUser, err := useCase.GetUser(createdUser.ID)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if retrievedUser.ID != createdUser.ID {
		t.Errorf("Expected ID '%s', got '%s'", createdUser.ID, retrievedUser.ID)
	}
}

func TestDeleteUser(t *testing.T) {
	// Arrange
	repo := repository.NewInMemoryUserRepository()
	useCase := NewUserUseCase(repo)

	createdUser, _ := useCase.CreateUser("Bob Smith", "bob@example.com")

	// Act
	err := useCase.DeleteUser(createdUser.ID)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify user is deleted
	_, err = useCase.GetUser(createdUser.ID)
	if err == nil {
		t.Error("Expected error when retrieving deleted user")
	}
}

func TestListUsers(t *testing.T) {
	// Arrange
	repo := repository.NewInMemoryUserRepository()
	useCase := NewUserUseCase(repo)

	useCase.CreateUser("User 1", "user1@example.com")
	useCase.CreateUser("User 2", "user2@example.com")
	useCase.CreateUser("User 3", "user3@example.com")

	// Act
	users, err := useCase.ListUsers()

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(users) != 3 {
		t.Errorf("Expected 3 users, got %d", len(users))
	}
}
