package services

import (
	"fmt"
	"sync"

	"ecommerce-api/models"
)

// ProductService handles product business logic
type ProductService struct {
	mu       sync.RWMutex
	products map[int32]*models.Product
}

// NewProductService creates a new product service
func NewProductService() *ProductService {
	return &ProductService{
		products: make(map[int32]*models.Product),
	}
}

// GetProduct retrieves a product by ID
func (s *ProductService) GetProduct(productID int32) (*models.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	product, exists := s.products[productID]
	if !exists {
		return nil, fmt.Errorf("product with ID %d not found", productID)
	}

	productCopy := *product
	return &productCopy, nil
}

// AddOrUpdateProduct adds or updates a product
func (s *ProductService) AddOrUpdateProduct(productID int32, product *models.Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	product.ProductID = productID
	s.products[productID] = product
	
	return nil
}

// ProductExists checks if a product exists
func (s *ProductService) ProductExists(productID int32) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, exists := s.products[productID]
	return exists
}