package repository

import (
	"context"

	"github.com/aksan-yoma/juniordev1/internal/domain/entity"
)

// ProductRepository defines the interface for product data operations
// This is the port in hexagonal architecture
type ProductRepository interface {
	Create(ctx context.Context, product *entity.Product) error
	FindByID(ctx context.Context, id uint) (*entity.Product, error)
	FindAll(ctx context.Context) ([]entity.Product, error)
	Update(ctx context.Context, product *entity.Product) error
	Delete(ctx context.Context, id uint) error
}
