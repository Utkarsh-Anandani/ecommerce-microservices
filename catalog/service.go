package catalog

import (
	"context"

	"github.com/segmentio/ksuid"
)

type Product struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       float64 `json:"price"`
}

type Service interface {
	PostProduct(ctx context.Context, name string, description string, price float64) (*Product, error)
	GetProduct(ctx context.Context, id string) (*Product, error)
	GetProducts(ctx context.Context, skip uint64, take uint64) ([]Product, error)
	GetProductsByIDs(ctx context.Context, ids []string) ([]Product, error)
	SearchProducts(ctx context.Context, query string, skip uint64, take uint64) ([]Product, error)
}

type CatalogService struct {
	repository Repository
}

func NewService(r Repository) Service {
	return &CatalogService{repository: r}
}

func (s *CatalogService) PostProduct(ctx context.Context, name string, description string, price float64) (*Product, error) {
	p := &Product{
		Name: name,
		Description: description,
		Price: price,
		ID: ksuid.New().String(),
	}

	if err := s.repository.PutProduct(ctx, *p); err != nil {
		return nil, err
	}

	return p, nil
}

func (s *CatalogService) GetProduct(ctx context.Context, id string) (*Product, error) {
	return s.repository.GetProductByID(ctx, id)
}

func (s *CatalogService) GetProducts(ctx context.Context, skip uint64, take uint64) ([]Product, error) {
	if take > 100 || (take == 0 && skip == 0) {
		take = 100
	}
	return s.repository.ListProducts(ctx, skip, take)
}

func (s *CatalogService) GetProductsByIDs(ctx context.Context, ids []string) ([]Product, error) {
	return s.repository.ListProductsWithIDs(ctx, ids)
}

func (s *CatalogService) SearchProducts(ctx context.Context, query string, skip uint64, take uint64) ([]Product, error) {
	if take > 100 || (take == 0 && skip == 0) {
		take = 100
	}
	return s.repository.SearchProducts(ctx, query, skip, take)
}
