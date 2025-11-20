# Go Clean Architecture - Examples

This document provides examples of how to use the functions and structures in this project.

## HTTP Handler Examples

### Creating a User

**Request:**
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "John Doe",
  "email": "john@example.com"
}
```

### Getting a User

**Request:**
```bash
curl http://localhost:8080/users/550e8400-e29b-41d4-a716-446655440000
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "John Doe",
  "email": "john@example.com"
}
```

### Listing All Users

**Request:**
```bash
curl http://localhost:8080/users
```

**Response:**
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com"
  },
  {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "name": "Jane Smith",
    "email": "jane@example.com"
  }
]
```

### Deleting a User

**Request:**
```bash
curl -X DELETE http://localhost:8080/users/550e8400-e29b-41d4-a716-446655440000
```

**Response:**
```
204 No Content
```

## Validator Functions

### Email Validation

```go
package main

import (
	"github.com/apipatb/go-clean-atigetech/pkg/utils"
)

func main() {
	// Valid email
	if utils.ValidateEmail("user@example.com") {
		println("Valid email")
	}

	// Invalid email
	if !utils.ValidateEmail("invalid-email") {
		println("Invalid email")
	}
}
```

### Password Validation

```go
package main

import (
	"github.com/apipatb/go-clean-atigetech/pkg/utils"
)

func main() {
	password := "MyPassword123!"
	isValid, message := utils.ValidatePassword(password)

	if isValid {
		println("Password is strong")
	} else {
		println("Password error:", message)
	}
}
```

### Name Validation

```go
package main

import (
	"github.com/apipatb/go-clean-atigetech/pkg/utils"
)

func main() {
	// Valid name
	if utils.ValidateName("John Doe") {
		println("Valid name")
	}

	// Too short
	if !utils.ValidateName("J") {
		println("Name too short")
	}
}
```

## String Utility Functions

### Generate Slug

```go
package main

import (
	"github.com/apipatb/go-clean-atigetech/pkg/utils"
)

func main() {
	slug := utils.GenerateSlug("Hello World Example")
	println(slug) // Output: hello-world-example
}
```

### Truncate String

```go
package main

import (
	"github.com/apipatb/go-clean-atigetech/pkg/utils"
)

func main() {
	truncated := utils.TruncateString("This is a long text", 10)
	println(truncated) // Output: This is a...
}
```

### Format Name

```go
package main

import (
	"github.com/apipatb/go-clean-atigetech/pkg/utils"
)

func main() {
	name := utils.FormatName("john doe smith")
	println(name) // Output: John Doe Smith
}
```

### Join Strings

```go
package main

import (
	"github.com/apipatb/go-clean-atigetech/pkg/utils"
)

func main() {
	result := utils.JoinStrings(" ", "Hello", "", "World", "")
	println(result) // Output: Hello World
}
```

### Split and Trim

```go
package main

import (
	"github.com/apipatb/go-clean-atigetech/pkg/utils"
)

func main() {
	parts := utils.SplitAndTrim("apple, banana, , orange", ",")
	// Output: [apple banana orange]
	for _, part := range parts {
		println(part)
	}
}
```

## Configuration Management

### Loading Configuration from Environment Variables

```go
package main

import (
	"log"

	"github.com/apipatb/go-clean-atigetech/pkg/config"
)

func main() {
	// Load config from environment variables
	cfg := config.NewConfig()

	log.Printf("App: %s v%s", cfg.App.Name, cfg.App.Version)
	log.Printf("Server: %s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Database: %s@%s:%d/%s", cfg.Database.User, cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)

	// Check environment
	if cfg.IsProduction() {
		log.Println("Running in production mode")
	}

	// Get database URL
	dbURL := cfg.GetDatabaseURL()
	log.Printf("Database URL: %s", dbURL)
}
```

### Setting Environment Variables

```bash
export APP_NAME="my-app"
export APP_VERSION="2.0.0"
export APP_ENV="production"
export SERVER_HOST="0.0.0.0"
export SERVER_PORT="3000"
export DB_DRIVER="postgres"
export DB_HOST="db.example.com"
export DB_PORT="5432"
export DB_USER="dbuser"
export DB_PASSWORD="secret"
export DB_NAME="mydb"
export DB_SSL_MODE="require"
export LOG_LEVEL="debug"
export LOG_FORMAT="json"

go run cmd/api/main.go
```

## Using the Email Service

```go
package main

import (
	"log"

	"github.com/apipatb/go-clean-atigetech/internal/service"
	"github.com/apipatb/go-clean-atigetech/pkg/logger"
)

func main() {
	// Initialize logger and email service
	log := logger.NewSimpleLogger()
	emailService := service.NewEmailService(log)

	// Send welcome email
	if err := emailService.SendWelcomeEmail("user@example.com", "John Doe"); err != nil {
		log.Error("Failed to send welcome email: %v", err)
	}

	// Send custom notification
	if err := emailService.SendNotificationEmail(
		"user@example.com",
		"Account Verified",
		"Your account has been successfully verified!",
	); err != nil {
		log.Error("Failed to send notification: %v", err)
	}
}
```

## Logging Examples

```go
package main

import (
	"github.com/apipatb/go-clean-atigetech/pkg/logger"
)

func main() {
	log := logger.NewSimpleLogger()

	// Log different levels
	log.Debug("Debug message: %s", "something")
	log.Info("Info message: %s", "started")
	log.Warn("Warning message: %s", "be careful")
	log.Error("Error message: %s", "something went wrong")

	// Uncomment to test fatal (will exit)
	// log.Fatal("Fatal error: %s", "critical failure")
}
```

## Testing Examples

### Unit Test Example

```go
package usecase

import (
	"testing"

	"github.com/apipatb/go-clean-atigetech/internal/domain"
	"github.com/apipatb/go-clean-atigetech/internal/repository"
)

func TestCreateUser(t *testing.T) {
	// Arrange - Set up test fixtures
	repo := repository.NewInMemoryUserRepository()
	useCase := NewUserUseCase(repo)

	// Act - Execute the function
	user, err := useCase.CreateUser("John Doe", "john@example.com")

	// Assert - Verify the results
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if user.Name != "John Doe" {
		t.Errorf("Expected name 'John Doe', got '%s'", user.Name)
	}
}
```

## Dependency Injection Pattern

The project uses constructor-based dependency injection:

```go
package main

import (
	"github.com/apipatb/go-clean-atigetech/internal/interfaces"
	"github.com/apipatb/go-clean-atigetech/internal/repository"
	"github.com/apipatb/go-clean-atigetech/internal/usecase"
)

func main() {
	// Create dependencies layer by layer
	userRepository := repository.NewInMemoryUserRepository()
	userUseCase := usecase.NewUserUseCase(userRepository)
	userHandler := interfaces.NewUserHandler(userUseCase)

	// Now userHandler can be used with HTTP router
	_ = userHandler
}
```

This pattern makes code:
- Easy to test (inject mocks)
- Easy to maintain (clear dependencies)
- Loosely coupled (depend on interfaces)
