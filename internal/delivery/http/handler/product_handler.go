package handler

import (
	"net/http"
	"strconv"

	"github.com/aksan-yoma/juniordev1/internal/domain/entity"
	"github.com/aksan-yoma/juniordev1/internal/usecase"
	"github.com/labstack/echo/v4"
)

// ProductHandler handles HTTP requests for products
type ProductHandler struct {
	productUseCase *usecase.ProductUseCase
}

// NewProductHandler creates a new product handler
func NewProductHandler(uc *usecase.ProductUseCase) *ProductHandler {
	return &ProductHandler{
		productUseCase: uc,
	}
}

// CreateProduct handles POST /products
func (h *ProductHandler) CreateProduct(c echo.Context) error {
	var product entity.Product

	if err := c.Bind(&product); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	if err := h.productUseCase.CreateProduct(c.Request().Context(), &product); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, product)
}

// GetAllProducts handles GET /products
func (h *ProductHandler) GetAllProducts(c echo.Context) error {
	products, err := h.productUseCase.GetAllProducts(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch products: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, products)
}

// GetProduct handles GET /products/:id
func (h *ProductHandler) GetProduct(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid product ID",
		})
	}

	product, err := h.productUseCase.GetProductByID(c.Request().Context(), uint(id))
	if err != nil {
		if err == entity.ErrProductNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "Product not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch product",
		})
	}

	return c.JSON(http.StatusOK, product)
}

// UpdateProduct handles PUT /products/:id
func (h *ProductHandler) UpdateProduct(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid product ID",
		})
	}

	var updateData entity.Product
	if err := c.Bind(&updateData); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	product, err := h.productUseCase.UpdateProduct(c.Request().Context(), uint(id), &updateData)
	if err != nil {
		if err == entity.ErrProductNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "Product not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to update product",
		})
	}

	return c.JSON(http.StatusOK, product)
}

// BUG 5: Type Mismatch Error
// Converting string to wrong type
func (h *ProductHandler) DeleteProduct(c echo.Context) error {
	idStr := c.Param("id")

	// BUG: Converting to float64 instead of int/uint
	// This will cause issues because Product.ID is uint, not float64
	// Should use strconv.ParseUint() instead
	id, err := strconv.ParseFloat(idStr, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid product ID",
		})
	}

	// BUG: Passing float64 to a function that expects uint
	if err := h.productUseCase.DeleteProduct(c.Request().Context(), uint(id)); err != nil {
		if err == entity.ErrProductNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "Product not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to delete product",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Product deleted successfully",
	})
}
