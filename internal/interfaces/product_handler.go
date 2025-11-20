package interfaces

import (
	"net/http"

	"github.com/apipatb/go-clean-atigetech/internal/domain"
	"github.com/gin-gonic/gin"
)

// ProductHandler handles HTTP requests for product operations
type ProductHandler struct {
	productUseCase domain.ProductUseCase
}

// NewProductHandler creates a new product handler
func NewProductHandler(productUseCase domain.ProductUseCase) *ProductHandler {
	return &ProductHandler{
		productUseCase: productUseCase,
	}
}

// CreateProductRequest represents the request body for creating a product
type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Price       float64 `json:"price" binding:"required,min=0"`
	Stock       int     `json:"stock" binding:"required,min=0"`
}

// UpdateProductRequest represents the request body for updating a product
type UpdateProductRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Price       float64 `json:"price" binding:"required,min=0"`
	Stock       int     `json:"stock" binding:"required,min=0"`
}

// ProductResponse represents the response for product operations
type ProductResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
}

// GetProductRequest represents the request parameters for getting a product
type GetProductRequest struct {
	ID string `uri:"id" binding:"required"`
}

// CreateProduct handles POST /products request
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req CreateProductRequest

	// Validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call use case
	product, err := h.productUseCase.CreateProduct(req.Name, req.Description, req.Price, req.Stock)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	response := ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
	}

	c.JSON(http.StatusCreated, response)
}

// GetProduct handles GET /products/:id request
func (h *ProductHandler) GetProduct(c *gin.Context) {
	var req GetProductRequest

	// Validate path parameter
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call use case
	product, err := h.productUseCase.GetProduct(req.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	// Return response
	response := ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
	}

	c.JSON(http.StatusOK, response)
}

// ListProducts handles GET /products request
func (h *ProductHandler) ListProducts(c *gin.Context) {
	// Call use case
	products, err := h.productUseCase.ListProducts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Convert to response format
	responses := make([]ProductResponse, len(products))
	for i, product := range products {
		responses[i] = ProductResponse{
			ID:          product.ID,
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
			Stock:       product.Stock,
		}
	}

	c.JSON(http.StatusOK, responses)
}

// UpdateProduct handles PUT /products/:id request
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	var reqUri GetProductRequest
	var reqBody UpdateProductRequest

	// Validate path parameter
	if err := c.ShouldBindUri(&reqUri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate request body
	if err := c.ShouldBindJSON(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call use case
	product, err := h.productUseCase.UpdateProduct(
		reqUri.ID,
		reqBody.Name,
		reqBody.Description,
		reqBody.Price,
		reqBody.Stock,
	)
	if err != nil {
		if err.Error() == "product not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	// Return response
	response := ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
	}

	c.JSON(http.StatusOK, response)
}

// DeleteProduct handles DELETE /products/:id request
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	var req GetProductRequest

	// Validate path parameter
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call use case
	if err := h.productUseCase.DeleteProduct(req.ID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
