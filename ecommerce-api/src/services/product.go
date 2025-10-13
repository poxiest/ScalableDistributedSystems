package services

import (
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"ecommerce-api/models"
)

// Predefined brand names for variety
var brands = []string{
	"TechPro", "NovaStar", "PrimeEdge", "Quantum", "Velocity",
	"Nexus", "Phoenix", "Titan", "Zenith", "Fusion",
	"Eclipse", "Horizon", "Apex", "Vortex", "Pulse",
}

// Description templates for different categories
var descriptionTemplates = map[int32][]string{
	1:  {"High-performance electronic device with advanced features", "State-of-the-art technology for modern users", "Premium electronic equipment with cutting-edge design"},
	2:  {"Engaging content for readers of all ages", "Bestselling title with compelling narrative", "Award-winning publication with critical acclaim"},
	3:  {"Quality home and garden essential for everyday use", "Durable and stylish addition to your living space", "Premium home accessory with modern design"},
	4:  {"Comfortable and fashionable clothing item", "Trendy apparel made from premium materials", "Stylish wardrobe essential for all seasons"},
	5:  {"Professional sports equipment for peak performance", "Durable sporting goods for athletes", "High-quality sports gear for training"},
	6:  {"Educational and entertaining toy for children", "Safe and fun playtime companion", "Creative toy that sparks imagination"},
	7:  {"Reliable automotive part for vehicle maintenance", "High-performance car accessory", "Essential automotive component for safety"},
	8:  {"Health and wellness product for better living", "Natural health supplement for daily use", "Medical-grade health equipment"},
	9:  {"Premium beauty product for personal care", "Luxury cosmetic item with natural ingredients", "Professional beauty tool for salon results"},
	10: {"Delicious gourmet food product", "Fresh and nutritious food item", "Premium culinary ingredient"},
	11: {"High-quality music equipment for audiophiles", "Professional audio gear for musicians", "Premium sound system component"},
	12: {"Essential office supply for productivity", "Professional workspace organizer", "High-quality business equipment"},
}

// ProductService handles product business logic
type ProductService struct {
	mu       sync.RWMutex
	products map[int32]*models.Product
}

// NewProductService creates a new product service and loads initial data
func NewProductService() *ProductService {
	s := &ProductService{
		products: make(map[int32]*models.Product, 100000),
	}
	s.loadInitialProducts()
	return s
}

// loadInitialProducts generates and loads 100,000 products at startup
func (s *ProductService) loadInitialProducts() {
	const totalProducts = 100000
		
	categories := make([]int32, 0, len(CategoryIDToName))
	for id := range CategoryIDToName {
		categories = append(categories, id)
	}
	
	for i := 1; i <= totalProducts; i++ {
		// Rotate through categories using modulo
		categoryID := categories[i%len(categories)]
		
		// Rotate through brands
		brand := brands[i%len(brands)]
		
		// Create product name (SKU): "Product [Brand] [ID]"
		productName := fmt.Sprintf("Product %s %d", brand, i)
		
		// Get description template for category
		descriptions := descriptionTemplates[categoryID]
		description := descriptions[rand.Intn(len(descriptions))]
		
		product := &models.Product{
			ProductID:    int32(i),
			SKU:          productName,
			Manufacturer: brand,
			CategoryID:   categoryID,
			Description:  fmt.Sprintf("%s - Model #%d", description, i),
			Weight:       int32(rand.Intn(5000) + 100), // Random weight between 100-5100 grams
			SomeOtherID:  int32(rand.Intn(1000) + 1),   // Random ID between 1-1000
		}
		
		s.products[int32(i)] = product
	}
}

// SearchProducts searches for products by checking exactly 100 products from the map
func (s *ProductService) SearchProducts(query string) (*models.SearchResponse, time.Duration) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	startTime := time.Now()
	
	// Split query by comma for multiple search terms (OR logic)
	searchTerms := strings.Split(query, ",")
	for i, term := range searchTerms {
		searchTerms[i] = strings.ToLower(strings.TrimSpace(term))
	}
	
	var results []models.Product
	totalFound := 0
	const maxCheck = 100
	const maxResults = 20
	
	// Get total number of products
	totalProducts := len(s.products)
	if totalProducts == 0 {
		return &models.SearchResponse{
			Products:   results,
			TotalFound: 0,
			SearchTime: "0.000s",
		}, 0
	}
	
	// Start from a random product ID for variety in results
	startID := int32(rand.Intn(totalProducts) + 1)
	
	// Check exactly 100 products by iterating through map keys
	for i := 0; i < maxCheck; i++ {
		// Calculate the product ID to check (wrapping around if necessary)
		productID := ((startID + int32(i) - 1) % int32(totalProducts)) + 1
		
		product, exists := s.products[productID]
		if !exists {
			// If product doesn't exist at this ID, try the next one
			continue
		}
				
		// Search in name (SKU) and category name
		productName := strings.ToLower(product.SKU)
		categoryName := ""
		if catName, exists := CategoryIDToName[product.CategoryID]; exists {
			categoryName = strings.ToLower(catName)
		}
		
		// Check if ANY of the search terms match name or category
		matched := false
		for _, term := range searchTerms {
			if term != "" && (strings.Contains(productName, term) || strings.Contains(categoryName, term)) {
				matched = true
				break
			}
		}
		
		if matched {
			totalFound++
			if len(results) < maxResults {
				// Make a copy to avoid data races
				productCopy := *product
				results = append(results, productCopy)
			}
		}
	}
	
	duration := time.Since(startTime)
	
	return &models.SearchResponse{
		Products:   results,
		TotalFound: totalFound,
		SearchTime: fmt.Sprintf("%.3fs", duration.Seconds()),
	}, duration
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

// GetTotalProductCount returns the total number of products
func (s *ProductService) GetTotalProductCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.products)
}