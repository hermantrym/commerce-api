package service

import (
	"github.com/hermantrym/commerce-api/internal/entity"
	"github.com/hermantrym/commerce-api/internal/repository"
)

type CatalogService interface {
	GetCategories() ([]entity.Category, error)
	GetProducts(limit, offset int) ([]entity.Product, error)
	GetProductBySlug(slug string) (*entity.Product, error)
	GetProductByID(id string) (*entity.Product, error)
}

type catalogService struct {
	productRepo  repository.ProductRepository
	categoryRepo repository.CategoryRepository
}

func NewCatalogService(prodRepo repository.ProductRepository, catRepo repository.CategoryRepository) CatalogService {
	return &catalogService{
		productRepo:  prodRepo,
		categoryRepo: catRepo,
	}
}

func (s *catalogService) GetCategories() ([]entity.Category, error) {
	return s.categoryRepo.FindAll()
}

func (s *catalogService) GetProducts(limit, offset int) ([]entity.Product, error) {
	if limit == 0 {
		limit = 30 // Default pagination limit
	}
	return s.productRepo.FindAll(limit, offset)
}

func (s *catalogService) GetProductBySlug(slug string) (*entity.Product, error) {
	return s.productRepo.FindBySlug(slug)
}

func (s *catalogService) GetProductByID(id string) (*entity.Product, error) {
	return s.productRepo.FindByID(id)
}
