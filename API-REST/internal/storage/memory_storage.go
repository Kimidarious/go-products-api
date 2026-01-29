package storage

import (
	"API-REST/API-REST/internal/domain"
	"sync"
	"time"
)

type MemoryStorage struct {
	products map[int]domain.Product
	nextID   int
	mu       sync.RWMutex
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		products: make(map[int]domain.Product),
		nextID:   1,
	}
}

func (s *MemoryStorage) Create(req domain.CreateProductRequest) (domain.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	product := domain.Product{
		ID:          s.nextID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	s.products[s.nextID] = product
	s.nextID++

	return product, nil
}

func (s *MemoryStorage) GetAll() []domain.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()

	products := make([]domain.Product, 0, len(s.products))
	for _, p := range s.products {
		products = append(products, p)
	}

	return products
}

func (s *MemoryStorage) GetByID(id int) (domain.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	product, exists := s.products[id]
	if !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}

	return product, nil
}

func (s *MemoryStorage) Update(id int, req domain.UpdateProductRequest) (domain.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	product, exists := s.products[id]
	if !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}

	if req.Name != nil {
		product.Name = *req.Name
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.Stock != nil {
		product.Stock = *req.Stock
	}

	product.UpdatedAt = time.Now()
	s.products[id] = product

	return product, nil
}

func (s *MemoryStorage) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.products[id]; !exists {
		return domain.ErrProductNotFound
	}

	delete(s.products, id)
	return nil
}