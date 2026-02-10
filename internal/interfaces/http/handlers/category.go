package handlers

import (
	"strconv"

	"pos-gin-api/internal/application/usecases"
	"pos-gin-api/internal/domain/entities"
	"pos-gin-api/internal/interfaces/http/dto"
	"pos-gin-api/internal/shared"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	useCase *usecases.CategoryUseCase
}

func NewCategoryHandler(useCase *usecases.CategoryUseCase) *CategoryHandler {
	return &CategoryHandler{useCase: useCase}
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var req dto.CreateCategoryRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request", err.Error())
		return
	}

	category, err := h.useCase.CreateCategory(&req)
	if err != nil {
		shared.SendInternalServerError(c, "Failed to create category", err.Error())
		return
	}

	shared.SendCreated(c, "Category created successfully", dto.ToCategoryResponse(category))
}

func (h *CategoryHandler) GetAll(c *gin.Context) {
	categories, err := h.useCase.GetAllCategories()
	if err != nil {
		shared.SendInternalServerError(c, "Failed to fetch categories", err.Error())
		return
	}

	// Convert pointers to values for DTO function
	categoryValues := make([]entities.Category, len(categories))
	for i, cat := range categories {
		categoryValues[i] = *cat
	}

	shared.SendOK(c, "Categories fetched successfully", dto.ToCategoryResponses(categoryValues))
}

func (h *CategoryHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		shared.SendBadRequest(c, "Invalid ID", err.Error())
		return
	}

	category, err := h.useCase.GetCategoryByID(uint(id))
	if err != nil {
		shared.SendNotFound(c, "Category not found", err.Error())
		return
	}

	shared.SendOK(c, "Category fetched successfully", dto.ToCategoryResponse(category))
}

func (h *CategoryHandler) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		shared.SendBadRequest(c, "Invalid ID", err.Error())
		return
	}

	var req dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request", err.Error())
		return
	}

	category, err := h.useCase.UpdateCategory(uint(id), &req)
	if err != nil {
		shared.SendInternalServerError(c, "Failed to update category", err.Error())
		return
	}

	shared.SendOK(c, "Category updated successfully", dto.ToCategoryResponse(category))
}
