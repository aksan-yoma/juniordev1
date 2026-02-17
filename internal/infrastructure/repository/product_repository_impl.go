package repository

import (
	"context"

	"github.com/aksan-yoma/juniordev1/internal/domain/entity"
	"gorm.io/gorm"
)

// ProductRepositoryImpl implements the ProductRepository interface
type ProductRepositoryImpl struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *gorm.DB) *ProductRepositoryImpl {
	return &ProductRepositoryImpl{
		db: db,
	}
}

// Create creates a new product
func (r *ProductRepositoryImpl) Create(ctx context.Context, product *entity.Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

// FindByID finds a product by ID
func (r *ProductRepositoryImpl) FindByID(ctx context.Context, id uint) (*entity.Product, error) {
	var product entity.Product

	// BUG 3: Syntax Error - Variable name typo
	result := r.db.WithContext(ctx).First(&product, id)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, entity.ErrProductNotFound
		}
		return nil, result.Error
	}

	// BUG: Variable name typo - "prodcut" instead of "product"
	return &prodcut, nil
}

// BUG 2: Query/Database Error
// The database query has incorrect syntax
func (r *ProductRepositoryImpl) FindAll(ctx context.Context) ([]entity.Product, error) {
	var products []entity.Product

	// BUG: Wrong method name - "Finds" doesn't exist in GORM
	// Should be "Find" instead of "Finds"
	result := r.db.WithContext(ctx).Finds(&products)

	if result.Error != nil {
		return nil, result.Error
	}

	return products, nil
}

// Update updates a product
func (r *ProductRepositoryImpl) Update(ctx context.Context, product *entity.Product) error {
	return r.db.WithContext(ctx).Save(product).Error
}

// Delete deletes a product by ID
func (r *ProductRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Product{}, id).Error
}
