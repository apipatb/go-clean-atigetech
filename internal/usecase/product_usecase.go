package usecase

import (
	"time"

	"github.com/apipatb/go-clean-atigetech/internal/domain"
	"github.com/google/uuid"
)

// ProductUseCaseImpl implements the ProductUseCase interface
type ProductUseCaseImpl struct {
	productRepo domain.ProductRepository
}

// NewProductUseCase creates a new product use case instance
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

// UpdateProduct updates an existing product
func (u *ProductUseCaseImpl) UpdateProduct(id, name, description string, price float64, stock int) (*domain.Product, error) {
	product, err := u.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	product.Name = name
	product.Description = description
	product.Price = price
	product.Stock = stock
	product.UpdatedAt = time.Now()

	if err := u.productRepo.Update(product); err != nil {
		return nil, err
	}

	return product, nil
}

// DeleteProduct deletes a product by ID
func (u *ProductUseCaseImpl) DeleteProduct(id string) error {
	return u.productRepo.Delete(id)
}

// ListProducts retrieves all products
func (u *ProductUseCaseImpl) ListProducts() ([]*domain.Product, error) {
	return u.productRepo.GetAll()
}

// GetProductByName retrieves a product by name
func (u *ProductUseCaseImpl) GetProductByName(name string) (*domain.Product, error) {
	return u.productRepo.GetByName(name)
}
