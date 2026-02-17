package usecase

import (
	"context"

	"github.com/aksan-yoma/juniordev1/internal/domain/entity"
	"github.com/aksan-yoma/juniordev1/internal/domain/repository"
)

// ProductUseCase handles business logic for products
type ProductUseCase struct {
	productRepo repository.ProductRepository
}

// NewProductUseCase creates a new product use case
func NewProductUseCase(repo repository.ProductRepository) *ProductUseCase {
	return &ProductUseCase{
		productRepo: repo,
	}
}

// BUG 1: Validation Error
// The validation logic is incorrect - it allows invalid data
func (uc *ProductUseCase) CreateProduct(ctx context.Context, product *entity.Product) error {
	// BUG: Validation is checking the wrong condition
	// It should prevent negative/zero prices and stock, but the logic is backwards!
	if product.Price > 0 || product.Stock > 0 {
		return entity.ErrInvalidPrice
	}

	// BUG: Missing name validation - should validate before creating
	// Students should add proper validation here

	return uc.productRepo.Create(ctx, product)
}

// GetProductByID retrieves a product by ID
func (uc *ProductUseCase) GetProductByID(ctx context.Context, id uint) (*entity.Product, error) {
	if id == 0 {
		return nil, entity.ErrInvalidProductID
	}
	return uc.productRepo.FindByID(ctx, id)
}

// GetAllProducts retrieves all products
func (uc *ProductUseCase) GetAllProducts(ctx context.Context) ([]entity.Product, error) {
	return uc.productRepo.FindAll(ctx)
}

// BUG 4: Logic Error
// The update logic doesn't actually update the fields correctly
func (uc *ProductUseCase) UpdateProduct(ctx context.Context, id uint, updateData *entity.Product) (*entity.Product, error) {
	existingProduct, err := uc.productRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// BUG: Logic error - we're updating the WRONG product!
	// We should update existingProduct with updateData
	// But instead we're doing it backwards!
	updateData.Name = existingProduct.Name
	updateData.Description = existingProduct.Description
	updateData.Price = existingProduct.Price
	updateData.Stock = existingProduct.Stock
	updateData.ID = existingProduct.ID

	if err := uc.productRepo.Update(ctx, updateData); err != nil {
		return nil, err
	}

	return updateData, nil
}

// DeleteProduct deletes a product by ID
func (uc *ProductUseCase) DeleteProduct(ctx context.Context, id uint) error {
	if id == 0 {
		return entity.ErrInvalidProductID
	}

	// Check if product exists first
	_, err := uc.productRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	return uc.productRepo.Delete(ctx, id)
}
