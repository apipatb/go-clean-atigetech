# Guide: Adding New Routes to the Project

This guide explains how to add a new route/feature to the Go Clean Architecture project.

## Overview

When adding a new route, you need to follow the Clean Architecture pattern across 4 layers:

```
Route Request
    ↓
HTTP Handler (interfaces)
    ↓
Use Case (business logic)
    ↓
Repository (data access)
    ↓
Domain (entities)
```

## Step-by-Step Guide

### Step 1: Create Domain Entity

First, create the entity and interfaces in `internal/domain/` directory.

**File: `internal/domain/product.go`**

```go
package domain

import "time"

// Product represents a product entity
type Product struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ProductRepository defines data access interface
type ProductRepository interface {
	GetByID(id string) (*Product, error)
	Save(product *Product) error
	Update(product *Product) error
	Delete(id string) error
	GetAll() ([]*Product, error)
}

// ProductUseCase defines business logic interface
type ProductUseCase interface {
	GetProduct(id string) (*Product, error)
	CreateProduct(name, description string, price float64, stock int) (*Product, error)
	UpdateProduct(id, name, description string, price float64, stock int) (*Product, error)
	DeleteProduct(id string) error
	ListProducts() ([]*Product, error)
}
```

**Key Points:**
- Define all fields your entity needs
- Add JSON tags for serialization
- Create two interfaces: `ProductRepository` and `ProductUseCase`
- Repository interface is for data access
- UseCase interface is for business logic

---

### Step 2: Create Repository

Create the repository implementation in `internal/repository/` directory.

**File: `internal/repository/product_repository.go`**

```go
package repository

import (
	"errors"
	"sync"

	"github.com/apipatb/go-clean-atigetech/internal/domain"
)

// InMemoryProductRepository implements ProductRepository
type InMemoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
}

func NewInMemoryProductRepository() domain.ProductRepository {
	return &InMemoryProductRepository{
		products: make(map[string]*domain.Product),
	}
}

// Implement all methods from domain.ProductRepository interface
func (r *InMemoryProductRepository) GetByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return nil, errors.New("product not found")
	}
	return product, nil
}

func (r *InMemoryProductRepository) Save(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[product.ID] = product
	return nil
}

// ... implement other methods
```

**Key Points:**
- Use `sync.RWMutex` for thread-safe access
- Each method should return `error` as last value
- Implement all methods from the repository interface
- Add helpful error messages

---

### Step 3: Create Use Case

Create the use case implementation in `internal/usecase/` directory.

**File: `internal/usecase/product_usecase.go`**

```go
package usecase

import (
	"time"

	"github.com/apipatb/go-clean-atigetech/internal/domain"
	"github.com/google/uuid"
)

// ProductUseCaseImpl implements ProductUseCase
type ProductUseCaseImpl struct {
	productRepo domain.ProductRepository
}

func NewProductUseCase(productRepo domain.ProductRepository) domain.ProductUseCase {
	return &ProductUseCaseImpl{
		productRepo: productRepo,
	}
}

// GetProduct retrieves a product by ID
func (u *ProductUseCaseImpl) GetProduct(id string) (*domain.Product, error) {
	return u.productRepo.GetByID(id)
}

// CreateProduct creates a new product
func (u *ProductUseCaseImpl) CreateProduct(name, description string, price float64, stock int) (*domain.Product, error) {
	product := &domain.Product{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		Price:       price,
		Stock:       stock,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := u.productRepo.Save(product); err != nil {
		return nil, err
	}

	return product, nil
}

// ... implement other methods
```

**Key Points:**
- Inject the repository through constructor
- Implement all methods from the use case interface
- Use repository methods for data access
- Add business logic here (validation, calculations, etc.)
- Use `uuid.New()` for generating unique IDs

---

### Step 4: Create HTTP Handler

Create the HTTP handler in `internal/interfaces/` directory.

**File: `internal/interfaces/product_handler.go`**

```go
package interfaces

import (
	"net/http"

	"github.com/apipatb/go-clean-atigetech/internal/domain"
	"github.com/gin-gonic/gin"
)

// ProductHandler handles HTTP requests
type ProductHandler struct {
	productUseCase domain.ProductUseCase
}

func NewProductHandler(productUseCase domain.ProductUseCase) *ProductHandler {
	return &ProductHandler{
		productUseCase: productUseCase,
	}
}

// Request/Response DTOs
type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Price       float64 `json:"price" binding:"required,min=0"`
	Stock       int     `json:"stock" binding:"required,min=0"`
}

type ProductResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
}

// CreateProduct handles POST /products
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req CreateProductRequest

	// Validate request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call use case
	product, err := h.productUseCase.CreateProduct(
		req.Name, req.Description, req.Price, req.Stock,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusCreated, ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
	})
}

// GetProduct handles GET /products/:id
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id := c.Param("id")

	product, err := h.productUseCase.GetProduct(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	c.JSON(http.StatusOK, ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
	})
}

// ListProducts handles GET /products
func (h *ProductHandler) ListProducts(c *gin.Context) {
	products, err := h.productUseCase.ListProducts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]ProductResponse, len(products))
	for i, p := range products {
		responses[i] = ProductResponse{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			Price:       p.Price,
			Stock:       p.Stock,
		}
	}

	c.JSON(http.StatusOK, responses)
}

// UpdateProduct handles PUT /products/:id
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var req CreateProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := h.productUseCase.UpdateProduct(
		id, req.Name, req.Description, req.Price, req.Stock,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	c.JSON(http.StatusOK, ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
	})
}

// DeleteProduct handles DELETE /products/:id
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id := c.Param("id")

	if err := h.productUseCase.DeleteProduct(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
```

**Key Points:**
- Inject the use case through constructor
- Create Request/Response DTOs (Data Transfer Objects)
- Add validation tags: `binding:"required,email,min=0"` etc.
- Return appropriate HTTP status codes
- Each handler should be a Gin HandlerFunc

---

### Step 5: Register Routes in main.go

Update `cmd/api/main.go` to register the new routes.

```go
func main() {
	// Load configuration
	cfg := config.NewConfig()

	// Initialize dependencies - Product
	productRepo := repository.NewInMemoryProductRepository()
	productUseCase := usecase.NewProductUseCase(productRepo)
	productHandler := interfaces.NewProductHandler(productUseCase)

	// Initialize router
	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	// Health check
	router.GET("/health", interfaces.HealthCheck)

	// Register routes
	productsGroup := router.Group("/products")
	{
		productsGroup.POST("", productHandler.CreateProduct)         // POST /products
		productsGroup.GET("", productHandler.ListProducts)          // GET /products
		productsGroup.GET("/:id", productHandler.GetProduct)        // GET /products/:id
		productsGroup.PUT("/:id", productHandler.UpdateProduct)     // PUT /products/:id
		productsGroup.DELETE("/:id", productHandler.DeleteProduct)  // DELETE /products/:id
	}

	// Start server
	serverAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	router.Run(serverAddr)
}
```

**Key Points:**
- Create and inject all dependencies in order (repo → usecase → handler)
- Use `router.Group()` to group related routes
- Use appropriate HTTP methods (GET, POST, PUT, DELETE, PATCH)
- Register handler functions with route paths

---

## Quick Reference: Common HTTP Methods

| Method | Purpose | Example |
|--------|---------|---------|
| `GET` | Retrieve data | `GET /products` (list all), `GET /products/:id` (get one) |
| `POST` | Create data | `POST /products` (create new) |
| `PUT` | Replace entire resource | `PUT /products/:id` (update all fields) |
| `PATCH` | Partial update | `PATCH /products/:id` (update some fields) |
| `DELETE` | Delete data | `DELETE /products/:id` (delete) |

---

## Common HTTP Status Codes

| Code | Meaning | When to Use |
|------|---------|------------|
| 200 | OK | Successful GET request |
| 201 | Created | Successful POST request (resource created) |
| 204 | No Content | Successful DELETE, or response with no body |
| 400 | Bad Request | Invalid input/validation error |
| 401 | Unauthorized | Authentication failed |
| 403 | Forbidden | User doesn't have permission |
| 404 | Not Found | Resource doesn't exist |
| 500 | Server Error | Unexpected server error |

---

## Gin Binding Validation Tags

Use these tags in struct fields for automatic validation:

```go
type CreateRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Age      int    `json:"age" binding:"min=0,max=150"`
	Price    float64 `json:"price" binding:"required,min=0"`
	URL      string `json:"url" binding:"required,url"`
	Filename string `json:"filename" binding:"required,endswith=.txt"`
}
```

Common tags:
- `required` - Field must be provided
- `email` - Must be valid email
- `min=X` - Minimum value/length
- `max=X` - Maximum value/length
- `url` - Must be valid URL
- `len=X` - Exact length

---

## Testing Your New Route

### Using cURL

```bash
# Create a product
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Laptop",
    "description": "High-performance laptop",
    "price": 999.99,
    "stock": 10
  }'

# List all products
curl http://localhost:8080/products

# Get specific product
curl http://localhost:8080/products/{product_id}

# Update product
curl -X PUT http://localhost:8080/products/{product_id} \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Gaming Laptop",
    "description": "High-performance gaming laptop",
    "price": 1299.99,
    "stock": 5
  }'

# Delete product
curl -X DELETE http://localhost:8080/products/{product_id}
```

### Using Postman or Insomnia

1. Create POST request to `http://localhost:8080/products`
2. Set Header: `Content-Type: application/json`
3. Set Body (JSON):
   ```json
   {
     "name": "Product Name",
     "description": "Description",
     "price": 100.00,
     "stock": 10
   }
   ```
4. Send request and check response

---

## Summary

To add a new route, follow these steps:

1. **Domain** (`internal/domain/`) - Define entity and interfaces
2. **Repository** (`internal/repository/`) - Implement data access
3. **Use Case** (`internal/usecase/`) - Implement business logic
4. **Handler** (`internal/interfaces/`) - Handle HTTP requests
5. **Routes** (`cmd/api/main.go`) - Register routes in router

This ensures clean separation of concerns and makes your code:
- ✅ Easy to test
- ✅ Easy to maintain
- ✅ Loosely coupled
- ✅ Highly scalable
