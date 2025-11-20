package repository

import (
	"errors"
	"sync"

	"github.com/apipatb/go-clean-atigetech/internal/domain"
)

// InMemoryProductRepository is an in-memory implementation of ProductRepository
type InMemoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
}

// NewInMemoryProductRepository creates a new in-memory product repository
func NewInMemoryProductRepository() domain.ProductRepository {
	return &InMemoryProductRepository{
		products: make(map[string]*domain.Product),
	}
}

// GetByID retrieves a product by ID
func (r *InMemoryProductRepository) GetByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return nil, errors.New("product not found")
	}

	return product, nil
}

// Save saves a product
func (r *InMemoryProductRepository) Save(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[product.ID]; exists {
		return errors.New("product already exists")
	}

	r.products[product.ID] = product
	return nil
}

// Update updates a product
func (r *InMemoryProductRepository) Update(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[product.ID]; !exists {
		return errors.New("product not found")
	}

	r.products[product.ID] = product
	return nil
}

// Delete deletes a product
func (r *InMemoryProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return errors.New("product not found")
	}

	delete(r.products, id)
	return nil
}

// GetAll retrieves all products
func (r *InMemoryProductRepository) GetAll() ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]*domain.Product, 0, len(r.products))
	for _, product := range r.products {
		products = append(products, product)
	}

	return products, nil
}

// GetByName retrieves a product by name
func (r *InMemoryProductRepository) GetByName(name string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, product := range r.products {
		if product.Name == name {
			return product, nil
		}
	}

	return nil, errors.New("product not found")
}
