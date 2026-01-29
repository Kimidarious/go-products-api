package service

import (
	"API-REST/API-REST/internal/domain"
	"fmt"
)

type Storage interface {
	Create(req domain.CreateProductRequest) (domain.Product, error)
	GetAll() []domain.Product
	GetByID(id int) (domain.Product, error)
	Update(id int, req domain.UpdateProductRequest) (domain.Product, error)
	Delete(id int) error
}

type ProductService struct {
	storage Storage
}

func NewProductService(storage Storage) *ProductService {
	return &ProductService{
		storage: storage,
	}
}

func (s *ProductService) CreateProduct(req domain.CreateProductRequest) (domain.Product, error) {
	if err := req.Validate(); err != nil {
		return domain.Product{}, fmt.Errorf("validation error: %w", err)
	}

	product, err := s.storage.Create(req)
	if err != nil {
		return domain.Product{}, fmt.Errorf("failed to create product: %w", err)
	}

	return product, nil
}

func (s *ProductService) ListProducts() []domain.Product {
	return s.storage.GetAll()
}

func (s *ProductService) GetProduct(id int) (domain.Product, error) {
	product, err := s.storage.GetByID(id)
	if err != nil {
		return domain.Product{}, fmt.Errorf("failed to get product: %w", err)
	}

	return product, nil
}

func (s *ProductService) UpdateProduct(id int, req domain.UpdateProductRequest) (domain.Product, error) {
	if err := req.Validate(); err != nil {
		return domain.Product{}, fmt.Errorf("validation error: %w", err)
	}

	product, err := s.storage.Update(id, req)
	if err != nil {
		return domain.Product{}, fmt.Errorf("failed to update product: %w", err)
	}

	return product, nil
}

func (s *ProductService) DeleteProduct(id int) error {
	if err := s.storage.Delete(id); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	return nil
}