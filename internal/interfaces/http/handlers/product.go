package handlers

import (
	"strconv"

	"pos-gin-api/internal/application/usecases"
	"pos-gin-api/internal/domain/entities"
	"pos-gin-api/internal/interfaces/http/dto"
	"pos-gin-api/internal/shared"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	useCase *usecases.ProductUseCase
}

func NewProductHandler(useCase *usecases.ProductUseCase) *ProductHandler {
	return &ProductHandler{useCase: useCase}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req dto.CreateProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request", err.Error())
		return
	}

	product, err := h.useCase.CreateProduct(&req)
	if err != nil {
		shared.SendInternalServerError(c, "Failed to create product", err.Error())
		return
	}

	shared.SendCreated(c, "Product created successfully", dto.ToProductResponse(product))
}

func (h *ProductHandler) GetAll(c *gin.Context) {
	products, err := h.useCase.GetAllProducts()
	if err != nil {
		shared.SendInternalServerError(c, "Failed to fetch products", err.Error())
		return
	}

	// Convert pointers to values for DTO function
	productValues := make([]entities.Product, len(products))
	for i, prod := range products {
		productValues[i] = *prod
	}

	shared.SendOK(c, "Products fetched successfully", dto.ToProductResponses(productValues))
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		shared.SendBadRequest(c, "Invalid ID", err.Error())
		return
	}

	product, err := h.useCase.GetProductByID(uint(id))
	if err != nil {
		shared.SendNotFound(c, "Product not found", err.Error())
		return
	}

	shared.SendOK(c, "Product fetched successfully", dto.ToProductResponse(product))
}

func (h *ProductHandler) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		shared.SendBadRequest(c, "Invalid ID", err.Error())
		return
	}

	var req dto.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request", err.Error())
		return
	}

	product, err := h.useCase.UpdateProduct(uint(id), &req)
	if err != nil {
		shared.SendInternalServerError(c, "Failed to update product", err.Error())
		return
	}

	shared.SendOK(c, "Product updated successfully", dto.ToProductResponse(product))
}

func (h *ProductHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		shared.SendBadRequest(c, "Invalid ID", err.Error())
		return
	}

	if err := h.useCase.DeleteProduct(uint(id)); err != nil {
		shared.SendInternalServerError(c, "Failed to delete product", err.Error())
		return
	}

	shared.SendOK(c, "Product deleted successfully", nil)
}
