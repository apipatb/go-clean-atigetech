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

// ProductRepository defines the interface for product data operations
type ProductRepository interface {
	GetByID(id string) (*Product, error)
	Save(product *Product) error
	Update(product *Product) error
	Delete(id string) error
	GetAll() ([]*Product, error)
	GetByName(name string) (*Product, error)
}

// ProductUseCase defines the interface for product business logic
type ProductUseCase interface {
	GetProduct(id string) (*Product, error)
	CreateProduct(name, description string, price float64, stock int) (*Product, error)
	UpdateProduct(id, name, description string, price float64, stock int) (*Product, error)
	DeleteProduct(id string) error
	ListProducts() ([]*Product, error)
	GetProductByName(name string) (*Product, error)
}
